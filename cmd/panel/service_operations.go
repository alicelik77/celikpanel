package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/transport"
)

const (
	serviceOperationKindInstall        = "service_install"
	serviceOperationKindRuntimeInstall = "runtime_install"

	serviceOperationQueued    = "queued"
	serviceOperationRunning   = "running"
	serviceOperationSucceeded = "succeeded"
	serviceOperationFailed    = "failed"

	errCodeServiceOperationBusy            = "service_operation_busy"
	errCodeServiceOperationRequestConflict = "service_operation_request_conflict"
	errCodeServiceOperationRunnerPanicked  = "service_operation_runner_panicked"
	errCodeServiceOperationLeaseLost       = "service_operation_lease_lost"

	maxServiceOperationBody = 64 << 10
)

var (
	errServiceOperationBusy            = errors.New("service operation busy")
	errServiceOperationRequestConflict = errors.New("service operation request id conflict")
	errServiceOperationReplay          = errors.New("service operation request replay")
)

type serviceInstallRequest struct {
	ServiceID string `json:"service_id"`
	Package   string `json:"package,omitempty"`
	RequestID string `json:"request_id"`
	// alpha.105 (D-034 amendment): the PHP version a database tool is
	// installed for (a bundle's choice), and the owner's confirmation of
	// what the install brings beyond what it names. They live in the running
	// operation only; an interrupted install that resumes keeps the check
	// with nothing confirmed, so it never installs a notable package.
	PHPVersion        string   `json:"php_version,omitempty"`
	CheckInstalls     bool     `json:"check_installs,omitempty"`
	ConfirmedInstalls []string `json:"confirmed_installs,omitempty"`
	// InstallTogether (alpha.124, D-045 follow-up): the missing requirements
	// the owner confirmed to install first, as the install plan lists them.
	// It must equal the plan's list; the install then runs on the server as
	// one durable operation (service_install_together).
	InstallTogether []string `json:"install_together,omitempty"`
	// AcceptedPointUpdates is set only by a reviewed server setup step (never
	// from a request body): the exact "package=version" distribution point
	// updates its review listed and its confirmation covered.
	AcceptedPointUpdates []string `json:"-"`
	// LeaveHelpersOff is set only by the panel's own automatic connect of the
	// mail virus scan: a helper unit the owner switched off stays off.
	LeaveHelpersOff bool `json:"-"`
}

const maxConfirmedInstalls = 64

// validServiceInstallChoices checks the alpha.105 fields of an install.
func validServiceInstallChoices(req serviceInstallRequest) string {
	if req.PHPVersion != "" {
		// alpha.124: Roundcube's PHP version is chosen at its install too.
		if req.ServiceID != "phpmyadmin" && req.ServiceID != "phppgadmin" && req.ServiceID != "roundcube" {
			return "php_version is chosen only for phpMyAdmin, phpPgAdmin and Roundcube"
		}
		if !phpToolVersionPattern.MatchString(req.PHPVersion) {
			return "invalid php_version"
		}
	}
	if len(req.ConfirmedInstalls) > maxConfirmedInstalls {
		return "too many confirmed_installs"
	}
	for _, name := range req.ConfirmedInstalls {
		if !installPreviewPackagePattern.MatchString(name) {
			return "invalid confirmed_installs"
		}
	}
	return ""
}

type serviceOperationResult map[string]any

// serviceOperationFailure keeps the raw cause in memory for server logs only.
// Code and Message are stable, sanitized values safe to persist and return.
type serviceOperationFailure struct {
	Code    string
	Message string
	Cause   error
	// Component, Step and Detail are the owner guidance for an install
	// failure (service_failure_guidance.go); empty for other failures.
	Component string
	Step      string
	Detail    string
	// RepairCommand: what the owner runs before dpkg goes on (package_repair.go).
	RepairCommand string
}

func operationFailure(code, message string, cause error) *serviceOperationFailure {
	return &serviceOperationFailure{Code: code, Message: message, Cause: cause}
}

type serviceOperationError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Optional install-failure guidance read back from a failed row: the
	// component, the install step and one bounded, redacted host line.
	Component string `json:"component,omitempty"`
	Step      string `json:"step,omitempty"`
	Detail    string `json:"detail,omitempty"`
	// Reason refines HOST_MUTATION_BUSY with a transport.HostMutationReason*
	// code when the cause is known, and a failure that needs RepairCommand with
	// a hostcmd.PackageRepairReason*; empty otherwise.
	Reason string `json:"reason,omitempty"`
	// RepairCommand is the one line the server's owner runs before the package
	// manager accepts a change again (package_repair.go).
	RepairCommand string `json:"repair_command,omitempty"`
}

type serviceOperation struct {
	ID            string                 `json:"id"`
	RequestID     string                 `json:"request_id,omitempty"`
	Kind          string                 `json:"kind"`
	ServiceID     string                 `json:"service_id"`
	PackageName   string                 `json:"package_name,omitempty"`
	Status        string                 `json:"status"`
	Phase         string                 `json:"phase"`
	StartedAt     string                 `json:"started_at"`
	FinishedAt    string                 `json:"finished_at,omitempty"`
	Result        json.RawMessage        `json:"result,omitempty"`
	Error         *serviceOperationError `json:"error,omitempty"`
	OperationData string                 `json:"-"`
	// SetupChild marks an operation that a server setup run started as one of
	// its own steps. It is derived when the operation is read, not stored: the
	// run's execution record names the operation's request id.
	// SetupChild, bir sunucu kurulumunun kendi adımı olarak başlattığı işlemi
	// işaretler. Okunurken türetilir, saklanmaz.
	SetupChild bool `json:"setup_child,omitempty"`
}

