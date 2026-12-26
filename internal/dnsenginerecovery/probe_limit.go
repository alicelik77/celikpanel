package dnsenginerecovery

import "time"

// nativeProbeLimit bounds one question to systemctl or ss. The proofs that a
// DNS server was put back ask several, inside their caller's own limit. On a
// slow server systemd answered after 2.5 s and more (25 December 2026); a
// three-second limit made a rollback that had succeeded look unproven.
const nativeProbeLimit = 10 * time.Second
