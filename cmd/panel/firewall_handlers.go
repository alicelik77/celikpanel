package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// panelFirewallMu makes every panel-side Status→desired ports→Apply sequence
// indivisible. Without it, a service sync that read "on" could race a manual
// "off" and unexpectedly recreate the table after the operator disabled it.
//
// panelFirewallMu, panel tarafındaki Durum→istenen portlar→Uygula dizisini
// bölünmez yapar. Onsuz "açık" okuyan servis eşitlemesi elle "kapat" ile
// yarışıp operatör kapattıktan sonra tabloyu sürprizce yeniden oluşturabilirdi.
var panelFirewallMu sync.Mutex

var errFirewallNoEngine = errors.New("firewall engine is not installed")

var errFirewallNestedMutation = errors.New("firewall apply requires a fresh direct mutation lease")

// The three ways enabling the firewall can run into the SSH escape-hatch
// proof. Only errFirewallNoSSHService can be acknowledged past: a host with no
// SSH service has no door for the firewall to lock, so the proof is moot
// rather than violated. The other two are refusals with no way around them,
// because a probe that could not run is not a host without SSH.
//
// Güvenlik duvarını açmanın SSH kaçış-yolu kanıtıyla karşılaşabileceği üç
// durum. Yalnız errFirewallNoSSHService onaylanarak geçilebilir: SSH servisi
// olmayan bir sunucuda güvenlik duvarının kilitleyeceği bir kapı yoktur, bu
// yüzden kanıt çiğnenmiş değil konusuz kalmıştır. Diğer ikisi etrafından
// dolaşılamayan redlerdir; çünkü çalışamayan bir yoklama, SSH'ı olmayan bir
// sunucu değildir.
var (
	errFirewallNoSSHService    = errors.New("this server has no SSH service")
	errFirewallSSHNotListening = errors.New("this server has an SSH service but no listening sshd port")
	errFirewallSSHUnprovable   = errors.New("SSH listener discovery could not be completed")
)

// firewallSSHDiscoveryError maps an agent-reported discovery reason onto the
// panel sentinel that carries it to the HTTP boundary.
// firewallSSHDiscoveryError, agent'ın bildirdiği keşif nedenini, onu HTTP
// sınırına taşıyan panel işaretine eşler.
func firewallSSHDiscoveryError(reason string) error {
	switch reason {
	case transport.SSHDiscoveryNoService:
		return errFirewallNoSSHService
	case transport.SSHDiscoveryNotListening:
		return errFirewallSSHNotListening
	case transport.SSHDiscoveryProbeFailed:
		return errFirewallSSHUnprovable
	default:
		return nil
	}
}

// Firewall, panel side. The panel decides policy — which ports should be open
// — and the agent enforces it in nftables. The desired set is derived, never
// hand-typed: the panel's own port plus the firewall ports of every installed
// service. SSH is added by the agent from live listeners, so it is never
// possible to lock the box. Whenever a service is installed or removed, the
// firewall re-syncs, so the open ports always track the running services.
//
// Güvenlik duvarı, panel tarafı. Politikayı panel belirler (hangi portlar
// açık olmalı), agent nftables'ta uygular. İstenen küme türetilir, elle
// yazılmaz: panelin kendi portu + kurulu her servisin güvenlik-duvarı
// portları. SSH'ı agent canlı dinleyicilerden ekler; kutuyu kilitlemek asla
// mümkün değil. Bir servis kurulunca/kaldırılınca güvenlik duvarı yeniden
// senkronlanır; açık portlar daima koşan servisleri izler.

// panelPort returns the TCP port the panel itself listens on, so the firewall
// never closes the door it is administered through.
// panelPort, panelin dinlediği TCP portunu döndürür; güvenlik duvarı,
// yönetildiği kapıyı asla kapatmaz.
func panelPort() int {
	if port, err := panellisten.Port(listenAddr()); err == nil {
		return port
	}
	return panellisten.DefaultPort
}

// panelFirewallPorts are the panel's own ports: its listen port and, while a
// panel port change waits for the owner's confirmation, the trial port too
// (panel_port.go), so no firewall sync closes either door meanwhile.
func panelFirewallPorts() []int {
	ports := []int{panelPort()}
	if trial := activePanelPortTrialPort(); trial > 0 && trial != ports[0] {
		ports = append(ports, trial)
	}
	return ports
}

