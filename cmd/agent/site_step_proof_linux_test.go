package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/backupspec"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The proof of a site before a step (site_step_proof.go, D-053, last fix
// round of 14 December 2026).

// siteStepRPCs is every RPC that proves the site before it reads or writes
// in the site's home, its logs or its staging, or changes the site's
// account, services or scheduled tasks.
var siteStepRPCs = map[string]bool{
	// Backups that read the home or write into it, or stage for it.
	"CreateBackup": true, "InspectBackup": true, "RestoreBackup": true, "BackupContentsV1": true, "ImportBackupChunk": true,
	// The file manager.
	"ListFiles": true, "ReadFile": true, "WriteFile": true, "CreateFileOrDir": true, "DeleteFileOrDir": true,
	"ChmodFile": true, "RenameFile": true, "UploadFile": true,
	// Scheduled tasks and their move to the site's sandbox.
	"ListCronJobs": true, "AddCronJob": true, "UpdateCronJob": true, "DeleteCronJob": true, "KeepCronLineV1": true,
	"MoveSiteTasksV1": true, "UndoSiteTasksMoveV1": true, "RebuildSiteTaskSourceV1": true,
	// Applications.
	"AppPrerequisitesV1": true, "InstallCatalogAppV1": true, "SetupCatalogAppV1": true, "RemoveCatalogAppV1": true,
	"InstallWordPress": true, "WordPressStatusV1": true, "WordPressUpdateV1": true, "WordPressCloneV1": true,
	"SiteCopyV1": true, "ApplyAppUnit": true, "InspectAppUnit": true, "MoveAppFilesOwnerV1": true,
	"GitDeployV1": true, "NodeSiteInstallV1": true, "NodeSiteInstallStatusV1": true,
	"RuntimeAppCheckV1": true, "RuntimeAppRenderV1": true, "RuntimeAppControlV1": true, "RuntimeAppEnvV1": true,
	"RuntimeAppRemoveV1": true, "RuntimeAppStatusV1": true, "RuntimeAppLogsV1": true,
	"RuntimeAppBuildV1": true, "RuntimeAppBuildAdvanceV1": true,
	"ServiceAppPrepareV1": true, "ServiceAppActivateV1": true, "ServiceAppFinalizeV1": true, "ServiceAppSecretsV1": true,
	"ServiceAppRemoveV1": true, "ServiceAppStatusV1": true, "ServiceAppLogsV1": true, "ServiceAppControlV1": true,
	// Malware scan and quarantine.
	"MalwareScanSiteV1": true, "MalwareQuarantineV1": true, "MalwareRestoreV1": true,
	// File access, FTP logins, the account's suspension.
	"FileAccessStateV1": true, "FTPLoginsStateV1": true, "ApplyFTPLoginV1": true, "SetSiteAccountSuspensionV1": true,
	// The site's web server, PHP pool, settings and service.
	"ApplyVhost": true, "ApplyVhosts": true, "InspectSiteFile": true, "InspectSitePool": true, "ApplySitePool": true,
	"ApplySiteSettingsIncludeV1": true, "RemoveSitePHPServiceV1": true, "MoveSiteSliceV1": true,
	// Certificates whose challenge is written in the site's document root.
	"IssueLetsEncryptCertificate": true, "RenewLetsEncryptCertificate": true,
	// Logs, statistics, usage.
	"GetAccessLogs": true, "GetErrorLogs": true, "GetPHPLogs": true, "ClearLogs": true,
	"SiteLogStatusV1": true, "SiteLogRetentionV1": true, "SiteVisitorStatsV1": true, "SiteUsage": true,
	// An imported account's files.
	"ExtractCpmoveFiles": true,
}

