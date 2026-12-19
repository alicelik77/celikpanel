package services

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/passwordpolicy"
	"github.com/alicelik/celikpanel/internal/repositories"
	"github.com/alicelik/celikpanel/internal/transport"
)

type SiteOrchestrator struct {
	db                  *sql.DB
	domainRepo          repositories.DomainRepository
	agentClient         siteAgentRPCClient
	expectedBuildCommit string
	release             string
	// siteServerNames derives the managed host names of a domain with the
	// function the Panel's start and saves use (D-031). Nil: the Agent names
	// the domain alone, as before.
	siteServerNames func(context.Context, int) ([]string, error)
	// sitePHPLimits (alpha.128) gives creation the domain's site limits, so
	// the new pool starts within the plan's process limit. Nil: none.
	sitePHPLimits func(context.Context, int) transport.SitePHPLimits
	// siteSlice (S4 R2b fix round) gives creation the new site's slice with
	// its subscription's limits (site id, subscription id, domain), so its
	// limits file is in place before any task of it runs. Nil: none.
	siteSlice func(context.Context, int, int, string) *transport.SiteSlice
}

// SetSiteSlice gives creation the Panel's slice of a new site.
func (so *SiteOrchestrator) SetSiteSlice(derive func(context.Context, int, int, string) *transport.SiteSlice) {
	so.siteSlice = derive
}

// SetSitePHPLimits gives creation the Panel's limits of a domain's site.
func (so *SiteOrchestrator) SetSitePHPLimits(derive func(context.Context, int) transport.SitePHPLimits) {
	so.sitePHPLimits = derive
}

// SetSiteServerNames gives creation the Panel's own host-name derivation, so
// the vhost written at creation is the text the next start renders.
func (so *SiteOrchestrator) SetSiteServerNames(derive func(context.Context, int) ([]string, error)) {
	so.siteServerNames = derive
}

// siteAgentRPCClient keeps the orchestrator behind the panel's reviewed Agent
// RPC boundary. Production injects the guarded panel adapter; tests may still
// use the reconnecting transport directly because it implements this narrow
// interface.
type siteAgentRPCClient interface {
	CallContext(context.Context, string, any, any) error
}

type siteAgentRPCPreflighter interface {
	AuthorizeContext(context.Context, string, any) error
}

const (
	siteAgentCompensationTimeout = 2 * time.Minute
	siteDBCompensationTimeout    = 30 * time.Second
)

type deleteCreatedSiteRequest struct {
	ExpectedBuildCommit string
	SiteID              int
	SubscriptionID      int
	DomainID            int
	Domain              string
	Username            string
	PHPVersion          string
	SiteHome            string
	// CreationID is the creation request's identity (D-053): the Agent takes
	// back only a home whose root-only mark holds it, never a folder of the
	// same name this request did not make.
	CreationID string
	// WebServer is the creation's web server (D-055, A1a): the one that
	// wrote the site's file removes it.
	WebServer string
}

type deleteCreatedSiteResponse struct {
	Success bool
	Error   string
}

// newCreationID is a creation request's identity: 128 random bits, 32 lower
// case hexadecimal digits (D-053).
func newCreationID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("draw the creation's identity: %w", err)
	}
	return hex.EncodeToString(raw), nil
}

// SetReleaseLabel names the release that writes site files (ledger column
// written_release, D-031). Unset, the build commit is used.
func (so *SiteOrchestrator) SetReleaseLabel(label string) {
	so.release = strings.TrimSpace(label)
}

func (so *SiteOrchestrator) releaseLabel() string {
	if so.release != "" {
		return so.release
	}
	return so.expectedBuildCommit
}

func NewSiteOrchestrator(
	db *sql.DB,
	agentClient siteAgentRPCClient,
	expectedBuildCommit ...string,
) *SiteOrchestrator {
	commit := ""
	if len(expectedBuildCommit) > 0 {
		commit = strings.TrimSpace(expectedBuildCommit[0])
	}
	return &SiteOrchestrator{
		db:                  db,
		domainRepo:          repositories.NewPostgresDomainRepository(db),
		agentClient:         agentClient,
		expectedBuildCommit: commit,
	}
}