// desiredFirewallPorts computes the ports that must be open: the panel port
// plus every installed service's declared ports. Local-only services (empty
// FirewallPorts) contribute nothing — exactly the point.
// desiredFirewallPorts, açık olması gereken portları hesaplar: panel portu +
// kurulu her servisin bildirdiği portlar. Yalnız-yerel servisler katkı vermez.
func (p *Panel) desiredFirewallPorts(extraTCP ...int) (tcp []int, udp []int, err error) {
	return p.desiredFirewallPortsWith(nil, extraTCP...)
}

// desiredFirewallPortsWith is desiredFirewallPorts with the firewall's state
// the caller read (nil: none). Slice S3, fix round 1: a starting database
// tool's door keeps the rule it had, which the sync reads from it.
func (p *Panel) desiredFirewallPortsWith(applied *FirewallStatusResp, extraTCP ...int) (tcp []int, udp []int, err error) {
	tcp = append(tcp, panelFirewallPorts()...)
	tcp = append(tcp, extraTCP...)
	// alpha.129: the database ports with remote access rules; the Agent's
	// address filter narrows them to the listed addresses.
	tcp = append(tcp, p.databaseRemoteFirewallPorts()...)

	// Let's Encrypt renewal answers HTTP-01 on :80. A panel carrying a real
	// CA certificate with the firewall blocking 80 renews nothing — the
	// certificate dies silently in 90 days. Caught live (Jul 17): issuance
	// worked only because the firewall was still off that day.
	// Let's Encrypt yenilemesi HTTP-01'i :80'de cevaplar. Gerçek CA
	// sertifikası taşıyan bir panelde firewall 80'i keserse hiçbir şey
	// yenilenmez — sertifika 90 günde sessizce ölür. Canlıda yakalandı
	// (17 Tem): sertifika alınabildi çünkü o gün firewall henüz kapalıydı.
	if cert := currentPanelCert(); cert.HTTPSEnabled && !cert.SelfSigned {
		tcp = append(tcp, 80)
	}

	var installed []string
	if err := p.callAgent("Agent.InstalledServiceIDsStrict", &transport.Empty{}, &installed); err != nil {
		return nil, nil, fmt.Errorf("discover installed services for firewall policy: %w", err)
	}
	installedSet := map[string]bool{}
	for _, id := range installed {
		installedSet[id] = true
	}
	// Slice B1, second fix round, point 2: the tools' TCP 1924 belongs to the
	// set only while the tools' door is not known to be unable to use it (a
	// conflict of any cause, no HTTPS): otherwise whatever holds the port (a
	// site's program, another program) would be opened to the internet.
	doorOut := -1
	for i := range core.ManagedServices {
		m := &core.ManagedServices[i]
		if !installedSet[m.ID] {
			continue
		}
		// Slice S3, fix round 1 (decision 1): the database tool's TCP 1925
		// follows its door: in the set while the tool is installed and the
		// door listens; a starting door keeps the rule it had; every other
		// closed reason leaves it out (dbmDoorCannotUsePort).
		if m.ID == core.DBManagerServiceID && p.dbmDoorCannotUsePort(applied) {
			continue
		}
		for _, fp := range m.FirewallPorts {
			if fp.Port == core.DBToolsBrowserPort && fp.Proto != "udp" {
				if doorOut < 0 {
					doorOut = 0
					if p.dbToolsDoorCannotUsePort() {
						doorOut = 1
					}
				}
				if doorOut == 1 {
					continue
				}
			}
			if fp.Proto == "udp" {
				udp = append(udp, fp.Port)
			} else {
				tcp = append(tcp, fp.Port)
			}
		}
	}
	return tcp, udp, nil
}

// syncFirewall re-applies the firewall to match the installed service set,
// but only when the firewall is already enabled (never turns it on by
// surprise). Called after install/uninstall.
// syncFirewall, güvenlik duvarını kurulu servis kümesiyle eşleşecek şekilde
// yeniden uygular — yalnız zaten etkinken (asla sürpriz açmaz). Kurulum/
// kaldırma sonrası çağrılır.
func (p *Panel) syncFirewall(ctx context.Context) error {
	p.serviceMutationMu.Lock()
	defer p.serviceMutationMu.Unlock()
	return p.syncFirewallWithExtraTCPLocked(ctx)
}

