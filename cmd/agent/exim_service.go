package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Starting, stopping, restarting and reloading Exim, and knowing what came
// of it (D-055 slice S2, 19 Dec 2026; D-024, D-025 invariant 2).
//
// Measured on Debian 13 (Exim 4.98.2) and Ubuntu 26.04 (4.99.1): the native
// exim4.service runs `update-exim4.conf` as ExecStartPre and in ExecReload,
// so every start, restart and reload builds the running configuration again
// from the sources; a broken source makes the start or reload job fail and
// the previous generated configuration stays. The daemon runs as
// Debian-exim, its process is the unit's main process, and it logs to
// /var/log/exim4/mainlog, not to the journal. So, as for Postfix
// (mail_service_verify.go), the outcome is never systemctl's exit status
// alone:
//
//   - `exim4 -bV` first: Exim's own reading of the configuration it would
//     run with. A refusal is a verified failure with its own line, and
//     nothing is sent to the unit;
//   - a start or restart goes through systemd, then the unit must be active
//     with a main process that is Exim's program (a restart: a new one);
//   - a reload goes through systemd (the unit's own ExecReload), then the
//     unit must still be active with a live Exim main process;
//   - in every case the daemon must hold the listening sockets its own
//     command line and its configuration say together (fix round 1, M2):
//     `exim4 -bP local_interfaces daemon_smtp_ports`, with what the main
//     process's /proc/<pid>/cmdline overrides. Measured on Debian 13:
//     Debian's documented port 465 (README.Debian: `-oX 465:25 -oP
//     /run/exim4/exim.pid` in EXIMSERVICE in /etc/default/exim4) listens on
//     25 and 465 of every configured address, an -oX item with an address
//     replaces local_interfaces, and EXIMSERVICE='-q30m' (no -bd) is a queue
//     runner that stays the unit's main process and listens on nothing. The
//     distribution's default is 127.0.0.1:25 and [::1]:25 and nothing else.
//     A difference is a verified failure only on the install path, where
//     the command line and the configuration are the package's own;
//     elsewhere (an owner's Exim on the Services page) a difference that
//     cannot be reconciled is an unknown outcome, never a failure;
//   - a stop must leave the unit inactive and the daemon process gone.
//
// Three answers, never two: verified, a verified failure (Exim's or
// systemd's own line), or unknown (a command could not be run, a reading
// could not be made). Unknown is never success.
//
// Exim'i başlatmak, durdurmak, yeniden başlatmak, yeniden yüklemek ve
// sonucunu bilmek: önce Exim'in kendi denetimi, sonra birim, ana süreç ve
// yapılandırmanın söylediği dinleme adresleri. Üç yanıt: doğrulandı,
// doğrulanmış hata, bilinmiyor.

const (
	eximServiceID   = smtpServerExim
	eximServiceName = "Exim"
	eximUnitName    = "exim4"
)

// eximUnitState is what systemd says about exim4.service.
type eximUnitState struct {
	loaded bool
	active string
	sub    string
	result string
	pid    int
}

func (s eximUnitState) running() bool { return s.active == "active" && s.pid > 0 }
func (s eximUnitState) stopped() bool { return s.active == "inactive" || s.active == "failed" }

func (s eximUnitState) describe() string {
	text := s.active
	if s.sub != "" {
		text += " (" + s.sub + ")"
	}
	if s.result != "" && s.result != "success" {
		text += ", result " + s.result
	}
	return text
}