// siteStepExceptions is every RPC given a site's name, id or folder that
// does not prove it this way, with the reason.
var siteStepExceptions = map[string]string{
	"CreateSite":                      "makes the home and writes its mark; there is nothing to prove yet",
	"DeleteSite":                      "proves the mark by itself (site_rpc.go, home removal) and holds the domain id's lock alone",
	"FileAccessPreviewV1":             "file access's own proof of the mark (file_access.go)",
	"ApplyFileAccessV1":               "file access's own proof of the mark (file_access.go)",
	"RotateDatabaseUserPasswordV1":    "changes a database user; writes an application's file only after its own proof of the home's mark (transfer_rotation_wpconfig_linux.go)",
	"SubscriptionDiskUsageV1":         "measures; a home that is not proved is reported as unknown for that site (disk_usage_rpc.go)",
	"GetDomainLogPaths":               "computes the three log names; reads and writes nothing",
	"GitDeployKeyV1":                  "the deploy key store is root's, keyed by the site id; nothing in the site is touched",
	"GitDeployStatusV1":               "reads the deploy unit named by the site id",
	"NodeSiteEnvV1":                   "reads the environment file named by the site id",
	"ControlAppUnit":                  "acts on the unit named by the site id (celikapp-<id>)",
	"AppUnitStatus":                   "reads the unit named by the site id",
	"AppUnitLogs":                     "reads the journal of the unit named by the site id",
	"RemoveAppUnit":                   "removes the unit named by the site id",
	"GetPHPPoolConfig":                "reads the pool named by the site id",
	"SetAppUnitSuspensionV1":          "acts on the unit named by the site id",
	"SetEmergencyAppLockV1":           "acts on the unit named by the site id",
	"SyncVirusDoorV1":                 "writes root's own list and unit drop-ins by the account's and the unit's names (virus_door.go); nothing in the site is touched",
	"VirusDoorStateV1":                "reads the same list and unit",
	"SitePageCacheClearV1":            "clears the cache folder named by the site id",
	"ListBackups":                     "the backup store, keyed by the subscription's and the domain's ids",
	"ReadBackupChunk":                 "the backup store, keyed by the subscription's and the domain's ids",
	"DeleteBackup":                    "the backup store, keyed by the subscription's and the domain's ids",
	"AbortBackupImport":               "the backup store, keyed by the subscription's and the domain's ids",
	"DatabaseToolsInfoV1":             "a subscription's databases; staging in the store keyed by ids (database_tools.go)",
	"DatabaseCheckV1":                 "a subscription's databases; staging in the store keyed by ids (database_tools.go)",
	"DatabaseCopyV1":                  "a subscription's databases; staging in the store keyed by ids (database_tools.go)",
	"DatabaseExportV1":                "a subscription's databases; staging in the store keyed by ids (database_tools.go)",
	"DatabaseExportReadV1":            "a subscription's databases; staging in the store keyed by ids (database_tools.go)",
	"DatabaseImportSafetyV1":          "a subscription's databases; staging in the store keyed by ids (database_tools.go)",
	"DatabaseImportUploadV1":          "a subscription's databases; staging in the store keyed by ids (database_tools.go)",
	"DatabaseImportV1":                "a subscription's databases; staging in the store keyed by ids (database_tools.go)",
	"MalwareDeleteQuarantinedV1":      "the quarantine store, keyed by the subscription's and the domain's ids",
	"InstallCustomCertificate":        "the certificate store, never a site's home",
	"ValidateCertificate":             "reads the certificate given in the request",
	"InspectInstalledCertificate":     "the certificate store, never a site's home",
	"DeleteCertLineage":               "the certificate store, never a site's home",
	"GetCertificateInfo":              "the certificate store, never a site's home",
	"SiteCertificateRenewalStateV1":   "the certificate store, never a site's home",
	"SetSiteCertificateAutoRenewV1":   "the certificate store, never a site's home",
	"RetireSiteCertificateLineagesV1": "the certificate store, never a site's home",
	"IssuePanelCertificate":           "the panel's own certificate",
	"IssuePanelCertificateV2":         "the panel's own certificate",
	"PanelRenewalReadiness":           "the panel's own certificate",
	"IssueMailHostCertificateV1":      "the mail host's certificate",
	"MailHostCertificateStatus":       "the mail host's certificate",
	"SyncDNSZone":                     "a DNS zone, not a site",
	"SyncDNSZoneV2":                   "a DNS zone, not a site",
	"SyncDNSZoneV3":                   "a DNS zone, not a site",
	"RecoverDNSZoneV3":                "a DNS zone, not a site",
	"SwitchDNSEngineV1":               "DNS zones, not sites",
	"DNSEngineRollbackEvidenceV1":     "DNS zones, not sites",
	"EnsureDKIMKey":                   "a mail domain's key, not a site",
	"RemoveDKIMKey":                   "a mail domain's key, not a site",
	"GetDKIMStatus":                   "a mail domain's key, not a site",
	"DeleteMailDomain":                "a mail domain, not a site",
	"MailDeliveryLookupV1":            "a mail domain, not a site",
	"SetMailDomainSuspensionV1":       "a mail domain, not a site",
	"HoldLeftMailFolderV1":            "deletion holding, keyed by the domain id; never a site's home",
	"RemoveHeldItemV1":                "deletion holding, keyed by the domain id; never a site's home",
	"MailNightMakeV1":                 "a mailbox's nightly copy, never a site's home: the folder is made of the domain's and mailbox's numbers, and the address in the newest copy must be the mailbox's",
	"MailNightFinishV1":               "names or removes the copy MailNightMakeV1 just made for the same two numbers; the copy's own record must carry both",
	"MailNightThinV1":                 "deletes older nightly copies in the folder made of the two numbers; never a site's home",
	"MailBackCopiesV1":                "reads the names of nightly copies in the folder made of the two numbers; only copies whose own record carries the mailbox's address are named",
	"MailBackLookV1":                  "compares a mailbox with its nightly copy, never a site's home: only a copy whose own record carries the mailbox's address is opened",
	"MailBackStatusV1":                "reads a job in the Agent's memory, named by its random id and the domain it was started for",
	"MailBackRunningV1":               "names the mailboxes a return in the Agent's memory waits or works for",
	"MailBackMessagesV1":              "reads one page of a job's list, named by its random id and the domain it was started for",
	"MailBackPutV1":                   "adds messages to the mailbox the job was started for, through the mail store; never a site's home",
	"MailEngineRunV1":                 "runs the backup program on a mailbox's nightly copy, never a site's home: the folder is made of the two numbers, and only a copy whose own record carries the mailbox's address is sent",
	"MailBackStopV1":                  "ends a job in the Agent's memory, named by its random id and the domain it was started for",
	"ApplySiteSlicesV1":               "every site's resource slice at once, named by site ids",
	"SiteSlicesStatusV1":              "every site's resource slice at once; reads only",
	"CloseSideDoorsV1":                "every site's slice at once, named by site ids",
	"SyncReachV1":                     "the server's reach table for every site at once",
	"TrafficCollectV1":                "the server's traffic counters for every site at once; reads only",
	"SuspensionInspectV1":             "reads the state of many accounts at once; changes nothing",
	"SitePHPSettingsV1":               "reads the PHP settings of many sites at once; changes nothing",
	"ImportCpmoveDatabase":            "a database from the upload store, not a site's home",
	"InspectCpmove":                   "reads an archive in the upload store",
	"GetConfig":                       "server configuration files, administrator only",
	"UpdateConfig":                    "server configuration files, administrator only",
	"UpdateExtendedPHPConfig":         "the server's PHP configuration",
}

