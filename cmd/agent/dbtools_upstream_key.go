package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/loopbackowner"
)

// The database tools' local server answers only the panel (slice C2,
// 1 December 2026; design addendum Point 2, option 2D, and Point 3, the
// Agent's part).
//
// Until this slice the loopback nginx server of phpMyAdmin and phpPgAdmin
// (127.0.0.1:8306, dbtools_rpc.go) answered every local account: a hosted
// site's program, a PHP site, a scheduled task reached the tools' own sign-in
// pages with no panel sign-in, licence, suspension or limit in front. Now:
//
//   - The Agent makes a key: 32 random bytes, written as 64 hexadecimal
//     characters to /etc/celikpanel/dbtools-upstream.key, mode 0640, owner
//     root, group celikpanel (the panel's own group; the panel's unit runs
//     as celikpanel:celikpanel and already reads agent.token, 0640, in the
//     same folder, which its unit leaves readable: ProtectSystem=strict makes
//     /etc read-only, not hidden). A key lives only as long as the keyed form
//     it was written for (second fix round, point 1): a new key is made
//     whenever a form that does not check it (an earlier form, or no file)
//     becomes the keyed form, and when the side doors step puts an earlier
//     form back after nginx had loaded the keyed one (renewDBToolsKey); a
//     keyed form that is only rewritten (a tool installed, removed or moved,
//     its optional lines changed) keeps its key. A missing file is made
//     again, a file that is not exactly so (another
//     mode, owner or group, not a plain file, empty, not a key) is never
//     used and never replaced by itself: nothing keyed is written and
//     Problems now says what the server owner does.
//   - The tools' file, in its keyed form (renderDBToolsKeyedConfig), is
//     written 0600 root (webmail's file is the precedent) and refuses with
//     403 every request whose X-CelikPanel-Tools header is not the key, at
//     the server level: nginx runs a server's rewrite directives before it
//     looks for a location (ngx_http_rewrite_module, "the directives of this
//     module specified on the server level are executed sequentially;
//     repeatedly: a location is searched ..."), so no location, static file
//     or PHP of the tools is reached without it, and an internal redirect
//     (index) starts again at the same phase.
//   - PHP never receives the header: every location that hands a request to
//     PHP sets fastcgi_param HTTP_X_CELIKPANEL_TOOLS "". nginx leaves out a
//     request header whose name, lower-cased with "-" as "_", is the name of
//     a fastcgi_param that begins with HTTP_ (ngx_http_fastcgi_module.c,
//     ngx_http_fastcgi_init_params and ngx_http_fastcgi_create_request; the
//     same code in nginx 1.24 and 1.26, the versions Ubuntu 24.04 and Debian
//     13 ship), so the script receives the empty value only.
//   - The key is never logged and never put in an error, a Problems line,
//     an RPC answer or evidence: every text that could carry nginx's own
//     words about the file passes redactDBToolsKey.
//
// Veritabanı araçlarının yerel sunucusu yalnız paneli yanıtlar: anahtar
// (0640 root:celikpanel) yalnız kendisi için yazıldığı anahtarlı biçim kadar
// yaşar, araçların dosyası 0600 root olur ve anahtarı taşımayan her isteği
// konum aranmadan 403 ile geri çevirir; anahtarlı biçimin PHP'si anahtarı
// hiç almaz; anahtar hiçbir günlüğe, hataya ya da yanıta girmez.

const (
	// dbToolsKeyHeader is the header the panel's door and the Agent's own
	// check send; dbToolsKeyVariable is nginx's name for it.
	dbToolsKeyHeader   = "X-CelikPanel-Tools"
	dbToolsKeyVariable = "$http_x_celikpanel_tools"
	// dbToolsKeyParam is the FastCGI parameter nginx would pass the header
	// as; the keyed form sets it empty.
	dbToolsKeyParam = "HTTP_X_CELIKPANEL_TOOLS"
	// dbToolsKeyRefusedText is the body of the server's 403 for a missing or
	// wrong key: the panel's door tells it from a tool's own 403 by it (it
	// holds no secret).
	dbToolsKeyRefusedText = "celikpanel-dbtools-key-refused"
	// dbToolsKeyedMark marks every answer of the keyed form, its 403 too
	// (first fix round, point 3): the server level's add_header ... always
	// is inherited by the key check's if block and by every location, none
	// of which has an add_header of its own. The panel's door and the
	// Agent's check stop sending the key after an answer without it; the
	// door strips every X-CelikPanel-* header outward.
	dbToolsKeyedMark     = "X-CelikPanel-Tools-Keyed"
	dbToolsKeyedMarkLine = "add_header " + dbToolsKeyedMark + " 1 always;"
	// The two lines the keyed form adds only where the server's owner set no
	// such value at nginx's http level (dbtools_upstream_limits.go).
	dbToolsBodyLimitLine   = "client_max_body_size 8m;"
	dbToolsReadTimeoutLine = "fastcgi_read_timeout 300s;"
	// dbToolsKeyGroup is the panel's own group.
	dbToolsKeyGroup = "celikpanel"
)