// eximUnit reads exim4.service. A reading that could not be made is an
// unknown outcome.
func eximUnit(run mailServiceRunner) (eximUnitState, *mailServiceError) {
	out, err := run("systemctl", "show", eximUnitName+".service",
		"--property=LoadState", "--property=ActiveState", "--property=SubState",
		"--property=Result", "--property=MainPID")
	if err != nil {
		failure := mailServiceFailure(eximServiceName, mailServiceStageVerify, out, err)
		failure.unknown = true
		return eximUnitState{}, failure
	}
	values := systemdProperties(out)
	first := func(name string) string {
		if len(values[name]) == 0 {
			return ""
		}
		return values[name][0]
	}
	state := eximUnitState{loaded: first("LoadState") == "loaded", active: first("ActiveState"),
		sub: first("SubState"), result: first("Result")}
	state.pid, _ = strconv.Atoi(first("MainPID"))
	if state.active == "" {
		return eximUnitState{}, &mailServiceError{service: eximServiceName, stage: mailServiceStageVerify, unknown: true,
			detail: eximUnitName + ".service did not report its state"}
	}
	if !state.loaded {
		return eximUnitState{}, &mailServiceError{service: eximServiceName, stage: mailServiceStageVerify, unknown: true,
			detail: eximUnitName + ".service is not loaded on this server (LoadState " + first("LoadState") + ")"}
	}
	return state, nil
}

// eximProcRoot is /proc (a variable for tests).
var eximProcRoot = "/proc"

// eximDaemonProcess reports whether pid is a live Exim program. known is
// false when /proc could not be read for a reason other than "it is gone".
func eximDaemonProcess(pid int) (alive bool, known bool) {
	if pid <= 0 {
		return false, true
	}
	name, err := mailServiceReadFile(filepath.Join(eximProcRoot, strconv.Itoa(pid), "comm"))
	if err != nil {
		return false, errors.Is(err, fs.ErrNotExist)
	}
	comm := strings.TrimSpace(string(name))
	return comm == "exim4" || comm == "exim", true
}

// eximPortNames are the service names Exim's port options take (Debian's
// /etc/services spelling); anything else is not read.
var eximPortNames = map[string]int{"smtp": 25, "submission": 587, "submissions": 465, "smtps": 465, "ssmtp": 465, "urd": 465}