// markServerSetupChild sets SetupChild when a server setup execution lists the
// operation's request id as one of its steps. A lookup that fails leaves it
// false: the operation is then treated as an ordinary one.
// markServerSetupChild, bir sunucu kurulumu yürütmesi işlemin istek kimliğini
// adımı olarak listeliyorsa SetupChild'ı ayarlar. Arama başarısız olursa false
// kalır; işlem sıradan sayılır.
func (p *Panel) markServerSetupChild(ctx context.Context, op serviceOperation) serviceOperation {
	// A state the runner could not save yet is shown from memory (it is
	// presentation only: the saved row keeps its real phase).
	// A row being settled after its Finish failed says what is being done
	// with it (D1); an unsaved wait, more specific, is laid over that.
	op = overlayServiceOperationSettle(op)
	op = overlayServiceOperationPanelBusy(op)
	if !validServiceOperationID(op.RequestID) {
		return op
	}
	var found int
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT 1 FROM server_setup_executions
		WHERE instr(execution_json, ?) > 0 LIMIT 1`,
		`"request_id":"`+op.RequestID+`"`,
	).Scan(&found)
	if err == nil {
		op.SetupChild = true
	}
	return op
}

func (p *Panel) markServerSetupChildPtr(ctx context.Context, op *serviceOperation) *serviceOperation {
	if op == nil {
		return nil
	}
	marked := p.markServerSetupChild(ctx, *op)
	return &marked
}

type serviceOperationActor struct {
	UserID    int
	IP        string
	UserAgent string
}

type serviceOperationRunner func(context.Context, func(string) error) (serviceOperationResult, *serviceOperationFailure)

func captureServiceOperationActor(r *http.Request) serviceOperationActor {
	actor := serviceOperationActor{
		UserID:    currentUserID(r),
		IP:        clientIP(r),
		UserAgent: r.UserAgent(),
	}
	if len(actor.UserAgent) > 300 {
		actor.UserAgent = actor.UserAgent[:300]
	}
	return actor
}

func decodeServiceOperationJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxServiceOperationBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

// handleServiceInstall enqueues the machine mutation and returns immediately.
// The package manager, service configuration, scan and firewall work runs on a
// background context that is deliberately independent from r.Context().
func (p *Panel) handleServiceInstall(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// A new install must not stack on top of an interrupted operation that
	// startup could not resolve; the refusal carries the reason so the screen
	// can say it instead of spinning.
	// Yeni bir kurulum, açılışın çözemediği yarım kalmış bir işlemin üstüne
	// binmemeli; ret, sebebi taşır ki ekran dönmek yerine onu söyleyebilsin.
	if !p.requireSubsystemOperational(w, degradedSubsystemServiceOperations) {
		return
	}
	var req serviceInstallRequest
	if err := decodeServiceOperationJSON(w, r, &req); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if !validServiceOperationID(req.RequestID) {
		writeClientError(w, http.StatusBadRequest, "invalid request_id")
		return
	}
	req.ServiceID = strings.TrimSpace(req.ServiceID)
	req.Package = strings.TrimSpace(req.Package)
	req.PHPVersion = strings.TrimSpace(req.PHPVersion)
	if req.ServiceID == "" {
		writeClientError(w, http.StatusBadRequest, "service_id is required")
		return
	}
	if reason := validServiceInstallChoices(req); reason != "" {
		writeClientError(w, http.StatusBadRequest, reason)
		return
	}
	if core.GetManagedServiceByID(req.ServiceID) == nil {
		writeClientError(w, http.StatusBadRequest, "unknown managed service")
		return
	}
	if !requireAdministratorForComponent(w, r, req.ServiceID) {
		return
	}
	// Slice S3: the database tool cannot be turned on in a build without its
	// screens or program, or without a database engine; nothing queues.
	if p.refuseDBManagerInstall(w, r, req.ServiceID) {
		return
	}
	// alpha.124 (D-045 follow-up): missing requirements confirmed in the
	// install window are installed first, in one durable operation.
	if len(req.InstallTogether) > 0 {
		p.startInstallTogether(w, r, req)
		return
	}
	existing, found, err := p.idempotentServiceOperation(
		r.Context(), req.RequestID, serviceOperationKindInstall, req.ServiceID, req.Package,
	)
	if err != nil {
		if errors.Is(err, errServiceOperationRequestConflict) {
			writeServiceOperationRequestConflict(w)
			return
		}
		writeServerError(w, err)
		return
	}
	if found {
		writeAcceptedServiceOperation(w, existing)
		return
	}
	if managedDNSEngineServiceID(req.ServiceID) {
		writeDNSEngineWorkflowRequired(w)
		return
	}
	if refuseComponentInstalledByVersion(w, req.ServiceID) {
		return
	}
	// D-043: a withdrawn version or engine is refused before anything queues.
	if p.refuseWithdrawnInstall(w, r, req.ServiceID, req.Package, req.PHPVersion) {
		return
	}
	release, busy := p.beginServiceMutation(w, r)
	if busy {
		return
	}
	releaseInHandler := true
	defer func() {
		if releaseInHandler {
			release()
		}
	}()
	actor := captureServiceOperationActor(r)
	op, err := p.createServiceOperationRequestWithState(
		r.Context(), serviceOperationKindInstall, req.ServiceID, req.Package, req.RequestID, actor,
		"queued", encodeServiceInstallOperationData(req),
	)
	if errors.Is(err, errServiceOperationBusy) {
		writeServiceOperationBusy(w)
		return
	}
	if errors.Is(err, errServiceOperationReplay) {
		writeAcceptedServiceOperation(w, op)
		return
	}
	if errors.Is(err, errServiceOperationRequestConflict) {
		writeServiceOperationRequestConflict(w)
		return
	}
	if err != nil {
		writeServerError(w, err)
		return
	}

	p.launchServiceOperation(
		op, actor, "installing",
		"service.install:"+req.ServiceID,
		"service.install.failed:"+req.ServiceID,
		release,
		func(ctx context.Context, advance func(string) error) (serviceOperationResult, *serviceOperationFailure) {
			return p.runServiceInstall(ctx, req, advance)
		},
	)
	releaseInHandler = false
	writeAcceptedServiceOperation(w, op)
}

// refuseComponentInstalledByVersion answers the generic package install for a
// runtime that is installed by version through its own path (alpha.140: the
// alpha.138 lab sent it for Node.js; it was queued and then failed at the
// package step with "cannot be installed automatically on this system yet",
// although Components → Node.js installs it). Nothing is queued: the answer
// says where the version is chosen. The Agent keeps its own refusal
// (install_rpc.go) as the second line.
// Kendi yolundan sürüm sürüm kurulan çalışma ortamının genel paket kurulumunu
// kuyruğa almadan reddeder ve sürümün nerede seçildiğini söyler.
func refuseComponentInstalledByVersion(w http.ResponseWriter, ids ...string) bool {
	for _, id := range ids {
		svc := core.GetManagedServiceByID(id)
		if !svc.InstalledByVersion() {
			continue
		}
		log.Printf("[409] generic install refused for %s: it is installed by version from Components", svc.ID)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(apiErrorBody{
			Error: svc.Name + " is not installed as a package: open Components → " + svc.Name +
				" and choose a version there. Nothing was queued and nothing was changed.",
			Code:   errCodeComponentInstalledByVersion,
			Action: "/components?component=" + svc.ID + "&install=",
			Vars:   map[string]string{"component": svc.ID, "name": svc.Name},
		})
		return true
	}
	return false
}

func writeAcceptedServiceOperation(w http.ResponseWriter, op serviceOperation) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]any{"operation": op})
}

func writeServiceOperationBusy(w http.ResponseWriter) {
	writeServiceOperationBusyReason(w, "")
}

// Right after an update the first one-click install said "another package
// operation is already in progress" while no operation was listed (owner,
// alpha.120): the holder was the start-up work the Agent and the Panel run
// after an update or restart. A busy refusal whose holder is such work says
// so (reason agent_startup): nobody needs to act, it ends by itself within a
// minute or two, and the same press works then. Nothing is retried for the
// owner.
// Guncellemeden sonraki baslangic isi mesgul ettiyse ret bunu soyler.
const (
	serviceOperationBusyReasonStartup = "agent_startup"
	// serviceOperationBusyReasonAgentHeld: the Agent refuses every change
	// because it could not prove what an unfinished one left on the server (25
	// December 2026). Waiting does not end it; the Agent's own start does.
	serviceOperationBusyReasonAgentHeld = "agent_held"
	// serviceOperationBusyReasonAgentHeldProvider: the same, said to somebody
	// who does not own the server (the VPN page is open to customers).
	serviceOperationBusyReasonAgentHeldProvider = "agent_held_provider"
	panelStartupBusyWindow                      = 10 * time.Minute
)

// panelProcessStartedAt is when this Panel process started.
var panelProcessStartedAt = time.Now()

// serviceOperationBusyReason: agent_startup when the active Agent job that
// refused the change is start-up work: this Panel process started at most
// panelStartupBusyWindow ago and the job did not start before it (a job
// older than this start is something else, said as before). "" otherwise.
func serviceOperationBusyReason(job *agentMutationJob, started, now time.Time) string {
	if job == nil || now.Sub(started) > panelStartupBusyWindow {
		return ""
	}
	if !job.StartedAt.IsZero() && job.StartedAt.Before(started.Add(-2*time.Minute)) {
		return ""
	}
	return serviceOperationBusyReasonStartup
}

func writeServiceOperationBusyReason(w http.ResponseWriter, reason string) {
	// alpha.145 lab, D1: a refusal while an earlier operation's row is being
	// settled, or could not be, says so and who acts; "wait for it to finish"
	// alone was said of a row that would never finish.
	if reason == "" {
		reason = serviceOperationSettleBusyReason()
	}
	message := "another package operation is already in progress"
	switch reason {
	case serviceOperationBusyReasonStartup:
		message = "the server is finishing its start-up work after an update or restart; this ends by itself in a minute or two"
	case serviceOperationBusyReasonAgentHeld:
		message = "the server agent holds every change, because it could not prove what an unfinished change left on this server; websites, mail and DNS keep running; the server owner runs sudo systemctl restart celikpanel-agent (only the agent restarts, it finishes the check at its start), then presses the same button again"
	case serviceOperationBusyReasonAgentHeldProvider:
		message = "nothing was changed: this server holds every change until its administrator has checked one that did not finish; websites, mail and DNS keep running; ask your administrator or provider to look at it, then press the same button again"
	case serviceOperationBusyReasonStartupDeciding:
		message = "the server restarted while a change was running; the panel waits until the server has finished starting and has checked what was done, which ends by itself within a few minutes, then press the same button again"
	case serviceOperationBusyReasonSettling:
		message = "the panel could not yet record the end of the previous server change and is reading what the server did (an interrupted install is first run once more); this ends by itself, then press the same button again"
	case serviceOperationBusyReasonUnsettled:
		message = "the panel could not record the end of the previous server change; the server owner first checks the agent (sudo systemctl status celikpanel-agent), then runs sudo systemctl restart celikpanel-panel (only the panel's web process restarts), which records it, then press the same button again"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error:  message,
		Code:   errCodeServiceOperationBusy,
		Action: "/api/v1/service/operation",
		Reason: reason,
	})
}

func writeServiceOperationRequestConflict(w http.ResponseWriter) {
	writeCodedError(
		w,
		http.StatusConflict,
		errCodeServiceOperationRequestConflict,
		"request_id already belongs to another package operation",
		"",
	)
}

// rejectIfServiceOperationBusy gates synchronous package mutations that have
// not yet moved to the durable job runner.
func (p *Panel) beginServiceMutation(w http.ResponseWriter, r *http.Request) (func(), bool) {
	release, refusal, err := p.admitServiceMutation(r.Context())
	switch {
	case err != nil:
		writeServerError(w, err)
		return nil, true
	case refusal == serviceMutationRefusedSetup:
		writeCodedError(w, http.StatusConflict, "server_setup_busy", "Server setup is in progress. Follow its current operation.", "/setup")
		return nil, true
	case refusal != "":
		if refusal == serviceMutationRefusedBusy {
			refusal = ""
		}
		writeServiceOperationBusyReason(w, refusal)
		return nil, true
	}
	return release, false
}

// The refusals of admitServiceMutation that are not a busy reason of their own.
const (
	serviceMutationRefusedSetup = "server_setup_busy"
	serviceMutationRefusedBusy  = "busy"
)

// admitServiceMutation is the admission of one service mutation, for a
// person's request (beginServiceMutation) and for the panel's own work that
// runs without one (webmail_address_auto.go): a reviewed setup that is
// changing the server, another operation, or an Agent job holds it. It
// returns the held lease's release, or the refusal (serviceMutationRefusedSetup,
// serviceMutationRefusedBusy or a busy reason such as agent_startup), or an
// error when admission could not be checked; nothing is held then.
func (p *Panel) admitServiceMutation(ctx context.Context) (func(), string, error) {
	// A reviewed setup owns the package/configuration sequence until it reaches
	// a terminal state; parallel manual changes would invalidate later steps.
	if active, err := p.serverSetupExecutionMutating(ctx); err != nil {
		return nil, "", err
	} else if active {
		return nil, serviceMutationRefusedSetup, nil
	}
	if !p.serviceMutationMu.TryLock() {
		return nil, serviceMutationRefusedBusy, nil
	}
	release := p.serviceMutationMu.Unlock
	op, err := p.activeServiceOperation(ctx)
	if err != nil {
		release()
		return nil, "", err
	}
	if op != nil {
		release()
		return nil, serviceMutationRefusedBusy, nil
	}
	statusCtx, statusCancel := context.WithTimeout(ctx, panelMutationFinishTimeout)
	agentJob, hold, statusErr := p.statusAgentMutationWithHold(statusCtx, "")
	statusCancel()
	if statusErr != nil {
		release()
		// Admission is checked before any change; an Agent that cannot be
		// reached is named by writeServerError (AGENT_UNREACHABLE), any other
		// cause keeps the generic answer.
		// Kabul her değişiklikten önce denetlenir; ulaşılamayan Agent'ı
		// writeServerError adıyla söyler, diğer nedenler genel yanıtta kalır.
		return nil, "", fmt.Errorf("verify privileged service mutation admission: %w", statusErr)
	}
	if agentJob != nil && agentMutationActive(agentJob.Status) {
		release()
		if hold != "" {
			log.Printf("[409] service mutation refused: the agent holds every change (%s) after %s", hold, hostMutationBusyHolderName(agentJob))
			return nil, serviceOperationBusyReasonAgentHeld, nil
		}
		reason := serviceOperationBusyReason(agentJob, panelProcessStartedAt, time.Now())
		if reason != "" {
			log.Printf("[409] service mutation refused: start-up work %s holds the server", hostMutationBusyHolderName(agentJob))
			return nil, reason, nil
		}
		return nil, serviceMutationRefusedBusy, nil
	}
	return release, "", nil
}

func newServiceOperationID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func nullablePositiveInt(value int) any {
	if value > 0 {
		return value
	}
	return nil
}

func nullableNonEmpty(value string) any {
	if value != "" {
		return value
	}
	return nil
}

func (p *Panel) createServiceOperation(
	ctx context.Context,
	kind, serviceID, packageName string,
	actor serviceOperationActor,
) (serviceOperation, error) {
	return p.createServiceOperationRequest(ctx, kind, serviceID, packageName, "", actor)
}

func (p *Panel) createServiceOperationRequest(
	ctx context.Context,
	kind, serviceID, packageName, requestID string,
	actor serviceOperationActor,
) (serviceOperation, error) {
	return p.createServiceOperationRequestWithState(
		ctx, kind, serviceID, packageName, requestID, actor, "queued", "",
	)
}

func (p *Panel) createServiceOperationRequestWithState(
	ctx context.Context,
	kind, serviceID, packageName, requestID string,
	actor serviceOperationActor,
	initialPhase, operationData string,
) (serviceOperation, error) {
	id, err := newServiceOperationID()
	if err != nil {
		return serviceOperation{}, err
	}
	if requestID == "" {
		// Older API clients do not know a pre-request id. Giving their operation
		// a server-generated identity preserves the schema invariant, although
		// only new clients can recover a lost POST response by that identity.
		// Eski API istemcileri istek öncesi kimliği bilmez. Sunucunun ürettiği
		// kimlik şema değişmezini korur; kayıp POST yanıtını bu kimlikle yalnız
		// yeni istemciler kurtarabilir.
		requestID = id
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	op := serviceOperation{
		ID: id, RequestID: requestID, Kind: kind, ServiceID: serviceID, PackageName: packageName,
		Status: serviceOperationQueued, Phase: initialPhase, StartedAt: now,
		OperationData: operationData,
	}
	_, err = p.db.GetDB().ExecContext(ctx, `
		INSERT INTO service_operations (
			id, request_id, kind, service_id, package_name, status, phase,
			operation_data,
			requested_by, request_ip, user_agent,
			started_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, requestID, kind, serviceID, nullableNonEmpty(packageName),
		serviceOperationQueued, initialPhase, nullableNonEmpty(operationData),
		nullablePositiveInt(actor.UserID), nullableNonEmpty(actor.IP), nullableNonEmpty(actor.UserAgent),
		now, now, now,
	)
	if err == nil {
		return op, nil
	}
	if requestID != "" {
		existing, found, lookupErr := p.idempotentServiceOperation(
			ctx, requestID, kind, serviceID, packageName,
		)
		if lookupErr != nil {
			return serviceOperation{}, lookupErr
		}
		if found {
			return existing, errServiceOperationReplay
		}
	}
	active, activeErr := p.activeServiceOperation(ctx)
	if activeErr == nil && active != nil {
		return serviceOperation{}, errServiceOperationBusy
	}
	return serviceOperation{}, err
}

// serviceOperationFailureAudit (Beta-1 lab, 17 Dec 2026): an install the
// Agent held for the administrator's confirmation of what it also brings
// (INSTALL_NEEDS_CONFIRMATION; nothing was installed) is recorded as waiting
// for that confirmation, not as "could not install". Every other failure
// keeps its action.
// Onay bekleyen kurulum "kuramadı" değil, onay bekliyor diye kaydedilir.
func serviceOperationFailureAudit(failureAudit string, result serviceOperationResult) string {
	const failed = "service.install.failed:"
	if refusal, _ := result["install_refusal"].(string); refusal == "INSTALL_NEEDS_CONFIRMATION" && strings.HasPrefix(failureAudit, failed) {
		return "service.install.confirmation:" + strings.TrimPrefix(failureAudit, failed)
	}
	return failureAudit
}

func (p *Panel) launchServiceOperation(
	op serviceOperation,
	actor serviceOperationActor,
	initialPhase, successAudit, failureAudit string,
	releaseMutation func(),
	runner serviceOperationRunner,
) {
	p.launchServiceOperationWithAudit(
		op, actor, initialPhase, successAudit, failureAudit,
		releaseMutation, runner, p.auditServiceOperation,
	)
}

type serviceOperationAuditWriter func(context.Context, serviceOperationActor, string)

// launchServiceOperationWithAudit owns the mutation lock until a terminal row
// is durably persisted. The injected writer keeps that ordering testable even
// when an audit backend becomes slow.
// launchServiceOperationWithAudit, terminal satır kalıcı olarak yazılana dek
// değişiklik kilidini tutar. Enjekte edilen yazıcı, denetim altyapısı yavaşlasa
// bile bu sıralamanın test edilebilmesini sağlar.
func (p *Panel) launchServiceOperationWithAudit(
	op serviceOperation,
	actor serviceOperationActor,
	initialPhase, successAudit, failureAudit string,
	releaseMutation func(),
	runner serviceOperationRunner,
	auditWriter serviceOperationAuditWriter,
) {
	p.launchServiceOperationWithAuditMode(
		op, actor, initialPhase, successAudit, failureAudit,
		releaseMutation, runner, auditWriter, false, false, false,
	)
}

func wireGuardInstallNeedsPeerSync(op serviceOperation) bool {
	return op.Kind == serviceOperationKindInstall && op.ServiceID == "wireguard"
}

func powerDNSInstallNeedsZoneSync(op serviceOperation) bool {
	return op.Kind == serviceOperationKindInstall && op.ServiceID == "pdns"
}

const firewallChildPhasePrefix = "firewall-child/v1|"
const mailTLSChildPhasePrefix = "mail-tls-child/v1|"

type firewallChildIdentity struct {
	RequestID string
	OwnerID   string
	Qualifier string
}

type mailTLSChildIdentity struct {
	RequestID string
	OwnerID   string
	Qualifier string
}

func mailProfileNeedsMailTLSSync(op serviceOperation) bool {
	return op.Kind == serviceOperationKindMailProfileInstall
}

func encodeMailTLSChildPhase(identity mailTLSChildIdentity) (string, error) {
	if !validServiceOperationID(identity.RequestID) ||
		!validServiceOperationID(identity.OwnerID) ||
		!mutationpayload.ValidMailTLSSyncQualifier(identity.Qualifier) {
		return "", errors.New("invalid mail TLS child identity")
	}
	return mailTLSChildPhasePrefix + identity.RequestID + "|" +
		identity.OwnerID + "|" + identity.Qualifier, nil
}

func parseMailTLSChildPhase(phase string) (mailTLSChildIdentity, bool) {
	if !strings.HasPrefix(phase, mailTLSChildPhasePrefix) {
		return mailTLSChildIdentity{}, false
	}
	parts := strings.Split(strings.TrimPrefix(phase, mailTLSChildPhasePrefix), "|")
	if len(parts) != 3 {
		return mailTLSChildIdentity{}, false
	}
	identity := mailTLSChildIdentity{
		RequestID: parts[0], OwnerID: parts[1], Qualifier: parts[2],
	}
	if !validServiceOperationID(identity.RequestID) ||
		!validServiceOperationID(identity.OwnerID) ||
		!mutationpayload.ValidMailTLSSyncQualifier(identity.Qualifier) {
		return mailTLSChildIdentity{}, false
	}
	return identity, true
}

