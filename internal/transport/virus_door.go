package transport

// The door to the virus scanner for the programs of sites (beta.10,
// cmd/agent/virus_door.go, internal/virusdoor).

// VirusDoorProgram is one site's program: the site it belongs to and the
// systemd unit it runs as.
type VirusDoorProgram struct {
	Domain   string `json:"domain"`
	DomainID int    `json:"domain_id"`
	Unit     string `json:"unit"`
}

// VirusDoorSyncRequest names EVERY program that may pass now. The Agent brings
// the server to exactly that: what is not named may not pass afterwards.
type VirusDoorSyncRequest struct {
	ExpectedBuildCommit string
	Programs            []VirusDoorProgram
}

// VirusDoorSyncResponse: Note is what was left as the server's owner has it.
type VirusDoorSyncResponse struct {
	Error string
	Note  string
}

// VirusDoorStateRequest asks for one program, read-only.
type VirusDoorStateRequest struct {
	Program VirusDoorProgram
}

// Whether the door itself stands open.
const (
	// VirusDoorNone: no program of this server may pass, so there is no door.
	VirusDoorNone = "none"
	// VirusDoorOpen: it answers.
	VirusDoorOpen = "open"
	// VirusDoorClosed: it is set up and does not answer.
	VirusDoorClosed = "closed"
	// VirusDoorSwitchedOff: the server's owner switched it off by hand.
	VirusDoorSwitchedOff = "switched_off"
)

// VirusDoorState is what is true on the server for one program.
type VirusDoorState struct {
	Error string
	// Socket and Variable are what the program is given.
	Socket         string
	Variable       string
	FileLimitBytes int64
	// Allowed: the program's account is on the door's list.
	Allowed bool
	// AllowedByOwner: it stands there on a line of the server's owner, which no
	// switch takes away.
	AllowedByOwner bool
	// Given: CelikPanel's own file gives the unit the variable.
	Given bool
	// Kept: that file was changed by hand, so it stays whatever is saved.
	Kept bool
	// OwnVariable: the variable is set by somebody else (the program's own
	// environment, or a drop-in of the server's owner), and theirs counts.
	OwnVariable bool
	Door        string
	// Component and Program name the antivirus; Scanner is one of
	// MailVirusUnknown, MailVirusNoAntivirus, MailVirusSignatures,
	// MailVirusStarting, MailVirusStopped and MailVirusScanning (it answers).
	Component string
	Program   string
	Scanner   string
	Reason    string
}