// dbToolsKeyPath is a variable so tests can point it at a temporary tree.
var dbToolsKeyPath = "/etc/celikpanel/dbtools-upstream.key"

var (
	dbToolsKeyText = regexp.MustCompile(`^[0-9a-f]{64}$`)
	// dbToolsKeyIfLine reads the key of a keyed form (the server level line).
	dbToolsKeyIfLine = regexp.MustCompile(`(?m)^    if \(\$http_x_celikpanel_tools != "([0-9a-f]{64})"\) \{$`)
	// dbToolsHexRun is any run of 64 hexadecimal characters: scrubbed from
	// every text about the tools' file that leaves the Agent.
	dbToolsHexRun = regexp.MustCompile(`[0-9a-fA-F]{64}`)
)

// errDBToolsKey says why the key file cannot be used. Its text names the
// file and the one action, never the key.
type errDBToolsKey struct {
	Path   string
	Reason string
}

func (e *errDBToolsKey) Error() string {
	return fmt.Sprintf("the database tools' key file %s %s, so CelikPanel does not use it and does not write the tools' keyed web server file; the server owner deletes that file (CelikPanel then makes a new one), then the administrator presses Try again", e.Path, e.Reason)
}

// errDBToolsKeyWrite: CelikPanel could not WRITE the key file (a full or
// read-only disk). It is not a bad key file (third fix round, point 5(a)):
// nothing is to be deleted; its text gives the cause as the system gave it
// and the server owner's action, never the key.
type errDBToolsKeyWrite struct {
	Path  string
	Cause string
}

func (e *errDBToolsKeyWrite) Error() string {
	return fmt.Sprintf("CelikPanel could not write the database tools' key file %s (%s); the server owner frees space on the disk or makes /etc/celikpanel writable, then the administrator presses Try again", e.Path, e.Cause)
}

// dbToolsKeyOps is the key file's seam; production fills it with host
// operations, tests with a temporary tree and recorders.
type dbToolsKeyOps struct {
	path     string
	lstat    func(string) (os.FileInfo, error)
	readFile func(string) ([]byte, error)
	owner    func(os.FileInfo) (uid, gid uint32, ok bool)
	panelGID func() (uint32, error)
	// write publishes the file atomically: mode 0640, owner root, group gid.
	write  func(path string, content []byte, gid uint32) error
	random io.Reader
}

func hostDBToolsKeyOps() dbToolsKeyOps {
	return dbToolsKeyOps{
		path:     dbToolsKeyPath,
		lstat:    os.Lstat,
		readFile: os.ReadFile,
		owner:    fileOwnerIDs,
		panelGID: lookupPanelGroupID,
		write: func(path string, content []byte, gid uint32) error {
			return secureWriteConfigOwnedBy(path, content, 0o640, 0, gid)
		},
		random: rand.Reader,
	}
}