func serviceOperationNeedsFirewallSync(op serviceOperation) bool {
	return op.Kind == serviceOperationKindInstall ||
		op.Kind == serviceOperationKindMailProfileInstall ||
		op.Kind == serviceOperationKindRemoveTogether ||
		op.Kind == serviceOperationKindInstallTogether
}

func serviceOperationFirewallPhase(op serviceOperation) string {
	if op.Kind == serviceOperationKindMailProfileInstall {
		return mailProfilePhase(op.ServiceID, "firewall")
	}
	return "firewall"
}

func encodeFirewallChildPhase(identity firewallChildIdentity) (string, error) {
	if !validServiceOperationID(identity.RequestID) ||
		!validServiceOperationID(identity.OwnerID) ||
		!mutationpayload.ValidFirewallApplyQualifier(identity.Qualifier) {
		return "", errors.New("invalid firewall child identity")
	}
	return firewallChildPhasePrefix + identity.RequestID + "|" +
		identity.OwnerID + "|" + identity.Qualifier, nil
}

func parseFirewallChildPhase(phase string) (firewallChildIdentity, bool) {
	if !strings.HasPrefix(phase, firewallChildPhasePrefix) {
		return firewallChildIdentity{}, false
	}
	parts := strings.Split(strings.TrimPrefix(phase, firewallChildPhasePrefix), "|")
	if len(parts) != 3 {
		return firewallChildIdentity{}, false
	}
	identity := firewallChildIdentity{
		RequestID: parts[0],
		OwnerID:   parts[1],
		Qualifier: parts[2],
	}
	if !validServiceOperationID(identity.RequestID) ||
		!validServiceOperationID(identity.OwnerID) ||
		!mutationpayload.ValidFirewallApplyQualifier(identity.Qualifier) {
		return firewallChildIdentity{}, false
	}
	return identity, true
}

// syncFirewallAfterOperation opens the direct firewall child only after the
// outer agent job is exact terminal success. The process mutation lock remains
// held by launchServiceOperationWithAuditMode through this call and panel-row
// terminalization.
//
// A busy host is a wait, not a failure (lab run 4, I1): when the Agent refuses
// the firewall child at admission because another change or the package
// manager is still running, and its ledger holds no job for that child's
// request (proven: nothing ran), the sync is tried again with a fresh read of
// the status and ports, every firewallSyncHostBusyInterval for at most
// firewallSyncHostBusyBound. Between tries the row shows the waiting phase and
// only the launcher's serviceMutationMu stays held (as during the whole
// operation; panelFirewallMu is released). What keeps the host busy is the
// package manager or a job under its own Agent lease, not this lock; the wait
// is bounded either way. Past the bound the operation fails with
// firewall_sync_host_busy naming the cause. A joined, terminal-uncertain or
// unobservable refusal keeps firewall_sync_failed and its reconciliation.
// Meşgul sunucu beklemedir: hiçbir şey başlamadığı kanıtlanırsa güvenlik
// duvarı eşitlemesi sınırlı süre yeniden denenir.
func (p *Panel) syncFirewallAfterOperation(op serviceOperation) *serviceOperationFailure {
	return p.syncFirewallAfterOperationWithin(op, firewallSyncHostBusyBound)
}

// Bounds of the busy wait above; variables only so tests can shorten them.
var (
	firewallSyncHostBusyBound    = 10 * time.Minute
	firewallSyncHostBusyInterval = 5 * time.Second
)

const firewallSyncHostBusyCode = "firewall_sync_host_busy"

func (p *Panel) syncFirewallAfterOperationWithin(op serviceOperation, bound time.Duration) *serviceOperationFailure {
	if !serviceOperationNeedsFirewallSync(op) {
		return nil
	}
	started := time.Now()
	for attempts := 1; ; attempts++ {
		syncCtx, cancelSync := context.WithTimeout(
			context.Background(),
			panelMutationRecoveryTimeout,
		)
		requestID, err := p.syncFirewallChildForServiceOperation(syncCtx, op)
		if err == nil {
			cancelSync()
			return nil
		}
		refused := p.firewallChildRefusedAtAdmission(syncCtx, requestID, err)
		waiting := refused && time.Since(started) < bound
		var phaseErr error
		if waiting {
			phaseErr = p.updateServiceOperationPhase(syncCtx, op.ID, serviceOperationFirewallWaitPhase(op))
		}
		cancelSync()
		switch {
		case !refused:
			return firewallSyncFailure(err)
		case !waiting:
			return firewallSyncHostStayedBusy(err, attempts)
		case phaseErr != nil:
			return operationAdvanceFailure(phaseErr)
		}
		log.Printf("service operation %s (%s): the firewall update waits: the Agent refused it at admission (%s) and nothing ran; trying again (attempt %d)",
			op.ID, op.ServiceID, hostMutationBusyLogDetail(err), attempts)
		time.Sleep(firewallSyncHostBusyInterval)
	}
}

// firewallChildRefusedAtAdmission is the same proof the setup firewall step
// uses (serverSetupAgentRequestRefusedBusy): a pure busy refusal of the child
// that was sent, and no job for its request in the Agent's ledger.
func (p *Panel) firewallChildRefusedAtAdmission(ctx context.Context, requestID string, err error) bool {
	if requestID == "" || !hostMutationRefusedAsBusy(err) || !isPureWrappedError(err, errHostMutationBusy) {
		return false
	}
	job, statusErr := p.statusAgentMutation(ctx, requestID)
	return statusErr == nil && job == nil
}

func serviceOperationFirewallWaitPhase(op serviceOperation) string {
	if op.Kind == serviceOperationKindMailProfileInstall {
		return mailProfilePhase(op.ServiceID, "firewall_waiting")
	}
	return "firewall_waiting"
}

// firewallSyncHostStayedBusy: past the bound, a verified failure that names
// what kept the host busy; the firewall was never changed by this operation.
func firewallSyncHostStayedBusy(cause error, attempts int) *serviceOperationFailure {
	return operationFailure(
		firewallSyncHostBusyCode,
		"The service changed successfully, but this server stayed busy ("+serverSetupHostBusyCause(hostMutationBusyReason(cause))+
			"), so the firewall was not updated and nothing was started for it (attempts: "+strconv.Itoa(attempts)+"). "+
			"You, the owner: let the other change finish, then run this operation again (in server setup: Review a revised plan); that updates the firewall.",
		cause,
	)
}

// syncMailTLSAfterOperation runs only after the mail-profile agent job is
// exact terminal success. serviceMutationMu remains held by the launcher while
// the helper takes mailTLSSyncMu and opens a fresh direct payload-bound lease.
func (p *Panel) syncMailTLSAfterOperation(
	op serviceOperation,
	result serviceOperationResult,
) *serviceOperationFailure {
	if !mailProfileNeedsMailTLSSync(op) {
		return nil
	}
	syncCtx, cancelSync := context.WithTimeout(
		context.Background(), panelMailTLSSyncTimeout,
	)
	defer cancelSync()
	if err := p.authorizeAgentRPCContext(syncCtx, "Agent.SyncMailTLSV2"); err != nil {
		return mailTLSSyncFailure(err)
	}
	if err := p.requireMailTLSSyncV2Agent(syncCtx); err != nil {
		return mailTLSSyncFailure(err)
	}
	mailTLSSyncMu.Lock()
	defer mailTLSSyncMu.Unlock()
	host, sni, err := p.loadMailTLSSnapshotLocked(syncCtx, 0)
	if err != nil {
		return mailTLSSyncFailure(fmt.Errorf("build mail TLS snapshot: %w", err))
	}
	commitment, err := mutationpayload.CanonicalMailTLSSync(
		panelMailTLSManagedRoot, host, sni,
	)
	if err != nil {
		return mailTLSSyncFailure(fmt.Errorf("canonicalize mail TLS snapshot: %w", err))
	}
	requestID, err := newServiceOperationID()
	if err != nil {
		return operationStartFailure(err)
	}
	ownerID, err := newServiceOperationID()
	if err != nil {
		return operationStartFailure(err)
	}
	phase, err := encodeMailTLSChildPhase(mailTLSChildIdentity{
		RequestID: requestID, OwnerID: ownerID, Qualifier: commitment.Qualifier,
	})
	if err != nil {
		return operationStartFailure(err)
	}
	if err := p.updateServiceOperationPhase(syncCtx, op.ID, phase); err != nil {
		return operationAdvanceFailure(err)
	}
	response, err := p.applyCanonicalMailTLSV2Identity(
		syncCtx, commitment, requestID, ownerID,
	)
	if err != nil {
		return mailTLSSyncFailure(fmt.Errorf("mail TLS synchronization: %w", err))
	}
	tlsResult := mailProfileTLSResult{
		Configured: true, SNICount: response.SNICount,
		FallbackOnly:    response.SNICount == 0,
		HostCertificate: mailProfileHostCertificateState(response.HostCertificate),
	}
	result["mail_tls"] = tlsResult
	if tlsResult.FallbackOnly {
		result["warnings"] = []string{mailProfileTLSWarning(tlsResult.HostCertificate)}
	}
	return nil
}

// syncWireGuardPeersAfterInstall opens a fresh, unbound durable mutation only
// after the outer service_install job is terminal. The process mutation lock
// remains owned by the caller until this step and the panel row are terminal.
func (p *Panel) syncWireGuardPeersAfterInstall(
	op serviceOperation,
) *serviceOperationFailure {
	if !wireGuardInstallNeedsPeerSync(op) {
		return nil
	}
	syncCtx, cancelSync := context.WithTimeout(
		context.Background(),
		panelMutationRecoveryTimeout,
	)
	defer cancelSync()
	if err := p.updateServiceOperationPhase(syncCtx, op.ID, "syncing"); err != nil {
		return operationAdvanceFailure(err)
	}
	if err := p.syncVPNPeers(syncCtx); err != nil {
		return vpnUsersAfterInstallFailure(fmt.Errorf(
			"WireGuard peer synchronization: %w",
			err,
		))
	}
	// The VPN runs: the filter's step keeps its answer and the hourly read
	// starts without waiting for the panel's next start; the step waits for a
	// quiet server, so it runs after this operation ends
	// (vpn_forward_filter.go, second fix round).
	p.startVPNForwardFilterAfterSetup()
	return nil
}

// syncPowerDNSZonesAfterInstall opens fresh direct V2 children only after the
// outer pdns install is exact terminal success. The caller still owns
// serviceMutationMu, so this helper takes only dnsPublicationMu.
func (p *Panel) syncPowerDNSZonesAfterInstall(
	op serviceOperation,
) *serviceOperationFailure {
	syncCtx, cancelSync := dnsZoneBatchContext(context.Background())
	defer cancelSync()
	return p.syncPowerDNSZonesAfterInstallContext(syncCtx, op)
}

func (p *Panel) syncPowerDNSZonesAfterInstallContext(
	syncCtx context.Context,
	op serviceOperation,
) *serviceOperationFailure {
	if !powerDNSInstallNeedsZoneSync(op) {
		return nil
	}
	if err := p.updateServiceOperationPhase(syncCtx, op.ID, "syncing_dns"); err != nil {
		return operationAdvanceFailure(err)
	}
	dnsPublicationMu.Lock()
	result, err := p.syncAllZonesLocked(syncCtx)
	dnsPublicationMu.Unlock()
	if err != nil {
		return serviceInstallFailure(fmt.Errorf(
			"PowerDNS V2 zone synchronization (%d/%d applied): %w",
			result.Synced,
			result.Attempted,
			err,
		))
	}
	return nil
}