// eximListItems splits one of Exim's lists: ":" by default, another
// separator after "<"; with ":" a doubled "::" is one literal colon.
func eximListItems(value string) []string {
	value = strings.TrimSpace(value)
	sep := ":"
	if strings.HasPrefix(value, "<") && len(value) > 1 {
		sep = value[1:2]
		value = value[2:]
	}
	var items []string
	if sep == ":" {
		var current strings.Builder
		for i := 0; i < len(value); i++ {
			if value[i] == ':' {
				if i+1 < len(value) && value[i+1] == ':' {
					current.WriteByte(':')
					i++
					continue
				}
				items = append(items, current.String())
				current.Reset()
				continue
			}
			current.WriteByte(value[i])
		}
		items = append(items, current.String())
	} else {
		items = strings.Split(value, sep)
	}
	out := items[:0]
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// eximPort reads one port: a number or a known service name.
func eximPort(item string) (int, bool) {
	if port, err := strconv.Atoi(item); err == nil && port > 0 && port < 65536 {
		return port, true
	}
	port, ok := eximPortNames[strings.ToLower(item)]
	return port, ok
}

// eximListenAddress is one "address:port" in the form the listener reading
// uses: 127.0.0.1:25, [::1]:25.
func eximListenAddress(ip net.IP, port int) string {
	if v4 := ip.To4(); v4 != nil {
		return v4.String() + ":" + strconv.Itoa(port)
	}
	return "[" + ip.String() + "]:" + strconv.Itoa(port)
}

// eximWildcard is the configuration's "every interface" (local_interfaces
// unset or empty): the daemon binds the IPv6 and IPv4 wildcard, and on a
// dual-stack system the IPv4 one may be covered by the IPv6 one.
type eximWildcard struct{ ports []int }

// eximConfiguredListeners reads what Exim's configuration says it listens
// on, from `exim4 -bP local_interfaces daemon_smtp_ports`. An item this
// reading does not know leaves the answer unknown (ok false): nothing is
// claimed then.
func eximConfiguredListeners(run mailServiceRunner) (exact []string, wildcard *eximWildcard, detail string, ok bool) {
	interfaces, ports, detail, ok := eximListenerSettings(run)
	if !ok {
		return nil, nil, detail, false
	}
	return eximListenersFromItems(interfaces, ports)
}

// eximListenerSettings reads local_interfaces and daemon_smtp_ports as
// lists of items.
func eximListenerSettings(run mailServiceRunner) (interfaces, ports []string, detail string, ok bool) {
	out, err := run("exim4", "-bP", "local_interfaces", "daemon_smtp_ports")
	if err != nil {
		return nil, nil, "exim4 -bP could not be read: " + mailServiceLine(out), false
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		name, value, found := strings.Cut(line, "=")
		if !found {
			if trimmed := strings.TrimSpace(line); trimmed != "" {
				return nil, nil, "exim4 -bP printed a line it was not asked for: " + mailServiceLine([]byte(trimmed)), false
			}
			continue
		}
		values[strings.TrimSpace(name)] = strings.TrimSpace(value)
	}
	interfacesValue, haveInterfaces := values["local_interfaces"]
	portsValue, havePorts := values["daemon_smtp_ports"]
	if !haveInterfaces || !havePorts {
		return nil, nil, "exim4 -bP did not answer local_interfaces and daemon_smtp_ports", false
	}
	return eximListItems(interfacesValue), eximListItems(portsValue), "", true
}

// eximListenersFromItems is what a daemon with these local_interfaces and
// daemon_smtp_ports items listens on.
func eximListenersFromItems(interfaceItems, portItems []string) (exact []string, wildcard *eximWildcard, detail string, ok bool) {
	var ports []int
	for _, item := range portItems {
		port, known := eximPort(item)
		if !known {
			return nil, nil, "daemon_smtp_ports names a port this check does not read: " + item, false
		}
		ports = append(ports, port)
	}
	if len(ports) == 0 {
		ports = []int{25}
	}
	if len(interfaceItems) == 0 {
		return nil, &eximWildcard{ports: ports}, "", true
	}
	seen := map[string]bool{}
	for _, item := range interfaceItems {
		addresses, err := eximInterfaceItem(item, ports)
		if err != nil {
			return nil, nil, err.Error(), false
		}
		for _, address := range addresses {
			if !seen[address] {
				seen[address] = true
				exact = append(exact, address)
			}
		}
	}
	sort.Strings(exact)
	return exact, nil, "", true
}

// eximCommandLine is what the daemon's own command line says about its
// listeners (Exim's exim.c and daemon.c: -oX takes the next argument, a
// list whose items with a dot or a colon replace local_interfaces and whose
// other items replace daemon_smtp_ports; without -bd the daemon only runs
// the queue).
type eximCommandLine struct {
	text string
	// listens: -bd or -bdf is given.
	listens bool
	// override is -oX's value, when given (hasOverride).
	override    string
	hasOverride bool
	// understood: every argument is one this check models (-bd, -bdf, -q…,
	// -oX, -oP).
	understood bool
}

// parseEximCommandLine reads the arguments (the program first).
func parseEximCommandLine(args []string) eximCommandLine {
	line := eximCommandLine{text: strings.Join(args, " "), understood: len(args) > 0}
	for i := 1; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-oX" || arg == "-oP":
			if i+1 >= len(args) {
				line.understood = false
				continue
			}
			if arg == "-oX" {
				line.override, line.hasOverride = args[i+1], true
			}
			i++
		case strings.HasPrefix(arg, "-bd"):
			line.listens = true
			if arg != "-bd" && arg != "-bdf" {
				line.understood = false
			}
		case strings.HasPrefix(arg, "-q"):
		default:
			line.understood = false
		}
	}
	return line
}

// readEximCommandLine reads the main process's command line.
func readEximCommandLine(pid int) (eximCommandLine, error) {
	raw, err := mailServiceReadFile(filepath.Join(eximProcRoot, strconv.Itoa(pid), "cmdline"))
	if err != nil {
		return eximCommandLine{}, err
	}
	args := strings.Split(strings.TrimRight(string(raw), "\x00"), "\x00")
	if len(args) == 0 || args[0] == "" {
		return eximCommandLine{}, errors.New("the command line is empty")
	}
	return parseEximCommandLine(args), nil
}

