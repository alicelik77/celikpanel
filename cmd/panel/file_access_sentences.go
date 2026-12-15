package main

import (
	"path"
	"regexp"
	"strings"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The file access answers of the Panel (reviews A-M1 and B-S4, 14 December
// 2026). The Agent describes each planned change by kind, target, action and
// detail: an operator's words, with paths on the server, unit names and
// English. The Panel names the plain sentence of each change itself ("say",
// the screen's catalogue key without its "filechg." prefix, and its values),
// so that a caller who is not the administrator gets the sentence and never
// the target, the detail, the account's root or the Agent's words. The
// administrator gets everything, as before.
//
// Dosya erişimi yanıtları: Panel her değişikliğin düz cümlesini kendisi
// adlandırır; yönetici olmayan kişi sunucudaki yolu, birim adını ya da
// Agent'ın İngilizce sözlerini hiç almaz. Yönetici her şeyi alır.

// fileAccessChangeView is one planned change as an answer carries it.
type fileAccessChangeView struct {
	Kind   string            `json:"kind"`
	Target string            `json:"target,omitempty"`
	Action string            `json:"action"`
	Detail string            `json:"detail,omitempty"`
	Say    string            `json:"say"`
	Vars   map[string]string `json:"vars,omitempty"`
}

// fileAccessJailMissing is the Agent's detail for the jail's programs this
// server lacks (cmd/agent/file_access.go); the names that follow are program
// names, never paths.
const fileAccessJailMissing = "not on this server: "

var fileAccessLeadingCount = regexp.MustCompile(`^\d+`)

// fileAccessChangeSay names the sentence of one change: the same choice the
// screen made from the Agent's words before (web/src/lib/fileAccessChanges.ts).
// username is the site's own account; enabling whether the change leaves its
// access open.
func fileAccessChangeSay(change transport.FileAccessChange, username string, enabling bool) (string, map[string]string) {
	kind, target, action, detail := change.Kind, change.Target, change.Action, change.Detail
	name := target
	if name == "" {
		name = username
	}
	named := func(value string) map[string]string { return map[string]string{"name": value} }
	switch kind {
	case "file":
		if action != "create" && action != "update" && action != "remove" {
			return "other", nil
		}
		switch {
		case target == fileaccess.SSHDropInPath:
			if enabling && action != "remove" {
				return "sftpOpen", named(username)
			}
			return "sftpClosed", named(username)
		case strings.HasPrefix(target, fileaccess.KeysDir+"/"):
			account := path.Base(target)
			if action == "remove" {
				return "keysRemoved", named(account)
			}
			return "keysSaved", map[string]string{"name": account, "count": fileAccessLeadingCount.FindString(detail)}
		case target == fileaccess.VsftpdConfPath:
			return "ftpServer", nil
		case target == fileaccess.VsftpdPAMPath:
			return "ftpSignIn", nil
		case target == fileaccess.VsftpdUserList:
			return "ftpList", nil
		case strings.HasPrefix(target, fileaccess.VsftpdUserConfDir+"/"):
			if action == "remove" {
				return "ftpRemoved", nil
			}
			if strings.HasPrefix(detail, "FTP login ") {
				return "ftpLogin", named(path.Base(target))
			}
			return "ftpFolder", named(path.Base(target))
		case target == fileaccess.Fail2banJailPath:
			return "fail2ban", nil
		}
		return "file", nil
	case "account":
		switch action {
		case "remove":
			return "accountGone", named(name)
		case "keep":
			return "accountKept", named(name)
		case "unknown":
			return "accountUnknown", named(name)
		case "set":
		default:
			return "other", nil
		}
		switch {
		case strings.HasPrefix(detail, "group "):
			return "group", named(name)
		case strings.HasPrefix(detail, "login shell "):
			if strings.TrimSpace(strings.TrimPrefix(detail, "login shell ")) == fileaccess.NoLoginShell {
				return "shellClosed", named(name)
			}
			return "shellOpen", named(name)
		case detail == "new password":
			return "passwordSaved", named(name)
		case detail == "password locked":
			return "passwordLocked", named(name)
		case detail == "password unlocked":
			return "passwordUnlocked", named(name)
		case detail == "empty password replaced by no password":
			return "passwordEmpty", named(name)
		case strings.HasPrefix(detail, "password removed"):
			return "passwordRemoved", named(name)
		case detail == "locked account opened for keys only":
			return "keysOnly", named(name)
		}
		return "account", named(name)
	case "view":
		// The target is the account's own root, named after the account: the
		// site's own, or one that is gone (review A-M2 a).
		owner := username
		if target != "" {
			owner = path.Base(target)
		}
		switch action {
		case "create":
			return "viewMade", named(owner)
		case "update":
			return "viewChecked", named(owner)
		case "remove":
			return "viewRemoved", named(owner)
		case "keep":
			return "viewKept", named(owner)
		}
		return "other", nil
	case "jail":
		switch action {
		case "remove":
			return "jailRemoved", nil
		case "update":
			return "jailUpdate", nil
		case "keep":
			if names := strings.TrimSpace(strings.TrimPrefix(detail, fileAccessJailMissing)); strings.HasPrefix(detail, fileAccessJailMissing) && names != "" {
				return "jailMissing", map[string]string{"names": names}
			}
		}
		return "jail", nil
	case "service":
		fail2ban := strings.HasPrefix(target, "fail2ban")
		ftp := strings.HasPrefix(target, "vsftpd")
		switch {
		case action == "keep" && ftp:
			return "ftpKept", nil
		case action == "keep" && fail2ban:
			return "fail2banKept", nil
		case action == "restart" && ftp:
			return "ftpRestart", nil
		case action == "reload" && fail2ban:
			return "fail2banReload", nil
		case action == "reload" && (target == "ssh.service" || target == "sshd.service"):
			return "sshReload", nil
		}
		return "service", nil
	}
	return "other", nil
}

// fileAccessChangesFor is the change list of an answer: every change with its
// sentence; target and detail only for the administrator. own (D-053, 14
// December 2026, review S4) are the accounts of the request's own
// subscription, read from the Panel's rows: for a caller who is not the
// administrator, a change that names another account (the clean-up of a gone
// account of another subscription, which still happens) is left out of the
// answer. The administrator reads every change.
func fileAccessChangesFor(changes []transport.FileAccessChange, username string, enabling, admin bool, own map[string]bool) []fileAccessChangeView {
	out := make([]fileAccessChangeView, 0, len(changes))
	for _, change := range changes {
		say, vars := fileAccessChangeSay(change, username, enabling)
		if !admin {
			if named, ok := vars["name"]; ok && !own[named] {
				continue
			}
		}
		view := fileAccessChangeView{Kind: change.Kind, Action: change.Action, Say: say, Vars: vars}
		if admin {
			view.Target, view.Detail = change.Target, change.Detail
		}
		out = append(out, view)
	}
	return out
}

// fileAccessStateFor is the account's state as an answer carries it: without
// the account's root on the server and without the Agent's words for a
// caller who is not the administrator.
func fileAccessStateFor(state transport.FileAccessStateResponse, admin bool) transport.FileAccessStateResponse {
	if !admin {
		state.Account.ChrootDir = ""
		state.Error = ""
		// The caller who pressed reads a refusal in the answer; the standing
		// note of the last refused change is the administrator's.
		state.Account.LastRefused = ""
	}
	return state
}