func (p *Panel) launchServiceOperationWithAuditMode(
	op serviceOperation,
	actor serviceOperationActor,
	initialPhase, successAudit, failureAudit string,
	releaseMutation func(),
	runner serviceOperationRunner,
	auditWriter serviceOperationAuditWriter,
	resumeAgent bool,
	panelAlreadyRunning bool,
	// liveSettle: a run again started by a running panel settling a row
	// (D1), not by startup recovery.
	liveSettle bool,
) {
	go func() {
		var releaseOnce sync.Once
		release := func() { releaseOnce.Do(releaseMutation) }
		// A row settled by resuming it hands the lock to the resumed run
		// (settleAbandonedServiceOperation), which releases it at its end.
		lockTransferred := false
		defer func() {
			if !lockTransferred {
				release()
			}
		}()
		ownerID, err := newServiceOperationID()
		if err != nil {
			failure := operationStartFailure(err)
			if fallbackErr := p.forceFailActiveServiceOperation(
				context.Background(), op.ID, "lease_failed", failure,
			); fallbackErr != nil {
				log.Printf("service operation %s lease identity failure could not be persisted: %v", op.ID, fallbackErr)
			}
			return
		}
		agentJob, leaseAskedAt, err := p.beginServiceOperationLease(op, ownerID, resumeAgent)
		if err != nil && resumeAgent && hostMutationRefusedAsBusy(err) {
			// D1 review, finding 6: a run again the Agent kept refusing
			// because the host stayed busy (the package manager, a release).
			// The interrupted change may have been made, so it is never
			// recorded as "not started". A running panel leaves the row to
			// its next start; startup has no further step, so the row ends
			// there with what is known, and other changes are admitted again.
			if liveSettle {
				log.Printf("service operation %s could not be run again: the host stayed busy (%v); the panel finishes it at its next start", op.ID, err)
				noteServiceOperationUnsettled(op)
				return
			}
			failure := serviceOperationRerunHostBusyFailure(op, err)
			log.Printf("service operation %s could not be run again at startup: the host stayed busy (%v); ended as %s", op.ID, err, failure.Code)
			if fallbackErr := p.forceFailActiveServiceOperation(
				context.Background(), op.ID, "interrupted", failure,
			); fallbackErr != nil {
				log.Printf("service operation %s busy-host outcome could not be persisted: %v", op.ID, fallbackErr)
				noteServiceOperationUnsettled(op)
				return
			}
			clearServiceOperationSettle(op.ID)
			release()
			auditWriter(context.Background(), actor, failureAudit+" — "+failure.Code)
			return
		}
		if err != nil {
			log.Printf("service operation %s could not acquire the agent lease: %v", op.ID, err)
			failure := operationStartFailure(err)
			if fallbackErr := p.forceFailActiveServiceOperation(
				context.Background(), op.ID, "lease_failed", failure,
			); fallbackErr != nil {
				log.Printf("service operation %s lease failure could not be persisted: %v", op.ID, fallbackErr)
				return
			}
			auditWriter(context.Background(), actor, failureAudit+" — "+failure.Code)
			return
		}
		// A continuation that waited for a busy host runs as an ordinary
		// operation from here on.
		clearServiceOperationSettle(op.ID)
		binding := agentMutationBinding{
			MutationRequestID: op.RequestID,
			MutationOwnerID:   ownerID,
		}
		identity := agentMutationIdentityForOperation(op, ownerID)
		deadline := agentJob.DeadlineAt
		if deadline.IsZero() {
			deadline = time.Now().Add(45 * time.Minute)
		}
		workerBase, cancelWorker := context.WithDeadline(context.Background(), deadline)
		ctx := withPanelMutationBinding(workerBase, binding)
		stopHeartbeat := p.startAgentMutationHeartbeat(workerBase, cancelWorker, binding, leaseAskedAt)
		defer func() {
			_ = stopHeartbeat()
			cancelWorker()
		}()
		startErr := error(nil)
		if panelAlreadyRunning {
			startErr = p.updateServiceOperationPhase(ctx, op.ID, initialPhase)
		} else {
			startErr = p.markServiceOperationRunning(ctx, op.ID, initialPhase)
		}
		if startErr != nil {
			log.Printf("service operation %s could not start: %v", op.ID, startErr)
			failure := operationStartFailure(startErr)
			if _, finishErr := p.finishAgentMutation(binding, false, failure); finishErr != nil {
				log.Printf("service operation %s agent start failure could not be finalized: %v", op.ID, finishErr)
				noteServiceOperationUnsettled(op)
				return
			}
			terminalCtx, cancelTerminal := context.WithTimeout(context.Background(), panelMutationFinishTimeout)
			defer cancelTerminal()
			if fallbackErr := p.forceFailActiveServiceOperation(terminalCtx, op.ID, "start_failed", failure); fallbackErr != nil {
				log.Printf("service operation %s start failure could not be persisted: %v", op.ID, fallbackErr)
				noteServiceOperationUnsettled(op)
				return
			}
			release()
			auditWriter(terminalCtx, actor, failureAudit+" — "+failure.Code)
			return
		}
		phase := initialPhase
		advance := func(next string) error {
			if err := p.updateServiceOperationPhase(ctx, op.ID, next); err != nil {
				return err
			}
			pingCtx, pingCancel := context.WithTimeout(context.Background(), panelMutationHeartbeatInterval)
			_, heartbeatErr := p.heartbeatAgentMutation(pingCtx, binding, next)
			pingCancel()
			// An unanswered renewal is left to the periodic heartbeat, which
			// stops the worker only on a definite answer or after its window
			// (D1); the Agent's answer that the lease is gone stops it here.
			if heartbeatErr != nil && agentMutationHeartbeatDefinite(heartbeatErr) {
				cancelWorker()
				return fmt.Errorf("agent service mutation heartbeat: %w", heartbeatErr)
			}
			phase = next
			return nil
		}

		result, failure := runServiceOperationRunner(ctx, advance, runner)
		if heartbeatErr := stopHeartbeat(); heartbeatErr != nil && failure == nil {
			failure = operationFailure(
				errCodeServiceOperationLeaseLost,
				"The package operation lost its privileged agent lease.",
				heartbeatErr,
			)
		}
		agentTerminal, finishErr := p.finishExpectedAgentMutation(
			binding,
			identity,
			failure == nil,
			failure,
		)
		if finishErr != nil {
			// alpha.145 lab, D1: returning here left the row running until
			// the panel restarted. The row is settled now, from what the
			// Agent recorded, by the reconciliation startup runs.
			log.Printf("service operation %s agent terminal state could not be persisted: %v; settling it from the agent's record", op.ID, finishErr)
			lockTransferred = p.settleAbandonedServiceOperation(op, deadline, release)
			return
		}
		if failure == nil && agentTerminal.Status != agentMutationSucceeded {
			failure = operationFailure(
				errCodeServiceOperationLeaseLost,
				"The privileged agent did not commit the package operation as successful.",
				fmt.Errorf("agent terminal status is %s", agentTerminal.Status),
			)
		}
		if failure == nil && serviceOperationNeedsFirewallSync(op) {
			phase = serviceOperationFirewallPhase(op)
			if syncFailure := p.syncFirewallAfterOperation(op); syncFailure != nil {
				if result == nil {
					result = serviceOperationResult{}
				}
				result["success"] = false
				failure = syncFailure
			}
		}
		if failure == nil && mailProfileNeedsMailTLSSync(op) {
			phase = mailProfilePhase(op.ServiceID, "mail-tls")
			if result == nil {
				result = serviceOperationResult{}
			}
			if syncFailure := p.syncMailTLSAfterOperation(op, result); syncFailure != nil {
				result["success"] = false
				failure = syncFailure
			}
		}
		if failure == nil && powerDNSInstallNeedsZoneSync(op) {
			phase = "syncing_dns"
			if syncFailure := p.syncPowerDNSZonesAfterInstall(op); syncFailure != nil {
				if result == nil {
					result = serviceOperationResult{}
				}
				result["success"] = false
				failure = syncFailure
			}
		}
		if failure == nil && wireGuardInstallNeedsPeerSync(op) {
			phase = "syncing"
			if syncFailure := p.syncWireGuardPeersAfterInstall(op); syncFailure != nil {
				if result == nil {
					result = serviceOperationResult{}
				}
				result["success"] = false
				failure = syncFailure
			}
		}
		terminalCtx, cancelTerminal := context.WithTimeout(context.Background(), panelMutationFinishTimeout)
		defer cancelTerminal()
		if failure != nil {
			if failure.Cause != nil {
				log.Printf("service operation %s (%s) failed in %s: %v", op.ID, op.ServiceID, phase, failure.Cause)
			}
			annotateServiceOperationFailure(op.ServiceID, phase, failure)
			result = withServiceFailureGuidance(result, failure)
			if err := p.finishServiceOperationFailed(terminalCtx, op.ID, phase, result, failure); err != nil {
				log.Printf("service operation %s failure could not be persisted: %v", op.ID, err)
				fallback := operationAdvanceFailure(err)
				if fallbackErr := p.forceFailActiveServiceOperation(terminalCtx, op.ID, phase, fallback); fallbackErr != nil {
					log.Printf("service operation %s failure fallback could not be persisted: %v", op.ID, fallbackErr)
					noteServiceOperationUnsettled(op)
					return
				}
			}
			release()
			p.outgoingLimiterChanged(serviceOperationComponents(op)...)
			auditWriter(withAuditDetails(terminalCtx, operationAuditDetails(op, result)), actor, serviceOperationFailureAudit(failureAudit, result)+" — "+failure.Code)
			return
		}
		if err := p.finishServiceOperationSucceeded(terminalCtx, op.ID, result); err != nil {
			log.Printf("service operation %s success could not be persisted: %v", op.ID, err)
			fallback := operationAdvanceFailure(err)
			if fallbackErr := p.forceFailActiveServiceOperation(terminalCtx, op.ID, phase, fallback); fallbackErr != nil {
				log.Printf("service operation %s success fallback could not be persisted: %v", op.ID, fallbackErr)
				noteServiceOperationUnsettled(op)
				return
			}
			release()
			auditWriter(terminalCtx, actor, failureAudit+" — "+fallback.Code)
			return
		}
		release()
		p.outgoingLimiterChanged(serviceOperationComponents(op)...)
		auditWriter(withAuditDetails(terminalCtx, operationAuditDetails(op, result)), actor, successAudit)
	}()
}

// serviceOperationComponents: every component the operation installs or
// removes: its own, and the ones confirmed to go together with it.
func serviceOperationComponents(op serviceOperation) []string {
	components := []string{op.ServiceID}
	if op.Kind == serviceOperationKindInstallTogether || op.Kind == serviceOperationKindRemoveTogether {
		components = append(components, strings.Split(op.PackageName, ",")...)
	}
	return components
}

// runServiceOperationRunner converts a runner panic into the same sanitized
// failure contract as an ordinary runner error. The caller then CAS-transitions
// the active row before releasing the process-local mutation lock.
// runServiceOperationRunner, runner panic'ini sıradan runner hatasıyla aynı
// temizlenmiş hata sözleşmesine dönüştürür. Çağıran, süreç içi değişiklik
// kilidini bırakmadan önce etkin satırı CAS ile terminal duruma geçirir.
func runServiceOperationRunner(
	ctx context.Context,
	advance func(string) error,
	runner serviceOperationRunner,
) (result serviceOperationResult, failure *serviceOperationFailure) {
	defer func() {
		if recovered := recover(); recovered != nil {
			result = serviceOperationResult{"success": false}
			failure = operationFailure(
				errCodeServiceOperationRunnerPanicked,
				"The package operation stopped unexpectedly.",
				fmt.Errorf("service operation runner panic: %v", recovered),
			)
		}
	}()
	return runner(ctx, advance)
}

// execServiceOperationState writes one change of an operation's own state.
// A busy panel database is asked again with a bounded backoff, and the
// reads show the operation waiting meanwhile, instead of the write being
// dropped or a succeeded operation being recorded as failed because its
// result could not be saved under someone else's lock (alpha.123 lab).
// Every write is a compare-and-set on the row's status, so a retry never
// applies twice.
func (p *Panel) execServiceOperationState(ctx context.Context, id, query string, args ...any) (sql.Result, error) {
	var result sql.Result
	err := retryPanelBusyWrite(ctx, panelBusyKeyOperation(id), func(attempt context.Context) error {
		var execErr error
		result, execErr = p.db.GetDB().ExecContext(attempt, query, args...)
		return execErr
	})
	return result, err
}

func (p *Panel) forceFailActiveServiceOperation(
	ctx context.Context,
	id, phase string,
	failure *serviceOperationFailure,
) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	update, err := p.execServiceOperationState(ctx, id, `
		UPDATE service_operations
		SET status=?, phase=?, result_json='{"success":false}',
		    error_code=?, error_message=?, finished_at=?, updated_at=?
		WHERE id=? AND status IN (?, ?)`,
		serviceOperationFailed, phase, failure.Code, failure.Message,
		now, now, id, serviceOperationQueued, serviceOperationRunning,
	)
	if err != nil {
		return err
	}
	affected, err := update.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return errors.New("active operation fallback lost its mutable state")
	}
	return nil
}

func (p *Panel) markServiceOperationRunning(ctx context.Context, id, phase string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := p.execServiceOperationState(ctx, id, `
		UPDATE service_operations
		SET status=?, phase=?, updated_at=?
		WHERE id=? AND status=?`,
		serviceOperationRunning, phase, now, id, serviceOperationQueued,
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return errors.New("operation is not queued")
	}
	return nil
}

func (p *Panel) updateServiceOperationPhase(ctx context.Context, id, phase string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := p.execServiceOperationState(ctx, id, `
		UPDATE service_operations SET phase=?, updated_at=?
		WHERE id=? AND status=?`,
		phase, now, id, serviceOperationRunning,
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return errors.New("operation is not running")
	}
	return nil
}

// noteWaitingServiceOperationPhase names what an operation that has not started
// yet waits for; its status stays as it is.
func (p *Panel) noteWaitingServiceOperationPhase(ctx context.Context, id, phase string) error {
	_, err := p.execServiceOperationState(ctx, id, `
		UPDATE service_operations SET phase=?, updated_at=?
		WHERE id=? AND status IN (?, ?)`,
		phase, time.Now().UTC().Format(time.RFC3339Nano), id, serviceOperationQueued, serviceOperationRunning,
	)
	return err
}

func marshalServiceOperationResult(result serviceOperationResult) (string, error) {
	if result == nil {
		result = serviceOperationResult{"success": false}
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func (p *Panel) finishServiceOperationSucceeded(
	ctx context.Context,
	id string,
	result serviceOperationResult,
) error {
	resultJSON, err := marshalServiceOperationResult(result)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	update, err := p.execServiceOperationState(ctx, id, `
		UPDATE service_operations
		SET status=?, phase='completed', result_json=?,
		    error_code=NULL, error_message=NULL,
		    finished_at=?, updated_at=?
		WHERE id=? AND status=?`,
		serviceOperationSucceeded, resultJSON, now, now, id, serviceOperationRunning,
	)
	if err != nil {
		return err
	}
	affected, err := update.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return errors.New("operation completion lost its running state")
	}
	return nil
}

func (p *Panel) finishServiceOperationFailed(
	ctx context.Context,
	id, phase string,
	result serviceOperationResult,
	failure *serviceOperationFailure,
) error {
	resultJSON, err := marshalServiceOperationResult(result)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	update, err := p.execServiceOperationState(ctx, id, `
		UPDATE service_operations
		SET status=?, phase=?, result_json=?, error_code=?, error_message=?,
		    finished_at=?, updated_at=?
		WHERE id=? AND status=?`,
		serviceOperationFailed, phase, resultJSON, failure.Code, failure.Message,
		now, now, id, serviceOperationRunning,
	)
	if err != nil {
		return err
	}
	affected, err := update.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return errors.New("operation failure lost its running state")
	}
	return nil
}

