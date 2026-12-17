package main

import (
	"context"
	"log"

	"github.com/alicelik/celikpanel/internal/transport"
)

// FTP's ports when a save of file access takes the package's vsftpd over
// (beta lab A.9, 17 December 2026).
//
// A vsftpd installed before CelikPanel with the package's own files is taken
// over by the first save of file access (its card's ftp_config goes from
// "package" to "managed": file_access_package.go in the Agent). The card then
// read "FTP active", but CelikPanel's firewall opened 21 and the passive range
// only at a Components install, so FTP timed out from outside until the
// administrator pressed Components → vsftpd install. The take-over now runs
// the same firewall synchronisation the Components install runs (the ports
// come from the catalogue's one list, core vsftpdFirewallPorts, through the
// installed services; a firewall that is off stays off). An owner's own
// vsftpd configuration is not taken over and this opens nothing, as before.
//
// Paketin vsftpd'si devralınınca FTP portları Bileşenler kurulumundaki aynı
// güvenlik duvarı eşitlemesiyle açılır; açılamazsa kartta söylenir.

// fileAccessFirewallSync is the firewall synchronisation of the Components
// install; a variable for tests.
var fileAccessFirewallSync = func(p *Panel, ctx context.Context) error { return p.syncFirewall(ctx) }

// openFTPPortsAfterTakeOver synchronises the firewall when this save turned
// the package's vsftpd configuration into CelikPanel's, and answers the
// warning to show when that failed ("" otherwise).
func (p *Panel) openFTPPortsAfterTakeOver(ctx context.Context, before transport.FileAccessStateResponse, after transport.ApplyFileAccessResponse) string {
	if before.Server.FTPConfig != transport.FileAccessFilePackage || after.State.Server.FTPConfig != transport.FileAccessFileManaged {
		return ""
	}
	if err := fileAccessFirewallSync(p, ctx); err != nil {
		log.Printf("file access: vsftpd was taken over, but the firewall could not be synchronised, so FTP's ports may stay closed: %v", err)
		// Its sentence says who acts (web fileAccess.warn.ftp_firewall_closed).
		return transport.FileAccessWarnFTPFirewallClosed
	}
	log.Printf("file access: vsftpd was taken over; the firewall was synchronised with FTP's ports as a Components install does")
	return ""
}
