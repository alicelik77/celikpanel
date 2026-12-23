package transport

// The state of the mail virus scan (Agent.MailVirusScanStateV1, 23 Dec 2026),
// read-only. In the order they are decided: a later one is reported only when
// the earlier ones do not hold.
const (
	// MailVirusNoMailServer: there is no mail server here.
	MailVirusNoMailServer = "no_mail_server"
	// MailVirusUnknown: the state could not be read; Detail says why.
	MailVirusUnknown = "unknown"
	// MailVirusNoAntivirus: no antivirus is installed.
	MailVirusNoAntivirus = "no_antivirus"
	// MailVirusOwner: the server's owner composes Postfix's filter lists
	// (main.cf, or port 25's own in master.cf), and CelikPanel's entry is not
	// in them.
	MailVirusOwner = "owner"
	// MailVirusSwitchedOff: the scan was connected once and its owner switched
	// it off by hand (systemctl); CelikPanel leaves it off until Connect.
	MailVirusSwitchedOff = "switched_off"
	// MailVirusBridgeMissing: the packages in MissingPackages are needed.
	MailVirusBridgeMissing = "bridge_missing"
	// MailVirusNotConnected: everything is installed, mail does not pass it.
	MailVirusNotConnected = "not_connected"
	// MailVirusSignatures: the first virus signatures are still downloaded.
	MailVirusSignatures = "signatures"
	// MailVirusStarting: the antivirus is loading.
	MailVirusStarting = "starting"
	// MailVirusScanning: every message is scanned.
	MailVirusScanning = "scanning"
	// MailVirusStopped: connected, but the antivirus does not run.
	MailVirusStopped = "stopped"
)

// Why a connected antivirus does not scan (Reason with MailVirusStopped);
// empty when it was simply stopped.
const (
	MailVirusReasonMemory   = "memory"
	MailVirusReasonRepeated = "repeated"
	MailVirusReasonSilent   = "silent"
)

// MailVirusScanState is what is true now.
type MailVirusScanState struct {
	MailServer bool   `json:"mail_server"`
	State      string `json:"state"`
	Reason     string `json:"reason,omitempty"`
	Detail     string `json:"detail,omitempty"`
	// Component, Program and Unit name the installed antivirus; Unit is what
	// a Start of it names.
	Component      string `json:"component,omitempty"`
	Unit           string `json:"unit,omitempty"`
	Program        string `json:"program,omitempty"`
	ProgramRunning bool   `json:"program_running,omitempty"`
	// UpdaterOff names the unit that would renew the virus signatures, where
	// it was switched off.
	UpdaterOff string `json:"updater_off,omitempty"`
	// MissingPackages are what an install of Component would still bring.
	MissingPackages []string `json:"missing_packages,omitempty"`
	// ScanLimitBytes is the largest message scanned; MessageLimitBytes is
	// the largest message the mail server takes (0: no limit), when known.
	ScanLimitBytes    int64 `json:"scan_limit_bytes"`
	MessageLimitBytes int64 `json:"message_limit_bytes"`
	MessageLimitKnown bool  `json:"message_limit_known"`
}
