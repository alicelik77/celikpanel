// SCREEN catalogue part "fileAccessView" (13 December 2026, D-052,
// docs/FILE-ACCESS-VIEW.md): a site's FTP, SFTP and SSH access shows the site
// under its domain name, in a root of its own. The optional folder step of
// the FileZilla box, the site's folder not attached, access not opened
// because that root could not be made (the administrator's sentences name the
// cause and the fix; a customer's and a reseller's say that the provider puts
// it right), and the change list's sentences for the account's own folder. A
// part of its own, because "connectionDetails" is at its budget; no part's
// budget is raised.
//
// "fileAccessView" ekran parçası: dosya erişimi siteyi alan adıyla, kendine
// ait bir kökte gösterir.

export const enFileAccessViewScreens = {
    'conndet.stepFolderOptional': 'Optional: set Default remote directory on the Advanced tab to {folder}, so the program opens your site’s folder directly. Your site’s files are in public_html there.',
    'conndet.folderShellHint': 'Your site’s own folder is {folder} here, beside the folders the command line needs. The files the web server shows are in public_html inside it.',
    'conndet.viewDetached': 'Your site’s folder is not attached to your access as it should be right now, so your program may not open it. Your files are safe. Your provider (the server’s administrator) puts it right; ask them.',
    'conndet.viewDetachedAdmin': 'This site’s folder is not attached to the account’s file access as it should be, so a program that signs in may not open it; the site and its files are fine. On the server run sudo systemctl restart {unit}, then open this page again. sudo systemctl status {unit} shows why it was not attached.',
    'conndet.viewRefused': 'File access could not be opened for this site just now. Nothing was changed and your site works as before. Your provider (the server’s administrator) puts it right; ask them, then try again.',
    'conndet.askProvider': 'Your provider (the server’s administrator) puts it right; ask them, then try again.',
    'conndet.viewRefusedAdmin.view_failed': 'File access was not opened and nothing was left behind; the site works as before. Put right what the server reports below, then save again; if the site’s folder could not be attached, sudo systemctl status {unit} shows more. The server reports:',
    'conndet.viewRefusedAdmin.view_group_shared': 'File access was not opened: other accounts are in the group of {name}, so a folder only that group can read would not be this site’s alone. Nothing was changed. On the server take the other accounts out of that group, then save again.',
    'conndet.viewRefusedAdmin.view_unit_owner': 'File access was not opened: {file} was changed by hand on the server, and CelikPanel never overwrites it. Nothing was changed. Remove that file or put CelikPanel’s version back, then save again.',
    'conndet.viewRefusedAdmin.view_name_invalid': 'File access was not opened: this site’s domain name cannot be used as a folder name. Nothing was changed and the site works as before. This is a fault in CelikPanel, not in your settings; report it with the site’s name.',
    'filechg.jailRemoved': 'The command line’s tools are taken out of this account’s folder.',
    'filechg.viewMade': '{name} gets a folder of its own, where the site’s folder carries the site’s name.',
    'filechg.viewChecked': 'The folder of {name} that shows the site under its name is checked.',
    'filechg.viewRemoved': 'The folder of {name} that showed the site under its name is removed; the site’s files stay.',
    'filechg.viewKept': 'The folder of {name} could not be taken away completely yet; the site’s files are not affected.',
} as const;

export type FileAccessViewScreenKey = keyof typeof enFileAccessViewScreens;