// siteStepNamingFields are the fields that name a site or a folder of one.
var siteStepNamingFields = map[string]bool{
	"Domain": true, "DomainName": true, "DomainID": true, "WorkDir": true, "Home": true, "SiteHome": true,
	"DocumentRoot": true, "LogPath": true, "SourceDir": true, "TargetDir": true,
}

func siteStepNamesSite(t reflect.Type, depth int) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() == reflect.String && depth == 0 {
		return true
	}
	if t.Kind() != reflect.Struct || depth > 3 {
		return false
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		ft := f.Type
		for ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		switch ft.Kind() {
		case reflect.String, reflect.Int, reflect.Int64:
			if siteStepNamingFields[f.Name] {
				return true
			}
		case reflect.Struct:
			if siteStepNamesSite(ft, depth+1) {
				return true
			}
		case reflect.Slice:
			if siteStepNamesSite(ft.Elem(), depth+1) {
				return true
			}
		}
	}
	return false
}

func agentRPCMethods() map[string]reflect.Method {
	methods := map[string]reflect.Method{}
	at := reflect.TypeOf(&Agent{})
	errorType := reflect.TypeOf((*error)(nil)).Elem()
	for i := 0; i < at.NumMethod(); i++ {
		m := at.Method(i)
		if m.Type.NumIn() != 3 || m.Type.NumOut() != 1 || m.Type.Out(0) != errorType || m.Type.In(2).Kind() != reflect.Pointer {
			continue
		}
		methods[m.Name] = m
	}
	return methods
}