// eximExpectation is what the daemon should hold.
type eximExpectation struct {
	exact    []string
	wildcard *eximWildcard
	// none: a queue runner only, which listens on nothing.
	none bool
	// from says where the expectation comes from, for the answer.
	from string
}

func (e eximExpectation) text() string {
	switch {
	case e.none:
		return "nothing"
	case e.wildcard != nil:
		var ports []string
		for _, port := range e.wildcard.ports {
			ports = append(ports, strconv.Itoa(port))
		}
		return "every address, port " + strings.Join(ports, ", ")
	}
	return strings.Join(e.exact, ", ")
}

func (e eximExpectation) agrees(held []string) bool {
	if e.none {
		return len(held) == 0
	}
	return eximListenersAgree(held, e.exact, e.wildcard)
}

// eximExpected is what the daemon with this command line should hold. An
// unreadable command line falls back to the configuration alone.
func eximExpected(run mailServiceRunner, line eximCommandLine, lineErr error) (eximExpectation, string, bool) {
	if lineErr == nil && !line.listens {
		return eximExpectation{none: true, from: "its command line (" + line.text + ") runs the queue only, without -bd"}, "", true
	}
	interfaces, ports, detail, ok := eximListenerSettings(run)
	from := "its configuration says"
	if lineErr == nil && line.hasOverride {
		items := eximListItems(line.override)
		if len(items) == 0 {
			return eximExpectation{}, "its command line gives -oX with no value: " + line.text, false
		}
		var overrideInterfaces, overridePorts []string
		for _, item := range items {
			if strings.ContainsAny(item, ".:") {
				overrideInterfaces = append(overrideInterfaces, item)
			} else {
				overridePorts = append(overridePorts, item)
			}
		}
		if len(overrideInterfaces) > 0 && len(overridePorts) > 0 {
			interfaces, ports, ok = overrideInterfaces, overridePorts, true
		} else if !ok {
			return eximExpectation{}, detail, false
		} else if len(overrideInterfaces) > 0 {
			interfaces = overrideInterfaces
		} else {
			ports = overridePorts
		}
		from = "its command line (" + line.text + ") and its configuration say"
	} else if !ok {
		return eximExpectation{}, detail, false
	}
	exact, wildcard, detail, ok := eximListenersFromItems(interfaces, ports)
	if !ok {
		return eximExpectation{}, detail, false
	}
	return eximExpectation{exact: exact, wildcard: wildcard, from: from}, "", true
}

// eximInterfaceItem reads one local_interfaces item: an address (listening
// on every daemon_smtp_ports port), "address.port" or "[address]:port".
func eximInterfaceItem(item string, ports []int) ([]string, error) {
	unknown := fmt.Errorf("local_interfaces names an address this check does not read: %s", item)
	withPorts := func(ip net.IP, list []int) []string {
		var out []string
		for _, port := range list {
			out = append(out, eximListenAddress(ip, port))
		}
		return out
	}
	if strings.HasPrefix(item, "[") {
		end := strings.Index(item, "]")
		if end < 0 {
			return nil, unknown
		}
		ip := net.ParseIP(item[1:end])
		if ip == nil {
			return nil, unknown
		}
		rest := item[end+1:]
		if rest == "" {
			return withPorts(ip, ports), nil
		}
		port, known := eximPort(strings.TrimPrefix(strings.TrimPrefix(rest, ":"), "."))
		if !known || (rest[0] != ':' && rest[0] != '.') {
			return nil, unknown
		}
		return withPorts(ip, []int{port}), nil
	}
	if ip := net.ParseIP(item); ip != nil {
		return withPorts(ip, ports), nil
	}
	dot := strings.LastIndex(item, ".")
	if dot <= 0 {
		return nil, unknown
	}
	ip := net.ParseIP(item[:dot])
	port, known := eximPort(item[dot+1:])
	if ip == nil || !known {
		return nil, unknown
	}
	return withPorts(ip, []int{port}), nil
}