type CreateSiteRequest struct {
	SubscriptionID int    `json:"subscription_id"`
	Domain         string `json:"domain"`
	ParentDomainID *int   `json:"-"`
	UseTemporary   bool   `json:"use_temporary"`
	// InitialStatus is an internal fail-closed creation control. It is not
	// accepted from the public HTTP request; an empty value preserves the
	// normal active-site behaviour.
	InitialStatus string `json:"-"`
	// DNS ownership is selected by the server, never the public create body.
	DNSManagement         string `json:"-"`
	DNSRemoteConnectionID string `json:"-"`
	// ProjectType selects what this domain does on this server: "php" or
	// "static" (a website — needs a web server) or "dnsonly" (no web hosting
	// at all: just the domain and its DNS zone — Plesk's "no web hosting").
	// The requirement follows the ROLE: a domain does not inherently need
	// PHP, nor even a web server. Empty means "php" (backward compatible).
	// ProjectType, bu domain'in bu sunucuda ne yapacağını seçer: "php" ya da
	// "static" (bir web sitesi — web sunucusu ister) veya "dnsonly" (hiç web
	// barındırma yok: yalnız domain + DNS zone'u — Plesk'in "no web
	// hosting"i). Gereksinim ROLÜ izler: bir domain doğası gereği PHP'ye,
	// hatta web sunucusuna bile muhtaç değildir. Boş, "php" demektir.
	ProjectType string `json:"project_type"`
	// ForwardTo and ForwardCode (19 December 2026) are a "forwarding" site's
	// target and kind (301 or 302), checked by the caller with the hosting
	// page's own check before anything is created. Empty for other types.
	ForwardTo    string `json:"forward_to"`
	ForwardCode  int    `json:"forward_code"`
	PHPVersion   string `json:"php_version"`
	SSLType      string `json:"ssl_type"`      // letsencrypt, custom, none
	AccessMethod string `json:"access_method"` // ftp, sftp, both
}

type CreateSiteResponse struct {
	DomainID     int
	SiteID       int
	Domain       string
	TempDomain   string
	DocumentRoot string
	ProjectType  string
	FTPUser      string
	FTPPassword  string
	PHPVersion   string
}

// CreationProjectTypes are the types selectable at domain creation. node and
// proxy exist as types but are configured on the domain's hosting page after
// creation (they need extra inputs: port, upstream). forwarding is created
// directly with its target and kind (19 December 2026), as the site that
// "add as a website, then change to Forwarding" leaves.
// CreationProjectTypes, domain oluşturmada seçilebilen tiplerdir. node ve
// proxy oluşturma sonrası barındırma sayfasından yapılandırılır; forwarding
// hedefi ve türüyle doğrudan oluşturulur.
var CreationProjectTypes = map[string]bool{"php": true, "static": true, "forwarding": true, "dnsonly": true}