// Every RPC given a site's name, id or folder is in one of the two lists:
// an RPC of the site family added without its proof fails here.
func TestEveryRPCNamingASiteProvesItOrSaysWhyNot(t *testing.T) {
	methods := agentRPCMethods()
	var missing, stale, both []string
	for name, m := range methods {
		if !siteStepNamesSite(m.Type.In(1), 0) {
			continue
		}
		if !siteStepRPCs[name] && siteStepExceptions[name] == "" {
			missing = append(missing, name)
		}
	}
	for name := range siteStepRPCs {
		if _, ok := methods[name]; !ok {
			stale = append(stale, name)
		}
		if siteStepExceptions[name] != "" {
			both = append(both, name)
		}
	}
	for name := range siteStepExceptions {
		if _, ok := methods[name]; !ok {
			stale = append(stale, name)
		}
	}
	sort.Strings(missing)
	sort.Strings(stale)
	sort.Strings(both)
	if len(missing) > 0 {
		t.Errorf("RPCs naming a site that neither prove it nor say why not: %v", missing)
	}
	if len(stale) > 0 {
		t.Errorf("names in the lists that are no RPC of the Agent: %v", stale)
	}
	if len(both) > 0 {
		t.Errorf("RPCs in both lists: %v", both)
	}
}

const proofTableDomain = "proof-table.test"

// proofTableFill fills a request so that it names proofTableDomain with
// domain id 7.
func proofTableFill(v reflect.Value, depth int) {
	if depth > 4 {
		return
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			if v.Type().Elem().Kind() != reflect.Struct {
				return
			}
			v.Set(reflect.New(v.Type().Elem()))
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	home, _ := hostingpath.SiteHome(proofTableDomain)
	access, _, _ := siteLogPaths(proofTableDomain)
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		fv := v.Field(i)
		switch fv.Kind() {
		case reflect.String:
			switch f.Name {
			case "Domain", "DomainName":
				fv.SetString(proofTableDomain)
			case "WorkDir", "Home", "SiteHome", "SourceDir", "TargetDir":
				fv.SetString(home)
			case "DocumentRoot":
				fv.SetString(filepath.Join(home, "public_html"))
			case "LogPath":
				fv.SetString(access)
			case "Username", "RunAsUser", "FromUser", "ToUser":
				fv.SetString("proof_table")
			case "RequestID", "OperationID":
				fv.SetString(proofOtherCreation)
			case "Command":
				fv.SetString("node server.js")
			case "Path":
				fv.SetString("public_html/index.php")
			}
		case reflect.Int, reflect.Int64:
			switch f.Name {
			case "DomainID":
				fv.SetInt(7)
			case "SiteID":
				fv.SetInt(3)
			case "SubscriptionID":
				fv.SetInt(2)
			case "ProtocolVersion":
				fv.SetInt(int64(backupspec.ProtocolVersion))
			case "AppID", "InstallID":
				fv.SetInt(1)
			case "Port":
				fv.SetInt(3001)
			case "MemoryMB":
				fv.SetInt(512)
			case "Tasks":
				fv.SetInt(64)
			case "CPUPercent":
				fv.SetInt(100)
			case "KeepDays":
				fv.SetInt(7)
			}
		case reflect.Struct, reflect.Pointer:
			proofTableFill(fv, depth+1)
		case reflect.Slice:
			elem := fv.Type().Elem()
			if f.Name == "Units" && elem.Kind() == reflect.String {
				fv.Set(reflect.ValueOf([]string{"celikapp-3.service"}))
				continue
			}
			if elem.Kind() == reflect.Struct || (elem.Kind() == reflect.Pointer && elem.Elem().Kind() == reflect.Struct) {
				one := reflect.New(elem).Elem()
				proofTableFill(one, depth+1)
				fv.Set(reflect.Append(fv, one))
			}
		}
	}
}