// lookupPanelGroupID is the celikpanel group's id.
func lookupPanelGroupID() (uint32, error) {
	group, err := user.LookupGroup(dbToolsKeyGroup)
	if err != nil {
		return 0, err
	}
	gid, err := strconv.ParseUint(group.Gid, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(gid), nil
}

// readDBToolsKey reads the key file. exists is false (and err nil) only when
// it is missing; a file that is there and not exactly as CelikPanel writes it
// is an *errDBToolsKey.
func readDBToolsKey(ops dbToolsKeyOps) (key string, exists bool, err error) {
	bad := func(format string, args ...any) (string, bool, error) {
		return "", true, &errDBToolsKey{Path: ops.path, Reason: fmt.Sprintf(format, args...)}
	}
	info, err := ops.lstat(ops.path)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return bad("could not be read (%v)", err)
	}
	if !info.Mode().IsRegular() {
		return bad("is not a plain file")
	}
	if perm := info.Mode().Perm(); perm != 0o640 {
		return bad("has mode %04o instead of 0640 (readable by root and the panel only)", uint32(perm))
	}
	uid, gid, ok := ops.owner(info)
	if !ok {
		return bad("has an owner that could not be read")
	}
	if uid != 0 {
		return bad("is not owned by root")
	}
	want, err := ops.panelGID()
	if err != nil {
		return bad("could not be checked: the group %s could not be found (%v)", dbToolsKeyGroup, err)
	}
	if gid != want {
		return bad("is not in the group %s", dbToolsKeyGroup)
	}
	data, err := ops.readFile(ops.path)
	if err != nil {
		return bad("could not be read (%v)", err)
	}
	text := strings.TrimSuffix(string(data), "\n")
	if strings.TrimSpace(text) == "" {
		return bad("is empty")
	}
	if !dbToolsKeyText.MatchString(text) {
		return bad("does not hold a key in CelikPanel's form")
	}
	return text, true, nil
}

// ensureDBToolsKey answers the key, making it when the file is missing: once,
// from 32 random bytes, read back before it is used. A file that is there and
// bad is never replaced here.
func ensureDBToolsKey(ops dbToolsKeyOps) (key string, created bool, err error) {
	key, exists, err := readDBToolsKey(ops)
	if err != nil || exists {
		return key, false, err
	}
	key, err = makeDBToolsKey(ops)
	return key, err == nil, err
}

// renewDBToolsKey replaces the key file's key with a new one (second fix
// round, point 1): a key lives only as long as the keyed form it was written
// for. It runs when a form that does not check the key (an earlier form, or
// no file) is turned into the keyed form, and when the side doors step puts
// an earlier form back after nginx had loaded the keyed one, so the key the
// panel's door may still send once to the earlier form's PHP is worth
// nothing. A key file that is there and bad is never replaced here either.
func renewDBToolsKey(ops dbToolsKeyOps) (string, error) {
	if _, _, err := readDBToolsKey(ops); err != nil {
		return "", err
	}
	return makeDBToolsKey(ops)
}

// makeDBToolsKey writes a new key to the key file (0640 root:celikpanel,
// atomically) and reads it back.
func makeDBToolsKey(ops dbToolsKeyOps) (string, error) {
	gid, err := ops.panelGID()
	if err != nil {
		return "", &errDBToolsKey{Path: ops.path, Reason: fmt.Sprintf("could not be made: the group %s could not be found (%v)", dbToolsKeyGroup, err)}
	}
	raw := make([]byte, 32)
	if _, err := io.ReadFull(ops.random, raw); err != nil {
		return "", &errDBToolsKey{Path: ops.path, Reason: fmt.Sprintf("could not be made: no random bytes (%v)", err)}
	}
	made := hex.EncodeToString(raw)
	if err := ops.write(ops.path, []byte(made+"\n"), gid); err != nil {
		return "", &errDBToolsKeyWrite{Path: ops.path, Cause: redactDBToolsKey(err.Error(), made)}
	}
	again, _, err := readDBToolsKey(ops)
	if err != nil {
		return "", err
	}
	if again != made {
		return "", &errDBToolsKey{Path: ops.path, Reason: "did not read back as it was written"}
	}
	return made, nil
}

// redactDBToolsKey removes the key, and any run of 64 hexadecimal characters,
// from a text that leaves the Agent (nginx's own words about the file, an
// error of a write).
func redactDBToolsKey(text, key string) string {
	if key != "" {
		text = strings.ReplaceAll(text, key, "[key]")
	}
	return dbToolsHexRun.ReplaceAllString(text, "[key]")
}

// dbToolsServerLimits are the keyed form's optional lines.
type dbToolsServerLimits struct {
	BodyLimit   bool // client_max_body_size 8m;
	ReadTimeout bool // fastcgi_read_timeout 300s;
}