// syncFirewallLocked is the composite/uninstall entry point. Its caller owns
// serviceMutationMu and this helper takes only the component lock, preserving
// the global -> firewall lock order.
func (p *Panel) syncFirewallLocked(ctx context.Context) error {
	return p.syncFirewallWithExtraTCPLocked(ctx)
}

// syncFirewallWithExtraTCP temporarily extends the derived live policy for
// an operation that must become reachable before its durable state exists.
// The panel certificate HTTP-01 preflight is the current caller: on a fresh
// self-signed installation, :80 must be open before certbot can prove the
// hostname. Disabled firewalls remain disabled.
func (p *Panel) syncFirewallWithExtraTCP(ctx context.Context, extraTCP ...int) error {
	p.serviceMutationMu.Lock()
	defer p.serviceMutationMu.Unlock()
	return p.syncFirewallWithExtraTCPLocked(ctx, extraTCP...)
}

func (p *Panel) syncFirewallWithExtraTCPLocked(ctx context.Context, extraTCP ...int) error {
	if _, err := panelMutationBinding(ctx); err == nil {
		return errFirewallNestedMutation
	}
	panelFirewallMu.Lock()
	defer panelFirewallMu.Unlock()
	// Slice S3, fix round 1 (decision 1): the database tool's door's side as
	// this sync reads it; a sync that succeeds covers every change of the
	// door's side seen before it (the door's own sync is coalesced with it).
	doorGen := p.dbManager.fwFollow.generation()

	// Freeze the complete caller-controlled policy before BeginServiceMutation.
	// The qualifier stored in the durable job therefore commits to exactly the
	// same detached slices later sent to ApplyFirewallV2.
	var st FirewallStatusResp
	if err := p.callAgentContext(ctx, "Agent.FirewallStatus", &transport.Empty{}, &st); err != nil {
		return fmt.Errorf("read firewall status: %w", err)
	}
	if st.Error != "" {
		return fmt.Errorf("read firewall status: %s", st.Error)
	}
	if !st.Enabled {
		p.dbManager.fwFollow.cover(doorGen)
		p.dbmFirewallApplied(false, nil)
		return nil
	}
	tcp, udp, err := p.desiredFirewallPortsWith(&st, extraTCP...)
	if err != nil {
		return err
	}
	commitment, err := mutationpayload.CanonicalFirewallApply(true, false, tcp, udp)
	if err != nil {
		return fmt.Errorf("canonicalize firewall policy: %w", err)
	}
	out, err := p.applyCanonicalFirewallV2(ctx, "firewall_sync", commitment)
	if err != nil {
		return fmt.Errorf("apply firewall policy: %w", err)
	}
	if out.Error != "" {
		return fmt.Errorf("apply firewall policy: %s", out.Error)
	}
	p.dbManager.fwFollow.cover(doorGen)
	// Fix round 2 of S3 (decision 1): the administrator's note reads what
	// this sync applied, not a reading from before it.
	p.dbmFirewallApplied(true, commitment.TCPPorts)
	return nil
}

type applyFirewallReq = transport.ApplyFirewallRequest

// Must mirror the agent's FirewallStatusResponse field-for-field: net/rpc
// (gob) transfers by exported field NAME, so a field missing here is silently
// dropped in transit. EngineAvailable was added to the agent but not here —
// that is why the panel never saw "nftables not installed" and the UI kept
// offering "Turn on" against a missing engine.
// Agent'ın FirewallStatusResponse'unu alan alan yansıtmalı: net/rpc (gob)
// dışa açık alan ADIYLA taşır; burada eksik bir alan sessizce yolda düşer.
// EngineAvailable agent'a eklenmiş ama buraya eklenmemişti — panelin
// 'nftables kurulu değil'i asla görmemesinin ve motor yokken 'Turn on'
// sunmaya devam etmesinin nedeni buydu.
type FirewallStatusResp = transport.FirewallStatusResponse

func (p *Panel) readFirewallStatus() (FirewallStatusResp, error) {
	panelFirewallMu.Lock()
	defer panelFirewallMu.Unlock()
	var st FirewallStatusResp
	if err := p.callAgent("Agent.FirewallStatus", &transport.Empty{}, &st); err != nil {
		return st, err
	}
	if st.Error == "" {
		// The Firewall page's read is a read of 1924 too: one that shows it
		// applied ends the tools' "not let in" line (slice B1, second fix
		// round, point 4a).
		p.dbTools.firewall.observe(dbToolsFirewallStateOf(st), time.Now())
		// And of 1925 (slice S3, fix round 2): the database tool's note.
		p.dbmFirewallSaw(dbmFirewallStateOf(st), time.Now())
	}
	return st, nil
}

