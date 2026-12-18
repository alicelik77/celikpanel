package core

// The database tool's catalogue entry (docs/DBMANAGER-JOIN-DESIGN.md §F;
// slices S1 and S3). Its program is carried by the panel, so it installs
// through the Agent's DBManager install and removal rather than distribution
// packages.
//
// Slice S3 (13 December 2026) joins the entry to ManagedServices: Components
// lists it and the administrator installs ("turns on") and removes ("turns
// off") it there like any other entry. It is AdminOnly: no plan, reseller set
// or store product names it, and no bundle or setup step installs it (the
// wizard skips administrator-only entries); an update never installs it.
// Whether it is installed is the Agent's own record (core.EvidenceCarried:
// its four files present and sealed). "Requires MariaDB or PostgreSQL" is the
// panel's and the Agent's own refusal (DBM_NO_ENGINE), not a Requires entry:
// Requires cannot say "any of these", and removing one engine must not need
// the tool to go first.
//
// Veritabanı aracının katalog girdisi; S3 ile ManagedServices'e katılır:
// Bileşenler'de listelenir, yönetici onu orada çalıştırır ve kapatır. Yalnız
// yöneticiye aittir; hiçbir paket grubu, kurulum adımı ya da güncelleme onu
// kurmaz.

// DBManagerServiceID is the tool's catalogue id.
const DBManagerServiceID = "dbmanager"

// InstallKind says how a catalogue entry is installed: "" is the
// distribution packages of Packages; InstallKindCarried is a program the
// panel carries, installed and removed by the Agent's own calls.
type InstallKind string

// InstallKindCarried is a program carried by the panel.
const InstallKindCarried InstallKind = "carried"

// DBManagerComponent is the tool's entry. FirewallPorts names the door's
// port: CelikPanel's firewall lets it in while the tool is installed and the
// panel's door holds the port (cmd/panel desiredFirewallPorts).
var DBManagerComponent = ManagedService{
	ID:            DBManagerServiceID,
	Name:          "CelikDBManager",
	Description:   "See and change MariaDB and PostgreSQL databases in the browser. It comes with the panel; nothing is downloaded.",
	Icon:          "🗄️",
	Category:      "database",
	Kind:          KindTool,
	FirewallPorts: []FirewallPort{{Port: 1925, Proto: "tcp"}},
	Install:       InstallKindCarried,
	AdminOnly:     true,
}

// Carried says whether the entry's program is carried by the panel.
func (s *ManagedService) Carried() bool { return s != nil && s.Install == InstallKindCarried }