// renderDBToolsKeyedConfig is the tools' server in its keyed form (slice C2).
// The key check is the first thing in the server block; every location that
// hands a request to PHP blanks the key's parameter and says HTTPS is on.
func renderDBToolsKeyedConfig(tools []string, roots, sockets map[string]string, key string, limits dbToolsServerLimits) string {
	var b strings.Builder
	b.WriteString("# Managed by CelikPanel — database web tools, loopback only.\n")
	b.WriteString("# Only the panel's door on port 1924 is answered: a request without the panel's\n")
	b.WriteString("# key in X-CelikPanel-Tools is refused before any location; PHP never receives it.\n")
	b.WriteString("# The key is in /etc/celikpanel/dbtools-upstream.key; keep this file readable by root only.\n")
	b.WriteString("# Each tool runs on the PHP version its fastcgi_pass names; choose it in the tool's Manage window.\n")
	b.WriteString("server {\n")
	fmt.Fprintf(&b, "    listen %s;\n", dbToolsAddr)
	b.WriteString("    server_name _;\n")
	fmt.Fprintf(&b, "    if (%s != \"%s\") {\n", dbToolsKeyVariable, key)
	fmt.Fprintf(&b, "        return 403 \"%s\\n\";\n", dbToolsKeyRefusedText)
	b.WriteString("    }\n")
	fmt.Fprintf(&b, "    %s\n", dbToolsKeyedMarkLine)
	if limits.BodyLimit {
		fmt.Fprintf(&b, "    %s\n", dbToolsBodyLimitLine)
	}
	if limits.ReadTimeout {
		fmt.Fprintf(&b, "    %s\n", dbToolsReadTimeoutLine)
	}
	for _, id := range tools {
		root := roots[id]
		fmt.Fprintf(&b, `
    location /dbtool/%s/ {
        alias %s/;
        index index.php;
        location ~ ^/dbtool/%s/(.+\.php)$ {
            alias %s/$1;
            include fastcgi_params;
            fastcgi_param SCRIPT_FILENAME $request_filename;
            fastcgi_param HTTPS on;
            fastcgi_param %s "";
            fastcgi_pass unix:%s;
        }
    }
`, id, root, id, root, dbToolsKeyParam, sockets[id])
		fmt.Fprintf(&b, `
    # CelikPanel's PHP check for %s (asked only by the Agent; never forwarded by the panel).
    location = %s%s {
        include fastcgi_params;
        fastcgi_param SCRIPT_FILENAME %s;
        fastcgi_param CELIKPANEL_PHP_EXTENSIONS "%s";
        fastcgi_param %s "";
        fastcgi_pass unix:%s;
    }
`, id, phpToolCheckPrefix, id, phpToolCheckScriptPath, strings.Join(phpToolExtensions[id], ","), dbToolsKeyParam, sockets[id])
	}
	b.WriteString("}\n")
	return b.String()
}

// dbToolsKeyedForm reads a keyed form: its key and its optional lines, when
// the content is exactly renderDBToolsKeyedConfig for the tools, roots and
// sockets it names.
func dbToolsKeyedForm(content string) (key string, limits dbToolsServerLimits, ok bool) {
	match := dbToolsKeyIfLine.FindStringSubmatch(content)
	if match == nil {
		return "", dbToolsServerLimits{}, false
	}
	tools, roots, sockets := dbToolsFormParts(content)
	for _, candidate := range []dbToolsServerLimits{{}, {BodyLimit: true}, {ReadTimeout: true}, {BodyLimit: true, ReadTimeout: true}} {
		if content == renderDBToolsKeyedConfig(tools, roots, sockets, match[1], candidate) {
			return match[1], candidate, true
		}
	}
	return "", dbToolsServerLimits{}, false
}

// dbToolsFormParts reads the tools, roots and sockets a tools' file names.
func dbToolsFormParts(content string) ([]string, map[string]string, map[string]string) {
	var tools []string
	roots := map[string]string{}
	for _, match := range dbToolLocationBlock.FindAllStringSubmatch(content, -1) {
		tools = append(tools, match[1])
		roots[match[1]] = match[2]
	}
	return tools, roots, parseDBToolsFPMSockets(content)
}

// dbToolsServedKey is the key the tools' file on disk asks for ("" when it
// is not in the keyed form): the Agent's own check sends exactly that.
func dbToolsServedKey() string {
	if match := dbToolsKeyIfLine.FindStringSubmatch(readFileString(phpToolDBToolsConfPath)); match != nil {
		return match[1]
	}
	return ""
}

// dbToolsProbeKey is the key the Agent's own check sends: the key
// CelikPanel's keyed form on disk names, and "" for any other file, so no
// key goes to a file CelikPanel did not write itself. Third fix round,
// point 1: an owner's own file is asked without a key only, whatever it
// holds (before, the key file's key went to an owner's file that carried
// the key check).
func dbToolsProbeKey() string {
	if key, _, keyed := dbToolsKeyedForm(readFileString(phpToolDBToolsConfPath)); keyed {
		return key
	}
	return ""
}