// applyFirewallSetting is the explicit operator path. persist is true only for
// Save for reboot or explicit disable, never for live enable/background sync.
//
// applyFirewallSetting açık operatör yoludur. persist yalnız Save for reboot
// veya açık kapatmada doğrudur; canlı açma/arka plan eşitlemesinde asla değil.
func (p *Panel) applyFirewallSetting(enabled, persist bool) (FirewallStatusResp, error) {
	return p.applyFirewallSettingContext(context.Background(), enabled, persist, false)
}

type firewallAgentResponseError struct {
	message string
}

func (e *firewallAgentResponseError) Error() string {
	return e.message
}

func (p *Panel) applyFirewallSettingContext(
	ctx context.Context,
	enabled, persist, noSSHAcknowledged bool,
) (FirewallStatusResp, error) {
	// Non-HTTP callers acquire the process-wide mutation lock here. Production
	// HTTP admission uses beginServiceMutation and calls the locked helper below
	// so the invariant is always serviceMutationMu -> panelFirewallMu.
	p.serviceMutationMu.Lock()
	defer p.serviceMutationMu.Unlock()
	return p.applyFirewallSettingContextLocked(ctx, enabled, persist, noSSHAcknowledged)
}

// noSSHAcknowledged is the operator's own consent to enable the firewall on a
// server the agent proved has no SSH service. It is deliberately its own
// argument rather than a reuse of any other confirmation: a click meant for
// "turn the firewall on" must never stand in for "I accept that this server
// has no SSH way back in". It is read only when the agent reports exactly that
// state, and it can never make a failed or ambiguous discovery pass.
//
// noSSHAcknowledged, agent'ın hiç SSH servisi olmadığını kanıtladığı bir
// sunucuda güvenlik duvarını açmaya operatörün kendi onayıdır. Bilerek başka
// bir onayın yeniden kullanımı değil, kendi başına bir argümandır: "güvenlik
// duvarını aç" için yapılan bir tıklama, "bu sunucuda geri dönecek bir SSH
// yolu olmadığını kabul ediyorum"un yerine asla geçmemelidir. Yalnız agent tam
// olarak bu durumu bildirdiğinde okunur ve başarısız ya da belirsiz bir keşfi
// asla geçirebilir hâle getiremez.
func (p *Panel) applyFirewallSettingContextLocked(
	ctx context.Context,
	enabled, persist, noSSHAcknowledged bool,
) (FirewallStatusResp, error) {
	if _, err := panelMutationBinding(ctx); err == nil {
		return FirewallStatusResp{}, errFirewallNestedMutation
	}
	panelFirewallMu.Lock()
	defer panelFirewallMu.Unlock()

	var tcp, udp []int
	if enabled {
		var cur FirewallStatusResp
		if err := p.callAgentContext(ctx, "Agent.FirewallStatus", &transport.Empty{}, &cur); err != nil {
			return FirewallStatusResp{}, err
		}
		if cur.Error != "" {
			return FirewallStatusResp{Error: cur.Error}, nil
		}
		if !cur.EngineAvailable {
			return FirewallStatusResp{}, errFirewallNoEngine
		}
		if reason := firewallSSHDiscoveryError(cur.SSHDiscoveryReason); reason != nil {
			if !errors.Is(reason, errFirewallNoSSHService) || !noSSHAcknowledged {
				return FirewallStatusResp{SSHDiscoveryReason: cur.SSHDiscoveryReason}, reason
			}
		}
		var err error
		tcp, udp, err = p.desiredFirewallPorts()
		if err != nil {
			return FirewallStatusResp{}, err
		}
	}
	commitment, err := mutationpayload.CanonicalFirewallApply(enabled, persist, tcp, udp)
	if err != nil {
		return FirewallStatusResp{}, fmt.Errorf("canonicalize firewall policy: %w", err)
	}
	st, err := p.applyCanonicalFirewallV2(ctx, "firewall_apply", commitment)
	var responseErr *firewallAgentResponseError
	if errors.As(err, &responseErr) {
		return st, nil
	}
	if err == nil {
		// Slice S3, fix round 2: the database tool's note reads what the
		// Firewall page applied.
		p.dbmFirewallApplied(enabled, tcp)
	}
	return st, err
}