// CreateSite orchestrates site creation via Agent RPC
func (so *SiteOrchestrator) CreateSite(ctx context.Context, req *CreateSiteRequest) (*CreateSiteResponse, error) {
	initialStatus := strings.TrimSpace(req.InitialStatus)
	if initialStatus == "" {
		initialStatus = "active"
	}
	if initialStatus != "active" && initialStatus != "pending" {
		return nil, fmt.Errorf("unsupported initial site status %q", initialStatus)
	}

	// Normalise the project type once; everything below branches on it.
	// Proje tipini bir kez normalize et; aşağıdaki her şey ona göre dallanır.
	if req.ProjectType == "" {
		req.ProjectType = "php"
	}
	if !CreationProjectTypes[req.ProjectType] {
		return nil, fmt.Errorf("unsupported project type %q (php, static, forwarding, dnsonly)", req.ProjectType)
	}
	if req.ProjectType == "forwarding" {
		if req.ForwardTo == "" || (req.ForwardCode != 301 && req.ForwardCode != 302) {
			return nil, fmt.Errorf("a forwarding site needs its checked target and a kind of 301 or 302")
		}
	} else {
		req.ForwardTo, req.ForwardCode = "", 0
	}

	// 1. Create domain record
	domain := &core.Domain{
		SubscriptionID:        req.SubscriptionID,
		Name:                  req.Domain,
		ParentDomainID:        req.ParentDomainID,
		Status:                initialStatus,
		DNSManagement:         req.DNSManagement,
		DNSRemoteConnectionID: req.DNSRemoteConnectionID,
	}
	err := so.domainRepo.Create(ctx, domain)
	if err != nil {
		return nil, fmt.Errorf("failed to create domain: %w", err)
	}
	req.Domain = domain.Name

	// DNS-only: the domain exists to be served by DNS (and later mail), not
	// hosted as a website. No system user, no docroot, no vhost, no FTP —
	// nothing to build on the OS, so the agent is never called. The DNS zone
	// itself is created by the caller (handleCreateDomain), same as web types.
	// Yalnız-DNS: domain, web sitesi olarak barındırılmak için değil, DNS'te
	// (ve ileride postada) sunulmak için var. Sistem kullanıcısı, docroot,
	// vhost, FTP yok — OS'ta kurulacak bir şey yok; agent hiç çağrılmaz. DNS
	// zone'unu, web tiplerinde olduğu gibi çağıran (handleCreateDomain) kurar.
	if req.ProjectType == "dnsonly" {
		site := &core.Site{
			DomainID:    domain.ID,
			ProjectType: "dnsonly",
			Status:      initialStatus,
		}
		siteID, err := so.createSiteRecord(ctx, site)
		if err != nil {
			cause := fmt.Errorf("failed to create site record: %w", err)
			return nil, errors.Join(cause, so.rollbackCreatedSiteMetadata(domain.ID, 0))
		}
		return &CreateSiteResponse{
			DomainID:    domain.ID,
			SiteID:      siteID,
			Domain:      req.Domain,
			ProjectType: "dnsonly",
		}, nil
	}

	// 2. Generate necessary data
	username := so.generateUsername(req.Domain)
	password := so.generatePassword()

	// The site's folder is named after the domain's canonical name as the
	// repository stored it (domain.Name), never the request's text (D-053).
	// Sitenin klasörü, alan adının deponun sakladığı kanonik adıyla adlandırılır.
	documentRoot, err := hostingpath.DocumentRoot(domain.Name)
	if err != nil {
		cause := fmt.Errorf("derive the site's folder: %w", err)
		return nil, errors.Join(cause, so.rollbackCreatedSiteMetadata(domain.ID, 0))
	}

	tempDomain := ""
	if req.UseTemporary {
		tempDomain = fmt.Sprintf("%s.celik.panel", strings.ReplaceAll(req.Domain, ".", "-"))
	}

	// 3. Create site record first (to get site ID)
	site := &core.Site{
		DomainID:     domain.ID,
		DocumentRoot: documentRoot,
		ProjectType:  req.ProjectType,
		PHPVersion:   req.PHPVersion,
		// A site is created without a certificate: the creation vhost is
		// rendered with SSL off (cmd/agent/site_rpc.go) and nothing is issued
		// here. ssl_enabled means "a certificate is active and served", and the
		// activation of a real certificate is what sets it (cmd/panel/ssl_state.go).
		// Setting it from the REQUESTED type made lists report SSL on for a site
		// that had none. The request is carried out afterwards, through the
		// certificate request the SSL page uses, and its outcome is shown.
		// Site sertifikasız oluşturulur; ssl_enabled yalnız etkin ve sunulan
		// gerçek bir sertifikayı belirtir, istenen türü değil.
		SSLEnabled:  false,
		Status:      initialStatus,
		ForwardTo:   req.ForwardTo,
		ForwardCode: req.ForwardCode,
	}

	siteID, err := so.createSiteRecord(ctx, site)
	if err != nil {
		cause := fmt.Errorf("failed to create site record: %w", err)
		return nil, errors.Join(cause, so.rollbackCreatedSiteMetadata(domain.ID, 0))
	}
	site.ID = siteID

	// 4. Call Agent RPC to create site with sudo privileges. The request
	// carries its own identity (D-053): the Agent writes it into the home's
	// mark, and a compensation sends it back, so that only what this request
	// made is ever taken back. The name is the one the repository stored for
	// domain.ID (review B-M4).
	creationID, err := newCreationID()
	if err != nil {
		return nil, errors.Join(err, so.rollbackCreatedSiteMetadata(domain.ID, siteID))
	}
	agentReq := transport.CreateSiteRequest{
		ExpectedBuildCommit: so.expectedBuildCommit,
		SiteID:              siteID,
		SubscriptionID:      req.SubscriptionID,
		DomainID:            domain.ID,
		Domain:              domain.Name,
		CreationID:          creationID,
		TempDomain:          tempDomain,
		DocumentRoot:        documentRoot,
		ProjectType:         req.ProjectType,
		PHPVersion:          req.PHPVersion,
		SSLType:             req.SSLType,
		ForwardTo:           req.ForwardTo,
		ForwardCode:         req.ForwardCode,
		Username:            username,
		Password:            password,
		// D-055 (A1a): the web server the record names writes the site.
		WebServer: core.SiteWebServerOnTheWire(site.WebServer),
	}

	if so.siteServerNames != nil {
		names, err := so.siteServerNames(ctx, domain.ID)
		if err != nil {
			cause := fmt.Errorf("derive the site's host names: %w", err)
			return nil, errors.Join(cause, so.rollbackCreatedSiteMetadata(domain.ID, siteID))
		}
		agentReq.ServerNames = names
	}
	if so.sitePHPLimits != nil {
		agentReq.PHPLimits = so.sitePHPLimits(ctx, domain.ID)
	}
	if so.siteSlice != nil {
		agentReq.Slice = so.siteSlice(ctx, siteID, req.SubscriptionID, req.Domain)
	}

	var agentReply transport.CreateSiteResponse
	if preflighter, ok := so.agentClient.(siteAgentRPCPreflighter); ok {
		if err := preflighter.AuthorizeContext(ctx, "Agent.CreateSite", &agentReq); err != nil {
			cause := fmt.Errorf("agent RPC preflight failed: %w", err)
			return nil, errors.Join(cause, so.rollbackCreatedSiteMetadata(domain.ID, siteID))
		}
	}
	err = so.agentClient.CallContext(ctx, "Agent.CreateSite", agentReq, &agentReply)
	if err != nil {
		cause := fmt.Errorf("agent RPC failed: %w", err)
		return nil, errors.Join(cause, so.rollbackCreatedSite(agentReq, domain.ID, siteID))
	}

	if !agentReply.Success {
		if agentReply.ErrorCode == transport.SiteIdentityExists {
			// Refused before anything was made: the account or the home
			// exists, possibly another site's. Only this site's records go;
			// a deletion keyed by that account's name is never asked for.
			return nil, errors.Join(ErrSiteAccountTaken, so.rollbackCreatedSiteMetadata(domain.ID, siteID))
		}
		if agentReply.ErrorCode == transport.SiteFolderExists {
			// D-053: the folder of an earlier site with this name is still
			// on the server; refused before anything was made, as above.
			// The earlier site's files never pass to the new site.
			return nil, errors.Join(&SiteFolderLeftError{Folder: agentReply.ErrorDetail},
				so.rollbackCreatedSiteMetadata(domain.ID, siteID))
		}
		if agentReply.ErrorCode == transport.SiteAccessLeft {
			// A file access unit or root of the account's name that the Agent
			// does not remove (an owner-changed unit, a root with something
			// attached): refused before anything was made, as above.
			return nil, errors.Join(&SiteFolderLeftError{Folder: agentReply.ErrorDetail, Access: true},
				so.rollbackCreatedSiteMetadata(domain.ID, siteID))
		}
		if agentReply.ErrorCode == transport.SiteAccountDatabaseRole || agentReply.ErrorCode == transport.SiteAccountDatabaseRolesUnread ||
			agentReply.ErrorCode == transport.SiteAccountNameKept {
			// R4a: refused before anything was made, as above; only this
			// site's records go.
			cause := &SiteAccountRoleError{Unread: agentReply.ErrorCode == transport.SiteAccountDatabaseRolesUnread,
				Kept: agentReply.ErrorCode == transport.SiteAccountNameKept, Detail: agentReply.ErrorDetail}
			return nil, errors.Join(cause, so.rollbackCreatedSiteMetadata(domain.ID, siteID))
		}
		var cause error = fmt.Errorf("site creation failed: %s", agentReply.ErrorMessage)
		if agentReply.ErrorCode == transport.HostingRootNotTraversable && agentReply.HostingRoot != nil {
			cause = &HostingRootNotTraversableError{Block: *agentReply.HostingRoot}
		}
		if agentReply.ErrorCode == transport.SiteConfigExists {
			// D-031: the file at the site's vhost path is not CelikPanel's
			// and was kept. The Agent already removed what it created for the
			// site; asking it to delete the site would remove that file too,
			// so only the records are removed, and only when the Agent's own
			// removal was complete.
			cause = &SiteConfigExistsError{Path: agentReply.ErrorDetail}
			if strings.Contains(agentReply.ErrorMessage, "automatic rollback is incomplete") {
				return nil, errors.Join(cause, fmt.Errorf(
					"rollback site metadata: retained domain %d and site %d because agent cleanup was not confirmed",
					domain.ID, siteID,
				))
			}
			return nil, errors.Join(cause, so.rollbackCreatedSiteMetadata(domain.ID, siteID))
		}
		if agentReply.ErrorCode == transport.SitePHPServiceFailed {
			// R3a: the site's own PHP service. The Agent took back what it
			// made; the deletion below confirms it, as for any failure.
			cause = NewSitePHPServiceFailedError(agentReply.ErrorDetail)
		}
		if agentReply.ErrorCode == transport.SiteHomeMarkRefused {
			// D-053: the file system of the sites refused the home's mark; the
			// Agent took the empty home back, the compensation below confirms.
			// An empty home the Agent could not take back has no mark, so no
			// take-back removes it: the records stay, the domain stays listed
			// and its deletion names the folder to the administrator.
			cause = ErrSiteHomeMarkRefused
			if strings.Contains(agentReply.ErrorMessage, "automatic rollback is incomplete") {
				return nil, errors.Join(cause, fmt.Errorf(
					"rollback site metadata: retained domain %d and site %d because the empty site folder was not removed",
					domain.ID, siteID,
				))
			}
		}
		if agentReply.ErrorCode == transport.WebServerRefusedConfig {
			cause = &WebServerRefusedConfigError{Detail: agentReply.ErrorDetail}
		}
		if agentReply.ErrorCode == transport.SiteReachRefused {
			cause = &SiteReachRefusedError{}
		}
		return nil, errors.Join(cause, so.rollbackCreatedSite(agentReq, domain.ID, siteID))
	}

	// The vhost's ledger row (D-031). The file's header is the authority; a
	// row that could not be written is re-created at the next render.
	if agentReply.SiteFile != nil {
		if err := RecordSiteFileResult(ctx, so.db, siteID, domain.ID, *agentReply.SiteFile, so.releaseLabel(), 0); err != nil {
			log.Printf("site %d: record the vhost in the managed site files ledger: %v", siteID, err)
		}
	}

	// 5. Update site record with PHP socket
	result, err := so.db.ExecContext(ctx, "UPDATE sites SET php_fpm_socket = ? WHERE id = ?", agentReply.PHPSocket, siteID)
	if err == nil {
		err = requireSingleSiteMutation(result, "record PHP-FPM socket")
	}
	if err != nil {
		cause := fmt.Errorf("failed to record PHP-FPM socket: %w", err)
		return nil, errors.Join(cause, so.rollbackCreatedSite(agentReq, domain.ID, siteID))
	}

	return &CreateSiteResponse{
		DomainID:     domain.ID,
		SiteID:       siteID,
		Domain:       req.Domain,
		TempDomain:   tempDomain,
		DocumentRoot: documentRoot,
		ProjectType:  req.ProjectType,
		FTPUser:      username,
		FTPPassword:  password,
		PHPVersion:   req.PHPVersion,
	}, nil
}