// procListeners reads every listening TCP socket of /proc/net/tcp{,6} by
// its inode.
func procListeners() (map[string]string, error) {
	byInode := map[string]string{}
	for _, name := range []string{"tcp", "tcp6"} {
		data, err := mailServiceReadFile(filepath.Join(eximProcRoot, "net", name))
		if err != nil {
			if name == "tcp6" && errors.Is(err, fs.ErrNotExist) {
				continue // a kernel without IPv6
			}
			return nil, err
		}
		for i, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if i == 0 || len(fields) < 10 || fields[3] != "0A" { // 0A: LISTEN
				continue
			}
			address, ok := procSocketAddress(fields[1])
			if !ok {
				continue
			}
			byInode[fields[9]] = address
		}
	}
	return byInode, nil
}

// procSocketAddress reads /proc/net/tcp's "hexaddress:hexport".
func procSocketAddress(field string) (string, bool) {
	hexIP, hexPort, found := strings.Cut(field, ":")
	if !found {
		return "", false
	}
	port, err := strconv.ParseUint(hexPort, 16, 16)
	if err != nil {
		return "", false
	}
	raw, err := hex.DecodeString(hexIP)
	if err != nil || (len(raw) != 4 && len(raw) != 16) {
		return "", false
	}
	ip := make(net.IP, len(raw))
	// Each 32-bit word is in the host's (little-endian) byte order.
	for word := 0; word < len(raw); word += 4 {
		for b := 0; b < 4; b++ {
			ip[word+b] = raw[word+3-b]
		}
	}
	if len(raw) == 16 && ip.To4() != nil && !ip.Equal(net.IPv6zero) {
		// An IPv4-mapped IPv6 listener keeps its IPv6 form.
		return "[::ffff:" + ip.To4().String() + "]:" + strconv.Itoa(int(port)), true
	}
	return eximListenAddress(ip, int(port)), true
}

// processListeners are the listening TCP sockets process pid holds.
func processListeners(pid int) ([]string, error) {
	byInode, err := procListeners()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(eximProcRoot, strconv.Itoa(pid), "fd")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var held []string
	for _, entry := range entries {
		target, err := os.Readlink(filepath.Join(dir, entry.Name()))
		if err != nil || !strings.HasPrefix(target, "socket:[") {
			continue
		}
		inode := strings.TrimSuffix(strings.TrimPrefix(target, "socket:["), "]")
		if address, ok := byInode[inode]; ok && !seen[address] {
			seen[address] = true
			held = append(held, address)
		}
	}
	sort.Strings(held)
	return held, nil
}

// eximProcessListeners is processListeners (a variable for tests).
var eximProcessListeners = processListeners

// eximListenersAgree compares what the daemon holds with the configuration.
func eximListenersAgree(held, exact []string, wildcard *eximWildcard) bool {
	if wildcard == nil {
		return strings.Join(held, ",") == strings.Join(exact, ",")
	}
	allowed := map[string]bool{}
	for _, port := range wildcard.ports {
		allowed[eximListenAddress(net.IPv4zero, port)] = true
		allowed[eximListenAddress(net.IPv6unspecified, port)] = true
	}
	for _, address := range held {
		if !allowed[address] {
			return false
		}
	}
	for _, port := range wildcard.ports {
		if !slices.Contains(held, eximListenAddress(net.IPv4zero, port)) && !slices.Contains(held, eximListenAddress(net.IPv6unspecified, port)) {
			return false
		}
	}
	return true
}