// applyCanonicalFirewallV2 opens a fresh direct lease for an already frozen
// firewall payload. Callers must hold panelFirewallMu from discovery through
// this function so another local firewall decision cannot overtake the
// commitment. A bound context is deliberately rejected: direct firewall jobs
// never borrow a package/profile/certificate mutation identity.
func (p *Panel) applyCanonicalFirewallV2(
	ctx context.Context,
	kind string,
	commitment mutationpayload.FirewallApplyCommitment,
) (FirewallStatusResp, error) {
	return p.applyCanonicalFirewallV2Identity(ctx, kind, commitment, "", "")
}

func (p *Panel) applyCanonicalFirewallV2Identity(
	ctx context.Context,
	kind string,
	commitment mutationpayload.FirewallApplyCommitment,
	requestID, ownerID string,
) (FirewallStatusResp, error) {
	if _, err := panelMutationBinding(ctx); err == nil {
		return FirewallStatusResp{}, errFirewallNestedMutation
	}
	if kind != "firewall_apply" && kind != "firewall_sync" {
		return FirewallStatusResp{}, errors.New("invalid direct firewall mutation kind")
	}
	canonical, err := mutationpayload.CanonicalFirewallApply(
		commitment.Enabled,
		commitment.Persist,
		commitment.TCPPorts,
		commitment.UDPPorts,
	)
	if err != nil {
		return FirewallStatusResp{}, fmt.Errorf("validate canonical firewall payload: %w", err)
	}
	if !mutationpayload.ValidFirewallApplyQualifier(commitment.Qualifier) ||
		canonical.Qualifier != commitment.Qualifier {
		return FirewallStatusResp{}, errors.New("invalid canonical firewall qualifier")
	}
	commitment = canonical

	var response FirewallStatusResp
	rpcResponseObserved := false
	call := func(callCtx context.Context, binding agentMutationBinding) error {
		request := applyFirewallReq{
			ServiceMutationBinding: binding,
			Enabled:                commitment.Enabled,
			Persist:                commitment.Persist,
			TCPPorts:               append([]int(nil), commitment.TCPPorts...),
			UDPPorts:               append([]int(nil), commitment.UDPPorts...),
		}
		if err := p.callAgentContext(
			callCtx,
			"Agent.ApplyFirewallV2",
			&request,
			&response,
		); err != nil {
			return err
		}
		rpcResponseObserved = true
		if response.Error != "" {
			return &firewallAgentResponseError{message: response.Error}
		}
		return nil
	}
	err = nil
	if requestID == "" && ownerID == "" {
		err = p.withStandaloneAgentMutation(
			ctx, kind, "nftables", commitment.Qualifier, call,
		)
	} else {
		err = p.withStandaloneAgentMutationIdentity(
			ctx,
			serviceOperation{
				RequestID:   requestID,
				Kind:        kind,
				ServiceID:   "nftables",
				PackageName: commitment.Qualifier,
			},
			ownerID,
			call,
		)
	}
	if err == nil && !rpcResponseObserved {
		// The agent may have durably committed success before the RPC response
		// was lost. withStandaloneAgentMutationIdentity proved the exact
		// terminal receipt; refresh only the display/status fields here.
		if statusErr := p.callAgentContext(
			ctx, "Agent.FirewallStatus", &transport.Empty{}, &response,
		); statusErr != nil {
			return response, fmt.Errorf("read committed firewall status: %w", statusErr)
		}
		if response.Error != "" {
			return response, fmt.Errorf("read committed firewall status: %s", response.Error)
		}
		if response.Enabled != commitment.Enabled {
			return response, errors.New("committed firewall status does not match the exact payload")
		}
	}
	return response, err
}

// syncFirewallForServiceOperation derives and freezes the desired live policy,
// persists the exact child identity in the active panel row, and only then
// begins the direct firewall_sync job. A persisted phase without an active
// child is intentional recoverable desired work after a process crash.
func (p *Panel) syncFirewallForServiceOperation(
	ctx context.Context,
	op serviceOperation,
) error {
	_, err := p.syncFirewallChildForServiceOperation(ctx, op)
	return err
}

