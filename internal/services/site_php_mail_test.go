package services

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// PHP's mail() answers false for a refused message (site_php_mail.go).

const sitePHPMailLineWant = `php_admin_value[sendmail_path] = "/usr/bin/perl -e 'exit 1 if system @ARGV' /usr/sbin/sendmail -t -i"`

func TestBothFormsOfASitesPHPCarryTheMailLine(t *testing.T) {
	perSiteFixtureHost(t)
	request := perSiteFixtureRequest()
	for form, body := range map[string]string{
		"shared":   sitePoolFile(request, "8.4", nil, nil, transport.SiteFileTriggerCreate).Body,
		"per-site": perSitePHPConfigFile(request, "8.4", perSiteFixtureHome, 0, nil, nil, transport.SiteFileTriggerCreate).Body,
	} {
		if strings.Count(body, "\n"+sitePHPMailLineWant+"\n") != 1 || strings.Count(body, "sendmail_path]") != 1 {
			t.Errorf("%s form:\n%s", form, body)
		}
		if sitePHPMailDue(transport.SiteFileManagedUnchanged, []byte(body), "8.4") {
			t.Errorf("%s form: a fresh text is due", form)
		}
	}
}

// beforeTheMailLine makes the pool what the releases before the line wrote.
func beforeTheMailLine(t *testing.T, path string) {
	t.Helper()
	_, body, ok := splitManagedHeaderWith(ManagedHeaderPrefixINI, []byte(readPoolTestFile(t, path)))
	if !ok {
		t.Fatal("the pool has no header")
	}
	old := strings.Replace(string(body), sitePHPMailComment+sitePHPMailLineWant+"\n", "", 1)
	if old == string(body) {
		t.Fatalf("no mail block in\n%s", body)
	}
	if err := os.WriteFile(path, []byte(SealManagedTextWith(ManagedHeaderPrefixINI, old)), 0o640); err != nil {
		t.Fatal(err)
	}
}

func mailLineDue(t *testing.T) bool {
	t.Helper()
	return NewPHPPoolManager().ReadSitePHPSettings(transport.SitePHPSettingsSite{SiteID: 42, Username: "celik_site42", PHPVersion: "8.3"}).MailLineDue
}

func applyPoolAgain(t *testing.T) transport.SiteFileResult {
	t.Helper()
	result, err := NewPHPPoolManager().ApplySitePool(sitePoolTestRequest(transport.SitePoolOperationApply))
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestAnExistingPoolGetsTheMailLineOnce(t *testing.T) {
	path, reloads := withSealedPool(t)
	beforeTheMailLine(t, path)
	if !mailLineDue(t) {
		t.Fatal("an earlier release's pool is not due")
	}
	if result := applyPoolAgain(t); result.Outcome != transport.SiteFileOutcomeWritten || *reloads != 1 {
		t.Fatalf("%+v reloads=%d", result, *reloads)
	}
	if !strings.Contains(readPoolTestFile(t, path), sitePHPMailLineWant) || mailLineDue(t) {
		t.Fatal("the line is not there, or still due")
	}
	if result := applyPoolAgain(t); result.Outcome != transport.SiteFileOutcomeUnchanged || *reloads != 1 {
		t.Fatalf("second write: %+v reloads=%d", result, *reloads)
	}
}

func TestAPoolTheOwnerEditedIsNeverDueAndKept(t *testing.T) {
	path, reloads := withSealedPool(t)
	beforeTheMailLine(t, path)
	owner := readPoolTestFile(t, path) + "php_admin_value[sendmail_path] = /usr/local/bin/mine\n"
	if err := os.WriteFile(path, []byte(owner), 0o640); err != nil {
		t.Fatal(err)
	}
	if mailLineDue(t) {
		t.Fatal("an owner's file is due")
	}
	if result := applyPoolAgain(t); result.Outcome != transport.SiteFileOutcomeKept || *reloads != 0 || readPoolTestFile(t, path) != owner {
		t.Fatalf("%+v reloads=%d", result, *reloads)
	}
}

func TestTheOwnersSendmailPathInPHPIniWins(t *testing.T) {
	for _, name := range []string{"php.ini", "conf.d/99-mine.ini"} {
		path, _ := withSealedPool(t)
		ini := filepath.Join(phpEtcDir, "8.3", "fpm", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(ini), 0o755); err != nil {
			t.Fatal(err)
		}
		// The distribution's php.ini has the key as a comment.
		if err := os.WriteFile(ini, []byte("[mail function]\n;sendmail_path =\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if mailLineDue(t) {
			t.Fatalf("%s: a commented key is the owner's", name)
		}
		if err := os.WriteFile(ini, []byte("[mail function]\nsendmail_path = /usr/bin/msmtp -t\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if !mailLineDue(t) {
			t.Fatalf("%s: CelikPanel's line stays over the owner's", name)
		}
		if result := applyPoolAgain(t); result.Outcome != transport.SiteFileOutcomeWritten {
			t.Fatalf("%s: %+v", name, result)
		}
		if strings.Contains(readPoolTestFile(t, path), "sendmail_path]") || mailLineDue(t) {
			t.Fatalf("%s: the line is still there", name)
		}
	}
}

// Without perl the line would fail accepted messages too: none is written.
func TestAServerWithoutPerlKeepsItsPool(t *testing.T) {
	path, _ := withSealedPool(t)
	beforeTheMailLine(t, path)
	perl := sitePHPMailPerl
	t.Cleanup(func() { sitePHPMailPerl = perl })
	sitePHPMailPerl = filepath.Join(t.TempDir(), "perl")
	if mailLineDue(t) {
		t.Fatal("due without perl")
	}
	if result := applyPoolAgain(t); result.Outcome != transport.SiteFileOutcomeUnchanged {
		t.Fatalf("%+v", result)
	}
}

func TestARefusedCheckPutsThePoolBackWithoutTheMailLine(t *testing.T) {
	path, _ := withSealedPool(t)
	beforeTheMailLine(t, path)
	before := readPoolTestFile(t, path)
	checks := 0
	phpFPMConfigTest = func(string) error {
		checks++
		if checks == 1 {
			return errors.New("php-fpm8.3 -t: refused")
		}
		return nil
	}
	result := applyPoolAgain(t)
	if result.Outcome != transport.SiteFileOutcomeFailed || result.Restore != transport.SiteFileRestoreConfirmed || readPoolTestFile(t, path) != before {
		t.Fatalf("%+v", result)
	}
}