type serviceOperationScanner interface {
	Scan(...any) error
}

func scanServiceOperation(scanner serviceOperationScanner) (serviceOperation, error) {
	var op serviceOperation
	var requestID, packageName, finishedAt, resultJSON, errorCode, errorMessage, operationData sql.NullString
	err := scanner.Scan(
		&op.ID, &requestID, &op.Kind, &op.ServiceID, &packageName, &op.Status, &op.Phase, &op.StartedAt,
		&finishedAt, &resultJSON, &errorCode, &errorMessage, &operationData,
	)
	if err != nil {
		return serviceOperation{}, err
	}
	if finishedAt.Valid {
		op.FinishedAt = finishedAt.String
	}
	if packageName.Valid {
		op.PackageName = packageName.String
	}
	if requestID.Valid {
		op.RequestID = requestID.String
	}
	if resultJSON.Valid && json.Valid([]byte(resultJSON.String)) {
		op.Result = json.RawMessage(resultJSON.String)
	}
	if errorCode.Valid || errorMessage.Valid {
		op.Error = &serviceOperationError{Code: errorCode.String, Message: errorMessage.String}
		if errorCode.String == errCodeHostMutationBusy {
			op.Error.Reason = hostMutationBusyReasonForMessage(errorMessage.String)
		}
		if op.Status == serviceOperationFailed && op.Result != nil {
			if guidance, ok := serviceFailureGuidanceFromResult(string(op.Result)); ok {
				op.Error.Component, op.Error.Step, op.Error.Detail = guidance.Component, guidance.Step, guidance.Detail
				if repair := packageRepairFromCommand(guidance.RepairCommand); repair.Needed() {
					op.Error.Reason, op.Error.RepairCommand = repair.Reason(), repair.Command()
				}
			}
		}
	}
	if operationData.Valid {
		op.OperationData = operationData.String
	}
	return op, nil
}

const serviceOperationSelect = `
	SELECT id, request_id, kind, service_id, package_name, status, phase, started_at,
	       finished_at, result_json, error_code, error_message, operation_data
	FROM service_operations`

func (p *Panel) serviceOperationByID(ctx context.Context, id string) (serviceOperation, error) {
	return scanServiceOperation(p.db.GetDB().QueryRowContext(
		ctx, serviceOperationSelect+` WHERE id=?`, id,
	))
}

func (p *Panel) serviceOperationByRequestID(ctx context.Context, requestID string) (serviceOperation, error) {
	return scanServiceOperation(p.db.GetDB().QueryRowContext(
		ctx, serviceOperationSelect+` WHERE request_id=?`, requestID,
	))
}

// idempotentServiceOperation returns the prior operation only when both the
// opaque request id and its immutable target agree. Reusing one id for another
// mutation is a conflict and is never treated as success.
// idempotentServiceOperation, önceki işlemi yalnız opak istek kimliği ile
// değişmez hedefi birlikte eşleştiğinde döndürür. Bir kimliği başka değişiklik
// için yeniden kullanmak çakışmadır ve asla başarı sayılmaz.
func (p *Panel) idempotentServiceOperation(
	ctx context.Context,
	requestID, kind, serviceID, packageName string,
) (serviceOperation, bool, error) {
	op, err := p.serviceOperationByRequestID(ctx, requestID)
	if errors.Is(err, sql.ErrNoRows) {
		return serviceOperation{}, false, nil
	}
	if err != nil {
		return serviceOperation{}, false, err
	}
	if op.Kind != kind || op.ServiceID != serviceID || op.PackageName != packageName {
		return serviceOperation{}, false, errServiceOperationRequestConflict
	}
	return op, true, nil
}

func (p *Panel) activeServiceOperation(ctx context.Context) (*serviceOperation, error) {
	op, err := scanServiceOperation(p.db.GetDB().QueryRowContext(
		ctx,
		serviceOperationSelect+`
		WHERE status IN (?, ?)
		ORDER BY started_at DESC LIMIT 1`,
		serviceOperationQueued, serviceOperationRunning,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &op, nil
}

func (p *Panel) latestServiceOperation(ctx context.Context) (*serviceOperation, error) {
	if active, err := p.activeServiceOperation(ctx); err != nil || active != nil {
		return active, err
	}
	op, err := scanServiceOperation(p.db.GetDB().QueryRowContext(
		ctx, serviceOperationSelect+` ORDER BY started_at DESC LIMIT 1`,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &op, nil
}

func validServiceOperationID(id string) bool {
	if len(id) != 32 {
		return false
	}
	if strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func (p *Panel) handleServiceOperation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	requestID := r.URL.Query().Get("request_id")
	activeValues, activePresent := r.URL.Query()["active"]
	if activePresent && (len(activeValues) != 1 || activeValues[0] != "1") {
		writeClientError(w, http.StatusBadRequest, "active must be 1")
		return
	}
	selectorCount := 0
	for _, selected := range []bool{id != "", requestID != "", activePresent} {
		if selected {
			selectorCount++
		}
	}
	if selectorCount > 1 {
		writeClientError(w, http.StatusBadRequest, "choose id, request_id or active")
		return
	}
	if id != "" {
		if !validServiceOperationID(id) {
			writeClientError(w, http.StatusNotFound, "service operation not found")
			return
		}
		op, err := p.serviceOperationByID(r.Context(), id)
		if errors.Is(err, sql.ErrNoRows) {
			writeClientError(w, http.StatusNotFound, "service operation not found")
			return
		}
		if err != nil {
			writeServerError(w, err)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"operation": p.markServerSetupChild(r.Context(), op)})
		return
	}
	if requestID != "" {
		if !validServiceOperationID(requestID) {
			writeClientError(w, http.StatusNotFound, "service operation not found")
			return
		}
		op, err := p.serviceOperationByRequestID(r.Context(), requestID)
		if errors.Is(err, sql.ErrNoRows) {
			writeClientError(w, http.StatusNotFound, "service operation not found")
			return
		}
		if err != nil {
			writeServerError(w, err)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"operation": p.markServerSetupChild(r.Context(), op)})
		return
	}
	if activePresent {
		op, err := p.activeServiceOperation(r.Context())
		if err != nil {
			writeServerError(w, err)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"operation": p.markServerSetupChildPtr(r.Context(), op)})
		return
	}
	op, err := p.latestServiceOperation(r.Context())
	if err != nil {
		writeServerError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"operation": p.markServerSetupChildPtr(r.Context(), op)})
}

func validDirectVPNPeerSync(job *agentMutationJob) bool {
	return job != nil && agentMutationActive(job.Status) &&
		validServiceOperationID(job.RequestID) &&
		validServiceOperationID(job.OwnerID) &&
		job.Kind == "vpn_peer_sync" &&
		job.Target == "wireguard" &&
		mutationpayload.ValidVPNPeerSyncQualifier(job.PackageName)
}

func validDirectFirewallMutation(job *agentMutationJob) bool {
	return job != nil && agentMutationActive(job.Status) &&
		validServiceOperationID(job.RequestID) &&
		validServiceOperationID(job.OwnerID) &&
		(job.Kind == "firewall_apply" || job.Kind == "firewall_sync") &&
		job.Target == "nftables" &&
		mutationpayload.ValidFirewallApplyQualifier(job.PackageName)
}

func validDirectMailTLSSync(job *agentMutationJob) bool {
	return job != nil && agentMutationActive(job.Status) &&
		validServiceOperationID(job.RequestID) &&
		validServiceOperationID(job.OwnerID) &&
		job.Kind == "mail_tls_sync" &&
		job.Target == "mail-tls" &&
		mutationpayload.ValidMailTLSSyncQualifier(job.PackageName)
}

func recoverableFirewallChild(
	op *serviceOperation,
	job *agentMutationJob,
) bool {
	if op == nil || !serviceOperationNeedsFirewallSync(*op) ||
		!validDirectFirewallMutation(job) || job.Kind != "firewall_sync" {
		return false
	}
	persisted, ok := parseFirewallChildPhase(op.Phase)
	return ok && job.RequestID == persisted.RequestID &&
		job.OwnerID == persisted.OwnerID &&
		job.PackageName == persisted.Qualifier
}

func recoverableMailTLSChild(
	op *serviceOperation,
	job *agentMutationJob,
) bool {
	if op == nil || !mailProfileNeedsMailTLSSync(*op) ||
		!validDirectMailTLSSync(job) {
		return false
	}
	persisted, ok := parseMailTLSChildPhase(op.Phase)
	return ok && job.RequestID == persisted.RequestID &&
		job.OwnerID == persisted.OwnerID &&
		job.PackageName == persisted.Qualifier
}

func (p *Panel) persistedMailTLSChildSucceeded(
	ctx context.Context,
	op serviceOperation,
) (bool, error) {
	identity, ok := parseMailTLSChildPhase(op.Phase)
	if !ok {
		return false, nil
	}
	job, err := p.statusAgentMutation(ctx, identity.RequestID)
	if err != nil {
		return false, err
	}
	if job == nil {
		// The child identity is persisted before BeginServiceMutation. A crash in
		// that narrow window is safe to retry because no agent-owned work exists.
		return false, nil
	}
	if job.RequestID != identity.RequestID || job.OwnerID != identity.OwnerID ||
		job.Kind != "mail_tls_sync" || job.Target != "mail-tls" ||
		job.PackageName != identity.Qualifier {
		return false, errors.New("persisted mail TLS child identity disagrees with the agent ledger")
	}
	if job.Status != agentMutationSucceeded {
		return false, nil
	}
	mutationIdentity := agentMutationIdentity{
		RequestID: identity.RequestID, OwnerID: identity.OwnerID,
		Kind: "mail_tls_sync", Target: "mail-tls",
		PackageName: identity.Qualifier,
	}
	if err := validateAgentMutationSucceededReceipt(job, mutationIdentity); err != nil {
		return false, err
	}
	return true, nil
}

func recoverableWireGuardPeerSync(
	op *serviceOperation,
	job *agentMutationJob,
) bool {
	return op != nil && wireGuardInstallNeedsPeerSync(*op) &&
		validDirectVPNPeerSync(job)
}

func (p *Panel) recoverablePowerDNSZoneSync(
	ctx context.Context,
	op *serviceOperation,
	job *agentMutationJob,
) bool {
	if op == nil || !powerDNSInstallNeedsZoneSync(*op) || !validDirectDNSZoneSync(job) {
		return false
	}
	_, err := p.exactDNSZoneLeaseForJob(ctx, job)
	return err == nil
}

func agentMutationJobIdentity(job *agentMutationJob) agentMutationIdentity {
	if job == nil {
		return agentMutationIdentity{}
	}
	return agentMutationIdentity{
		RequestID:   job.RequestID,
		OwnerID:     job.OwnerID,
		Kind:        job.Kind,
		Target:      job.Target,
		PackageName: job.PackageName,
	}
}

// waitIndependentPanelCertificateActivations consumes only the exact,
// agent-owned activation that can restart this process while verifying the
// newly published TLS leaf. The listener is already serving behind the startup
// HTTP gate when this runs, so the activation can finish without being
// cancelled and without admitting application traffic. Reloading the global
// slot after every terminal receipt also handles a queued activation retry.
func (p *Panel) waitIndependentPanelCertificateActivations(
	ctx context.Context,
	observed *agentMutationJob,
) (*agentMutationJob, error) {
	current := observed
	for current != nil && agentMutationActive(current.Status) &&
		current.Kind == "panel-certificate-activation" {
		if !validIndependentPanelCertificateActivation(current) {
			return current, errors.New(
				"active panel certificate activation has an invalid durable identity",
			)
		}
		identity := agentMutationJobIdentity(current)
		terminal, err := p.waitExpectedAgentMutationTerminal(ctx, identity)
		if err != nil {
			return terminal, fmt.Errorf(
				"wait for independent panel certificate activation: %w",
				err,
			)
		}
		if !identity.matches(terminal) ||
			(terminal.Status != agentMutationSucceeded &&
				terminal.Status != agentMutationFailed) {
			return terminal, errors.New(
				"independent panel certificate activation did not return an exact terminal receipt",
			)
		}
		current, err = p.statusAgentMutation(ctx, "")
		if err != nil {
			return current, fmt.Errorf(
				"reload privileged mutation ledger after panel certificate activation: %w",
				err,
			)
		}
	}
	return current, nil
}

func (p *Panel) refreshStartupGlobalMutation(
	ctx context.Context,
) (*agentMutationJob, error) {
	var response agentMutationResponse
	err := p.callAgentContext(ctx, "Agent.ServiceMutationStatus", &transport.ServiceMutationStatusRequest{}, &response)
	if err == nil {
		err = serviceMutationResponseError(response)
	}
	job := response.Job
	if err != nil {
		return job, fmt.Errorf("read privileged mutation ledger during startup: %w", err)
	}
	// The Agent has still to decide the job a restart interrupted: nothing
	// about it can be cancelled, repeated or settled yet (startup_undecided.go).
	if response.Undecided && job != nil && agentMutationActive(job.Status) {
		return job, undecidedAgentMutation(job)
	}
	job, err = p.waitIndependentPanelCertificateActivations(ctx, job)
	if err != nil {
		return job, err
	}
	if err := undecidedRetryAdmitsJob(ctx, job); err != nil {
		return job, err
	}
	return job, nil
}

