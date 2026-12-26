package hostcmd

import (
	"regexp"
	"slices"
	"strings"
)

// PackageRepair is what the server's owner runs before dpkg accepts a package
// change again. The package manager stops for three different reasons, and each
// has its own command:
//
//   - Interrupted: an earlier run was cut off before it ended. apt then
//     refuses every change ("dpkg was interrupted").
//   - Reinstall: these packages were cut off while their files were being
//     unpacked (dpkg's "reinstreq" flag). `dpkg --configure -a` fails on them;
//     only installing them again repairs them.
//   - Missing: the run was cut off before it unpacked packages that others
//     depend on. apt then refuses every change, a simulation too ("Unmet
//     dependencies. Try 'apt --fix-broken install'"). That command installs
//     what is missing and installs the cut-off packages again as well, but only
//     when it names no package: with one, apt refuses it for the same reason.
//
// The Agent and the Panel both read it here, so that the sentence and the
// command are one text on both sides. Nothing runs this text: since 26 December
// 2026 the screens offer the button "Finish" first, and its work is the
// Agent's own, from what dpkg says at that moment (cmd/agent/package_finish.go);
// the command is the owner's second way.
//
// PackageRepair, dpkg yeniden değişiklik kabul edene kadar sunucu sahibinin
// çalıştırabileceği komuttur. Bu metni hiçbir şey çalıştırmaz; ekrandaki
// "Tamamla" düğmesinin işini Agent, dpkg'nin o an söylediğinden yapar.
type PackageRepair struct {
	Interrupted bool
	Reinstall   []string
	Missing     bool
}

// The reasons the screens have words for.
const (
	PackageRepairReasonInterrupted = "package_manager_interrupted"
	PackageRepairReasonReinstall   = "package_reinstall_required"
	PackageRepairReasonMissing     = "package_dependencies_missing"
)

const (
	packageRepairConfigure = "sudo dpkg --configure -a"
	packageRepairReinstall = "sudo apt-get install --reinstall "
	packageRepairMissing   = "sudo apt-get install --fix-broken"
)

var (
	packageRepairErrorLine  = regexp.MustCompile(`dpkg: error processing (?:package|archive) (\S+) \(--[a-z-]+\):\s*$`)
	packageRepairAPTRefusal = regexp.MustCompile(`E: The package (\S+) needs to be reinstalled`)
	packageRepairNamed      = regexp.MustCompile("`(?:" + packageRepairConfigure + "; )?" + packageRepairReinstall + "([a-z0-9.+: -]+)`")
	packageRepairFixBroken  = regexp.MustCompile("`(?:" + packageRepairConfigure + "; )?" + packageRepairMissing + "`")
	packageRepairName       = regexp.MustCompile(`^[a-z0-9][a-z0-9.+-]{0,127}(?::[a-z0-9-]{1,32})?$`)
)

// ReadPackageRepair reads the repair out of apt's and dpkg's own output, or
// out of a text that holds Sentence. Only a valid package name is taken, so
// nothing else of the output can reach the command.
func ReadPackageRepair(out string) PackageRepair {
	var repair PackageRepair
	lines := strings.Split(strings.ReplaceAll(out, "\r", "\n"), "\n")
	for i, line := range lines {
		// apt names the command in every one of its languages; the sentence
		// below holds it between backticks.
		if (strings.Contains(line, "E: ") && strings.Contains(line, "dpkg --configure -a")) ||
			strings.Contains(line, "`"+packageRepairConfigure) {
			repair.Interrupted = true
		}
		// The same for the command apt names here: it stands in every language.
		if (strings.Contains(line, "E: ") && strings.Contains(line, "apt --fix-broken install")) ||
			packageRepairFixBroken.MatchString(line) {
			repair.Missing = true
		}
		if found := packageRepairErrorLine.FindStringSubmatch(line); found != nil {
			if strings.Contains(continuedLines(lines, i), "reinstall it before") {
				repair.add(found[1])
			}
		}
		if found := packageRepairAPTRefusal.FindStringSubmatch(line); found != nil {
			repair.add(found[1])
		}
		for _, found := range packageRepairNamed.FindAllStringSubmatch(line, -1) {
			for _, name := range strings.Fields(found[1]) {
				repair.add(name)
			}
		}
	}
	return repair
}

func (repair *PackageRepair) add(name string) {
	if packageRepairName.MatchString(name) && !slices.Contains(repair.Reinstall, name) {
		repair.Reinstall = append(repair.Reinstall, name)
	}
}

// With returns the repair with further packages dpkg's own list marks.
func (repair PackageRepair) With(names []string) PackageRepair {
	repair.Reinstall = slices.Clone(repair.Reinstall)
	for _, name := range names {
		repair.add(name)
	}
	return repair
}

// Needed reports whether the owner has anything to run.
func (repair PackageRepair) Needed() bool {
	return repair.Interrupted || repair.Missing || len(repair.Reinstall) > 0
}

// Reason is the screens' name for the state; empty when nothing is needed.
func (repair PackageRepair) Reason() string {
	switch {
	case repair.Missing:
		return PackageRepairReasonMissing
	case len(repair.Reinstall) > 0:
		return PackageRepairReasonReinstall
	case repair.Interrupted:
		return PackageRepairReasonInterrupted
	}
	return ""
}

// Command is the line that works, whole; empty when nothing is needed. An
// interrupted run is finished first, because apt refuses the reinstall until
// then. That first command ends with an error for the packages the second one
// repairs, so the two are not joined with "&&". With packages missing the
// second command names none: it installs the cut-off ones again too.
func (repair PackageRepair) Command() string {
	command := packageRepairMissing
	switch {
	case repair.Missing:
	case len(repair.Reinstall) > 0:
		command = packageRepairReinstall + strings.Join(repair.Reinstall, " ")
	case repair.Interrupted:
		return packageRepairConfigure
	default:
		return ""
	}
	if repair.Interrupted {
		command = packageRepairConfigure + "; " + command
	}
	return command
}

// Sentence says what happened, who acts and how the work goes on, for an
// install and for a removal alike; empty when nothing is needed.
func (repair PackageRepair) Sentence() string {
	switch {
	case repair.Missing:
		return "An earlier package installation on this server was cut off before all its packages were there, " +
			"so the server's package manager refuses every new change until the missing ones are installed. " +
			"The server owner runs `" + repair.Command() + "` on the server, waits until it ends, " +
			"then starts the same change again."
	case len(repair.Reinstall) > 0:
		return "An earlier package installation on this server was cut off while it was unpacking, " +
			"so the server's package manager cannot go on until what it left is installed again. " +
			"The server owner runs `" + repair.Command() + "` on the server, waits until it ends, " +
			"then starts the same change again."
	case repair.Interrupted:
		return "An earlier package installation on this server was cut off before it ended, " +
			"so the server's package manager refuses every new change until that one is finished. " +
			"The server owner runs `" + repair.Command() + "` on the server, waits until it ends, " +
			"then starts the same change again."
	}
	return ""
}

// continuedLines joins the indented lines that follow line i, which is how
// dpkg writes the rest of one message.
func continuedLines(lines []string, i int) string {
	var said []string
	for _, line := range lines[i+1:] {
		text := strings.TrimSpace(line)
		if text == "" || (line[0] != ' ' && line[0] != '\t') {
			break
		}
		said = append(said, text)
	}
	return strings.Join(said, " ")
}