// dbToolsNextForm decides the form of the next write of the tools' file by
// an install, a removal or a move (current is the file's content now):
//   - a keyed form stays keyed, with the key file's key and the optional
//     lines it has;
//   - CelikPanel's earlier forms stay as they are: only the side doors
//     step turns them into the keyed form (dbtools_upstream_step.go), after
//     a start, when the server is quiet, never inside an update;
//   - a missing or empty file (a tool installed on a server that had none)
//     is written keyed (first fix round, point 5: this release never writes
//     an open file of its own; before, an open form was written until the
//     next start), with a NEW key (second fix round, point 1: a key lives
//     only as long as the keyed form it was written for; a keyed file that
//     was deleted took its key with it). Its optional lines wait for the
//     side doors step, which reads nginx -T.
//
// A key file that is there and bad is an error: nothing keyed is written
// without a good key, and nothing is written open instead.
func dbToolsNextForm(current string, ops dbToolsKeyOps) (keyed bool, key string, limits dbToolsServerLimits, err error) {
	kept := dbToolsServerLimits{}
	if strings.TrimSpace(current) == "" {
		key, err = renewDBToolsKey(ops)
	} else {
		var isKeyed bool
		if _, kept, isKeyed = dbToolsKeyedForm(current); !isKeyed {
			return false, "", dbToolsServerLimits{}, nil
		}
		key, _, err = ensureDBToolsKey(ops)
	}
	if err != nil {
		return false, "", dbToolsServerLimits{}, err
	}
	return true, key, kept, nil
}

// renderDBToolsNext renders the tools' file in the form dbToolsNextForm
// decides for the file as it is on disk now.
func renderDBToolsNext(tools []string, roots, sockets map[string]string) (string, error) {
	keyed, key, limits, err := dbToolsNextForm(readFileString(phpToolDBToolsConfPath), hostDBToolsKeyOps())
	if err != nil {
		return "", err
	}
	if keyed {
		return renderDBToolsKeyedConfig(tools, roots, sockets, key, limits), nil
	}
	return renderDBToolsConfig(tools, roots, sockets), nil
}

// dbToolsConfMode is the tools' file's mode: root only when it holds a key.
func dbToolsConfMode(content []byte) os.FileMode {
	if dbToolsKeyIfLine.Match(content) {
		return 0o600
	}
	return 0o644
}

// setDBToolsProbeKey puts the key on one of the Agent's own requests to the
// tools' server ("" sends none: the file is not keyed).
func setDBToolsProbeKey(request *http.Request, key string) {
	if key != "" {
		request.Header.Set(dbToolsKeyHeader, key)
	}
}

// dbToolsProbeListener is who listens on the tools' address the Agent's check
// asks (a variable for tests; a test's own server is not the tools' address
// and counts as the server's own).
var dbToolsProbeListener = func() loopbackowner.Verdict {
	if dbToolsProbeBase != "http://"+dbToolsAddr {
		return loopbackowner.Root
	}
	verdict, _ := loopbackowner.Read(8306)
	return verdict
}

// errDBToolsProbeListener: what listens on the tools' address is not this
// server's own nginx, or could not be told; no connection was made.
var errDBToolsProbeListener = errors.New("the database tools' local address is not served by this server's own nginx")

// dbToolsProbeTransport is the Agent's check's transport to the tools'
// server (second fix round, point 2): every request on a new connection
// (no keep-alive), each checked immediately before it is made, with or
// without the key; nothing listens: no connection; not root's or not known:
// errDBToolsProbeListener. No proxy from the environment.
func dbToolsProbeTransport() *http.Transport {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return &http.Transport{
		Proxy:             nil,
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			switch dbToolsProbeListener() {
			case loopbackowner.Root:
				return dialer.DialContext(ctx, network, address)
			case loopbackowner.None:
				return nil, fmt.Errorf("nothing listens on %s", dbToolsAddr)
			}
			return nil, errDBToolsProbeListener
		},
	}
}