func (p *Panel) requireStartupAgentMutationSlot(ctx context.Context) error {
	job, err := p.refreshStartupGlobalMutation(ctx)
	if err != nil {
		return err
	}
	if job != nil && agentMutationActive(job.Status) {
		// errRecoveryHostLeaseHeld: a running panel settling one row asks
		// again once that job has ended (D1); startup stops as before.
		return &recoveryHostLeaseHeldError{message: fmt.Sprintf(
			"agent mutation %s acquired the host lease during startup recovery",
			job.RequestID,
		)}
	}
	return nil
}

func (p *Panel) terminalizeInterruptedWireGuardPeerSync(
	ctx context.Context,
	job *agentMutationJob,
) error {
	identity := agentMutationJobIdentity(job)
	if !validDirectVPNPeerSync(job) || !identity.matches(job) {
		return errors.New("interrupted WireGuard peer sync has an invalid durable identity")
	}
	current := job
	if current.Status == agentMutationRunning {
		cancelErr := p.cancelAgentMutation(
			ctx,
			current,
			"panel_restarted_during_vpn_peer_sync",
			"Panel restarted before WireGuard peer synchronization was reconciled.",
		)
		if cancelErr != nil {
			observed, statusErr := p.statusAgentMutation(ctx, identity.RequestID)
			if statusErr != nil {
				return errors.Join(
					fmt.Errorf("cancel interrupted WireGuard peer sync: %w", cancelErr),
					fmt.Errorf("verify interrupted WireGuard peer sync: %w", statusErr),
				)
			}
			if err := validateAgentMutationIdentity(observed, identity); err != nil {
				return err
			}
			current = observed
			if current.Status == agentMutationRunning {
				return fmt.Errorf("cancel interrupted WireGuard peer sync: %w", cancelErr)
			}
		}
	}
	if agentMutationActive(current.Status) {
		terminal, err := p.waitAgentMutationTerminal(ctx, identity.RequestID)
		if err != nil {
			return fmt.Errorf("wait for interrupted WireGuard peer sync: %w", err)
		}
		if err := validateAgentMutationIdentity(terminal, identity); err != nil {
			return err
		}
		current = terminal
	}
	if current == nil || agentMutationActive(current.Status) {
		return errors.New("interrupted WireGuard peer sync did not reach a terminal state")
	}
	return nil
}

func (p *Panel) terminalizeInterruptedFirewallMutation(
	ctx context.Context,
	job *agentMutationJob,
) error {
	identity := agentMutationJobIdentity(job)
	if !validDirectFirewallMutation(job) || !identity.matches(job) {
		return errors.New("interrupted direct firewall mutation has an invalid durable identity")
	}
	current := job
	if current.Status == agentMutationRunning {
		cancelErr := p.cancelAgentMutation(
			ctx,
			current,
			"panel_restarted_during_firewall_mutation",
			"Panel restarted before direct firewall synchronization was reconciled.",
		)
		if cancelErr != nil {
			observed, statusErr := p.statusAgentMutation(ctx, identity.RequestID)
			if statusErr != nil {
				return errors.Join(
					fmt.Errorf("cancel interrupted firewall mutation: %w", cancelErr),
					fmt.Errorf("verify interrupted firewall mutation: %w", statusErr),
				)
			}
			if err := validateAgentMutationIdentity(observed, identity); err != nil {
				return err
			}
			current = observed
			if current.Status == agentMutationRunning {
				return fmt.Errorf("cancel interrupted firewall mutation: %w", cancelErr)
			}
		}
	}
	if agentMutationActive(current.Status) {
		terminal, err := p.waitAgentMutationTerminal(ctx, identity.RequestID)
		if err != nil {
			return fmt.Errorf("wait for interrupted firewall mutation: %w", err)
		}
		if err := validateAgentMutationIdentity(terminal, identity); err != nil {
			return err
		}
		current = terminal
	}
	if current == nil || agentMutationActive(current.Status) {
		return errors.New("interrupted firewall mutation did not reach a terminal state")
	}
	return nil
}

func (p *Panel) terminalizeInterruptedMailTLSSync(
	ctx context.Context,
	job *agentMutationJob,
) (*agentMutationJob, error) {
	identity := agentMutationJobIdentity(job)
	if !validDirectMailTLSSync(job) || !identity.matches(job) {
		return job, errors.New("interrupted direct mail TLS sync has an invalid durable identity")
	}
	current := job
	if current.Status == agentMutationRunning {
		cancelErr := p.cancelAgentMutation(
			ctx,
			current,
			"panel_restarted_during_mail_tls_sync",
			"The panel restarted before direct mail TLS synchronization was reconciled.",
		)
		if cancelErr != nil {
			observed, statusErr := p.statusAgentMutation(ctx, identity.RequestID)
			if statusErr != nil {
				return observed, errors.Join(cancelErr, statusErr)
			}
			if err := validateAgentMutationIdentity(observed, identity); err != nil {
				return observed, err
			}
			current = observed
			if agentMutationActive(current.Status) && current.Status != agentMutationCancelling {
				return current, cancelErr
			}
		}
	}
	if agentMutationActive(current.Status) {
		terminal, err := p.waitAgentMutationTerminal(ctx, identity.RequestID)
		if err != nil {
			return terminal, fmt.Errorf("wait for interrupted mail TLS sync: %w", err)
		}
		if err := validateAgentMutationIdentity(terminal, identity); err != nil {
			return terminal, err
		}
		current = terminal
	}
	if current == nil || agentMutationActive(current.Status) {
		return current, errors.New("interrupted mail TLS sync did not reach a terminal state")
	}
	return current, nil
}

func (p *Panel) clearInterruptedVPNSyncLease(ctx context.Context) (bool, error) {
	result, err := p.db.GetDB().ExecContext(ctx, `
		UPDATE vpn_sync_state
		SET status = 'pending', last_error = NULL,
		    lease_token = NULL, lease_expires_at = NULL,
		    updated_at = datetime('now')
		WHERE id = 1 AND lease_token IS NOT NULL`)
	if err != nil {
		return false, fmt.Errorf("clear interrupted VPN synchronization lease: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verify interrupted VPN synchronization lease cleanup: %w", err)
	}
	return affected == 1, nil
}

func (p *Panel) syncVPNPeersAfterRecovery() error {
	syncCtx, cancelSync := context.WithTimeout(
		context.Background(),
		panelMutationRecoveryTimeout,
	)
	defer cancelSync()
	return p.syncVPNPeers(syncCtx)
}

func (p *Panel) recoverInterruptedServiceOperations(ctx context.Context) (int64, error) {
	p.serviceMutationMu.Lock()
	lockTransferred := false
	defer func() {
		if !lockTransferred {
			p.serviceMutationMu.Unlock()
		}
	}()

	op, err := p.activeServiceOperation(ctx)
	if err != nil {
		return 0, err
	}
	if err := startupRepeatAdmitsRow(ctx, op); err != nil {
		return 0, err
	}
	recoveryCtx, cancel := context.WithTimeout(ctx, panelMutationRecoveryTimeout)
	defer cancel()

	globalJob, err := p.refreshStartupGlobalMutation(recoveryCtx)
	if err != nil {
		return 0, err
	}
	// "Finish" cut off while an interrupted DNS change waits for the same
	// packages (startup_packages.go): its row is settled first. The DNS change
	// cannot be proven yet, and a row left running would refuse the next press.
	var finishSettled int64
	if op != nil && op.Kind == serviceOperationKindPackageFinish &&
		(globalJob == nil || !agentMutationActive(globalJob.Status) || globalJob.RequestID == op.RequestID) {
		pending, stateErr := p.dnsEngineSwitchUnsettled(recoveryCtx)
		if stateErr != nil {
			return 0, stateErr
		}
		if pending {
			var lockLeft bool
			finishSettled, lockLeft, err = p.settleInterruptedFinishLocked(ctx, recoveryCtx, op)
			lockTransferred = lockLeft
			if err != nil {
				return finishSettled, err
			}
			op = nil
			if globalJob, err = p.refreshStartupGlobalMutation(recoveryCtx); err != nil {
				return finishSettled, err
			}
		}
	}
	if handled, engineErr := p.recoverDNSEngineSwitchLocked(
		recoveryCtx, globalJob,
	); handled || engineErr != nil {
		if engineErr != nil {
			if errors.Is(engineErr, errAgentMutationRecoveryRequired) {
				log.Printf(
					"DNS engine startup recovery remains operator-gated: %v",
					engineErr,
				)
				return finishSettled, nil
			}
			return finishSettled, engineErr
		}
		return finishSettled, nil
	}
	if op != nil && op.Kind == serviceOperationKindPanelCertificate {
		if !validServiceOperationID(op.RequestID) {
			return 0, errors.New("active panel certificate operation has no durable request identity")
		}
		if _, err := decodePanelCertificateSagaData(*op); err != nil {
			return 0, fmt.Errorf("validate active panel certificate operation: %w", err)
		}
		globalJob, err = p.refreshStartupGlobalMutation(recoveryCtx)
		if err != nil {
			return 0, err
		}
		if globalJob != nil && agentMutationActive(globalJob.Status) &&
			!recoverablePanelCertificateSagaChild(*op, globalJob) {
			return 0, fmt.Errorf(
				"active agent mutation %s does not match the persisted panel certificate operation",
				globalJob.RequestID,
			)
		}
		if err := p.resumePanelCertificateSagaLocked(*op); err != nil {
			return 0, err
		}
		lockTransferred = true
		return 0, nil
	}
	if op == nil {
		dnsClusterPending, observeErr := p.observeDNSClusterSagaStartup(
			recoveryCtx, globalJob,
		)
		if observeErr != nil {
			return 0, observeErr
		}
		if validDirectDNSClusterConfigure(globalJob) {
			globalJob, err = p.refreshStartupGlobalMutation(recoveryCtx)
			if err != nil {
				return 0, err
			}
		}
		if globalJob == nil || !agentMutationActive(globalJob.Status) {
			cleared, clearErr := p.clearInterruptedVPNSyncLease(recoveryCtx)
			if clearErr != nil {
				return 0, clearErr
			}
			if cleared {
				if err := p.requireStartupAgentMutationSlot(recoveryCtx); err != nil {
					return 0, err
				}
				if err := p.syncVPNPeersAfterRecovery(); err != nil {
					return 0, fmt.Errorf("resynchronize orphaned WireGuard peers: %w", err)
				}
			}
			if !dnsClusterPending {
				if err := p.recoverDNSZoneSyncStateLocked(recoveryCtx); err != nil {
					return 0, fmt.Errorf("reconcile pending DNS publications: %w", err)
				}
			}
			return 0, nil
		}
		if validDirectDNSZoneSync(globalJob) {
			if dnsClusterPending {
				return 0, nil
			}
			if err := p.recoverDirectDNSZoneSyncLocked(recoveryCtx, globalJob); err != nil {
				return 0, fmt.Errorf("reconcile interrupted DNS publication: %w", err)
			}
			return 0, nil
		}
		if validDirectDNSSECSecure(globalJob) {
			if dnsClusterPending {
				return 0, nil
			}
			if err := p.recoverDirectDNSSECSecureLocked(
				recoveryCtx, globalJob,
			); err != nil {
				return 0, fmt.Errorf("reconcile interrupted DNSSEC signing: %w", err)
			}
			return 0, nil
		}
		if validDirectFirewallMutation(globalJob) {
			if err := p.terminalizeInterruptedFirewallMutation(
				recoveryCtx,
				globalJob,
			); err != nil {
				return 0, err
			}
			// There is no active panel row carrying desired firewall work.
			// Reconstructing a payload from a digest would fabricate authority;
			// exact agent terminalization is the complete orphan recovery.
			if !dnsClusterPending {
				if err := p.recoverDNSZoneSyncStateLocked(recoveryCtx); err != nil {
					return 0, fmt.Errorf("reconcile pending DNS publications: %w", err)
				}
			}
			return 0, nil
		}
		if validDirectMailTLSSync(globalJob) {
			if _, err := p.terminalizeInterruptedMailTLSSync(
				recoveryCtx, globalJob,
			); err != nil {
				return 0, err
			}
			if !dnsClusterPending {
				if err := p.recoverDNSZoneSyncStateLocked(recoveryCtx); err != nil {
					return 0, fmt.Errorf("reconcile pending DNS publications: %w", err)
				}
			}
			return 0, nil
		}
		if validDirectVPNPeerSync(globalJob) {
			if err := p.terminalizeInterruptedWireGuardPeerSync(
				recoveryCtx,
				globalJob,
			); err != nil {
				return 0, err
			}
			if _, err := p.clearInterruptedVPNSyncLease(recoveryCtx); err != nil {
				return 0, err
			}
			if err := p.requireStartupAgentMutationSlot(recoveryCtx); err != nil {
				return 0, err
			}
			if err := p.syncVPNPeersAfterRecovery(); err != nil {
				return 0, fmt.Errorf("resynchronize interrupted WireGuard peers: %w", err)
			}
			if !dnsClusterPending {
				if err := p.recoverDNSZoneSyncStateLocked(recoveryCtx); err != nil {
					return 0, fmt.Errorf("reconcile pending DNS publications: %w", err)
				}
			}
			return 0, nil
		}
		if globalJob.Status == agentMutationRunning {
			if err := p.cancelAgentMutation(
				recoveryCtx,
				globalJob,
				"panel_operation_missing",
				"The agent mutation has no matching active panel operation after restart.",
			); err != nil {
				return 0, fmt.Errorf("cancel unmatched privileged mutation: %w", err)
			}
		}
		if _, err := p.waitAgentMutationTerminal(recoveryCtx, globalJob.RequestID); err != nil {
			return 0, fmt.Errorf("wait for unmatched privileged mutation: %w", err)
		}
		if !dnsClusterPending {
			if err := p.recoverDNSZoneSyncStateLocked(recoveryCtx); err != nil {
				return 0, fmt.Errorf("reconcile pending DNS publications: %w", err)
			}
		}
		return 0, nil
	}
	settled, transferred, err := p.reconcileInterruptedServiceOperationLocked(ctx, recoveryCtx, op, p.serviceMutationMu.Unlock, false)
	lockTransferred = transferred
	return settled, err
}

