package main

import (
	"encoding/json"
	"net/http"

	"github.com/alicelik/celikpanel/internal/backupspec"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A database load the site's memory limit stopped (17 December 2026).
//
// The Agent says so (DBToolsImportResponse.Cause, RestoreResponse.Cause) only
// for a MariaDB load whose client was killed while the site's own memory
// limit was reached (cmd/agent/database_client_memory.go); a PostgreSQL load
// runs in the Agent's own process and never carries it. The sentence is
// used only where the database was put back from the safety copy taken just
// before (an import: load_failed and rolled back; a restore: load_reverted);
// when putting it back did not finish either, that code's own sentence about
// the kept safety copy stands. An answer without the cause (an older Agent,
// or a kill not proved to be the site's limit) keeps the earlier words.
//
// Who acts: the site's memory limit is set by the administrator (and, within
// the administrator's ceiling, by a reseller in a plan); a customer is told
// to ask the provider. The administrator's sentence is the reason "admin".
//
// Sitenin bellek sınırının durdurduğu veritabanı yüklemesi: düz cümle;
// müşteri sağlayıcısına sorar, yönetici sınırı yükseltir.

const (
	errCodeDBImportSiteMemory = "DB_IMPORT_SITE_MEMORY"
	errCodeRestoreSiteMemory  = "BACKUP_RESTORE_SITE_MEMORY"
)

const (
	dbImportSiteMemoryMessage = "The file was not loaded: loading it was stopped because the site reached its memory limit " +
		"(a very large statement in the file is the usual reason; the site's own programs share that limit). " +
		"The database was put back from the safety copy taken just before, so it is as it was. " +
		"Who acts: your provider, who sets this site's limits. Next: ask them to raise the site's memory limit, " +
		"or split the file into smaller statements; then start the import again (the file is loaded from the beginning)."
	dbImportSiteMemoryAdminMessage = "The file was not loaded: loading it was stopped because the site reached its memory limit " +
		"(a very large statement in the file is the usual reason; the site's own programs share that limit). " +
		"The database was put back from the safety copy taken just before, so it is as it was. " +
		"Who acts: you, the administrator. Next: raise the memory limit on the site's page or in its plan, " +
		"or split the file into smaller statements; then start the import again (the file is loaded from the beginning)."
	restoreSiteMemoryMessage = "The backup was not restored: loading its database was stopped because the site reached its memory limit " +
		"(the site's own programs share that limit). The safety copy taken just before the restore was loaded back into the database. " +
		"Who acts: your provider, who sets this site's limits. Next: ask them to raise the site's memory limit, then restore this backup again."
	restoreSiteMemoryAdminMessage = "The backup was not restored: loading its database was stopped because the site reached its memory limit " +
		"(the site's own programs share that limit). The safety copy taken just before the restore was loaded back into the database. " +
		"Who acts: you, the administrator. Next: raise the memory limit on the site's page or in its plan, then restore this backup again."
)

// writeDatabaseImportSiteMemory answers an import the site's memory limit
// stopped; false (nothing written) for any other answer.
func writeDatabaseImportSiteMemory(w http.ResponseWriter, r *http.Request, resp transport.DBToolsImportResponse) bool {
	if resp.Cause != transport.DBImportCauseSiteMemory || resp.Code != transport.DBImportCodeLoadFailed || !resp.RolledBack {
		return false
	}
	writeDatabaseLoadSiteMemory(w, r, errCodeDBImportSiteMemory, dbImportSiteMemoryMessage, dbImportSiteMemoryAdminMessage, resp.Error)
	return true
}

// writeRestoreSiteMemory answers a restore the site's memory limit stopped;
// false (nothing written) for any other answer.
func writeRestoreSiteMemory(w http.ResponseWriter, r *http.Request, resp backupspec.RestoreResponse) bool {
	if resp.Cause != backupspec.RestoreCauseSiteMemory || resp.Code != backupspec.RestoreCodeLoadReverted {
		return false
	}
	writeDatabaseLoadSiteMemory(w, r, errCodeRestoreSiteMemory, restoreSiteMemoryMessage, restoreSiteMemoryAdminMessage, resp.Detail)
	return true
}

// writeDatabaseLoadSiteMemory writes the answer: the customer's sentence, or
// the administrator's (reason "admin") with the Agent's own line as detail.
func writeDatabaseLoadSiteMemory(w http.ResponseWriter, r *http.Request, code, message, adminMessage, agentLine string) {
	body := apiErrorBody{Error: message, Code: code}
	if callerIsAdministrator(r) {
		body.Error, body.Reason = adminMessage, "admin"
		if agentLine != "" {
			body.Details = []string{boundedAgentDiagnostic(agentLine)}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(body)
}