// syncFirewallChildForServiceOperation is syncFirewallForServiceOperation that
// also returns the request identity of the firewall child it sent to the
// Agent (empty when none was sent), so a busy refusal can be proven to have
// started nothing (lab run 4, I1).
// Ajana gönderilen güvenlik duvarı alt işinin kimliğini de döndürür.
func (p *Panel) syncFirewallChildForServiceOperation(
	ctx context.Context,
	op serviceOperation,
) (string, error) {
	if !serviceOperationNeedsFirewallSync(op) {
		return "", errors.New("service operation does not require firewall synchronization")
	}
	if _, err := panelMutationBinding(ctx); err == nil {
		return "", errFirewallNestedMutation
	}
	panelFirewallMu.Lock()
	defer panelFirewallMu.Unlock()

	var status FirewallStatusResp
	if err := p.callAgentContext(ctx, "Agent.FirewallStatus", &transport.Empty{}, &status); err != nil {
		return "", fmt.Errorf("read firewall status: %w", err)
	}
	if status.Error != "" {
		return "", fmt.Errorf("read firewall status: %s", status.Error)
	}
	// Slice S3, fix round 2 (decision 1): a successful sync of an operation
	// covers the database tool's door's side it read, and the
	// administrator's note reads what it applied (a turn-on never shows a
	// stale "not let in").
	doorGen := p.dbManager.fwFollow.generation()
	if !status.Enabled {
		if err := p.updateServiceOperationPhase(ctx, op.ID, serviceOperationFirewallPhase(op)); err != nil {
			return "", err
		}
		p.dbManager.fwFollow.cover(doorGen)
		p.dbmFirewallApplied(false, nil)
		return "", nil
	}
	tcp, udp, err := p.desiredFirewallPorts()
	if err != nil {
		return "", err
	}
	tcp, udp, err = p.setupChildFirewallPorts(ctx, op, status, tcp, udp)
	if err != nil {
		return "", err
	}
	commitment, err := mutationpayload.CanonicalFirewallApply(true, false, tcp, udp)
	if err != nil {
		return "", fmt.Errorf("canonicalize firewall policy: %w", err)
	}
	requestID, err := newServiceOperationID()
	if err != nil {
		return "", fmt.Errorf("create firewall child request identity: %w", err)
	}
	ownerID, err := newServiceOperationID()
	if err != nil {
		return "", fmt.Errorf("create firewall child owner identity: %w", err)
	}
	phase, err := encodeFirewallChildPhase(firewallChildIdentity{
		RequestID: requestID,
		OwnerID:   ownerID,
		Qualifier: commitment.Qualifier,
	})
	if err != nil {
		return "", err
	}
	if err := p.updateServiceOperationPhase(ctx, op.ID, phase); err != nil {
		return "", err
	}
	response, err := p.applyCanonicalFirewallV2Identity(
		ctx, "firewall_sync", commitment, requestID, ownerID,
	)
	if err != nil {
		return requestID, err
	}
	if response.Error != "" {
		return requestID, &firewallAgentResponseError{message: response.Error}
	}
	p.dbManager.fwFollow.cover(doorGen)
	p.dbmFirewallApplied(true, commitment.TCPPorts)
	return requestID, nil
}