// reconcileInterruptedServiceOperationLocked settles one active row from
// the Agent's record of its job: startup recovery runs it for the row a
// stopped panel left, and a running panel for a row whose Finish it could
// not record (alpha.145 lab, D1; settleAbandonedServiceOperation). ctx
// carries the row's own writes, recoveryCtx the Agent reads. The caller
// owns the process lock through release; transferred means a resumed run
// took it and releases it at its end.
// Bir etkin satırı Agent'ın kaydından kapatır: başlangıç kurtarması ve
// Finish'i kaydedemeyen çalışan panel aynı kodu kullanır.
func (p *Panel) reconcileInterruptedServiceOperationLocked(
	ctx, recoveryCtx context.Context,
	op *serviceOperation,
	release func(),
	live bool,
) (int64, bool, error) {
	if !validServiceOperationID(op.RequestID) {
		return 0, false, errors.New("active panel operation has no durable request identity")
	}
	if strings.HasPrefix(op.Phase, firewallChildPhasePrefix) {
		if _, ok := parseFirewallChildPhase(op.Phase); !ok {
			return 0, false, errors.New("active panel operation has a malformed firewall child identity")
		}
	}
	if strings.HasPrefix(op.Phase, mailTLSChildPhasePrefix) {
		if _, ok := parseMailTLSChildPhase(op.Phase); !ok {
			return 0, false, errors.New("active panel operation has a malformed mail TLS child identity")
		}
	}
	var recoveryProfile mailProfileDefinition
	if op.Kind == serviceOperationKindMailProfileInstall {
		if op.PackageName != "" {
			return 0, false, errors.New("interrupted mail profile operation has an unexpected package target")
		}
		var ok bool
		recoveryProfile, ok = mailProfileByID(op.ServiceID)
		if !ok {
			return 0, false, errors.New("interrupted mail profile operation has an unknown profile target")
		}
	}
	recoveredPowerDNSChild := false
	recoveredMailTLSChild := false
	globalJob, err := p.refreshStartupGlobalMutation(recoveryCtx)
	if err != nil {
		return 0, false, err
	}
	if globalJob != nil && agentMutationActive(globalJob.Status) &&
		globalJob.RequestID != op.RequestID {
		switch {
		case recoverableFirewallChild(op, globalJob):
			if err := p.terminalizeInterruptedFirewallMutation(
				recoveryCtx,
				globalJob,
			); err != nil {
				return 0, false, err
			}
		case recoverableMailTLSChild(op, globalJob):
			terminal, err := p.terminalizeInterruptedMailTLSSync(
				recoveryCtx, globalJob,
			)
			if err != nil {
				return 0, false, err
			}
			recoveredMailTLSChild = false
			if terminal != nil && terminal.Status == agentMutationSucceeded {
				persisted, ok := parseMailTLSChildPhase(op.Phase)
				if !ok {
					return 0, false, errors.New("persisted mail TLS child identity is invalid")
				}
				identity := agentMutationIdentity{
					RequestID: persisted.RequestID, OwnerID: persisted.OwnerID,
					Kind: "mail_tls_sync", Target: "mail-tls",
					PackageName: persisted.Qualifier,
				}
				if err := validateAgentMutationSucceededReceipt(terminal, identity); err != nil {
					return 0, false, err
				}
				recoveredMailTLSChild = true
			}
		case recoverableWireGuardPeerSync(op, globalJob):
			if err := p.terminalizeInterruptedWireGuardPeerSync(
				recoveryCtx,
				globalJob,
			); err != nil {
				return 0, false, err
			}
		case p.recoverablePowerDNSZoneSync(recoveryCtx, op, globalJob):
			if err := p.recoverDirectDNSZoneSyncLocked(
				recoveryCtx,
				globalJob,
			); err != nil {
				return 0, false, err
			}
			recoveredPowerDNSChild = true
		default:
			// Nothing was changed yet: a running panel asks again once the
			// other job has ended (errRecoveryHostLeaseHeld).
			return 0, false, &recoveryHostLeaseHeldError{message: fmt.Sprintf(
				"agent mutation %s does not match active panel operation %s",
				globalJob.RequestID,
				op.RequestID,
			)}
		}
	}
	if !recoveredMailTLSChild && mailProfileNeedsMailTLSSync(*op) {
		recoveredMailTLSChild, err = p.persistedMailTLSChildSucceeded(recoveryCtx, *op)
		if err != nil {
			return 0, false, fmt.Errorf("reconcile persisted mail TLS child: %w", err)
		}
	}

	job, err := p.statusAgentMutation(recoveryCtx, op.RequestID)
	if err != nil {
		return 0, false, fmt.Errorf("read matching privileged mutation: %w", err)
	}
	if job == nil {
		// A running panel has not restarted: the result is not known, and the
		// row is left to the next start (D1 review, finding 4).
		if live {
			return 0, false, errAgentMutationNoRecord
		}
		failure := operationFailure(
			"panel_restarted_without_agent_ledger",
			"Panel restarted and the privileged agent has no matching operation record.",
			nil,
		)
		if err := p.forceFailActiveServiceOperation(ctx, op.ID, "interrupted", failure); err != nil {
			return 0, false, err
		}
		return 1, false, nil
	}
	if job.Kind != op.Kind || job.Target != op.ServiceID ||
		job.PackageName != op.PackageName {
		return 0, false, errors.New("panel and agent service mutation identities disagree")
	}

	if agentMutationActive(job.Status) {
		if job.Status == agentMutationRunning {
			if err := p.cancelAgentMutation(
				recoveryCtx,
				job,
				"panel_restarted_during_mutation",
				"Panel restarted before the privileged operation result was committed.",
			); err != nil {
				return 0, false, fmt.Errorf("cancel interrupted privileged mutation: %w", err)
			}
		}
		job, err = p.waitAgentMutationTerminal(recoveryCtx, op.RequestID)
		if err != nil {
			return 0, false, fmt.Errorf("wait for interrupted privileged mutation: %w", err)
		}
		if job == nil {
			return 0, false, errors.New("agent lost the interrupted mutation while reconciling it")
		}
	}
	if wireGuardInstallNeedsPeerSync(*op) {
		if _, err := p.clearInterruptedVPNSyncLease(recoveryCtx); err != nil {
			return 0, false, err
		}
	}

	if job.Status == agentMutationSucceeded {
		result := serviceOperationResult{"success": true, "recovered": true}
		if op.Kind == serviceOperationKindMailProfileInstall {
			result, err = p.reconstructSucceededMailProfileResult(recoveryCtx, recoveryProfile)
			if err != nil {
				return 0, false, fmt.Errorf("reconstruct succeeded mail profile operation: %w", err)
			}
		}
		if op.Status == serviceOperationQueued {
			if err := p.markServiceOperationRunning(ctx, op.ID, "recovered_terminal"); err != nil {
				return 0, false, err
			}
		}
		if serviceOperationNeedsFirewallSync(*op) {
			if err := p.requireStartupAgentMutationSlot(recoveryCtx); err != nil {
				return 0, false, err
			}
		}
		// D1 review, finding 5: once a privileged sync may have run, a running
		// panel never asks this reconciliation again (the syncs are not run a
		// second time); the error then leaves the row to the restart.
		synced := serviceOperationNeedsFirewallSync(*op)
		afterSync := func(err error) error {
			if synced {
				return &recoveryAfterSyncError{err: err}
			}
			return err
		}
		// Startup recovery tries once: a busy host fails the operation with
		// its coded cause instead of holding startup for the busy wait.
		if syncFailure := p.syncFirewallAfterOperationWithin(*op, 0); syncFailure != nil {
			if result == nil {
				result = serviceOperationResult{}
			}
			result["success"] = false
			terminalCtx, cancelTerminal := context.WithTimeout(
				context.Background(),
				panelMutationFinishTimeout,
			)
			defer cancelTerminal()
			if err := p.finishServiceOperationFailed(
				terminalCtx,
				op.ID,
				serviceOperationFirewallPhase(*op),
				result,
				syncFailure,
			); err != nil {
				return 0, false, afterSync(err)
			}
			return 1, false, nil
		}
		if mailProfileNeedsMailTLSSync(*op) && !recoveredMailTLSChild {
			if err := p.requireStartupAgentMutationSlot(recoveryCtx); err != nil {
				return 0, false, afterSync(err)
			}
			synced = true
			if syncFailure := p.syncMailTLSAfterOperation(*op, result); syncFailure != nil {
				if result == nil {
					result = serviceOperationResult{}
				}
				result["success"] = false
				terminalCtx, cancelTerminal := context.WithTimeout(
					context.Background(), panelMutationFinishTimeout,
				)
				defer cancelTerminal()
				if err := p.finishServiceOperationFailed(
					terminalCtx, op.ID, mailProfilePhase(op.ServiceID, "mail-tls"),
					result, syncFailure,
				); err != nil {
					return 0, false, afterSync(err)
				}
				return 1, false, nil
			}
		}
		if powerDNSInstallNeedsZoneSync(*op) && !recoveredPowerDNSChild {
			dnsBatchCtx, cancelDNSBatch := dnsZoneBatchContext(recoveryCtx)
			if err := p.requireStartupAgentMutationSlot(dnsBatchCtx); err != nil {
				cancelDNSBatch()
				return 0, false, afterSync(err)
			}
			synced = true
			syncFailure := p.syncPowerDNSZonesAfterInstallContext(dnsBatchCtx, *op)
			cancelDNSBatch()
			if syncFailure != nil {
				if result == nil {
					result = serviceOperationResult{}
				}
				result["success"] = false
				terminalCtx, cancelTerminal := context.WithTimeout(
					context.Background(),
					panelMutationFinishTimeout,
				)
				defer cancelTerminal()
				if err := p.finishServiceOperationFailed(
					terminalCtx,
					op.ID,
					"syncing_dns",
					result,
					syncFailure,
				); err != nil {
					return 0, false, afterSync(err)
				}
				return 1, false, nil
			}
		}
		if wireGuardInstallNeedsPeerSync(*op) {
			if err := p.requireStartupAgentMutationSlot(recoveryCtx); err != nil {
				return 0, false, afterSync(err)
			}
		}
		synced = synced || wireGuardInstallNeedsPeerSync(*op)
		if syncFailure := p.syncWireGuardPeersAfterInstall(*op); syncFailure != nil {
			if result == nil {
				result = serviceOperationResult{}
			}
			result["success"] = false
			annotateServiceOperationFailure(op.ServiceID, "syncing", syncFailure)
			result = withServiceFailureGuidance(result, syncFailure)
			terminalCtx, cancelTerminal := context.WithTimeout(
				context.Background(),
				panelMutationFinishTimeout,
			)
			defer cancelTerminal()
			if err := p.finishServiceOperationFailed(
				terminalCtx,
				op.ID,
				"syncing",
				result,
				syncFailure,
			); err != nil {
				return 0, false, afterSync(err)
			}
			return 1, false, nil
		}
		if err := p.finishServiceOperationSucceeded(
			ctx,
			op.ID,
			result,
		); err != nil {
			return 0, false, afterSync(err)
		}
		p.outgoingLimiterChanged(serviceOperationComponents(*op)...)
		return 1, false, nil
	}
	if !agentMutationCanResume(job) {
		failure := operationFailure(
			nonEmptyMutationValue(job.ErrorCode, "interrupted_service_mutation_failed"),
			nonEmptyMutationValue(job.ErrorMessage, "The interrupted privileged operation failed."),
			nil,
		)
		if err := p.forceFailActiveServiceOperation(ctx, op.ID, "interrupted", failure); err != nil {
			return 0, false, err
		}
		return 1, false, nil
	}
	if err := p.requireStartupAgentMutationSlot(recoveryCtx); err != nil {
		return 0, false, err
	}
	if err := p.resumeInterruptedServiceOperationWith(*op, release, live); err != nil {
		return 0, false, err
	}
	return 0, true, nil
}

