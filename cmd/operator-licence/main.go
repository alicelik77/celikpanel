// Command operator-licence makes the signing key of CelikPanel operator
// licences and signs a licence for one server. It runs on the key holder's
// own computer (Windows first; it builds for Linux too), never on a server and
// never from a release archive. It has no network code.
//
//	operator-licence new-key [--show] [--dir FOLDER]
//	operator-licence sign --machine-id HEX --holder TEXT [--days N] [--show] [--dir FOLDER]
//	operator-licence public [--dir FOLDER]
//
// The passphrase is read only at a terminal: never from an argument, an
// environment variable, a pipe or a file. It is hidden, and new-key asks for
// it twice; with --show (the owner's choice, 15 December 2026) it is visible
// as it is typed and new-key asks once.
//
// CelikPanel operatör lisanslarının imzalama anahtarını yapar ve tek sunucu için
// lisans imzalar. Anahtar sahibinin kendi bilgisayarında çalışır; sunucuda ve
// sürüm arşivinde asla. Ağ kodu yoktur. Parola yalnız gizli terminal isteminden
// okunur.
package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/operatorsign"
)

// DefaultFolderName is the key folder under the user's home, used without
// --dir when no key file of this tool lies beside the program.
const DefaultFolderName = "celikpanel-operator-licence"

// env is what a run may touch, so tests replace the terminal and the clock.
type env struct {
	out, errOut io.Writer
	// prompt reads one passphrase at a hidden prompt; visible reads one line
	// with echo on (--show). Both refuse anything but a terminal, and both
	// answer errInterrupted when the entry is stopped with Ctrl+C.
	prompt  func(label string) ([]byte, error)
	visible func(label string) ([]byte, error)
	now     func() time.Time
	home    func() (string, error)
	// programDir is the folder that holds the running program.
	programDir func() (string, error)
	// onServer reports whether this machine is a CelikPanel server.
	onServer func() bool
	kdf      operatorsign.KDFParams
}

func say(w io.Writer, en, tr string) { fmt.Fprintf(w, "%s\n%s\n", en, tr) }

const usage = `usage / kullanım:
  operator-licence new-key [--show] [--dir FOLDER]
  operator-licence sign --machine-id HEX --holder TEXT [--days N] [--show] [--dir FOLDER]
  operator-licence public [--dir FOLDER]
  --show: the passphrase is visible as you type it / parola yazılırken görünür
`

func main() {
	os.Exit(run(os.Args[1:], defaultEnv()))
}

// defaultEnv is what a real run uses: the terminal, the clock, the home
// folder, the program's folder, the server check and the key cost new-key
// seals with.
func defaultEnv() env {
	return env{out: os.Stdout, errOut: os.Stderr, now: time.Now, home: os.UserHomeDir, programDir: executableDir,
		prompt:   func(label string) ([]byte, error) { return terminalRead(label, false) },
		visible:  func(label string) ([]byte, error) { return terminalRead(label, true) },
		onServer: isCelikPanelServer, kdf: operatorsign.DefaultKDF}
}

func executableDir() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(path), nil
}

// keyBesideProgram is the program's own folder when a key file of this tool
// (the signing key or its public half) is there as a regular file, looked at
// without opening it; otherwise "".
func keyBesideProgram(e env) string {
	dir, err := e.programDir()
	if err != nil || dir == "" {
		return ""
	}
	for _, name := range []string{operatorsign.KeyFileName, operatorsign.PublicFileName} {
		if info, err := os.Lstat(filepath.Join(dir, name)); err == nil && info.Mode().IsRegular() {
			return dir
		}
	}
	return ""
}

// serverPaths are what a CelikPanel installation creates; either one present
// marks a CelikPanel server. Only tests point them elsewhere.
var serverPaths = []string{"/etc/celikpanel", "/opt/celikpanel"}

// isCelikPanelServer: the signing key never belongs on a server.
func isCelikPanelServer() bool {
	if runtime.GOOS == "windows" {
		return false
	}
	for _, path := range serverPaths {
		if _, err := os.Lstat(path); err == nil {
			return true
		}
	}
	return false
}

// visibleNotice is said before a visible prompt.
func visibleNotice(e env) {
	say(e.errOut, "The passphrase will be visible on this screen as you type it. Close this window when you are done.",
		"Parola yazarken bu ekranda görünecek. İşiniz bitince bu pencereyi kapatın.")
}

// stopped: the passphrase entry was stopped with Ctrl+C; nothing was written.
func stopped(e env) int {
	say(e.errOut, stoppedEN, stoppedTR)
	return 130
}