// handleFirewall: GET status; POST {enabled} turns on/off and the explicit
// {action:"save_for_reboot"} persists an already-live policy (admin-only).
// handleFirewall: GET durum; POST {enabled} açar/kapatır, açık
// {action:"save_for_reboot"} ise canlı politikayı kalıcılaştırır (yalnız admin).
func (p *Panel) handleFirewall(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if c := currentCaller(r); c == nil || c.Role != roleAdmin {
		writeClientError(w, http.StatusForbidden, "admin only")
		return
	}
	switch r.Method {
	case http.MethodGet:
		st, err := p.readFirewallStatus()
		if err != nil {
			writeAgentError(w, err, "firewall")
			return
		}
		json.NewEncoder(w).Encode(st)

	case http.MethodPost:
		var req struct {
			Action  string `json:"action"`
			Enabled *bool  `json:"enabled"`
			// Its own field, never folded into any other confirmation.
			// Kendi alanı; başka hiçbir onayın içine katlanmaz.
			NoSSHAcknowledged bool `json:"no_ssh_acknowledged"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeClientError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		saveForReboot := req.Action == "save_for_reboot"
		if req.Action != "" && !saveForReboot {
			writeClientError(w, http.StatusBadRequest, "invalid firewall action")
			return
		}
		if !saveForReboot && req.Enabled == nil {
			writeClientError(w, http.StatusBadRequest, "enabled is required")
			return
		}
		if req.NoSSHAcknowledged && !saveForReboot && !*req.Enabled {
			writeClientError(w, http.StatusBadRequest,
				"no_ssh_acknowledged is only valid when the firewall is being enabled")
			return
		}
		releaseMutation, busy := p.beginServiceMutation(w, r)
		if busy {
			return
		}
		defer releaseMutation()
		enabled := saveForReboot || *req.Enabled
		if saveForReboot {
			current, statusErr := p.readFirewallStatus()
			if statusErr != nil {
				writeAgentError(w, statusErr, "firewall")
				return
			}
			if !current.Enabled {
				writeClientError(w, http.StatusConflict, "firewall must be enabled before it can be saved for reboot")
				return
			}
		}
		persist := saveForReboot || !enabled
		// Save for reboot only persists a policy that is already live and was
		// already accepted once; it can never turn anything on, so it does not
		// ask for the no-SSH acknowledgement a second time.
		// Save for reboot yalnız zaten canlı olan ve bir kez kabul edilmiş bir
		// politikayı kalıcılaştırır; hiçbir şeyi açamaz, bu yüzden SSH'sız
		// onayını ikinci kez istemez.
		st, err := p.applyFirewallSettingContextLocked(
			r.Context(), enabled, persist, req.NoSSHAcknowledged || saveForReboot,
		)
		if errors.Is(err, errFirewallNoEngine) {
			writeCodedError(w, http.StatusConflict, errCodeFirewallNoEngine,
				"the firewall engine (nftables) is not installed — install it from Components first", adminInstallAction(r, "nftables"))
			return
		}
		if writeFirewallSSHDiscoveryError(w, err) {
			if saveForReboot {
				p.audit(r, "firewall.persistence.enable.failed — "+auditReason(err.Error()), "", 0)
			}
			return
		}
		if err != nil {
			if saveForReboot {
				p.audit(r, "firewall.persistence.enable.failed — "+auditReason(err.Error()), "", 0)
			}
			writeAgentError(w, err, "firewall")
			return
		}
		if st.Error != "" {
			if saveForReboot {
				p.audit(r, "firewall.persistence.enable.failed — "+auditReason(st.Error), "", 0)
			}
			// The agent can still refuse after the panel's own check — the
			// host may change between the two. Name the reason there too
			// rather than forwarding one opaque agent sentence.
			// Agent, panelin kendi kontrolünden sonra da reddedebilir; sunucu
			// ikisinin arasında değişmiş olabilir. Kapalı tek bir agent
			// cümlesini iletmek yerine nedeni orada da adlandır.
			if reason := firewallSSHDiscoveryError(st.SSHDiscoveryReason); reason != nil &&
				writeFirewallSSHDiscoveryError(w, reason) {
				return
			}
			writeClientError(w, http.StatusConflict, st.Error)
			return
		}
		action := "firewall.off"
		if saveForReboot {
			action = "firewall.persistence.enable"
		} else if enabled {
			action = "firewall.on"
			if st.SSHDiscoveryReason == transport.SSHDiscoveryNoService {
				action = "firewall.on — no SSH service on this server, acknowledged by the operator"
			}
		}
		p.audit(r, action, "", 0)
		json.NewEncoder(w).Encode(st)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// writeFirewallSSHDiscoveryError turns an SSH escape-hatch refusal into a
// coded 4xx the browser can translate and act on. Without a code the operator
// used to receive one untranslated agent sentence and no way forward.
// writeFirewallSSHDiscoveryError, bir SSH kaçış-yolu reddini tarayıcının
// çevirebileceği ve üzerine hareket edebileceği kodlu bir 4xx'e çevirir. Kod
// olmayınca operatör, çevrilmemiş tek bir agent cümlesi alıyor ve ileri
// gidecek bir yol bulamıyordu.
func writeFirewallSSHDiscoveryError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, errFirewallNoSSHService):
		writeCodedError(w, http.StatusConflict, errCodeFirewallNoSSHService,
			"this server has no SSH service, so no SSH port could be proven; "+
				"confirm you accept that before the firewall is enabled", "")
	case errors.Is(err, errFirewallSSHNotListening):
		writeCodedError(w, http.StatusConflict, errCodeFirewallSSHNotListening,
			"this server has an SSH service but no listening sshd port was found; "+
				"start SSH, or remove it, before enabling the firewall", "")
	case errors.Is(err, errFirewallSSHUnprovable):
		writeCodedError(w, http.StatusConflict, errCodeFirewallSSHUnprovable,
			"whether this server has a reachable SSH port could not be determined, "+
				"so the firewall was not changed", "")
	default:
		return false
	}
	return true
}

// setupChildFirewallPorts keeps the reviewed access policy across every setup
// child, including a child resumed after restart. Membership is proved from the
// durable execution and immutable plan, never from a browser flag or context.
func (p *Panel) setupChildFirewallPorts(ctx context.Context, op serviceOperation, status FirewallStatusResp, desiredTCP, desiredUDP []int) ([]int, []int, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT execution_json FROM server_setup_executions WHERE status IN ('running','waiting')`)
	if err != nil {
		return nil, nil, err
	}
	var saved []string
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return nil, nil, err
		}
		saved = append(saved, raw)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, nil, err
	}
	for _, raw := range saved {
		var execution serverSetupExecution
		if err := json.Unmarshal([]byte(raw), &execution); err != nil {
			return nil, nil, err
		}
		plan, err := p.loadServerSetupPlan(ctx, execution.PlanID)
		if err != nil {
			return nil, nil, err
		}
		if err := validateServerSetupExecution(plan, execution); err != nil {
			return nil, nil, err
		}
		for _, step := range execution.Steps {
			if step.RequestID != op.RequestID {
				continue
			}
			kind, qualifier := serviceOperationKindInstall, step.Qualifier
			switch step.Kind {
			case "service", "database_tool":
			case "mail_profile":
				kind = serviceOperationKindMailProfileInstall
			case "panel_certificate":
				kind = serviceOperationKindPanelCertificate
				certificate, err := mutationpayload.CanonicalPanelCertificateIssue(plan.Draft.PanelDomain, plan.ContactEmail, tlsDir(), plan.BuildCommit)
				if err != nil {
					return nil, nil, err
				}
				qualifier = certificate.Qualifier
			default:
				return nil, nil, errors.New("setup firewall child kind is invalid")
			}
			if !plan.CanStart || !plan.PreserveSSH || step.Status != "running" || op.Kind != kind || op.ServiceID != step.Target || op.PackageName != qualifier || (step.OperationID != "" && step.OperationID != op.ID) {
				return nil, nil, errors.New("setup firewall child does not match the reviewed operation")
			}
			contains := func(ports []int, port int) bool {
				for _, value := range ports {
					if value == port {
						return true
					}
				}
				return false
			}
			// Slice S4: port 1925 is never in a new server's plan list; the
			// database tool's turn-on step (and a child after it turned the
			// tool on) keeps it only while the tool's door listens, as the
			// administrator's "Turn on" does. Fix round of 14 December 2026
			// (B-M9): a child returns 1925 only while the door listens NOW
			// (the desired set holds it), whatever the reviewed list says, so
			// a 1925 reviewed while the door listened never comes back by
			// itself after the tool was turned off; such a reviewed 1925 that
			// is absent now is not a changed requirement.
			doorListens := contains(desiredTCP, panellisten.DBManagerPort)
			reviewedTCP := make([]int, 0, len(plan.TCPPorts)+1)
			for _, port := range plan.TCPPorts {
				if port != panellisten.DBManagerPort {
					reviewedTCP = append(reviewedTCP, port)
				}
			}
			if doorListens && (contains(plan.TCPPorts, panellisten.DBManagerPort) || serverSetupDatabaseToolPortAllowed(execution, step, desiredTCP)) {
				reviewedTCP = append(reviewedTCP, panellisten.DBManagerPort)
			}
			for _, port := range append(append([]int(nil), desiredTCP...), status.TCPPorts...) {
				// SSH preservation is an explicit reviewed promise, including a
				// newly discovered management listener. Other additions need review.
				if contains(reviewedTCP, port) || contains(status.SSHPorts, port) {
					continue
				}
				if port == panellisten.DBManagerPort && !doorListens && contains(plan.TCPPorts, port) {
					continue
				}
				return nil, nil, errors.New("firewall requirements changed after setup review")
			}
			for _, port := range append(append([]int(nil), desiredUDP...), status.UDPPorts...) {
				if !contains(plan.UDPPorts, port) {
					return nil, nil, errors.New("firewall requirements changed after setup review")
				}
			}
			tcp := append(append([]int(nil), reviewedTCP...), status.SSHPorts...)
			udp := append([]int(nil), plan.UDPPorts...)
			return tcp, udp, nil
		}
	}
	return desiredTCP, desiredUDP, nil
}
