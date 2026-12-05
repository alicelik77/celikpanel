package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/passwordpolicy"
	"github.com/alicelik/celikpanel/internal/repositories"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R-057. The panel used to tell the operator to "give this server a root
// password, then have an administrator register the server again with that
// password" - an instruction with nowhere to follow it, because the server
// list is filled by autodiscovery and there is no register-a-server screen.
//
// These handlers are the answer: the panel opens an account of its own on the
// engine, keeps the password sealed, and lets an administrator see it, change
// it, or take the account away. The operator's own root is not read, not
// written, and not depended on. docs/DATABASE-ADMIN-ACCOUNT.md records why
// that boundary is where it is.
//
// R-057. Panel eskiden operatore, takip edecek yeri olmayan bir talimat
// veriyordu. Bu isleyiciler yanittir: panel motorda kendi hesabini acar,
// parolayi muhurlu tutar ve bir yoneticinin onu gormesine, degistirmesine ya
// da kaldirmasina izin verir. Operatorun kendi kok hesabi okunmaz, yazilmaz.

// databaseAdminAccountAlphabet has no characters a person can mistake for
// another when they read the password off a screen and type it somewhere else,
// which an administrator is explicitly allowed to do here.
// databaseAdminAccountAlphabet, ekrandan okunup baska bir yere yazilirken
// birbirine karistirilabilecek karakterleri icermez.
// It carries -_. so the password meets the owner's rule (6 Nov 2026); none
// of them is mistaken for another character either.
const databaseAdminAccountAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789" + passwordpolicy.GeneratedSpecials

// databaseAdminAccountPasswordLength gives about 232 bits over the alphabet
// above. This credential is never typed by a person under time pressure and
// never transmitted anywhere but a unix socket, so there is no reason for it
// to be short.
// databaseAdminAccountPasswordLength, yukaridaki alfabede yaklasik 232 bit
// verir.
const databaseAdminAccountPasswordLength = 40

// generateDatabaseAdminPassword draws from crypto/rand and refuses to return a
// password it could not draw completely. A short read here would be a weak
// credential that nothing downstream could tell from a strong one.
// generateDatabaseAdminPassword, crypto/rand'dan cizer ve tam cizemedigi bir
// parolayi dondurmeyi reddeder.
func generateDatabaseAdminPassword() (string, error) {
	password, err := passwordpolicy.GenerateFrom(databaseAdminAccountAlphabet, databaseAdminAccountPasswordLength)
	if err != nil {
		return "", fmt.Errorf("generate database admin password: %w", err)
	}
	return password, nil
}

// newSealedDatabaseAdminPassword draws a password and seals it, and refuses to
// hand back either half unless it has both. A panel with no key would
// otherwise generate a credential, set it on a host, and then have no way to
// use it - which is worse than not having the account at all, because the
// account would exist.
//
// newSealedDatabaseAdminPassword, bir parola cizer ve muhurler; ikisine
// birden sahip olmadikca hicbir yarisini vermez. Anahtari olmayan bir panel,
// aksi halde bir kimlik bilgisi uretip makineye yazar ve sonra kullanamaz.
func (p *Panel) newSealedDatabaseAdminPassword() (string, string, error) {
	if p.secrets == nil {
		return "", "", fmt.Errorf(
			"CelikPanel has no key to seal a database credential with, so it will not set one")
	}
	plain, err := generateDatabaseAdminPassword()
	if err != nil {
		return "", "", err
	}
	sealed, err := p.secrets.Encrypt(plain)
	if err != nil {
		return "", "", err
	}
	return plain, sealed, nil
}

// databaseEngineIsOnThisMachine. The agent's privileged door - the unix socket
// on MariaDB, peer authentication on PostgreSQL - exists only on the machine
// the agent runs on. A remote engine is somebody else's machine and the panel
// must not pretend it can open an account there; an administrator supplies a
// credential for those instead.
//
// databaseEngineIsOnThisMachine. Agent'in ayricalikli kapisi yalnizca agent'in
// calistigi makinede vardir. Uzak bir motor baskasinin makinesidir.
func databaseEngineIsOnThisMachine(host string) bool {
	switch strings.ToLower(strings.TrimSpace(host)) {
	case "", "localhost", "127.0.0.1", "::1", "[::1]":
		return true
	default:
		return false
	}
}

