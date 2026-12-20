package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The mail store's one place for copying mail in (D-056, the pattern of
// #503's SMTP-server seat). Copying mail from another server asks here, and
// only here, which program keeps the mailboxes and how that program copies
// a mailbox from an IMAP server, reads a mailbox's size and limit and the
// Message-IDs it holds. The copy's RPCs, the guard, the Panel and the window
// never name the program. A second mail store pays only its own half: a
// mailStoreCopier of its own and a line in mailStoreCopierFor.
//
// Today: Dovecot 2.4 (Debian 13 2.4.1, Ubuntu 26.04 2.4.2, measured on both
// 20 Dec 2026). Dovecot 2.3 is not offered: its settings differ and the copy
// was not measured with it, so the screen says the server cannot copy yet.
//
// How Dovecot copies (phase 1 measurements, docs in the hand-back):
// `doveadm -c <run config> sync -1 -R -u <address> imapc:` — one-way, from
// the IMAP side into the mailbox here, never `backup` (which deletes here).
// The run config includes the server's own dovecot.conf and points imapc at
// CelikPanel's copy guard on 127.0.0.1 (mail_copy_guard.go) with a one-time
// token: Dovecot never sees the old password and never connects outside.
// imapc_features = guid-forced keeps a second run from copying a message
// twice after the mailbox's index was lost (measured: without it every later
// run doubled the messages copied into new/ after an index rebuild).
//
// Posta deposunun kopyalama için tek yeri: hangi programın kutuları tuttuğu
// ve bir kutuyu IMAP sunucusundan nasıl kopyaladığı yalnız burada bilinir.

// mailStoreCopier is what the copy needs from the mail store.
type mailStoreCopier interface {
	// mailboxUID is the system user id the mailbox's mail is written as;
	// an error when the mail store does not know the mailbox.
	mailboxUID(ctx context.Context, address string) (int, error)
	// usage is the mailbox's size and limit in bytes (limit 0: none).
	usage(ctx context.Context, address string) (used, limit int64, err error)
	// messageIDs are the Message-IDs of every message in the mailbox.
	messageIDs(ctx context.Context, address string) (map[string]bool, error)
	// freeBytes is the space left on the file system that holds the
	// mailbox's mail (watched for every mailbox while it is copied into).
	freeBytes(ctx context.Context, address string) (int64, error)
	// storeFreeBytes is the space left on the file system that holds new
	// mailboxes' mail (a Check of a mailbox not created yet).
	storeFreeBytes(ctx context.Context) (int64, error)
	// messageCount is how many messages the mailbox holds now.
	messageCount(ctx context.Context, address string) (int, error)
	// unusableFolder names an old server's folder this mail store cannot
	// keep under the copy's layout ("" when every folder can be kept).
	unusableFolder(layout imapLayout, folders []imapFolder) string
	// copyCommand is the command that copies the mailbox from the guard,
	// and the run's settings file (0600, removed after the run).
	copyCommand(plan mailStoreCopyPlan) (mailStoreCopyInvocation, error)
}

// mailStoreCopyPlan is one run as the mail store needs it.
type mailStoreCopyPlan struct {
	Address   string
	GuardPort int
	Token     string
	Layout    imapLayout
	RunDir    string
	RunID     string
}

// mailStoreCopyInvocation is a command without a shell; ConfigPath holds
// ConfigText while the command runs. No argument carries a secret.
type mailStoreCopyInvocation struct {
	Args       []string
	ConfigPath string
	ConfigText string
}

// mailStoreDoveadm is Dovecot's own tool, at the path Debian, Ubuntu and
// Arch install it.
const mailStoreDoveadm = "/usr/bin/doveadm"

// mailStoreEnv is the environment of the mail store's tool: nothing of the
// Agent's own.
var mailStoreEnv = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C", "LC_ALL=C"}

// Seams for tests.
var (
	mailStoreRun = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Env = mailStoreEnv
		cmd.SysProcAttr = mailCopyProcAttr()
		cmd.WaitDelay = 2 * time.Second
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil && stderr.Len() > 0 {
			return out, fmt.Errorf("%w: %s", err, boundedNativeDetail(strings.TrimSpace(stderr.String())))
		}
		return out, err
	}
	mailStoreDovecotConf = "/etc/dovecot/dovecot.conf"
	mailStoreHasDovecot  = func() bool { info, err := os.Stat(mailStoreDoveadm); return err == nil && info.Mode().IsRegular() }
	mailStoreFreeBytes   = mailCopyFreeBytes
	mailStoreIs24        = dovecotIs24
)