// dbToolsServerRefusesKeyless asks the tools' local server once, without the
// key, as the Agent's own check does (dbToolsProbeTransport: a new connection
// checked immediately before it is made, to a root listener only; no
// redirect followed). refused is true only for the keyed form's own refusal
// (third fix round, point 3: the side doors step's test that nginx has
// loaded the current keyed file); seen says what came instead, without the
// key.
func dbToolsServerRefusesKeyless(ctx context.Context) (refused bool, seen string) {
	askCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client := &http.Client{Transport: dbToolsProbeTransport(),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	request, err := http.NewRequestWithContext(askCtx, http.MethodGet, dbToolsProbeBase+"/", nil)
	if err != nil {
		return false, redactDBToolsKey(err.Error(), "")
	}
	response, err := client.Do(request)
	if errors.Is(err, errDBToolsProbeListener) {
		return false, "what listens on " + dbToolsAddr + " is not this server's own nginx, or could not be told, so nothing was sent to it"
	}
	if err != nil {
		return false, redactDBToolsKey("it did not answer: "+err.Error(), "")
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(response.Body, 512))
	if dbToolsRefusedAnswer(response.StatusCode, body) {
		return true, ""
	}
	return false, fmt.Sprintf("it answered %d without the key", response.StatusCode)
}

// dbToolsProbeKeying is one check's dealings with the tools' server (first
// fix round, point 3, as the panel's door does): every request goes without
// the key until the server answers with its refusal text; then the same
// request goes once more with the key; an answer to a keyed request without
// the keyed form's mark ends the key for the rest of the check. Every
// request, with the key or without, reaches only a root listener (the
// server's own nginx: while nginx is stopped another account may listen
// there): dbToolsProbeTransport. Webmail's server has no key.
type dbToolsProbeKeying struct {
	tool  string
	asked bool
	key   string
}

// send sends the request build makes and answers its status and (bounded)
// body.
func (k *dbToolsProbeKeying) send(client *http.Client, build func() (*http.Request, error)) (int, []byte, error) {
	attempt := func(key string) (int, []byte, http.Header, error) {
		request, err := build()
		if err != nil {
			return 0, nil, nil, err
		}
		setDBToolsProbeKey(request, key)
		response, err := client.Do(request)
		if errors.Is(err, errDBToolsProbeListener) {
			return 0, nil, nil, &phpToolProbeError{Kind: "tools_listener",
				Message: fmt.Sprintf("the database tools' local address %s is not served by this server's own nginx (a program of another account listens there, or the kernel's list of listening sockets could not be read), so CelikPanel sent it nothing", dbToolsAddr)}
		}
		if err != nil {
			return 0, nil, nil, &phpToolProbeError{Kind: "no_answer", Message: fmt.Sprintf("%s did not answer: %v", phpToolDisplayName(k.tool), err)}
		}
		defer response.Body.Close()
		body, err := io.ReadAll(io.LimitReader(response.Body, phpToolProbeBodyLimit))
		if err != nil {
			return 0, nil, nil, fmt.Errorf("%s answer could not be read: %v", phpToolDisplayName(k.tool), err)
		}
		if key != "" && response.Header.Get(dbToolsKeyedMark) == "" {
			k.asked = false
		}
		return response.StatusCode, body, response.Header, nil
	}
	sent := ""
	if k.tool != phpToolWebmail && k.asked {
		sent = k.key
	}
	status, body, _, err := attempt(sent)
	if err != nil || k.tool == phpToolWebmail || sent != "" || !dbToolsRefusedAnswer(status, body) {
		return status, body, err
	}
	key := dbToolsProbeKey()
	if key == "" {
		return status, body, nil
	}
	k.asked, k.key = true, key
	status, body, _, err = attempt(key)
	return status, body, err
}

// dbToolsRefusedAnswer: the tools' server's own 403 for a missing or wrong
// key (its fixed refusal text).
func dbToolsRefusedAnswer(status int, body []byte) bool {
	return status == http.StatusForbidden && strings.TrimSpace(string(body)) == dbToolsKeyRefusedText
}

// dbToolsKeyRefusal: the tools' server refused the Agent's request for its
// key (the server's own 403 body), said as such rather than as a PHP fault.
func dbToolsKeyRefusal(tool string, status int, body []byte) error {
	if tool == phpToolWebmail || status != http.StatusForbidden || strings.TrimSpace(string(body)) != dbToolsKeyRefusedText {
		return nil
	}
	return &phpToolProbeError{Kind: "key_refused", Status: status,
		Message: fmt.Sprintf("the database tools' local web server refused CelikPanel's key for %s (its file and %s do not agree)", phpToolDisplayName(tool), dbToolsKeyPath)}
}
