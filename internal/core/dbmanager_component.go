package core

// The database tool's catalogue entry (docs/DBMANAGER-JOIN-DESIGN.md §F;
// slice S1). Its program is carried by the panel, so it installs through the
// Agent's DBManager install and removal rather than distribution packages.
//
// HIDDEN until slice S3: the entry is NOT in ManagedServices, so no screen,
// bundle, setup step, inventory, store or firewall sync sees it, and
// GetManagedServiceByID does not find it. Only the Agent's InstallService and
// UninstallService reach it by its id. "Requires MariaDB or PostgreSQL" is
// the Agent's own refusal (DBM_NO_ENGINE), not a Requires entry: Requires
// cannot say "any of these".
//
// Veritabanı aracının katalog girdisi; S3'e kadar gizlidir: ManagedServices
// içinde değildir, hiçbir ekran, paket grubu, kurulum adımı ya da güvenlik
// duvarı eşitlemesi onu görmez.

// DBManagerServiceID is the tool's catalogue id.
const DBManagerServiceID = "dbmanager"

// InstallKind says how a catalogue entry is installed: "" is the
// distribution packages of Packages; InstallKindCarried is a program the
// panel carries, installed and removed by the Agent's own calls.
type InstallKind string

// InstallKindCarried is a program carried by the panel.
const InstallKindCarried InstallKind = "carried"

// DBManagerComponent is the tool's entry. FirewallPorts names the door's port
// for when S3 joins the entry to the list; while it is hidden, nothing opens
// it.
var DBManagerComponent = ManagedService{
	ID:            DBManagerServiceID,
	Name:          "Database tool",
	Description:   "See and change MariaDB and PostgreSQL databases in the browser. It comes with the panel; nothing is downloaded.",
	Icon:          "database",
	Category:      "database",
	Kind:          KindTool,
	FirewallPorts: []FirewallPort{{Port: 1925, Proto: "tcp"}},
	Install:       InstallKindCarried,
}

// Carried says whether the entry's program is carried by the panel.
func (s *ManagedService) Carried() bool { return s != nil && s.Install == InstallKindCarried }