// databaseRecordIsOurLocalEngine: a server record CelikPanel may reach through
// the Agent's own door on this machine (alpha.133 round 5). The door reaches
// the machine's own engine only - MariaDB over its socket whatever the record
// says, PostgreSQL the cluster on the record's port - so a record qualifies
// only when it is on this machine, is CelikPanel's own (its account is
// CelikPanel's, or it holds no credential at all: a record an administrator
// registered with a credential of their own is theirs), and, for MariaDB,
// names the socket engine's port (none, or the port autodiscovery records).
// Every other record is reached with its own credential.
//
// Agent'ın kapısından yalnız bu makinedeki, CelikPanel'in kendi kaydı olan ve
// MariaDB için soketteki motorun portunu gösteren kayıt geçer.
func databaseRecordIsOurLocalEngine(server *core.DatabaseServer) bool {
	if server == nil || !databaseEngineIsOnThisMachine(server.Host) {
		return false
	}
	name := strings.TrimSpace(server.AdminUsername)
	ours := name == transport.DatabaseAdminAccountName || (name == "" && strings.TrimSpace(server.AdminPasswordEncrypted) == "")
	if !ours {
		return false
	}
	if dbDriverTypeFor(server) == "mariadb" {
		return server.Port == 0 || server.Port == mariaDBSocketEnginePort
	}
	return true
}

// mariaDBSocketEnginePort is the port autodiscovery records for the
// machine's own MariaDB (database_server_types.default_port).
const mariaDBSocketEnginePort = 3306

// loadDatabaseServerForAdminAccount does the checks every one of these
// handlers needs, in the order that makes a refusal say the right thing.
// loadDatabaseServerForAdminAccount, bu isleyicilerin her birinin ihtiyac
// duydugu denetimleri yapar.
func (p *Panel) loadDatabaseServerForAdminAccount(
	w http.ResponseWriter, r *http.Request,
) (*core.DatabaseServer, bool) {
	if c := currentCaller(r); c == nil || c.Role != roleAdmin {
		writeClientError(w, http.StatusForbidden, "administrator access required")
		return nil, false
	}
	serverID, err := getServerIDFromPath(r.URL.Path)
	if err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid server ID")
		return nil, false
	}
	ctx := r.Context()
	if err := p.canAccessDBServer(ctx, currentCaller(r), serverID); err != nil {
		writeClientError(w, http.StatusNotFound, "invalid request")
		return nil, false
	}
	serverRepo := repositories.NewPostgresDatabaseServerRepository(p.db.GetDB())
	server, err := serverRepo.GetByID(ctx, serverID)
	if err != nil {
		writeClientError(w, http.StatusNotFound, "invalid request")
		return nil, false
	}
	return server, true
}