// proofOn turns the proof on for one test with the given reading of the
// home.
func proofOn(t *testing.T, exists func(string) (bool, error), read func(string) (siteHomeMark, error)) {
	t.Helper()
	oldOff, oldExists, oldRead := siteStepProofOff, siteStepExists, siteStepReadMark
	siteStepProofOff, siteStepExists, siteStepReadMark = false, exists, read
	t.Cleanup(func() { siteStepProofOff, siteStepExists, siteStepReadMark = oldOff, oldExists, oldRead })
}

const proofOtherCreation = "0123456789abcdef0123456789abcdef"

// Every RPC of siteStepRPCs, given a home marked for another domain id,
// refuses with the typed answer before it reads or writes anything.
func TestEverySiteStepRefusesAHomeMarkedForAnotherSite(t *testing.T) {
	home, err := hostingpath.SiteHome(proofTableDomain)
	if err != nil {
		t.Fatal(err)
	}
	access, errorLog, php := siteLogPaths(proofTableDomain)
	watched := []string{home, access, errorLog, php}
	for _, p := range watched {
		if _, err := os.Lstat(p); err == nil {
			t.Fatalf("%s exists before the test", p)
		}
	}
	read := 0
	proofOn(t,
		func(p string) (bool, error) { return p == home, nil },
		func(p string) (siteHomeMark, error) {
			if p != home {
				return siteHomeMark{}, fmt.Errorf("unexpected home %s", p)
			}
			read++
			// An earlier site's mark (a lower id than the requests' 7).
			return siteHomeMark{DomainID: 1, Creation: proofOtherCreation}, nil
		})
	// The retention round lists the log folder once before its items.
	oldLogDir := siteLogDir
	siteLogDir = t.TempDir()
	t.Cleanup(func() { siteLogDir = oldLogDir })
	methods := agentRPCMethods()
	names := make([]string, 0, len(siteStepRPCs))
	for name := range siteStepRPCs {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		m, ok := methods[name]
		if !ok {
			t.Errorf("%s: no such RPC", name)
			continue
		}
		t.Run(name, func(t *testing.T) {
			before := read
			req := reflect.New(m.Type.In(1)).Elem()
			proofTableFill(req, 0)
			if req.Kind() == reflect.String {
				req.SetString(proofTableDomain)
			}
			resp := reflect.New(m.Type.In(2).Elem())
			done := make(chan string, 1)
			go func() {
				defer func() {
					if r := recover(); r != nil {
						done <- fmt.Sprintf("panic: %v", r)
					}
				}()
				out := m.Func.Call([]reflect.Value{reflect.ValueOf(&Agent{}), req, resp})
				answer := fmt.Sprintf("%+v", resp.Elem().Interface())
				if e, _ := out[0].Interface().(error); e != nil {
					answer += " error: " + e.Error()
				}
				done <- answer
			}()
			var answer string
			select {
			case answer = <-done:
			case <-time.After(20 * time.Second):
				t.Fatal("no answer within 20 seconds")
			}
			if !strings.Contains(answer, transport.SiteNotProved+"("+transport.SiteNotProvedOtherSite+")") {
				t.Fatalf("answer without the typed refusal: %s", answer)
			}
			if read == before {
				t.Fatal("the home's mark was not read")
			}
			for _, p := range watched {
				if _, err := os.Lstat(p); err == nil {
					t.Fatalf("%s was made", p)
				}
			}
		})
	}
}

