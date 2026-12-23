package services

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// What a site's PHP mail() answers when the mail server refuses the message
// (23 Dec 2026; D-046's amendment of that date).
//
// Sites may not send without a mailbox's password, and the server's sendmail
// refuses them (D-046). Postfix's sendmail then ends with status 75, "try
// again later", and PHP's mail() counts 75 as sent: the script heard true and
// the visitor read "sent" for a message nobody has. One line of the site's
// pool turns every failure into status 1, which mail() answers with false. An
// accepted message is handed over exactly as before, and nothing is allowed
// or refused here: that stays the mail server's own setting.
//
// The line is ordinary PHP-FPM configuration that starts the server's own
// sendmail through perl, which every Debian and Ubuntu has (perl-base is
// Essential). No CelikPanel program is part of it, so it keeps working when
// the panel is removed (D-022).
//
// Why perl and not `/bin/sh -c '... "$@" || exit 1'`: mail libraries read
// ini_get('sendmail_path') and run it themselves, passed through
// escapeshellcmd(), which breaks the $ and | of that form (measured: the
// message went out with the wrong sender). This command holds no character
// escapeshellcmd() touches.
//
// The owner's own sendmail_path wins: one in the pool is an owner's edit of
// the file (D-031), and while one stands in the version's php.ini or its
// conf.d folder CelikPanel writes no line.
//
// Posta sunucusu iletiyi reddedince Postfix'in sendmail'i 75 ile biter ve PHP
// bunu "gönderildi" sayar. Havuzdaki tek satır her hatayı 1'e çevirir; mail()
// o zaman false der ve form kendi hatasını gösterebilir. Neyin
// gönderilebileceği değişmez. Sahibin kendi sendmail_path'i korunur.

const sitePHPMailComment = "; PHP's mail() answers \"not sent\" when the mail server refuses the message, so a contact form can show its error.\n" +
	"; A sendmail_path of your own in php.ini or its conf.d folder wins: CelikPanel then takes this line away.\n" +
	"; Posta sunucusu iletiyi reddedince PHP mail() \"gönderilmedi\" der; php.ini'deki kendi sendmail_path'iniz geçerli olur.\n"

// sitePHPMailPerl runs the command. A server without it (Arch does not promise
// it) gets no line: mail() would otherwise fail for accepted messages too.
var sitePHPMailPerl = "/usr/bin/perl"

// sitePHPMailLine is the pool line. What PHP appends after the command
// (mail()'s fifth argument, which PHP has already escaped for the shell)
// reaches sendmail word by word: system with a list starts no shell.
func sitePHPMailLine() string {
	return `php_admin_value[sendmail_path] = "/usr/bin/perl -e 'exit 1 if system @ARGV' ` + localMailSubmitCommand + `"`
}

// sitePHPMailWanted is the line a pool at this PHP version should carry now
// ("" while the owner has a sendmail_path of their own).
func sitePHPMailWanted(version string) string {
	if info, err := os.Stat(sitePHPMailPerl); err != nil || !info.Mode().IsRegular() || ownerSetsPHPSendmailPath(version) {
		return ""
	}
	return sitePHPMailLine()
}

// sitePHPMailBlock is that line with its comment, as the pool's text has it.
func sitePHPMailBlock(version string) string {
	line := sitePHPMailWanted(version)
	if line == "" {
		return ""
	}
	return sitePHPMailComment + line + "\n"
}

// sitePHPMailDue says whether CelikPanel's unchanged pool text does not carry
// the mail line it should have now. A file the owner changed is never due.
func sitePHPMailDue(state string, content []byte, version string) bool {
	if state != transport.SiteFileManagedUnchanged {
		return false
	}
	var held []string
	for _, raw := range strings.Split(string(content), "\n") {
		line := strings.TrimSpace(raw)
		if key, _, ok := configPair(line); ok && (key == "php_admin_value[sendmail_path]" || key == "php_value[sendmail_path]") {
			held = append(held, line)
		}
	}
	return strings.Join(held, "\n") != sitePHPMailWanted(version)
}

// ownerSetsPHPSendmailPath reads whether the version's php.ini or a file of
// its conf.d folder sets sendmail_path. A file that is there but cannot be
// read counts as set: what it holds is not known, so nothing is written over
// it.
func ownerSetsPHPSendmailPath(version string) bool {
	ini := phpINIPath(version)
	files := []string{ini}
	entries, err := os.ReadDir(filepath.Join(filepath.Dir(ini), "conf.d"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return true
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".ini") {
			files = append(files, filepath.Join(filepath.Dir(ini), "conf.d", entry.Name()))
		}
	}
	for _, file := range files {
		// conf.d holds links into mods-available: read through them, as PHP
		// does (only root writes there).
		content, err := os.ReadFile(file)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return true
		}
		for _, line := range strings.Split(string(content), "\n") {
			key, _, ok := strings.Cut(line, "=")
			if ok && strings.TrimSpace(key) == "sendmail_path" {
				return true
			}
		}
	}
	return false
}
