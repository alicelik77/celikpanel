// SCREEN catalogue part "fileAccessView" (13 December 2026, D-052,
// docs/FILE-ACCESS-VIEW.md): a site's FTP, SFTP and SSH access shows the site
// under its domain name, in a root of its own. The optional folder step of
// the FileZilla box, the site's folder not attached, an account kept in the
// earlier folder and why (the administrator's sentences name the unit and
// the command; a customer's never do), and the change list's sentences for
// the account's own folder. A part of its own, because "connectionDetails" is
// at its budget; no part's budget is raised.
//
// "fileAccessView" ekran parçası: dosya erişimi siteyi alan adıyla, kendine
// ait bir kökte gösterir.

export const enFileAccessViewScreens = {
    'conndet.stepFolderOptional': 'If you like, set Default remote directory on the Advanced tab to {folder}, so the program opens your site’s folder directly; your site’s files are in public_html there. This is optional, and a folder saved there before keeps working.',
    'conndet.viewDetached': 'Your site’s folder is not attached to your access as it should be right now, so your program may not open it. Your files are safe. Your provider (the server’s administrator) puts it right; ask them.',
    'conndet.viewDetachedAdmin': 'This site’s folder is not attached to the account’s file access as it should be, so a program that signs in may not open it; the site and its files are fine. On the server run sudo systemctl restart {unit}, then open this page again. sudo systemctl status {unit} shows why it was not attached.',
    'conndet.viewFailedAdmin': 'On the server, sudo systemctl status {unit} shows why the folder was not attached.',
    'conndet.layoutKept': 'Your access works as before: your program shows the site’s folder under its earlier name. Your provider can change that on the server.',
    'conndet.layoutKept.ftp_owner': 'This account still sees the site’s folder under its number, because FTP (vsftpd) was set up by hand on this server and CelikPanel leaves it alone. To show the folder under the site’s name, put CelikPanel’s FTP settings back, then wait for the panel’s next start, or turn this access off and on again.',
    'conndet.layoutKept.unit_owner': 'This account still sees the site’s folder under its number, because {file} was changed by hand and CelikPanel leaves it alone. Remove it or put CelikPanel’s version back, then wait for the panel’s next start.',
    'conndet.layoutKept.group_shared': 'This account still sees the site’s folder under its number, because other accounts share its group, so a folder only its group can read would not be its alone. Take the other accounts out of the group, then wait for the panel’s next start.',
    'conndet.layoutKept.failed': 'Showing the site’s folder under its name did not work here, so this account keeps the folder it had; it works as before. The panel tries again at its next start; Recent activity says what went wrong.',
    'filechg.jailUpdateOwn': 'The command line’s tools are prepared in this account’s own folder.',
    'filechg.jailRemoved': 'The command line’s tools are taken out of this account’s folder.',
    'filechg.viewMade': '{name} gets a folder of its own, where the site’s folder carries the site’s name.',
    'filechg.viewChecked': 'The folder of {name} that shows the site under its name is checked.',
    'filechg.viewRemoved': 'The folder of {name} that showed the site under its name is removed; the site’s files stay.',
    'filechg.viewKept': 'The folder of {name} was changed by hand on the server, so it is left as it is.',
} as const;

export type FileAccessViewScreenKey = keyof typeof enFileAccessViewScreens;