// eximListenersVerified waits for the daemon pid to hold the listeners its
// command line and configuration say together, and returns them with the
// sentence that says why they are right. strict: the install path, where
// the command line and the configuration are the package's own, so a
// difference is a verified failure; elsewhere a difference that cannot be
// reconciled is an unknown outcome.
func eximListenersVerified(run mailServiceRunner, pid int, action string, strict bool) ([]string, string, *mailServiceError) {
	// A command line that cannot be read leaves the configuration alone to
	// compare with; a difference is then never a verified failure.
	line, lineErr := readEximCommandLine(pid)
	if errors.Is(lineErr, fs.ErrNotExist) {
		return nil, "", &mailServiceError{service: eximServiceName, stage: mailServiceStageVerify, unknown: true,
			detail: fmt.Sprintf("Exim's daemon (%d) was gone before its listeners could be read", pid)}
	}
	want, detail, known := eximExpected(run, line, lineErr)
	if !known {
		return nil, "", &mailServiceError{service: eximServiceName, stage: mailServiceStageVerify, unknown: true,
			detail: "the addresses Exim should listen on could not be read, so its listeners were not compared: " + detail}
	}
	var held []string
	for attempt := 0; attempt < mailServiceStartPolls; attempt++ {
		if attempt > 0 {
			mailServiceSleep(mailServicePollInterval)
		}
		var err error
		if held, err = eximProcessListeners(pid); err != nil {
			return nil, "", &mailServiceError{service: eximServiceName, stage: mailServiceStageVerify, unknown: true,
				detail: fmt.Sprintf("the listening sockets of Exim's daemon (%d) could not be read: %v", pid, err)}
		}
		if want.agrees(held) {
			if want.none {
				return held, "it listens on nothing: " + want.from, nil
			}
			return held, "its daemon listens on " + strings.Join(held, ", ") + " as " + want.from, nil
		}
	}
	got := strings.Join(held, ", ")
	if got == "" {
		got = "nothing"
	}
	text := fmt.Sprintf("after systemctl %s %s Exim's daemon (%d) listens on %s, but %s %s", action, eximUnitName, pid, got, want.from, want.text())
	if strict && lineErr == nil && line.understood && line.listens && !line.hasOverride {
		return nil, "", &mailServiceError{service: eximServiceName, stage: mailServiceStageVerify, detail: text}
	}
	commandLine := "its command line is " + line.text
	if lineErr != nil {
		commandLine = fmt.Sprintf("its command line could not be read (%v)", lineErr)
	}
	return nil, "", &mailServiceError{service: eximServiceName, stage: mailServiceStageVerify, unknown: true,
		detail: text + "; " + commandLine + ", and the difference could not be reconciled, so whether Exim runs as it is set up is not known"}
}

// eximApplyOptions: strict is the install path (eximListenersVerified);
// verifyRunning: a start that finds Exim running still verifies its
// listeners.
type eximApplyOptions struct {
	strict, verifyRunning bool
}

// eximApplied is a verified start, restart or reload: what happened (a
// mailService* state), the listeners and why they are right.
type eximApplied struct {
	state string
	held  []string
	note  string
}

