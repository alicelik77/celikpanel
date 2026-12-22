package support

import (
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Config is read from environment values once, at start (Load). Where to listen and under which addresses
// to answer must be right, or the program does not start; every other missing or wrong value closes the
// part that needs it and is named on the desk and in the log.
//
//	SUPPORT_SOCKET        listen on a Unix socket at this path (HOST and PORT are not used then)
//	HOST, PORT            else: listen here (HOST=127.0.0.1)
//	SUPPORT_PATH          the English pages and everything both languages share, e.g. /support/
//	SUPPORT_PATH_TR       the Turkish pages, e.g. /tr/destek/; given together with SUPPORT_PATH. Without the
//	                      two: / and /tr/. Nothing answers outside them
//	SUPPORT_ADDRESS       the site's own address without a path, e.g. https://example.test: the links in mails
//	SMTP_USER             the mailbox the program signs in as; also the From address
//	SMTP_PASSWORD         that mailbox's password (secret)
//	SMTP_TLS_NAME         the name on the mail server's certificate; the password is sent only over TLS to it
//	SMTP_ADDR             the mail server (default 127.0.0.1:587; port 465 means TLS from the first byte)
//	SUPPORT_TO            the operator's address, the one recipient of the notices
//	DESK_PASSWORD         the password of the desk, at least 7 characters (secret)
//	DESK_LANGUAGE         en or tr: the desk before a language is picked there, and the notices (default en)
//	KEEP_CLOSED_DAYS      a report is deleted this many days after it was closed (default 365)
//	KEEP_SUSPICIOUS_DAYS  a suspicious report is deleted this many days after it arrived (default 90)
//	DATA_LIMIT_MB         the most all data together may take (default 1024)
//	REQUEST_LIMIT_KB      the largest request the web server in front lets through (default 1024, Nginx's own
//	                      default); the form's page makes pictures small enough for it before it sends them
//	DATA_DIR              the program's own data (default: data beside bin). Nothing else is read or written
type Config struct {
	Socket  string // the Unix socket; "" means Listen
	Listen  string // host:port
	BaseEN  string // without the last slash: "" is the root
	BaseTR  string
	DataDir string
	Address string // "" while SUPPORT_ADDRESS is missing or wrong

	To           string // "" while SUPPORT_TO is missing or wrong
	SMTPAddr     string
	SMTPTLSName  string
	SMTPUser     string
	SMTPPassword string
	ImplicitTLS  bool

	DeskPassword string
	DeskLanguage string

	KeepClosedDays int
	KeepHeldDays   int
	DataLimit      int64 // bytes, all data together
	HeldDataLimit  int64 // bytes, suspicious reports

	MailProblems   []string // why no mail can be sent at all, e.g. "missing=SMTP_PASSWORD"
	NoticeProblems []string // why no notice goes to the operator
	DeskProblems   []string // why the desk is closed
	OtherProblems  []string // links left out of mails, or a wrong value in whose place the default is used

	PerAddressPerHour  int // accepted reports from one address in an hour, held ones included
	TotalPerHour       int // reports for the list, from everybody
	TotalPerDay        int
	HeldPerAddress     int // held (suspicious) reports from one address in an hour
	HeldPerHour        int
	HeldPerDay         int
	HeldMax            int // held reports kept at one time
	ListMax            int // reports in the list at one time
	MessagesPerHour    int // further messages from one address in an hour
	MessagesPerReport  int
	PicturesPerHour    int // pictures of one address looked at in an hour, refused ones included
	PicturesPerHourAll int
	RepliesPerDay      int // answers sent by e-mail in 24 hours
	MinElapsed         time.Duration
	MaxBody            int64         // one request, all of it
	SlotWait           time.Duration // how long a form waits for its turn
	SendTimeout        time.Duration
	TicketLife         time.Duration
	WorkParts          int // the page's silent computation: this many answers ...
	WorkBits           int // ... each with this many leading zero bits
}

const (
	defaultSMTP     = "127.0.0.1:587"
	minDeskPassword = 7 // the owner's choice; the limits on wrong tries (desk.go) are strict for it
)

func defaultLimits(c *Config) {
	c.BaseEN, c.BaseTR = "", "/tr"
	c.DeskLanguage = "en"
	c.KeepClosedDays = 365
	c.KeepHeldDays = 90
	c.setDataLimit(1024)
	c.PerAddressPerHour = 5
	c.TotalPerHour = 30
	c.TotalPerDay = 100
	c.HeldPerAddress = 3
	c.HeldPerHour = 20
	c.HeldPerDay = 50
	c.HeldMax = 300
	c.ListMax = 5000
	c.MessagesPerHour = 10
	c.MessagesPerReport = 20
	c.PicturesPerHour = 30
	c.PicturesPerHourAll = 300
	c.RepliesPerDay = 20
	c.MinElapsed = 3 * time.Second
	c.MaxBody = 1 << 20
	c.SlotWait = 20 * time.Second
	c.SendTimeout = 25 * time.Second
	c.TicketLife = 12 * time.Hour
	c.WorkParts = 8 // several small answers take a steadier time than one large one
	c.WorkBits = 14
}

func (c *Config) setDataLimit(mb int) {
	c.DataLimit = int64(mb) << 20
	c.HeldDataLimit = c.DataLimit / 5
}

// pictureRoom is what is left of one request for the pictures together, beside the longest texts.
func (c Config) pictureRoom() int64 { return c.MaxBody - 100<<10 }

func (c Config) mailOK() bool    { return len(c.MailProblems) == 0 }
func (c Config) noticesOK() bool { return c.mailOK() && len(c.NoticeProblems) == 0 }

// Load reads the settings; get gives the value of a name, or "" (os.Getenv).
func Load(get func(string) string) (Config, error) {
	var c Config
	defaultLimits(&c)
	val := func(key, def string) string {
		if v := strings.TrimSpace(get(key)); v != "" {
			return v
		}
		return def
	}
	if c.Socket = val("SUPPORT_SOCKET", ""); c.Socket == "" {
		port := val("PORT", "")
		if port == "" {
			return c, errors.New("missing=PORT")
		}
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return c, errors.New("invalid=PORT")
		}
		c.Listen = net.JoinHostPort(val("HOST", "127.0.0.1"), port)
	} else if !filepath.IsAbs(c.Socket) {
		return c, errors.New("invalid=SUPPORT_SOCKET")
	}
	if en, tr := val("SUPPORT_PATH", ""), val("SUPPORT_PATH_TR", ""); en != "" || tr != "" {
		switch {
		case !basePath.MatchString(en):
			return c, errors.New("invalid=SUPPORT_PATH")
		case !basePath.MatchString(tr) || tr == en || strings.HasPrefix(en, tr) || strings.HasPrefix(tr, en):
			return c, errors.New("invalid=SUPPORT_PATH_TR")
		}
		c.BaseEN, c.BaseTR = strings.TrimSuffix(en, "/"), strings.TrimSuffix(tr, "/")
	}
	c.DataDir = val("DATA_DIR", filepath.Join(appFolder(), "data"))

	switch address := val("SUPPORT_ADDRESS", ""); {
	case address == "":
		c.OtherProblems = append(c.OtherProblems, "missing=SUPPORT_ADDRESS")
	default:
		var ok bool
		if c.Address, ok = parseSiteAddress(address); !ok {
			c.OtherProblems = append(c.OtherProblems, "invalid=SUPPORT_ADDRESS")
		}
	}

	c.SMTPUser = val("SMTP_USER", "")
	c.SMTPPassword = get("SMTP_PASSWORD")
	c.SMTPTLSName = val("SMTP_TLS_NAME", "")
	switch {
	case c.SMTPUser == "":
		c.MailProblems = append(c.MailProblems, "missing=SMTP_USER")
	case !validAddress(c.SMTPUser):
		c.MailProblems = append(c.MailProblems, "invalid=SMTP_USER")
	}
	if c.SMTPPassword == "" {
		c.MailProblems = append(c.MailProblems, "missing=SMTP_PASSWORD")
	}
	switch {
	case c.SMTPTLSName == "":
		c.MailProblems = append(c.MailProblems, "missing=SMTP_TLS_NAME")
	case !validHostName(c.SMTPTLSName):
		c.MailProblems = append(c.MailProblems, "invalid=SMTP_TLS_NAME")
	}
	c.SMTPAddr = val("SMTP_ADDR", defaultSMTP)
	if _, smtpPort, err := net.SplitHostPort(c.SMTPAddr); err != nil {
		c.MailProblems = append(c.MailProblems, "invalid=SMTP_ADDR")
	} else {
		c.ImplicitTLS = smtpPort == "465"
	}
	switch to := val("SUPPORT_TO", ""); {
	case to == "":
		c.NoticeProblems = append(c.NoticeProblems, "missing=SUPPORT_TO")
	case !validAddress(to):
		c.NoticeProblems = append(c.NoticeProblems, "invalid=SUPPORT_TO")
	default:
		c.To = to
	}

	switch c.DeskPassword = get("DESK_PASSWORD"); {
	case c.DeskPassword == "":
		c.DeskProblems = append(c.DeskProblems, "missing=DESK_PASSWORD")
	case utf8.RuneCountInString(c.DeskPassword) < minDeskPassword:
		c.DeskProblems = append(c.DeskProblems, "short=DESK_PASSWORD")
	}
	switch l := strings.ToLower(val("DESK_LANGUAGE", c.DeskLanguage)); l {
	case "en", "tr":
		c.DeskLanguage = l
	default:
		c.OtherProblems = append(c.OtherProblems, "invalid=DESK_LANGUAGE")
	}

	number := func(key string, low, high int, set func(int)) {
		v := val(key, "")
		if v == "" {
			return
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < low || n > high {
			c.OtherProblems = append(c.OtherProblems, "invalid="+key)
			return
		}
		set(n)
	}
	number("KEEP_CLOSED_DAYS", 1, 3650, func(n int) { c.KeepClosedDays = n })
	number("KEEP_SUSPICIOUS_DAYS", 1, 3650, func(n int) { c.KeepHeldDays = n })
	number("DATA_LIMIT_MB", 50, 100000, c.setDataLimit)
	number("REQUEST_LIMIT_KB", 512, 8192, func(n int) { c.MaxBody = int64(n) << 10 })
	return c, nil
}

// basePath is an address of the site as it is given in a setting: both slashes, plain words between.
var basePath = regexp.MustCompile(`^(?:/[a-z0-9]+(?:-[a-z0-9]+)*)+/$`)

// parseSiteAddress takes "https://name" (http only on this machine, for a trial) and gives it back
// without a trailing slash.
func parseSiteAddress(s string) (string, bool) {
	u, err := url.Parse(strings.TrimSuffix(strings.ToLower(s), "/"))
	if err != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && loopbackHost(u.Host)) {
		return "", false
	}
	if !loopbackHost(u.Host) && !validHostName(u.Hostname()) {
		return "", false
	}
	return u.Scheme + "://" + u.Host, true
}

// appFolder is the folder that holds bin/ with this program; where the program is not in a bin/ folder,
// it is the working folder (the hosting panel starts the program in the app folder).
func appFolder() string {
	if exe, err := os.Executable(); err == nil {
		if dir := filepath.Dir(exe); filepath.Base(dir) == "bin" {
			return filepath.Dir(dir)
		}
	}
	return "."
}

func validHostName(s string) bool {
	if len(s) > 253 || !strings.Contains(s, ".") {
		return false
	}
	for _, label := range strings.Split(s, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return true
}

var localPart = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+/=?^_`{|}~-]+(\\.[A-Za-z0-9!#$%&'*+/=?^_`{|}~-]+)*$")

// validAddress accepts an ordinary address: local@domain.tld, ASCII only, no name, no comment.
func validAddress(s string) bool {
	if len(s) > 254 {
		return false
	}
	at := strings.LastIndexByte(s, '@')
	if at < 1 {
		return false
	}
	local, domain := s[:at], s[at+1:]
	if len(local) > 64 || !localPart.MatchString(local) || !validHostName(domain) {
		return false
	}
	tld := domain[strings.LastIndexByte(domain, '.')+1:]
	return len(tld) >= 2 && !strings.ContainsAny(tld, "0123456789")
}