// A refusal for each way a home is not proved, and an id of 0.
func TestSiteStepProofRefusesEveryUnprovedHome(t *testing.T) {
	home, _ := hostingpath.SiteHome(proofTableDomain)
	cases := []struct {
		name   string
		id     int
		exists func(string) (bool, error)
		read   func(string) (siteHomeMark, error)
		reason string
	}{
		{"absent", 7, func(string) (bool, error) { return false, nil }, nil, transport.SiteNotProvedAbsent},
		{"no mark", 7, func(string) (bool, error) { return true, nil },
			func(string) (siteHomeMark, error) { return siteHomeMark{}, errSiteHomeMarkAbsent }, transport.SiteNotProvedNoMark},
		// Review minor 7: a mark of a later site (a higher id) is a request
		// that is out of date, never a folder to move aside.
		{"a later site's id", 7, func(string) (bool, error) { return true, nil },
			func(string) (siteHomeMark, error) {
				return siteHomeMark{DomainID: 8, Creation: proofOtherCreation}, nil
			}, transport.SiteNotProvedLaterSite},
		{"an earlier site's id", 7, func(string) (bool, error) { return true, nil },
			func(string) (siteHomeMark, error) {
				return siteHomeMark{DomainID: 6, Creation: proofOtherCreation}, nil
			}, transport.SiteNotProvedOtherSite},
		{"foreign mark", 7, func(string) (bool, error) { return true, nil },
			func(string) (siteHomeMark, error) { return siteHomeMark{}, errSiteHomeMarkForeign }, transport.SiteNotProvedOtherSite},
		{"unreadable", 7, func(string) (bool, error) { return true, nil },
			func(string) (siteHomeMark, error) { return siteHomeMark{}, errors.New("io") }, transport.SiteNotProvedUnreadable},
		{"no id", 0, func(string) (bool, error) { return true, nil },
			func(string) (siteHomeMark, error) {
				return siteHomeMark{DomainID: 7, Creation: proofOtherCreation}, nil
			}, transport.SiteNotProvedNoIdentity},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			proofOn(t, c.exists, c.read)
			release, err := proveSiteStep(proofTableDomain, c.id)
			release()
			var refusal *siteStepRefusal
			if !errors.As(err, &refusal) || refusal.Reason != c.reason {
				t.Fatalf("err = %v, want reason %s", err, c.reason)
			}
		})
	}
	proofOn(t, func(p string) (bool, error) { return p == home, nil },
		func(string) (siteHomeMark, error) {
			return siteHomeMark{DomainID: 7, Creation: proofOtherCreation}, nil
		})
	release, err := proveSiteStep(proofTableDomain, 7)
	if err != nil {
		t.Fatalf("a home marked for the id was refused: %v", err)
	}
	release()
	// A folder outside the site's home is refused before the mark is read.
	if _, err := proveSiteStepDir(proofTableDomain, 7, "/srv/elsewhere"); !isSiteStepRefusal(err) {
		t.Fatalf("a folder outside the home: %v", err)
	}
	otherHome, _ := hostingpath.SiteHome("other.test")
	if _, err := proveSiteStepDir(proofTableDomain, 7, otherHome); !isSiteStepRefusal(err) {
		t.Fatalf("another site's folder: %v", err)
	}
}