// handleProvisionDatabaseAdminAccount opens the panel's account on the engine,
// or gives it a new password if it is already there. Those are the same call
// on purpose: a panel that had to know which one it was doing would have to
// hold a belief about the engine that could be wrong, and being wrong would
// mean either refusing to repair a broken account or refusing to create a
// missing one.
//
// handleProvisionDatabaseAdminAccount, panelin hesabini motorda acar ya da
// zaten oradaysa ona yeni bir parola verir.
func (p *Panel) handleProvisionDatabaseAdminAccount(w http.ResponseWriter, r *http.Request) {
	server, ok := p.loadDatabaseServerForAdminAccount(w, r)
	if !ok {
		return
	}
	// One change of this account at a time per server (D-029). Each call sets
	// a new password on the engine and then records it; two calls that
	// interleave could leave the engine on one password and the Panel holding
	// the other. The row is read again under the lock so the record this call
	// writes is built from the state the previous call left.
	// Sunucu başına bu hesabın tek değişikliği (D-029). İç içe geçen iki çağrı
	// motoru bir parolada, Panel'i ötekinde bırakabilirdi.
	// alpha.133 round 5: the account is one per engine on this machine, so
	// the lock is too (databaseAdminAccountLockKey).
	unlock := databaseAdminAccountLocks.lock(databaseAdminAccountLockKey(server))
	defer unlock()
	server, err := repositories.NewPostgresDatabaseServerRepository(p.db.GetDB()).GetByID(r.Context(), server.ID)
	if err != nil {
		writeClientError(w, http.StatusNotFound, "invalid request")
		return
	}
	if !databaseEngineIsOnThisMachine(server.Host) {
		writeClientError(w, http.StatusConflict,
			"CelikPanel can only open an account for itself on a database engine "+
				"running on this machine. This server is recorded at another "+
				"address, so give CelikPanel a username and password for it instead.")
		return
	}

	// Sealed before the host is touched, so a panel that cannot keep the
	// credential never sets one on the engine. The reverse order would leave
	// an account on the host whose password nothing holds.
	// Makineye dokunmadan once muhurlenir; boylece kimlik bilgisini
	// saklayamayan bir panel motorda hicbir zaman parola belirlemez.
	password, sealed, err := p.newSealedDatabaseAdminPassword()
	if err != nil {
		writeServerError(w, err)
		return
	}

	var resp transport.ProvisionDatabaseAdminAccountResponse
	if err := p.callAgentContext(r.Context(), "Agent.ProvisionDatabaseAdminAccount",
		&transport.ProvisionDatabaseAdminAccountRequest{
			Engine:   server.TypeName,
			Password: password,
			Port:     databaseAdminAccountPort(server),
		}, &resp); err != nil {
		p.audit(r, "database.admin_account.provision.failed:"+server.TypeName,
			"database_server", server.ID)
		writeServerError(w, err)
		return
	}
	if !resp.Provisioned {
		p.audit(r, "database.admin_account.provision.failed:"+server.TypeName,
			"database_server", server.ID)
		// Second review B1: a site's system account has the account's name;
		// the administrator reads which site and what to do (pg_peer_names.go).
		if resp.NameIsSystemAccount {
			p.writeDatabaseAdminAccountNameTaken(w, r)
			return
		}
		writeClientError(w, http.StatusConflict, resp.Error)
		return
	}

	// The engine now has the account. If this write fails the panel holds a
	// credential it did not record, and the repair is to provision again -
	// which is exactly what this endpoint does, and why it is create-or-rotate.
	// Motorda hesap artik var. Bu yazma basarisiz olursa onarim, yeniden
	// olusturmaktir.
	server.AdminUsername = resp.Username
	server.AdminPasswordEncrypted = sealed
	p.recordEngineVersion(server)
	serverRepo := repositories.NewPostgresDatabaseServerRepository(p.db.GetDB())
	if err := serverRepo.Update(r.Context(), server); err != nil {
		writeServerError(w, err)
		return
	}
	if err := p.shareDatabaseAdminAccount(r.Context(), server); err != nil {
		writeServerError(w, err)
		return
	}

	p.audit(r, "database.admin_account.provision:"+server.TypeName,
		"database_server", server.ID)

	w.Header().Set("Content-Type", "application/json")
	// The password is not in this response. An administrator who wants to see
	// it asks for it, and asking leaves a record.
	// Parola bu yanitta degil. Gormek isteyen yonetici onu ister ve istemek
	// kayit birakir.
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":   "provisioned",
		"username": resp.Username,
	})
}