// rollbackCreatedSite tears down privileged state before removing its durable
// metadata. If the agent cannot confirm physical cleanup, the records stay in
// SQLite so an operator can see and retry the incomplete site instead of
// losing the only recovery identity for orphaned files, users and vhosts.
func (so *SiteOrchestrator) rollbackCreatedSite(
	created transport.CreateSiteRequest,
	domainID, siteID int,
) error {
	if err := so.rollbackCreatedAgentSite(created); err != nil {
		return errors.Join(
			err,
			fmt.Errorf(
				"rollback site metadata: retained domain %d and site %d because agent cleanup was not confirmed",
				domainID,
				siteID,
			),
		)
	}
	return so.rollbackCreatedSiteMetadata(domainID, siteID)
}

func (so *SiteOrchestrator) rollbackCreatedAgentSite(created transport.CreateSiteRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), siteAgentCompensationTimeout)
	defer cancel()

	req := deleteCreatedSiteRequest{
		ExpectedBuildCommit: created.ExpectedBuildCommit,
		SiteID:              created.SiteID,
		SubscriptionID:      created.SubscriptionID,
		DomainID:            created.DomainID,
		Domain:              created.Domain,
		Username:            created.Username,
		PHPVersion:          created.PHPVersion,
		SiteHome:            filepath.Dir(created.DocumentRoot),
		WebServer:           created.WebServer,
		// Never a compensation by name (D-053): a lost answer, a refusal
		// or a later failure takes back only what this request made.
		CreationID: created.CreationID,
	}
	if created.CreationID == "" {
		return errors.New("rollback agent site: the creation has no identity; nothing is taken back by name")
	}
	var reply deleteCreatedSiteResponse
	if err := so.agentClient.CallContext(ctx, "Agent.DeleteSite", &req, &reply); err != nil {
		return fmt.Errorf("rollback agent site: %w", err)
	}
	if !reply.Success {
		message := strings.TrimSpace(reply.Error)
		if message == "" {
			message = "agent did not confirm site deletion"
		}
		return fmt.Errorf("rollback agent site: %s", message)
	}
	return nil
}