// mailStoreCopierFor is the copier of the mail store installed here, or the
// reason there is none (mailStoreCopierForFunc is its test seam).
func mailStoreCopierFor() (mailStoreCopier, error) { return mailStoreCopierForFunc() }

var mailStoreCopierForFunc = installedMailStoreCopier

func installedMailStoreCopier() (mailStoreCopier, error) {
	if !mailStoreHasDovecot() {
		return nil, mailCopyFail(transport.MailCopyCodeStoreUnsupported, "this server keeps no mailboxes CelikPanel can copy into")
	}
	is24, err := mailStoreIs24()
	if err != nil {
		return nil, mailCopyFail(transport.MailCopyCodeStoreUnsupported, "the version of this server's mail store could not be read")
	}
	if !is24 {
		return nil, mailCopyFail(transport.MailCopyCodeStoreUnsupported,
			"this server's mail store (Dovecot 2.3) cannot copy mail from another server yet; Dovecot 2.4 can")
	}
	return dovecot24Copier{}, nil
}

type dovecot24Copier struct{}

func (dovecot24Copier) mailboxUID(ctx context.Context, address string) (int, error) {
	out, err := mailStoreRun(ctx, mailStoreDoveadm, "user", "-f", "uid", address)
	if err != nil {
		return 0, mailCopyFail(transport.MailCopyCodeMailboxUnknown, address+" is not a mailbox on this server")
	}
	uid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || uid <= 0 {
		return 0, mailCopyFail(transport.MailCopyCodeMailboxUnknown, address+" has no mail user on this server")
	}
	return uid, nil
}

// quotaLine is doveadm's flow line for the storage quota (sizes in KiB).
var quotaLine = regexp.MustCompile(`Type=STORAGE Value=(\d+) Limit=(-|\d+)`)

func (dovecot24Copier) usage(ctx context.Context, address string) (int64, int64, error) {
	out, err := mailStoreRun(ctx, mailStoreDoveadm, "-f", "flow", "quota", "get", "-u", address)
	if err != nil {
		return 0, 0, fmt.Errorf("the mailbox's size could not be read: %w", err)
	}
	return parseDovecotQuota(out)
}

func parseDovecotQuota(out []byte) (int64, int64, error) {
	m := quotaLine.FindSubmatch(out)
	if m == nil {
		return 0, 0, fmt.Errorf("the mailbox's size could not be read")
	}
	used, err := strconv.ParseInt(string(m[1]), 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("the mailbox's size could not be read")
	}
	var limit int64
	if string(m[2]) != "-" {
		if limit, err = strconv.ParseInt(string(m[2]), 10, 64); err != nil {
			return 0, 0, fmt.Errorf("the mailbox's limit could not be read")
		}
	}
	return used * 1024, limit * 1024, nil
}

func (dovecot24Copier) messageIDs(ctx context.Context, address string) (map[string]bool, error) {
	out, err := mailStoreRun(ctx, mailStoreDoveadm, "-f", "flow", "fetch", "-u", address, "hdr.message-id", "all")
	if err != nil {
		return nil, fmt.Errorf("the messages here could not be read: %w", err)
	}
	return parseDovecotMessageIDs(out), nil
}

func parseDovecotMessageIDs(out []byte) map[string]bool {
	ids := map[string]bool{}
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		if value, ok := strings.CutPrefix(scanner.Text(), "hdr.message-id="); ok {
			if id := normalizeMessageID(value); id != "" {
				ids[id] = true
			}
		}
	}
	return ids
}

func (dovecot24Copier) freeBytes(ctx context.Context, address string) (int64, error) {
	out, err := mailStoreRun(ctx, mailStoreDoveadm, "user", "-f", "home", address)
	if err != nil {
		return 0, fmt.Errorf("the mailbox's folder could not be read: %w", err)
	}
	home := strings.TrimSpace(string(out))
	if !filepath.IsAbs(home) {
		return 0, fmt.Errorf("the mailbox's folder could not be read")
	}
	return mailStoreFreeBytes(nearestExistingFolder(home))
}

// nearestExistingFolder: a mailbox that never held mail may have no folder
// yet; its nearest existing parent is on the same file system.
func nearestExistingFolder(path string) string {
	for path != "/" {
		if _, err := os.Stat(path); err == nil {
			break
		}
		path = filepath.Dir(path)
	}
	return path
}

func (dovecot24Copier) storeFreeBytes(context.Context) (int64, error) {
	root, err := managedMailRootPath()
	if err != nil {
		return 0, fmt.Errorf("the mail folder could not be read: %w", err)
	}
	return mailStoreFreeBytes(nearestExistingFolder(root))
}