// handleRevealDatabaseAdminAccountPassword gives an administrator the password
// the panel holds. The panel generated it, but it is not the panel's secret to
// keep from the person who owns the machine - and a credential that can be
// read without a trace is one nobody can account for, so reading it is audited
// exactly like changing it.
//
// handleRevealDatabaseAdminAccountPassword, yoneticiye panelin tuttugu
// parolayi verir. Okumak, degistirmek gibi denetim kaydina yazilir.
func (p *Panel) handleRevealDatabaseAdminAccountPassword(w http.ResponseWriter, r *http.Request) {
	server, ok := p.loadDatabaseServerForAdminAccount(w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(server.AdminUsername) == "" {
		writeClientError(w, http.StatusNotFound,
			"CelikPanel has not opened an account of its own on this database server.")
		return
	}
	if p.secrets == nil {
		writeServerError(w, fmt.Errorf("CelikPanel has no key to open this credential with"))
		return
	}
	password, err := p.secrets.Decrypt(server.AdminPasswordEncrypted)
	if err != nil {
		writeServerError(w, err)
		return
	}

	p.audit(r, "database.admin_account.reveal:"+server.TypeName,
		"database_server", server.ID)

	w.Header().Set("Content-Type", "application/json")
	// A credential must not sit in a shared cache on its way to one screen.
	// Kimlik bilgisi, tek bir ekrana giderken paylasilan bir onbellekte durmaz.
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"username": server.AdminUsername,
		"password": password,
	})
}

// handleRemoveDatabaseAdminAccount takes the panel's account off the engine.
// The forgetting happens whether or not the engine could be reached, because
// the alternative is a panel that keeps a credential for an account it has
// been told to give up.
//
// handleRemoveDatabaseAdminAccount, panelin hesabini motordan kaldirir.
func (p *Panel) handleRemoveDatabaseAdminAccount(w http.ResponseWriter, r *http.Request) {
	// alpha.127: the progress window follows these steps (operation_steps.go).
	reportOperationPlan(r.Context(), "check", "remove", "records")
	reportOperationStep(r.Context(), "check")
	server, ok := p.loadDatabaseServerForAdminAccount(w, r)
	if !ok {
		return
	}
	// Never interleaved with opening or re-keying the same account (D-029).
	// Aynı hesabın açılması ya da yeniden anahtarlanmasıyla iç içe geçmez.
	unlock := databaseAdminAccountLocks.lock(databaseAdminAccountLockKey(server))
	defer unlock()
	server, err := repositories.NewPostgresDatabaseServerRepository(p.db.GetDB()).GetByID(r.Context(), server.ID)
	if err != nil {
		writeClientError(w, http.StatusNotFound, "invalid request")
		return
	}
	if strings.TrimSpace(server.AdminUsername) == "" {
		writeClientError(w, http.StatusNotFound,
			"CelikPanel has not opened an account of its own on this database server.")
		return
	}

	var resp transport.RemoveDatabaseAdminAccountResponse
	reportOperationStep(r.Context(), "remove")
	if err := p.callAgentContext(r.Context(), "Agent.RemoveDatabaseAdminAccount",
		&transport.RemoveDatabaseAdminAccountRequest{Engine: server.TypeName, Port: databaseAdminAccountPort(server)},
		&resp); err != nil {
		writeServerError(w, err)
		return
	}
	if !resp.Removed {
		writeClientError(w, http.StatusConflict, resp.Error)
		return
	}

	server.AdminUsername = ""
	server.AdminPasswordEncrypted = ""
	serverRepo := repositories.NewPostgresDatabaseServerRepository(p.db.GetDB())
	reportOperationStep(r.Context(), "records")
	if err := serverRepo.Update(r.Context(), server); err != nil {
		writeServerError(w, err)
		return
	}
	if err := p.shareDatabaseAdminAccount(r.Context(), server); err != nil {
		writeServerError(w, err)
		return
	}

	p.audit(r, "database.admin_account.remove:"+server.TypeName,
		"database_server", server.ID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "removed"})
}