// applyEximVerified performs a start, restart or reload of Exim and returns
// what was verified. A nil error means verified; a *mailServiceError says
// whether the failure is verified or the outcome unknown.
func applyEximVerified(run mailServiceRunner, mode mailServiceMode, opts eximApplyOptions) (eximApplied, error) {
	if out, err := run("exim4", "-bV"); err != nil {
		return eximApplied{}, mailServiceFailure(eximServiceName, mailServiceStageCheck, out, err)
	}
	before, unknown := eximUnit(run)
	if unknown != nil {
		return eximApplied{}, unknown
	}
	beforeAlive := false
	if before.running() {
		alive, known := eximDaemonProcess(before.pid)
		if !known {
			return eximApplied{}, &mailServiceError{service: eximServiceName, stage: mailServiceStageVerify, unknown: true,
				detail: fmt.Sprintf("the main process (%d) of %s.service could not be looked at", before.pid, eximUnitName)}
		}
		beforeAlive = alive
	}
	if mode == mailServiceStart && beforeAlive {
		if !opts.verifyRunning {
			return eximApplied{state: mailServiceRunning}, nil
		}
		held, note, failure := eximListenersVerified(run, before.pid, "start", opts.strict)
		if failure != nil {
			return eximApplied{}, failure
		}
		return eximApplied{state: mailServiceRunning, held: held, note: note}, nil
	}
	if mode == mailServiceReload && !beforeAlive {
		return eximApplied{state: mailServiceNotRunning}, nil
	}
	action, stage, state := "reload", mailServiceStageReload, mailServiceReloaded
	switch {
	case mode == mailServiceRestart:
		action, stage, state = "restart", mailServiceStageStart, mailServiceRestarted
		if !beforeAlive {
			state = mailServiceStarted
		}
	case !beforeAlive:
		action, stage, state = "start", mailServiceStageStart, mailServiceStarted
	}
	if out, err := run("systemctl", action, eximUnitName); err != nil {
		return eximApplied{}, mailServiceFailure(eximServiceName, stage, out, err)
	}
	if stage == mailServiceStageReload {
		mailServiceSleep(mailServiceSettle)
	}
	var now eximUnitState
	daemon := false
	for attempt := 0; attempt < mailServiceStartPolls; attempt++ {
		if attempt > 0 {
			mailServiceSleep(mailServicePollInterval)
		}
		if now, unknown = eximUnit(run); unknown != nil {
			return eximApplied{}, unknown
		}
		if now.running() {
			alive, known := eximDaemonProcess(now.pid)
			if !known {
				return eximApplied{}, &mailServiceError{service: eximServiceName, stage: mailServiceStageVerify, unknown: true,
					detail: fmt.Sprintf("the main process (%d) of %s.service could not be looked at", now.pid, eximUnitName)}
			}
			fresh := !(action == "restart" && beforeAlive && now.pid == before.pid)
			if alive && fresh {
				daemon = true
				break
			}
		}
		if now.stopped() && attempt > 2 {
			break
		}
	}
	if !daemon {
		detail := fmt.Sprintf("systemctl %s %s reported success, but %s.service is %s", action, eximUnitName, eximUnitName, now.describe())
		if now.running() && action == "restart" && now.pid == before.pid {
			detail = fmt.Sprintf("systemctl restart %s reported success, but the same main process (%d) is still running: the restart did not reach it", eximUnitName, now.pid)
		} else if now.running() {
			detail = fmt.Sprintf("systemctl %s %s reported success, but the main process (%d) of %s.service is not Exim's program", action, eximUnitName, now.pid, eximUnitName)
		}
		failStage := mailServiceStageStart
		if stage == mailServiceStageReload {
			failStage = mailServiceStageVerify
		}
		return eximApplied{}, &mailServiceError{service: eximServiceName, stage: failStage, detail: detail}
	}
	held, note, failure := eximListenersVerified(run, now.pid, action, opts.strict)
	if failure != nil {
		return eximApplied{}, failure
	}
	return eximApplied{state: state, held: held, note: note}, nil
}

// stopEximVerified stops Exim through its unit and returns once the unit is
// stopped and its daemon process is gone.
func stopEximVerified(run mailServiceRunner) (string, error) {
	before, unknown := eximUnit(run)
	if unknown != nil {
		return "", unknown
	}
	if out, err := run("systemctl", "stop", eximUnitName); err != nil {
		return "", mailServiceFailure(eximServiceName, mailServiceStageStop, out, err)
	}
	var now eximUnitState
	for attempt := 0; attempt < mailServiceStartPolls; attempt++ {
		if attempt > 0 {
			mailServiceSleep(mailServicePollInterval)
		}
		if now, unknown = eximUnit(run); unknown != nil {
			return "", unknown
		}
		if !now.stopped() {
			continue
		}
		alive, known := eximDaemonProcess(before.pid)
		if !known {
			return "", &mailServiceError{service: eximServiceName, stage: mailServiceStageVerify, unknown: true,
				detail: fmt.Sprintf("systemctl stop %s reported success and the unit is %s, but whether its daemon (%d) is gone could not be read", eximUnitName, now.describe(), before.pid)}
		}
		if !alive {
			return mailServiceStopped, nil
		}
	}
	if !now.stopped() {
		return "", &mailServiceError{service: eximServiceName, stage: mailServiceStageStop,
			detail: fmt.Sprintf("systemctl stop %s reported success, but %s.service is %s", eximUnitName, eximUnitName, now.describe())}
	}
	return "", &mailServiceError{service: eximServiceName, stage: mailServiceStageStop,
		detail: fmt.Sprintf("systemctl stop %s reported success, but Exim's daemon (%d) is still running", eximUnitName, before.pid)}
}