func (so *SiteOrchestrator) rollbackCreatedSiteMetadata(domainID, siteID int) error {
	ctx, cancel := context.WithTimeout(context.Background(), siteDBCompensationTimeout)
	defer cancel()

	tx, err := so.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("rollback site metadata: begin transaction: %w", err)
	}
	fail := func(cause error) error {
		rollbackErr := tx.Rollback()
		if errors.Is(rollbackErr, sql.ErrTxDone) {
			rollbackErr = nil
		}
		if rollbackErr != nil {
			rollbackErr = fmt.Errorf("rollback metadata transaction: %w", rollbackErr)
		}
		return errors.Join(cause, rollbackErr)
	}

	if siteID > 0 {
		result, err := tx.ExecContext(ctx, "DELETE FROM sites WHERE id = ?", siteID)
		if err != nil {
			return fail(fmt.Errorf("rollback site metadata: delete site %d: %w", siteID, err))
		}
		if err := requireSingleSiteMutation(result, "rollback site metadata"); err != nil {
			return fail(err)
		}
	}

	result, err := tx.ExecContext(ctx, "DELETE FROM domains WHERE id = ?", domainID)
	if err != nil {
		return fail(fmt.Errorf("rollback site metadata: delete domain %d: %w", domainID, err))
	}
	if err := requireSingleSiteMutation(result, "rollback domain metadata"); err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("rollback site metadata: commit: %w", err)
	}
	return nil
}

