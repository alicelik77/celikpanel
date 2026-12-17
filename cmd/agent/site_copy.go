package main

import (
	"os"
	"path/filepath"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// SiteCopyV1 copies one site's web folder, and optionally one MariaDB
// database, into another site (alpha.128, PLESK-GAP G8). It uses the backup
// engine's own safe parts: the source folder is archived without following a
// link, the copy is unpacked into a stage beside the target owned by the
// target's account, and published with one rename (the previous folder kept
// until the rename succeeded). The source is only read. A target with content
// is refused unless the Panel says it made the target's backup first
// (Overwrite). The target is checked again right before publishing.
//
// Bir sitenin web klasörünü ve isteğe bağlı bir MariaDB veritabanını başka bir
// siteye kopyalar; kaynak yalnız okunur.
func (a *Agent) SiteCopyV1(req *transport.SiteCopyRequest, resp *transport.SiteCopyResponse) error {
	if req == nil {
		resp.Error = "a request is required"
		return nil
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "copying a website"); err != nil {
		resp.Error = err.Error()
		return nil
	}
	resp.CompensationSafe = true
	if !validWordPressOperationID(req.OperationID) {
		resp.Error = "an operation identity is required"
		return nil
	}
	// D-053: both sites are proved before anything is read or staged.
	release, err := proveSiteSteps(siteStepSite{req.Source.Domain, req.Source.DomainID}, siteStepSite{req.Target.Domain, req.Target.DomainID})
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	defer release()
	sourceRoot, err := validWordPressSite(req.Source)
	if err != nil {
		resp.Error = "source: " + err.Error()
		return nil
	}
	targetRoot, err := validWordPressSite(req.Target)
	if err != nil {
		resp.Error = "target: " + err.Error()
		return nil
	}
	if req.Source.DomainID == req.Target.DomainID || req.Source.SiteID == req.Target.SiteID {
		resp.Error = "a site is copied to another site"
		return nil
	}
	withDatabase := req.SourceDatabase != "" || req.TargetDatabase != ""
	if withDatabase {
		for _, name := range []string{req.SourceDatabase, req.TargetDatabase} {
			if err := services.ValidateSQLIdentifier(name); err != nil {
				resp.Error = "invalid database identity"
				return nil
			}
		}
		if req.SourceDatabase == req.TargetDatabase {
			resp.Error = "the copy's database must be a new one"
			return nil
		}
	}
	first, second := siteMutationMutex(req.Source.SiteID), siteMutationMutex(req.Target.SiteID)
	first.Lock()
	defer first.Unlock()
	if second != first {
		second.Lock()
		defer second.Unlock()
	}
	// F3: the target's public folder is exchanged; a login bound to it is
	// bound again.
	defer ftpLoginRefreshAfterExchange(req.Target.Domain)
	empty := func() bool {
		_, err := inspectInstallableDocumentRoot(targetRoot, req.Target.Domain)
		return err == nil
	}
	if !req.Overwrite && !empty() {
		resp.Code = transport.SiteCopyTargetNotEmpty
		resp.Error = "the target site's web folder already has content; nothing was changed"
		return nil
	}

	if err := secureMkdirAll(backupBaseDir, 0o700); err != nil {
		resp.Error = "prepare the copy folder: " + err.Error()
		return nil
	}
	work, err := os.MkdirTemp(backupBaseDir, ".site-copy-")
	if err != nil {
		resp.Error = "prepare the copy folder: " + err.Error()
		return nil
	}
	defer os.RemoveAll(work)
	if err := os.Chmod(work, 0o700); err != nil {
		resp.Error = err.Error()
		return nil
	}
	archive := filepath.Join(work, "files.tar.gz")
	if err := safeCreateFilesArchive(sourceRoot, archive); err != nil {
		resp.Error = "read the source files: " + boundedText(err.Error(), 300)
		return nil
	}
	staged, err := prepareFilesRestoreEdited(archive, targetRoot, nil)
	if err != nil {
		resp.Error = "prepare the copied files: " + boundedText(err.Error(), 300)
		return nil
	}
	defer staged.Cleanup()
	if withDatabase {
		// S1: the copy is loaded with the new database's own account.
		load := databaseLoadTarget{
			DatabaseIdentity: copyDatabaseIdentity(req.TargetDatabase),
			Account:          databaseLoadAccount{User: req.TargetDBUser, Password: req.TargetDBPass},
			SiteUser:         databaseLoadSiteUser(req.Target.SubscriptionID, req.Target.DomainID, req.Target.Domain),
		}
		if err := prepareDatabaseLoadFor(load); err != nil {
			resp.Error = "load the database copy: " + boundedText(err.Error(), 300) + "; nothing was copied"
			// R4c6 (N3): a refused step's whole line, as it is.
			if stepRefusal, ok := siteAccountRefusalOf(err); ok {
				resp.Error = stepRefusal.Error()
			}
			return nil
		}
		dump := filepath.Join(work, "database.sql.gz")
		if err := dumpDatabaseToFile(copyDatabaseIdentity(req.SourceDatabase), dump); err != nil {
			resp.Error = "read the source database: " + boundedText(err.Error(), 300)
			return nil
		}
		if err := checkLoadableByAccount(load.DatabaseIdentity, dump); err != nil {
			resp.Error = "load the database copy: " + boundedText(err.Error(), 300) + "; nothing was copied"
			return nil
		}
		if err := restoreDatabaseFromFile(load, dump); err != nil {
			resp.Error = siteAccountAnswer("load the database copy: ", err, 300)
			return nil
		}
	}
	// Without Overwrite the folder is judged once more and that judgement is
	// kept: the folder moved aside by the publish must be exactly it.
	var judged *wordpressDocumentRootSnapshot
	if !req.Overwrite {
		snapshot, err := inspectInstallableDocumentRoot(targetRoot, req.Target.Domain)
		if err != nil {
			resp.Code = transport.SiteCopyTargetNotEmpty
			resp.Error = "the target site's web folder got content while the copy was prepared; nothing was published"
			return nil
		}
		judged = &snapshot
	}
	changed, commitErr, err := publishSiteCopy(staged, judged, req.Target.Domain)
	switch {
	case err != nil && changed:
		// The folder changed and the copy could not be taken back: the copy
		// stays where it was published and the previous folder is kept
		// beside it; nothing of it was removed.
		resp.CompensationSafe = false
		resp.Code = transport.SiteCopyTargetNotEmpty
		resp.Error = "the target site's web folder got content while the copy was published, and putting the folder back did not finish (" +
			boundedText(err.Error(), 200) + "); the previous folder was kept and nothing of it was removed"
		return nil
	case err != nil:
		resp.Error = "publish the copied files: " + boundedText(err.Error(), 300)
		return nil
	case changed:
		resp.Code = transport.SiteCopyTargetNotEmpty
		resp.Error = "the target site's web folder got content while the copy was published; the folder was put back as it was and nothing was published"
		return nil
	}
	resp.CompensationSafe = false
	if commitErr != nil {
		resp.Detail = "the copy is published; cleaning up the previous folder did not finish: " + boundedText(commitErr.Error(), 200)
	}
	resp.Copied = true
	return nil
}

// siteCopyStage is what publishSiteCopy needs of a staged copy
// (stagedFilesRestore; a test's own stage).
type siteCopyStage interface {
	Publish() error
	Commit() error
	Rollback() error
	// PreviousRoot is where Publish moved the target's previous folder.
	PreviousRoot() string
}

// publishSiteCopy publishes a staged copy. judged, when given, is the
// target's folder as it was judged empty or holding only CelikPanel's welcome
// page: before Commit removes the previous folder, that folder is inspected
// again and must be the very same folder holding the very same page (or
// none), as the installer re-checks before its exchange (sameDocumentRoot).
// Otherwise something was written into it in between: the publish is undone,
// changed is true, and nothing of the target is removed (13 Dec 2026, review
// M1: a file a site's programs or FTP wrote during the copy was deleted).
// Yayımdan sonra kenara alınan klasör yeniden incelenir; değiştiyse yayım
// geri alınır ve hedeften hiçbir şey silinmez.
func publishSiteCopy(staged siteCopyStage, judged *wordpressDocumentRootSnapshot, domain string) (changed bool, commitErr error, err error) {
	if err := staged.Publish(); err != nil {
		return false, nil, err
	}
	if judged != nil {
		after, inspectErr := inspectInstallableDocumentRoot(staged.PreviousRoot(), domain)
		if inspectErr != nil || !sameDocumentRoot(*judged, after) {
			if rollbackErr := staged.Rollback(); rollbackErr != nil {
				return true, nil, rollbackErr
			}
			return true, nil, nil
		}
	}
	return false, staged.Commit(), nil
}