func run(args []string, e env) int {
	if len(args) == 0 {
		fmt.Fprint(e.errOut, usage)
		return 2
	}
	if e.onServer() {
		say(e.errOut, "This is a CelikPanel server. The signing key never belongs on a server: run this tool on your own computer.",
			"Bu bir CelikPanel sunucusu. İmzalama anahtarı sunucuda durmaz: bu aracı kendi bilgisayarınızda çalıştırın.")
		return 1
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(e.errOut)
	dir := flags.String("dir", "", "key folder / anahtar klasörü")
	var machineID, holder *string
	var days *int
	show := new(bool)
	if args[0] == "new-key" || args[0] == "sign" {
		show = flags.Bool("show", false, "the passphrase is visible as you type it / parola yazılırken görünür")
	}
	if args[0] == "sign" {
		machineID = flags.String("machine-id", "", "the server's /etc/machine-id (32 hex) / sunucunun /etc/machine-id değeri")
		holder = flags.String("holder", "", "holder label, shown on the server / sahip adı, sunucuda gösterilir")
		days = flags.Int("days", operatorsign.DefaultDays, "term in days / gün olarak süre")
	}
	switch args[0] {
	case "new-key", "sign", "public":
	default:
		fmt.Fprint(e.errOut, usage)
		return 2
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		fmt.Fprint(e.errOut, usage)
		return 2
	}
	// Without --dir: the program's own folder when its key lies there,
	// otherwise the folder under the home.
	folder := *dir
	if folder == "" {
		folder = keyBesideProgram(e)
	}
	if folder == "" {
		home, err := e.home()
		if err != nil {
			say(e.errOut, "Your home folder could not be found; give a folder with --dir.",
				"Ev klasörünüz bulunamadı; --dir ile bir klasör verin.")
			return 1
		}
		folder = filepath.Join(home, DefaultFolderName)
	}
	if abs, err := filepath.Abs(folder); err == nil {
		folder = abs
	}
	switch args[0] {
	case "new-key":
		return newKey(folder, *show, e)
	case "sign":
		return sign(folder, *machineID, *holder, *days, *show, e)
	default:
		return public(folder, e)
	}
}

func newKey(folder string, show bool, e env) int {
	if err := operatorsign.CheckNewKeyFolder(folder); err != nil {
		if errors.Is(err, operatorsign.ErrExists) {
			say(e.errOut, "A key already exists in "+folder+". new-key never overwrites a key; nothing was changed.",
				folder+" içinde zaten bir anahtar var. new-key bir anahtarın üzerine asla yazmaz; hiçbir şey değişmedi.")
		} else {
			say(e.errOut, "The key folder could not be checked: "+err.Error(), "Anahtar klasörü denetlenemedi: "+err.Error())
		}
		return 1
	}
	var first []byte
	var err error
	if show {
		visibleNotice(e)
		first, err = e.visible("New passphrase (at least 12 characters) / Yeni parola (en az 12 karakter): ")
	} else {
		first, err = e.prompt("New passphrase (hidden, at least 12 characters) / Yeni parola (gizli, en az 12 karakter): ")
	}
	defer operatorsign.Wipe(first)
	if errors.Is(err, errInterrupted) {
		return stopped(e)
	}
	if err != nil {
		say(e.errOut, "The passphrase can only be typed at a terminal; nothing was written.",
			"Parola yalnız bir terminalde yazılabilir; hiçbir şey yazılmadı.")
		return 1
	}
	if !operatorsign.ValidPassphrase(first) {
		say(e.errOut, "The passphrase needs at least 12 characters; nothing was written.",
			"Parola en az 12 karakter olmalı; hiçbir şey yazılmadı.")
		return 1
	}
	if !operatorsign.ASCIIPassphrase(first) {
		say(e.errOut, "Use only English letters, digits and signs in the passphrase; nothing was written.",
			"Parolada yalnız İngilizce harfler, rakamlar ve işaretler kullanın; hiçbir şey yazılmadı.")
		return 1
	}
	if !show {
		second, err := e.prompt("The same passphrase again / Aynı parola yeniden: ")
		defer operatorsign.Wipe(second)
		if errors.Is(err, errInterrupted) {
			return stopped(e)
		}
		if err != nil || !bytes.Equal(first, second) {
			say(e.errOut, "The two passphrases differ; nothing was written.", "İki parola farklı; hiçbir şey yazılmadı.")
			return 1
		}
	}
	publicHex, err := operatorsign.NewKey(folder, first, e.kdf, rand.Reader)
	if err != nil {
		say(e.errOut, "The key was not made: "+err.Error(), "Anahtar yapılmadı: "+err.Error())
		return 1
	}
	say(e.out, "Key file (encrypted): "+filepath.Join(folder, operatorsign.KeyFileName),
		"Anahtar dosyası (şifreli): "+filepath.Join(folder, operatorsign.KeyFileName))
	say(e.out, "Public half: "+filepath.Join(folder, operatorsign.PublicFileName)+"  "+publicHex,
		"Açık yarı: "+filepath.Join(folder, operatorsign.PublicFileName)+"  "+publicHex)
	say(e.out, "Keep copies of the key file and of the passphrase in two separate safe places: without them no new licence can be signed until a new panel release carries a new key.",
		"Anahtar dosyasının ve parolanın kopyalarını iki ayrı güvenli yerde saklayın: onlar olmadan yeni bir panel sürümü yeni anahtarı taşıyana kadar yeni lisans imzalanamaz.")
	return 0
}

func sign(folder, machineID, holder string, days int, show bool, e env) int {
	if machineID == "" || holder == "" {
		say(e.errOut, "sign needs --machine-id (the 32 hex characters of the server's /etc/machine-id) and --holder.",
			"sign için --machine-id (sunucunun /etc/machine-id dosyasındaki 32 onaltılık karakter) ve --holder gerekir.")
		return 2
	}
	if _, err := operatorsign.PublicKey(folder); err != nil {
		say(e.errOut, "No usable key file in "+folder+": "+err.Error(),
			folder+" içinde kullanılabilir anahtar dosyası yok: "+err.Error())
		return 1
	}
	var passphrase []byte
	var err error
	if show {
		visibleNotice(e)
		passphrase, err = e.visible("Passphrase / Parola: ")
	} else {
		passphrase, err = e.prompt("Passphrase (hidden) / Parola (gizli): ")
	}
	defer operatorsign.Wipe(passphrase)
	if errors.Is(err, errInterrupted) {
		return stopped(e)
	}
	if err != nil {
		say(e.errOut, "The passphrase can only be typed at a terminal; nothing was written.",
			"Parola yalnız bir terminalde yazılabilir; hiçbir şey yazılmadı.")
		return 1
	}
	key, err := operatorsign.LoadKey(folder, passphrase)
	defer operatorsign.Wipe(key)
	if err != nil {
		if errors.Is(err, operatorsign.ErrWrongPassphrase) {
			say(e.errOut, "Wrong passphrase; nothing was written.", "Parola yanlış; hiçbir şey yazılmadı.")
		} else {
			say(e.errOut, "The key could not be opened: "+err.Error(), "Anahtar açılamadı: "+err.Error())
		}
		return 1
	}
	licence, err := operatorsign.SignLicence(key, strings.TrimSpace(machineID), holder, days, e.now(), rand.Reader)
	if err != nil {
		say(e.errOut, "Nothing was signed: "+err.Error(), "Hiçbir şey imzalanmadı: "+err.Error())
		return 1
	}
	path, err := operatorsign.WriteLicence(folder, licence)
	if err != nil {
		say(e.errOut, "The licence file could not be written: "+err.Error(), "Lisans dosyası yazılamadı: "+err.Error())
		return 1
	}
	c := licence.Claims
	day := func(t int64) string { return time.Unix(t, 0).UTC().Format("2006-01-02 15:04 UTC") }
	say(e.out, "Server id: "+c.ServerID, "Sunucu kimliği: "+c.ServerID)
	say(e.out, "Valid from "+day(c.IssuedAt)+" until "+day(c.ExpiresAt)+".",
		day(c.IssuedAt)+" ile "+day(c.ExpiresAt)+" arasında geçerli.")
	say(e.out, "Licence file: "+path, "Lisans dosyası: "+path)
	say(e.out, "Paste the block below into the server's root terminal. It places the file; the panel reads it at its next request.",
		"Aşağıdaki bloğu sunucunun root terminaline yapıştırın. Dosyayı yerleştirir; panel bir sonraki istekte okur.")
	fmt.Fprint(e.out, "\n"+operatorsign.InstallBlock(licence)+"\n")
	say(e.out, "If the server's panel then says the file is damaged, copy the licence file above to the server instead, as root, to "+
		operatorsign.ServerLicenseFile+" with owner root, group "+operatorsign.ServerGroup+" and mode 0640.",
		"Sunucudaki panel ardından dosyanın bozuk olduğunu söylerse yukarıdaki lisans dosyasını bunun yerine root olarak sunucuya "+
			operatorsign.ServerLicenseFile+" adıyla kopyalayın: sahibi root, grubu "+operatorsign.ServerGroup+", izni 0640 olsun.")
	return 0
}

func public(folder string, e env) int {
	publicHex, err := operatorsign.PublicKey(folder)
	if err != nil {
		say(e.errOut, "No usable key file in "+folder+": "+err.Error(),
			folder+" içinde kullanılabilir anahtar dosyası yok: "+err.Error())
		return 1
	}
	fmt.Fprintln(e.out, publicHex)
	return 0
}