// A deletion and a proved step of the same site exclude each other, and the
// deletion never waits behind the step (review SF6): a check answers at once,
// a deletion within its bound, and while it tries a later step of the site is
// not held.
func TestSiteDeletionNeverWaitsBehindAProvedStep(t *testing.T) {
	proofOn(t, func(string) (bool, error) { return true, nil },
		func(string) (siteHomeMark, error) {
			return siteHomeMark{DomainID: 41, Creation: proofOtherCreation}, nil
		})
	savedWait := siteDeletionLockWait
	t.Cleanup(func() { siteDeletionLockWait = savedWait })
	siteDeletionLockWait = 400 * time.Millisecond
	release, err := proveSiteStep(proofTableDomain, 41)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, ok := lockSiteForDeletion(41, 0); ok || time.Since(start) > 100*time.Millisecond {
		t.Fatalf("a check while a step runs: ok %t after %v", ok, time.Since(start))
	}
	tried := make(chan bool, 1)
	go func() {
		_, ok := lockSiteForDeletion(41, siteDeletionLockWait)
		tried <- ok
	}()
	// While the deletion tries, a later step of the site is not held.
	time.Sleep(50 * time.Millisecond)
	later := make(chan error, 1)
	go func() {
		done, err := proveSiteStep(proofTableDomain, 41)
		done()
		later <- err
	}()
	select {
	case err := <-later:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("a later step of the site queued behind the deletion")
	}
	select {
	case ok := <-tried:
		if ok {
			t.Fatal("the deletion took the site while a proved step held it")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the deletion waited beyond its bound")
	}
	if elapsed := time.Since(start); elapsed < siteDeletionLockWait {
		t.Fatalf("the deletion gave up before its bound: %v", elapsed)
	}
	release()
	unlock, ok := lockSiteForDeletion(41, 0)
	if !ok {
		t.Fatal("the deletion could not go on after the step ended")
	}
	unlock()
}

// The deletion's RPC during a held step: the check and the deletion answer
// the typed state, and nothing of the site was called.
func TestADeletionDuringAStepAnswersThatTheStepRunsAndChangesNothing(t *testing.T) {
	withLifecycleTestBuild(t)
	savedWait := siteDeletionLockWait
	t.Cleanup(func() { siteDeletionLockWait = savedWait })
	siteDeletionLockWait = 200 * time.Millisecond
	req := validLifecycleDeleteRequest(t)
	// A step of the site runs: it holds the domain id's lock shared.
	held := siteStepLock(req.DomainID)
	held.RLock()
	defer held.RUnlock()
	for _, checkOnly := range []bool{true, false} {
		fake := &fakeSiteLifecycle{home: req.SiteHome, folderLeft: true, userExists: true,
			mark: &siteHomeMark{DomainID: req.DomainID, Creation: testCreationID}, failures: map[string]error{}}
		agent := lifecycleTestAgent(t, fake)
		request := req
		request.CheckOnly = checkOnly
		resp := &DeleteSiteResponse{}
		start := time.Now()
		if err := agent.DeleteSite(&request, resp); err != nil {
			t.Fatal(err)
		}
		bound := 100 * time.Millisecond
		if !checkOnly {
			bound = siteDeletionLockWait + time.Second
		}
		if resp.Success || resp.NotDeleted != transport.SiteNotDeletedStepRunning || len(fake.calls) != 0 || time.Since(start) > bound {
			t.Fatalf("check %t: resp %+v calls %v after %v", checkOnly, resp, fake.calls, time.Since(start))
		}
	}
}

// The disk count of a subscription counts a home only when it carries the
// mark of the site's domain id; a home of that name marked for another id
// or unmarked is unknown, never counted for this subscription.
func TestSubscriptionDiskCountsOnlyProvedHomes(t *testing.T) {
	oldWalk, oldLstat, oldAccess := diskUsageWalk, diskUsageLstat, diskUsageAccessStorage
	t.Cleanup(func() { diskUsageWalk, diskUsageLstat, diskUsageAccessStorage = oldWalk, oldLstat, oldAccess })
	diskUsageAccessStorage = func(string, string) (int64, error) { return 0, nil }
	diskUsageLstat = func(string) (os.FileInfo, error) { return nil, nil }
	diskUsageWalk = func(context.Context, string) (int64, error) { return 100, nil }
	shop, _ := hostingpath.SiteHome("shop.example.test")
	blog, _ := hostingpath.SiteHome("blog.example.test")
	proofOn(t, func(string) (bool, error) { return true, nil }, func(p string) (siteHomeMark, error) {
		switch p {
		case shop:
			return siteHomeMark{DomainID: 11, Creation: proofOtherCreation}, nil
		case blog:
			return siteHomeMark{DomainID: 99, Creation: proofOtherCreation}, nil
		}
		return siteHomeMark{}, errSiteHomeMarkAbsent
	})
	var resp transport.SubscriptionDiskUsageResponse
	if err := (&Agent{}).SubscriptionDiskUsageV1(&transport.SubscriptionDiskUsageRequest{SubscriptionID: 3,
		Sites:         []string{"shop.example.test", "blog.example.test", "plain.example.test"},
		SiteDomainIDs: []int{11, 12, 13}}, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.WebBytes != 100 {
		t.Fatalf("web bytes %d, want only the proved home", resp.WebBytes)
	}
	if got := strings.Join(resp.Unknown, "|"); got != "site files of blog.example.test|site files of plain.example.test" {
		t.Fatalf("unknown %q", got)
	}
}

// Restore, create and inspect on a home that is absent, unmarked or marked
// for another id: refused, nothing written in the site, no safety backup
// made, nothing read from the package.
func TestBackupStepsOnAnUnprovedHomeChangeNothing(t *testing.T) {
	backupRoot, docroot := installBackupTestPaths(t)
	home := filepath.Dir(docroot)
	writeTree(t, docroot, map[string]string{"index.html": "backed-up"})
	info, err := (&Agent{}).createBackup(testCreateRequest(backupspec.TypeFiles))
	if err != nil {
		t.Fatal(err)
	}
	writeTree(t, docroot, map[string]string{"index.html": "live"})
	countBackups := func() int {
		n := 0
		_ = filepath.Walk(backupRoot, func(_ string, fi os.FileInfo, err error) error {
			if err == nil && !fi.IsDir() {
				n++
			}
			return nil
		})
		return n
	}
	stored := countBackups()
	realHome, _ := hostingpath.SiteHome("example.test")
	cases := []struct {
		name   string
		exists func(string) (bool, error)
		read   func(string) (siteHomeMark, error)
		reason string
	}{
		{"no mark", func(p string) (bool, error) { return p == realHome, nil },
			func(string) (siteHomeMark, error) { return siteHomeMark{}, errSiteHomeMarkAbsent }, transport.SiteNotProvedNoMark},
		{"an earlier site's id", func(p string) (bool, error) { return p == realHome, nil },
			func(string) (siteHomeMark, error) {
				return siteHomeMark{DomainID: 1, Creation: proofOtherCreation}, nil
			}, transport.SiteNotProvedOtherSite},
		{"a later site's id", func(p string) (bool, error) { return p == realHome, nil },
			func(string) (siteHomeMark, error) {
				return siteHomeMark{DomainID: 1000, Creation: proofOtherCreation}, nil
			}, transport.SiteNotProvedLaterSite},
		{"absent", func(string) (bool, error) { return false, nil }, nil, transport.SiteNotProvedAbsent},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			proofOn(t, c.exists, c.read)
			typed := transport.SiteNotProved + "(" + c.reason + ")"

			restore := &backupspec.RestoreResponse{}
			if err := (&Agent{}).RestoreBackup(restoreRequest(info.Name), restore); err != nil {
				t.Fatal(err)
			}
			if restore.Success || restore.Code != backupspec.RestoreCodeSiteNotProved || !strings.Contains(restore.Error, typed) {
				t.Fatalf("restore answer = %#v", restore)
			}

			create := &backupspec.CreateResponse{}
			if err := (&Agent{}).CreateBackup(testCreateRequest(backupspec.TypeFiles), create); err != nil {
				t.Fatal(err)
			}
			if create.Success || !strings.Contains(create.Error, typed) {
				t.Fatalf("create answer = %#v", create)
			}

			inspect := inspectOn(t, testScope(), info.Name)
			if inspect.Success || inspect.Backup.Name != "" || !strings.Contains(inspect.Error, typed) {
				t.Fatalf("inspect answer = %#v", inspect)
			}

			if data, _ := os.ReadFile(filepath.Join(docroot, "index.html")); string(data) != "live" {
				t.Fatalf("the site was written: %q", data)
			}
			if n := countBackups(); n != stored {
				t.Fatalf("the backup store holds %d files, want %d (no safety backup, no new backup)", n, stored)
			}
			leftovers, _ := filepath.Glob(filepath.Join(home, ".restore-*"))
			if len(leftovers) != 0 {
				t.Fatalf("staging made: %v", leftovers)
			}
		})
	}
}