func (dovecot24Copier) messageCount(ctx context.Context, address string) (int, error) {
	out, err := mailStoreRun(ctx, mailStoreDoveadm, "-f", "flow", "mailbox", "status", "-u", address, "messages", "*")
	if err != nil {
		return 0, err
	}
	total, _ := countDoveadmMessages(out)
	return total, nil
}

// unusableFolder: the mailboxes here keep folders in Maildir++, where "."
// separates folder names on disk. When the old server separates with "/",
// the copy takes "/" for the run, and a folder whose own name holds "." at
// the old server would need a "." inside one name here, which Maildir++
// cannot hold (not measured: refused before the copy rather than tried).
func (dovecot24Copier) unusableFolder(layout imapLayout, folders []imapFolder) string {
	if layout.Separator != "/" {
		return ""
	}
	for _, folder := range folders {
		name := strings.TrimPrefix(folder.Name, layout.Prefix)
		if strings.Contains(name, ".") {
			return folder.Name
		}
	}
	return ""
}

// dovecotVersionLines are the first two settings a Dovecot 2.4 settings file
// must start with, read from the server's own dovecot.conf.
func dovecotVersionLines(conf []byte) (string, string, bool) {
	var config, storage string
	scanner := bufio.NewScanner(bytes.NewReader(conf))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if config == "" && strings.HasPrefix(line, "dovecot_config_version") {
			config = line
		}
		if storage == "" && strings.HasPrefix(line, "dovecot_storage_version") {
			storage = line
		}
	}
	return config, storage, config != "" && storage != ""
}

func (dovecot24Copier) copyCommand(plan mailStoreCopyPlan) (mailStoreCopyInvocation, error) {
	if !transport.ValidMailCopyRunID(plan.RunID) || plan.GuardPort <= 0 || plan.GuardPort > 65535 ||
		len(plan.Token) < 32 || strings.Trim(plan.Token, "0123456789abcdef") != "" {
		return mailStoreCopyInvocation{}, fmt.Errorf("copy plan is not valid")
	}
	if _, err := transport.CanonicalMailAddress(plan.Address); err != nil {
		return mailStoreCopyInvocation{}, fmt.Errorf("copy plan is not valid")
	}
	conf, err := os.ReadFile(mailStoreDovecotConf)
	if err != nil {
		return mailStoreCopyInvocation{}, mailCopyFail(transport.MailCopyCodeStoreUnsupported, "the mail store's settings could not be read")
	}
	configVersion, storageVersion, ok := dovecotVersionLines(conf)
	if !ok {
		return mailStoreCopyInvocation{}, mailCopyFail(transport.MailCopyCodeStoreUnsupported, "the mail store's settings name no version")
	}
	var text strings.Builder
	text.WriteString(configVersion + "\n" + storageVersion + "\n")
	text.WriteString("# CelikPanel: one copy run from another server (removed after the run).\n")
	text.WriteString("!include " + mailStoreDovecotConf + "\n")
	text.WriteString("mail_prefetch_count = 20\n")
	text.WriteString("imapc_host = 127.0.0.1\n")
	text.WriteString("imapc_port = " + strconv.Itoa(plan.GuardPort) + "\n")
	text.WriteString("imapc_ssl = no\n")
	text.WriteString("imapc_user = copy\n")
	text.WriteString("imapc_password = " + plan.Token + "\n")
	text.WriteString("imapc_features = guid-forced\n")
	prefix := strings.TrimSuffix(plan.Layout.Prefix, plan.Layout.Separator)
	if prefix != "" {
		if !mailStoreSafeName(prefix) {
			return mailStoreCopyInvocation{}, mailCopyFail(transport.MailCopyCodeLayoutUnsupported, "the old server's folder prefix cannot be used")
		}
		text.WriteString("imapc_list_prefix = " + prefix + "\n")
	}
	args := []string{mailStoreDoveadm, "-c", filepath.Join(plan.RunDir, plan.RunID+".conf")}
	switch plan.Layout.Separator {
	case ".":
	case "/":
		// The mailbox here takes the old server's separator for this run
		// only; its folders on disk stay as they are (measured).
		args = append(args, "-o", "namespace/inbox/separator=/")
	default:
		return mailStoreCopyInvocation{}, mailCopyFail(transport.MailCopyCodeLayoutUnsupported,
			"the old server separates folder names with a character the copy does not support")
	}
	args = append(args, "sync", "-1", "-R", "-u", plan.Address, "imapc:")
	return mailStoreCopyInvocation{Args: args, ConfigPath: args[2], ConfigText: text.String()}, nil
}

// mailStoreSafeName: a folder prefix that may stand in a settings line.
func mailStoreSafeName(value string) bool {
	if len(value) > 100 {
		return false
	}
	for _, r := range value {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}