// recordEngineVersion asks the engine what it is, now that the panel has an
// account on it that works.
//
// The version on a registered server came from the service scan, which reports
// "unknown" for an engine it can see running - so the databases screen said
// "unknown" beside a MariaDB the panel had installed itself and was connected
// to. The panel could always have asked; until R-057 it had no credential to
// ask with.
//
// Deliberately best-effort, and deliberately not allowed to fail the thing it
// decorates: an account was just opened on a host, and refusing to record that
// because a version string could not be read would trade the important half
// for the cosmetic one. A version that cannot be read stays as it was.
//
// recordEngineVersion, panelin artik calisan bir hesabi oldugu icin motora ne
// oldugunu sorar. Bilerek en-iyi-caba ve bilerek susledigi seyi dusurmesine
// izin verilmez.
func (p *Panel) recordEngineVersion(server *core.DatabaseServer) {
	// The running engine is asked whenever the Panel can ask it, whatever the
	// service scan had recorded (11 Oct 2026): one method on every platform.
	// The scan's value came from a program on disk, and on two platforms it
	// was not the server's version (Ubuntu 24.04: the client's "15.1"; Arch:
	// the column name "VERSION()"). A version that cannot be read stays as it
	// was.
	// Panel sorabildigi her durumda calisan motora sorar; her platformda tek
	// yontem. Okunamayan surum oldugu gibi kalir.
	driver, err := p.dbDriverFor(server)
	if err != nil {
		return
	}
	version, err := driver.ServerVersion()
	if err != nil {
		return
	}
	if version = strings.TrimSpace(version); version != "" {
		server.Version = version
	}
}

// provisionDatabaseAdminAccountsFor opens the panel's account on engines
// autodiscovery has just registered. It is deliberately the same work as the
// handler above, done without a request behind it, so an engine the panel
// claimed and an engine an administrator asked about end up in exactly the
// same state.
//
// It skips a server that already has an account, a server on another
// machine and a retired one. A server it cannot do does not stop the others
// (alpha.127: a PostgreSQL record of a removed version's cluster kept every
// later record of the running cluster without an account); the first failure
// is returned, so the caller's log line names something true.
//
// provisionDatabaseAdminAccountsFor, autodiscovery'nin az once kaydettigi
// motorlarda panelin hesabini acar. Yukaridaki isleyiciyle ayni istir.
func (p *Panel) provisionDatabaseAdminAccountsFor(
	ctx context.Context, subscriptionID int, engines []string,
) error {
	serverRepo := repositories.NewPostgresDatabaseServerRepository(p.db.GetDB())
	var first error
	for _, engine := range engines {
		servers, err := serverRepo.ListByType(ctx, subscriptionID, engine)
		if err != nil {
			return fmt.Errorf("find the %s server that was just registered: %w", engine, err)
		}
		for _, server := range servers {
			if !databaseEngineIsOnThisMachine(server.Host) || server.Status == "retired" {
				continue
			}
			if strings.TrimSpace(server.AdminUsername) != "" {
				continue
			}
			unlock := databaseAdminAccountLocks.lock(databaseAdminAccountLockKey(server))
			err := p.provisionOneDatabaseAdminAccount(ctx, engine, server)
			unlock()
			if err == nil {
				continue
			}
			var stop provisionStop
			if errors.As(err, &stop) {
				return stop.err
			}
			if first == nil {
				first = err
			}
		}
	}
	return first
}

// provisionStop: a failure that ends provisionDatabaseAdminAccountsFor.
type provisionStop struct{ err error }

func (s provisionStop) Error() string { return s.err.Error() }

// provisionOneDatabaseAdminAccount opens (or re-keys) the account on one
// record's engine and records it on every record of that engine. The caller
// holds the engine's lock; the record is read again under it, so a record
// another call has just given the account is left as it is.
func (p *Panel) provisionOneDatabaseAdminAccount(ctx context.Context, engine string, listed *core.DatabaseServer) error {
	serverRepo := repositories.NewPostgresDatabaseServerRepository(p.db.GetDB())
	server, err := serverRepo.GetByID(ctx, listed.ID)
	if err != nil {
		return provisionStop{err}
	}
	if strings.TrimSpace(server.AdminUsername) != "" {
		return nil
	}
	password, sealed, err := p.newSealedDatabaseAdminPassword()
	if err != nil {
		return provisionStop{err}
	}
	var resp transport.ProvisionDatabaseAdminAccountResponse
	if err := p.callAgentContext(ctx, "Agent.ProvisionDatabaseAdminAccount",
		&transport.ProvisionDatabaseAdminAccountRequest{
			Engine: engine, Password: password, Port: databaseAdminAccountPort(server),
		}, &resp); err != nil {
		if agentUnreachableAlone(err) {
			return provisionStop{err}
		}
		return err
	}
	if !resp.Provisioned {
		// Second review B1: the reason goes to the log line of the caller;
		// the administrator reads it on this engine's card (the listing's
		// admin_account_name_taken), and nothing asks again by itself:
		// autodiscovery opens an account only on a record it has just made.
		if resp.NameIsSystemAccount {
			_, message, _ := p.databaseAdminAccountNameTakenText(ctx)
			return fmt.Errorf("%s", message)
		}
		return fmt.Errorf("%s", resp.Error)
	}
	server.AdminUsername = resp.Username
	server.AdminPasswordEncrypted = sealed
	p.recordEngineVersion(server)
	if err := serverRepo.Update(ctx, server); err != nil {
		return provisionStop{err}
	}
	if err := p.shareDatabaseAdminAccount(ctx, server); err != nil {
		return provisionStop{err}
	}
	return nil
}

