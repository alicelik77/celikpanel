// SCREEN catalogue part "licenseFile" (15 December 2026, D-047 amendment of
// that date): the operator licence, a licence file signed for this server and
// placed on it by root, never checked online. What the license page says while
// it is valid, in its last 30 days and after its end, and the sentence for a
// file that is present but was not accepted, one per reason (who acts, what to
// do, how the panel resumes). A part of its own, because "settings" is at its
// budget; no part's budget is raised.
//
// "licenseFile" ekran parçası: bu sunucu için imzalanmış, çevrimiçi denetlenmeyen
// lisans dosyası.

export const enLicenseFileScreens = {
    "license.operator.title": "This server runs on a license signed for it",
    "license.operator.help": "Holder: {holder}. Valid until {until}. This license is a file placed on this server; it is not checked online, and the panel does not contact the license service while it is valid.",
    // A license file is never checked online: its clock is compared with the date the file was signed.
    "license.clockBehind.operatorHelp": "This server's clock is earlier than the date its license file was signed, or was set back, so the license cannot be confirmed. Sites, mail, DNS and scheduled tasks keep running. The server administrator should turn on time synchronisation (for example: timedatectl set-ntp true) or correct the clock, then press Check again.",
    "license.operator.soonTitle": "This server's license file ends on {until}",
    "license.operator.soonHelp": "Before that date the server's owner signs a new license file for this server with the operator-licence tool and places it on the server as root. The panel reads the new file at its next request; nothing else changes.",
    "license.operator.expiredHelp": "This server's license file has ended. The server's owner places a new license file signed for this server, or you can enter a license key below. The panel opens again as soon as either is valid. Sites, mail, DNS and scheduled tasks keep running.",
    "license.operatorFile.title": "A license file for this server is present but was not accepted",
    "license.operatorFile.note": "Nothing was changed: this file opens nothing, and the license shown here is judged as before.",
    "license.operatorFile.malformed": "The file is damaged or incomplete. The server's owner signs a new file for this server and places it again; the panel reads it at its next request.",
    "license.operatorFile.unknown_format": "The file is of a kind this panel release does not read. The server's owner signs a new file with the operator-licence tool that matches this release, or updates the panel; the panel reads the file at its next request.",
    "license.operatorFile.bad_signature": "The file's signature does not match the key this panel release trusts. The server's owner signs a new file with the right key and places it again; the panel reads it at its next request.",
    "license.operatorFile.other_server": "The file was signed for another server. The server's owner signs a file with this server's machine ID (cat /etc/machine-id) and places it again; the panel reads it at its next request.",
    "license.operatorFile.no_key": "This panel release carries no key for license files, so no file can be accepted. Install a CelikPanel release that carries it by updating the panel; the file is then read at the next request.",
    "license.operatorFile.not_regular": "The file is a link or not a regular file. The server's owner places it again as a regular file with the command the operator-licence tool prints; the panel reads it at its next request.",
    "license.operatorFile.not_root_owned": "The file is not owned by root. The server's owner places it again with the command the operator-licence tool prints (owner root, group celikpanel, mode 0640); the panel reads it at its next request.",
    "license.operatorFile.writable": "Users other than root can change the file. The server's owner runs, as root: chmod 0640 /etc/celikpanel/operator-license.json; the panel reads it at its next request.",
    "license.operatorFile.too_large": "The file is larger than a license file can be. The server's owner places the file the operator-licence tool wrote again; the panel reads it at its next request.",
    "license.operatorFile.unreadable": "The panel could not read the file. The server's owner places it again with the command the operator-licence tool prints (owner root, group celikpanel, mode 0640); the panel reads it at its next request.",
} as const;

export type LicenseFileScreenKey = keyof typeof enLicenseFileScreens;