func requireSingleSiteMutation(result sql.Result, operation string) error {
	if result == nil {
		return fmt.Errorf("%s: database returned no result", operation)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: read affected rows: %w", operation, err)
	}
	if rows != 1 {
		return fmt.Errorf("%s: affected %d rows, want exactly 1", operation, rows)
	}
	return nil
}

func (so *SiteOrchestrator) createSiteRecord(ctx context.Context, site *core.Site) (int, error) {
	if site.ProjectType == "" {
		site.ProjectType = "php"
	}
	// The site records the web server that writes it (D-055): the one the
	// web-server seat resolves to (core.WebServerForSeat), which the Agent's
	// site writer serves. A value CelikPanel does not write sites for is
	// refused before anything is recorded.
	webServer := site.WebServer
	if webServer == "" {
		webServer = core.WebServerForSeat(nil)
	}
	if !core.WritesSitesFor(webServer) {
		return 0, fmt.Errorf("create site record: CelikPanel does not write sites for web server %q", webServer)
	}
	// The creation's request to the Agent carries the recorded one (A1a).
	site.WebServer = webServer
	// A forwarding site's target and kind are the columns the hosting page
	// writes (NULL for every other type, as before).
	var forwardTo, forwardCode any
	if site.ProjectType == "forwarding" {
		forwardTo, forwardCode = site.ForwardTo, site.ForwardCode
	}
	query := `
		INSERT INTO sites (domain_id, document_root, web_server, project_type, php_version, php_fpm_socket, ssl_enabled, status, forward_to, forward_code)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := so.db.ExecContext(ctx, query,
		site.DomainID, site.DocumentRoot, webServer, site.ProjectType, site.PHPVersion, site.PHPFPMSocket, site.SSLEnabled, site.Status,
		forwardTo, forwardCode)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	return int(id), err
}

// ErrSiteAccountTaken: the Agent refused a new site because its system
// account already exists (transport.SiteIdentityExists).
var ErrSiteAccountTaken = errors.New("the site's system account already exists")

// SiteFolderLeftError (D-053): the Agent refused a new site because the
// folder its name gives (<sites>/<domain>) is still on the server, left by an
// earlier site with the same name (transport.SiteFolderExists). Folder is
// that path, for the administrator only.
// SiteFolderLeftError: aynı adlı önceki bir sitenin klasörü hâlâ sunucuda.
type SiteFolderLeftError struct {
	Folder string
	// Access: what is in the way is a file access unit or root of the site's
	// account name (transport.SiteAccessLeft; reviews A-M2 c, B-M5).
	Access bool
}

func (e *SiteFolderLeftError) Error() string {
	if e.Access {
		return "a file access unit or folder of an earlier site with this name is still on the server"
	}
	return "the folder of an earlier site with this name is still on the server"
}

// ErrSiteHomeMarkRefused (D-053): the file system of the sites refused the
// root-only mark on a new site's home (transport.SiteHomeMarkRefused); the
// site was not created. The administrator reads the Panel's log.
var ErrSiteHomeMarkRefused = errors.New("the sites' file system refused CelikPanel's mark on the new site's folder (extended attributes in the trusted namespace); the site was not created")

// SiteAccountRoleError (R4a, PostgreSQL peer names): the Agent refused a new
// site because a PostgreSQL role of this server has the name its system
// account would get (Unread false), or because the roles could not be read
// to check it (Unread true; it can be tried again). Detail names the
// cluster(s) and, when unread, why - for the administrator only. Kept (second
// review B1): the account would be a role name CelikPanel itself makes in
// PostgreSQL (transport.SiteAccountNameKept).
type SiteAccountRoleError struct {
	Unread bool
	Kept   bool
	Detail string
}

func (e *SiteAccountRoleError) Error() string {
	if e.Kept {
		return "the site's system account name is kept for CelikPanel's own PostgreSQL account"
	}
	if e.Unread {
		return "the PostgreSQL roles could not be read to check the site's system account name: " + e.Detail
	}
	return "a PostgreSQL role has the site's system account name: " + e.Detail
}

func (so *SiteOrchestrator) generateUsername(domain string) string {
	return SiteUsername(domain)
}

// SiteUsername derives the deterministic system username for a domain
// (example.com -> example_com). Exported because deletion recomputes it —
// the sites table stores no username column.
// SiteUsername, bir domain'in belirlenimci sistem kullanıcı adını türetir
// (example.com -> example_com). Dışa açık; çünkü silme yeniden hesaplar —
// sites tablosunda kullanıcı adı sütunu yoktur.
func SiteUsername(domain string) string {
	username := strings.ReplaceAll(domain, ".", "_")
	username = strings.ReplaceAll(username, "-", "_")
	if len(username) > 32 {
		username = username[:32]
	}
	return username
}

func (so *SiteOrchestrator) generatePassword() string {
	// Credentials must come from a CSPRNG; passwordpolicy.Generate draws with
	// crypto/rand and meets the owner's password rule with -_. as its only
	// specials, which no shell or config file reads specially.
	// Kimlik bilgileri CSPRNG'den gelmelidir; passwordpolicy.Generate
	// crypto/rand ile cizer ve sahibin kuralina uyar.
	password, err := passwordpolicy.Generate(20)
	if err != nil {
		// crypto/rand failing means the OS entropy source is broken;
		// weak credentials are worse than stopping.
		// crypto/rand'ın çalışmaması, işletim sistemi entropi
		// kaynağının bozulması demektir; zayıf kimlik bilgisi
		// üretmek durmaktan daha kötüdür.
		panic(fmt.Sprintf("crypto/rand unavailable: %v", err))
	}
	return password
}