// alpha.133 round 5. CelikPanel's account on an engine of this machine is
// one account, but every subscription has its own server record holding a
// copy of its credential. Opening the account, or giving it a new password,
// used to write only the record it was done through, so every other record
// kept a password the engine no longer accepted: a customer's database could
// then not be deleted (409 DATABASE_ENGINE_CREDENTIAL_REFUSED in the lab),
// and the connection limits of their users were not written. Now the same
// credential is written to every record of that engine on this machine
// (MariaDB: all; PostgreSQL: the same port, one cluster), and removing the
// account clears it from all of them. A record that holds a credential an
// administrator gave (another account name, or a password without a name,
// as before R-057) is left as it is.
//
// Panelin bu makinedeki bir motorda tek hesabı vardır; aynı kimlik bilgisi o
// motorun bütün kayıtlarına yazılır, kaldırılınca hepsinden silinir.
// Yöneticinin verdiği kimlik bilgisi değiştirilmez.

// databaseAdminAccountLockKey is the lock of the account a record's
// credential belongs to: one per engine on this machine (negative keys, so
// they never meet a record id), the record itself elsewhere.
func databaseAdminAccountLockKey(server *core.DatabaseServer) int {
	if server == nil || !databaseEngineIsOnThisMachine(server.Host) {
		if server == nil {
			return 0
		}
		return server.ID
	}
	if dbDriverTypeFor(server) == "postgresql" {
		return -100000 - server.Port
	}
	return -1
}

// shareDatabaseAdminAccount writes server's account (or its absence) to the
// other records of the same engine on this machine.
func (p *Panel) shareDatabaseAdminAccount(ctx context.Context, server *core.DatabaseServer) error {
	if server == nil || !databaseEngineIsOnThisMachine(server.Host) {
		return nil
	}
	port := 0
	if dbDriverTypeFor(server) == "postgresql" {
		port = server.Port
	}
	var username, sealed any
	if name := strings.TrimSpace(server.AdminUsername); name != "" {
		username, sealed = name, server.AdminPasswordEncrypted
	}
	_, err := p.db.GetDB().ExecContext(ctx, `
		UPDATE database_servers
		SET admin_username = ?1, root_password_encrypted = ?2, updated_at = datetime('now')
		WHERE id <> ?3 AND type_id = ?4
		  AND COALESCE(status, 'active') <> 'retired'
		  AND LOWER(TRIM(COALESCE(host, ''))) IN ('', 'localhost', '127.0.0.1', '::1', '[::1]')
		  AND (?5 = 0 OR port = ?5)
		  AND (COALESCE(admin_username, '') = ?6
		       OR (COALESCE(admin_username, '') = '' AND COALESCE(root_password_encrypted, '') = ''))`,
		username, sealed, server.ID, server.TypeID, port, transport.DatabaseAdminAccountName)
	if err != nil {
		return fmt.Errorf("record CelikPanel's account on the other records of this %s: %w", server.TypeName, err)
	}
	return nil
}

// databaseAdminAccountPort is the cluster a PostgreSQL record is (alpha.108:
// majors side by side, each on its own port); 0 for MariaDB.
func databaseAdminAccountPort(server *core.DatabaseServer) int {
	if server == nil || server.TypeName != "postgresql" {
		return 0
	}
	return server.Port
}