// eximServiceAction is the Services page's Start, Stop, Restart or Reload of
// Exim (service_action_verify.go).
func eximServiceAction(run mailServiceRunner, action string) (string, error) {
	modes := map[string]mailServiceMode{"reload": mailServiceReload, "restart": mailServiceRestart, "start": mailServiceStart}
	if mode, ok := modes[action]; ok {
		applied, err := applyEximVerified(run, mode, eximApplyOptions{})
		return applied.state, err
	}
	switch action {
	case "stop":
		return stopEximVerified(run)
	}
	return "", nil
}

// prepareInstalledExim is the install step's check before its units are
// released (D-055 slice S2, decision 3): the package's program is in place
// and the chooser now reads Exim as this server's SMTP server, and Exim
// accepts the configuration the package wrote (`exim4 -bV`). The
// distribution's configuration is left exactly as the package wrote it. A
// failure keeps the units held (the package start guard), so the
// distribution's configuration cannot serve until the install is repeated.
func (a *Agent) prepareInstalledExim(ctx context.Context, reading smtpServerReading, readErr error) error {
	if readErr != nil || reading.eximUnknown != "" {
		reason := reading.eximUnknown
		if reason == "" {
			reason = readErr.Error()
		}
		return fmt.Errorf("whether Exim is now installed could not be told: %s", reason)
	}
	if got := reading.installed(); got != smtpServerExim {
		if got == "" {
			got = "no SMTP server"
		}
		return fmt.Errorf("after its package install this server reads as having %s, not Exim: its daemon package or its program %s is missing", got, eximProgram)
	}
	out, err := runMailTLSMutationCommand(ctx, "exim4", "-bV")
	if err != nil {
		failure := mailServiceFailure(eximServiceName, mailServiceStageCheck, out, err)
		return failure
	}
	return nil
}

// startInstalledExim starts the installed Exim with the distribution's
// configuration and verifies it (the unit, the daemon, its listeners, also
// when it was already running: fix round 1, S1), and returns the sentence
// the install's answer carries.
func startInstalledExim(ctx context.Context, systemctl string) (string, error) {
	return startInstalledEximWith(serviceActionRunner(ctx, systemctl))
}

func startInstalledEximWith(run mailServiceRunner) (string, error) {
	applied, err := applyEximVerified(run, mailServiceStart, eximApplyOptions{strict: true, verifyRunning: true})
	if err != nil {
		return "", err
	}
	if applied.state == mailServiceRunning {
		return "Exim was already running and was left as it was; " + applied.note, nil
	}
	return "Exim started and verified: " + applied.note, nil
}

// eximAfterRemoval reads the chooser once Exim's packages are purged: "" when
// it reads no Exim, otherwise the sentence the removal's answer carries
// (D-024: an unknown is said as unknown, never as done).
// Exim kaldırıldıktan sonra seçicinin okuması; Exim hâlâ görünürse söylenir.
func (a *Agent) eximAfterRemoval() string {
	profile, err := readHostProfile()
	if err != nil {
		return "whether Exim is gone could not be read (" + err.Error() + "); check with dpkg -l 'exim4*'"
	}
	reading, _ := a.smtpServerOnHost(profile)
	switch {
	case reading.eximUnknown != "":
		return "whether Exim is gone could not be told (" + reading.eximUnknown + "); check with dpkg -l 'exim4*'"
	case reading.exim:
		return "Exim still reads as installed on this server (a daemon package and " + eximProgram + " are present); check with dpkg -l 'exim4*'"
	}
	return ""
}