func nonEmptyMutationValue(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func agentMutationCanResume(job *agentMutationJob) bool {
	if job == nil || job.Status != agentMutationFailed {
		return false
	}
	switch job.ErrorCode {
	case "panel_restarted_during_mutation",
		"agent_restarted_before_completion",
		"service_mutation_lease_expired":
		return true
	default:
		return false
	}
}

// resumeInterruptedServiceOperationLocked transfers the already-owned process
// mutation lock to the resumed goroutine, which releases it only after the
// panel operation reaches a durable terminal state.
func (p *Panel) resumeInterruptedServiceOperationLocked(op serviceOperation) error {
	return p.resumeInterruptedServiceOperationWith(op, p.serviceMutationMu.Unlock, false)
}

// resumeInterruptedServiceOperationWith is resumeInterruptedServiceOperation-
// Locked with the caller's own release of the process lock (a running panel
// settling a row hands over the release it holds; D1).
func (p *Panel) resumeInterruptedServiceOperationWith(op serviceOperation, release func(), live bool) error {
	var (
		runner       serviceOperationRunner
		successAudit string
		failureAudit string
	)
	switch op.Kind {
	case serviceOperationKindInstall:
		request := serviceInstallRequest{
			ServiceID: op.ServiceID,
			Package:   op.PackageName,
			RequestID: op.RequestID,
		}
		// The tool's PHP version and what the owner confirmed come back from
		// the record (alpha.105 review); the server checks the install again.
		restoreServiceInstallChoices(&request, op.OperationData)
		runner = func(ctx context.Context, advance func(string) error) (serviceOperationResult, *serviceOperationFailure) {
			return p.runServiceInstall(ctx, request, advance)
		}
		successAudit = "service.install.recovered:" + op.ServiceID
		failureAudit = "service.install.recovered.failed:" + op.ServiceID
	case serviceOperationKindRuntimeInstall:
		if op.ServiceID != "node" || !nodeSemverRe.MatchString(op.PackageName) {
			return errors.New("interrupted runtime operation has an invalid target")
		}
		runner = func(ctx context.Context, advance func(string) error) (serviceOperationResult, *serviceOperationFailure) {
			return p.runNodeInstall(ctx, op.PackageName, advance)
		}
		successAudit = "runtime.node.install.recovered:" + op.PackageName
		failureAudit = "runtime.node.install.recovered.failed:" + op.PackageName
	case serviceOperationKindWebmailUpdate:
		// alpha.109: an interrupted webmail update is reconciled read only;
		// the installed version decides and nothing is started again.
		if op.ServiceID != "roundcube" || !roundcubeReleaseText.MatchString(op.PackageName) {
			return errors.New("interrupted webmail update has an invalid target")
		}
		runner = func(ctx context.Context, _ func(string) error) (serviceOperationResult, *serviceOperationFailure) {
			return p.reconcileInterruptedWebmailUpdate(ctx, op.PackageName)
		}
		successAudit = "webmail.update.recovered:" + op.PackageName
		failureAudit = "webmail.update.recovered.failed:" + op.PackageName
	case serviceOperationKindPackageFinish:
		// 26 December 2026: read again only; the person's button continues it.
		if op.ServiceID != packageFinishTarget || op.PackageName != "" {
			return errors.New("interrupted package finish has an invalid target")
		}
		runner = func(ctx context.Context, _ func(string) error) (serviceOperationResult, *serviceOperationFailure) {
			return p.reconcileInterruptedPackageFinish(ctx)
		}
		successAudit = "packages.finish.recovered"
		failureAudit = "packages.finish.recovered.failed"
	case serviceOperationKindWebmailAddress, serviceOperationKindWebmailAddressRemove:
		// alpha.110: an interrupted webmail address operation is reconciled
		// read only from the server's state; nothing is started again.
		if op.ServiceID != "roundcube" || op.PackageName == "" {
			return errors.New("interrupted webmail address operation has an invalid target")
		}
		runner = func(ctx context.Context, _ func(string) error) (serviceOperationResult, *serviceOperationFailure) {
			return p.reconcileInterruptedWebmailAddress(ctx, op)
		}
		if op.Kind == serviceOperationKindWebmailAddress {
			successAudit = "webmail.address.recovered:" + op.PackageName
			failureAudit = "webmail.address.recovered.failed:" + op.PackageName
		} else {
			successAudit = "webmail.address.remove.recovered:" + op.PackageName
			failureAudit = "webmail.address.remove.recovered.failed:" + op.PackageName
		}
	case serviceOperationKindInstallTogether:
		// alpha.124: the plan is read again first and a requirement already
		// installed is skipped, so the same run resumes; an install the
		// Agent finished is idempotent.
		resumed, err := p.installTogetherRunner(op)
		if err != nil {
			return fmt.Errorf("interrupted install-together operation: %w", err)
		}
		runner = resumed
		successAudit = "service.install.together.recovered:" + op.ServiceID + pkgSuffix(op.PackageName)
		failureAudit = "service.install.together.recovered.failed:" + op.ServiceID + pkgSuffix(op.PackageName)
	case serviceOperationKindRemoveTogether:
		// alpha.123 (D-045): every step is idempotent and the plan is
		// checked again first, so the same run resumes.
		if core.GetManagedServiceByID(op.ServiceID) == nil {
			return errors.New("interrupted remove-together operation has an unknown target")
		}
		if op.PackageName != "" {
			if _, err := core.ParseRemoveTogetherQualifier(op.PackageName); err != nil {
				return fmt.Errorf("interrupted remove-together operation: %w", err)
			}
		}
		runner = p.removeTogetherRunner(op)
		successAudit = "service.uninstall.together.recovered:" + op.ServiceID + pkgSuffix(op.PackageName)
		failureAudit = "service.uninstall.together.recovered.failed:" + op.ServiceID + pkgSuffix(op.PackageName)
	case serviceOperationKindMailProfileInstall:
		if op.PackageName != "" {
			return errors.New("interrupted mail profile operation has an unexpected package target")
		}
		profile, ok := mailProfileByID(op.ServiceID)
		if !ok {
			return errors.New("interrupted mail profile operation has an unknown profile target")
		}
		reviewedHostname, err := decodeServerSetupMailChild(op)
		if err != nil {
			return err
		}
		runner = func(ctx context.Context, advance func(string) error) (serviceOperationResult, *serviceOperationFailure) {
			if reviewedHostname != "" {
				ctx = context.WithValue(ctx, serverSetupMailHostnameKey{}, reviewedHostname)
			}
			return p.runMailProfileInstall(ctx, profile.ID, advance)
		}
		successAudit = "mail.profile.install.recovered:" + profile.ID
		failureAudit = "mail.profile.install.recovered.failed:" + profile.ID
	default:
		return fmt.Errorf("cannot resume unsupported service operation kind %q", op.Kind)
	}

	p.launchServiceOperationWithAuditMode(
		op,
		serviceOperationActor{},
		"reconciling",
		successAudit,
		failureAudit,
		release,
		runner,
		p.auditServiceOperation,
		true,
		op.Status == serviceOperationRunning,
		live,
	)
	return nil
}

func (p *Panel) resumeInterruptedServiceOperation(op serviceOperation) error {
	p.serviceMutationMu.Lock()
	if err := p.resumeInterruptedServiceOperationLocked(op); err != nil {
		p.serviceMutationMu.Unlock()
		return err
	}
	return nil
}

func (p *Panel) auditServiceOperation(ctx context.Context, actor serviceOperationActor, action string) {
	// alpha.107 (D-038 §16): the operation's details, when the caller gave
	// them (withAuditDetails).
	p.recordAudit(auditRecord{
		UserID: actor.UserID, Action: action, ResourceType: "service",
		IP: actor.IP, UserAgent: actor.UserAgent, Details: auditDetailsText(auditDetailsFrom(ctx)),
	})
	if p.serviceOperationAudited != nil {
		p.serviceOperationAudited(action)
	}
}

func operationAdvanceFailure(err error) *serviceOperationFailure {
	return operationFailure(
		"operation_state_persist_failed",
		"The package operation state could not be persisted.",
		err,
	)
}

func operationStartFailure(err error) *serviceOperationFailure {
	if classification, ok := classifyHostMutationError(err); ok {
		return operationFailure(classification.Code, classification.Message, err)
	}
	return operationFailure(
		"operation_start_failed",
		"The package operation could not be started.",
		err,
	)
}

func platformServiceOperationFailure(cause error) *serviceOperationFailure {
	classification, ok := classifyAgentRPCPlatformError(cause)
	if !ok {
		return nil
	}
	return operationFailure(classification.Code, classification.Message, cause)
}

func serviceInstallFailure(cause error) *serviceOperationFailure {
	if failure := platformServiceOperationFailure(cause); failure != nil {
		return failure
	}
	return operationFailure(
		"service_install_failed",
		"The service could not be installed and verified.",
		cause,
	)
}

// The user list of a WireGuard that is already installed and set up could not
// be applied (25 December 2026; D-024). "The service could not be installed"
// was not true of it. vpn_users_not_applied: nothing is known to be held and
// only the list is left. vpn_users_held: the Agent could not prove what the
// attempt left on the running VPN and holds every change until its next start.
const (
	errCodeVPNUsersNotApplied = "vpn_users_not_applied"
	errCodeVPNUsersHeld       = "vpn_users_held"
)

func vpnUsersAfterInstallFailure(cause error) *serviceOperationFailure {
	if failure := platformServiceOperationFailure(cause); failure != nil {
		return failure
	}
	failure := operationFailure(
		errCodeVPNUsersNotApplied,
		"WireGuard is installed, but CelikPanel could not confirm that its user list was applied. The server owner corrects what the reason names, then presses Sync the device list with the server, under Technical details on the VPN page.",
		cause,
	)
	var held *agentMutationHeldError
	if errors.As(cause, &held) {
		failure.Code = errCodeVPNUsersHeld
		failure.Message = "WireGuard is installed, but its user list could not be applied, and the server agent could not prove what the attempt left on the running VPN, so it holds every change. The server owner runs sudo systemctl restart celikpanel-agent, then presses Sync the device list with the server, under Technical details on the VPN page."
	}
	// The Agent puts the technical reason last (hostMutationFailureVoice); the
	// line the owner reads is that reason, not the sentences before it.
	if _, reason, found := strings.Cut(cause.Error(), " Reason: "); found {
		failure.Detail = boundedServiceFailureDetail(reason)
	}
	return failure
}

func firewallSyncFailure(cause error) *serviceOperationFailure {
	return operationFailure(
		"firewall_sync_failed",
		"The service changed successfully, but the active firewall policy could not be synchronized.",
		cause,
	)
}

func nodeInstallFailure(cause error) *serviceOperationFailure {
	if failure := platformServiceOperationFailure(cause); failure != nil {
		return failure
	}
	return operationFailure(
		"node_runtime_install_failed",
		"The Node.js runtime could not be installed and verified.",
		cause,
	)
}

func verifyManagedServiceInstalled(services []ManagedServiceResponse, serviceID string) bool {
	for _, service := range services {
		if service.ID == serviceID {
			return service.Installed()
		}
	}
	return false
}

func verifyManagedServiceReady(services []ManagedServiceResponse, serviceID string) bool {
	managed := core.GetManagedServiceByID(serviceID)
	if managed == nil {
		return false
	}
	for _, service := range services {
		if service.ID != serviceID || !service.Installed() {
			continue
		}
		if managed.Kind != core.KindService {
			return true
		}
		return strings.HasPrefix(strings.ToLower(service.Status), "active")
	}
	return false
}

func verifyNodeVersionInstalled(services []ManagedServiceResponse, version string) bool {
	for _, service := range services {
		if service.ID == "node" {
			return contains(service.Versions, version)
		}
	}
	return false
}

func (p *Panel) runNodeInstall(
	ctx context.Context,
	version string,
	advance func(string) error,
) (serviceOperationResult, *serviceOperationFailure) {
	result := serviceOperationResult{"success": false, "installed": false, "version": version}
	// alpha.140: a new Node.js version may let an AI app run here; the
	// apps' next read asks the Agent again instead of the minute-old answer.
	defer resetServiceAppProbeCache()
	binding, err := panelMutationBinding(ctx)
	if err != nil {
		return result, nodeInstallFailure(err)
	}
	if err := preflightWhilePanelBusy(ctx, func() error {
		return p.preflightManagedServiceInstall(ctx, "node", "")
	}); err != nil {
		return result, nodeInstallFailure(err)
	}
	// D-043: a withdrawn Node.js version is not installed.
	if failure := p.withdrawnInstallFailure(ctx, "node", version, ""); failure != nil {
		return result, failure
	}
	var response transport.NodeInstallResponse
	if err := p.callAgentContext(ctx, "Agent.InstallNodeVersion", &transport.NodeInstallRequest{
		ServiceMutationBinding: transport.ServiceMutationBinding{
			MutationRequestID: binding.MutationRequestID,
			MutationOwnerID:   binding.MutationOwnerID,
		},
		Version: version,
	}, &response); err != nil {
		return result, nodeInstallFailure(err)
	}
	if response.Error != "" {
		cause := fmt.Errorf("agent refused Node.js install: %s", response.Error)
		if failure := nodeReleaseFailure(response.ErrorCode, cause); failure != nil {
			return result, failure
		}
		return result, nodeInstallFailure(cause)
	}
	result["installed"] = response.Installed
	if err := advance("scanning"); err != nil {
		return result, operationAdvanceFailure(err)
	}
	services, err := p.scanManagedServices(ctx)
	if err != nil {
		return result, nodeInstallFailure(fmt.Errorf("post-install scan: %w", err))
	}
	// D-054: the Agent installs exactly the requested release or nothing, so
	// the release the D-043 check above passed is the one the scan must find.
	if !verifyNodeVersionInstalled(services, version) {
		return result, nodeInstallFailure(errors.New("post-install scan did not find the requested Node.js version"))
	}
	result["success"], result["installed"] = true, true
	return result, nil
}

// The three ways a Node.js download is not installed (D-054), each with its own
// code and sentence: the screen tells them apart.
// Bir Node.js indirmesinin kurulmamasının üç yolu; her birinin kendi kodu ve
// cümlesi vardır.
var nodeReleaseFailureMessages = map[string]string{
	"node_signature_unreachable": "Node.js was not installed: its download or the signature that proves it could not be fetched from nodejs.org, so nothing was changed. This is usually a network problem: check that this server can reach nodejs.org, then try again.",
	"node_signature_refused":     "Node.js was not installed: the signature on its checksum list is wrong or was made by a key this panel does not know, so nothing was changed. Do not install Node.js from another source. If Node.js has added a new releaser, a CelikPanel update brings the new key.",
	"node_archive_unverified":    "Node.js was not installed: the downloaded archive does not match the checksum list Node.js signed, that list does not name it, or a downloaded file is larger than any file Node.js publishes, so nothing was changed. Try again later; if it happens again, do not install Node.js from another source.",
}

func nodeReleaseFailure(code string, cause error) *serviceOperationFailure {
	message, ok := nodeReleaseFailureMessages[code]
	if !ok {
		return nil
	}
	return operationFailure(code, message, cause)
}
