// SCREEN catalogue part "connectionDetails" (5 Dec 2026, owner: "bağlantı
// bilgileri karmakarışık ... celikpanel açık seçik user friendly olacak"): the
// one block of connection details at the top of a site's FTP, SFTP and SSH
// part, its Copy buttons, the form's password label and quiet command-line
// line, and the plain sentences of the change list built from the Agent's
// kind and action (filechg.). A part of its own, so the "fileAccess" part's
// budget does not change.
// Key prefixes kept here: conndet., filechg.
//
// "connectionDetails" ekran parçası: sitenin FTP, SFTP ve SSH bölümünün en
// üstündeki tek bağlantı bilgileri kutusu, Kopyala düğmeleri ve değişiklik
// listesinin düz cümleleri.

export const enConnectionDetailsScreens = {
    'conndet.title': 'Connection details',
    'conndet.copyLabel': 'Copy {label}',
    'conndet.copied': 'Copied.',
    'conndet.copyFailed': 'This browser did not allow copying, so the value is selected: press Ctrl+C (⌘C on a Mac).',
    'conndet.open': 'Access is open.',
    'conndet.closed': 'Access is closed. Open it below; you then connect with these details.',
    'conndet.password': 'Password',
    'conndet.passwordNone': 'Not set yet. Set one below.',
    'conndet.passwordNoneClosed': 'Not set yet. Tick File access below and type a password there.',
    'conndet.passwordNotYet': 'Not set yet.',
    'conndet.passwordSet': 'Set. CelikPanel does not keep it and cannot show it; set a new one below if you lost it.',
    'conndet.keysOnly': 'For SFTP this server takes only SSH keys.',
    'conndet.server': 'server',
    'conndet.port': 'port',
    'conndet.ftp': 'FTP (always over TLS)',
    'conndet.ftpMissing': 'Not installed on this server; use SFTP.',
    'conndet.folder': 'Start folder',
    'conndet.folderHint': 'Your site’s own folder. The files the web server shows are in public_html inside it; a program site’s program is in app/bin.',
    'conndet.folderRoot': 'You work inside {folder}. The folder above it (/) is closed: if your program shows “Permission denied” for /, nothing is wrong; open {folder}.',
    'conndet.ipHint': 'If the name does not reach this server yet, connect to {ip} instead.',
    'conndet.passwordFor': 'Password for {username}',
    'conndet.newPasswordFor': 'New password for {username}',
    'conndet.sshLater': 'The command line (SSH) is not offered on this server yet; FTP and SFTP work. Your provider can add it.',
    'conndet.sshLaterSFTP': 'The command line (SSH) is not offered on this server yet; SFTP works. Your provider can add it.',
    'conndet.sshKept': 'This account keeps its command line meanwhile.',
    'conndet.stepSFTP': 'Protocol SFTP, host {host}, port {port}.',
    'conndet.stepSFTPLogon': 'Logon type Normal with user {username} and your password, or Key file with your key.',

    'filechg.sftpOpen': 'SFTP is opened for {name}, closed into its own folder.',
    'filechg.sftpClosed': 'SFTP is closed for {name}.',
    'filechg.keysSaved': 'The SSH keys of {name} are saved on the server ({count}).',
    'filechg.keysRemoved': 'The SSH keys of {name} are removed.',
    'filechg.ftpServer': 'FTP over TLS is set up on the server.',
    'filechg.ftpSignIn': 'FTP sign-in with the account’s password is set up.',
    'filechg.ftpList': 'The list of accounts that may use FTP is updated.',
    'filechg.ftpFolder': 'FTP for {name} is closed into its own folder.',
    'filechg.ftpLogin': 'The FTP login {name} is set up.',
    'filechg.ftpRemoved': 'The FTP settings kept for an account without access are deleted; they are written again when its access is opened.',
    'filechg.fail2ban': 'Repeated wrong FTP passwords are blocked (Fail2ban).',
    'filechg.file': 'A setting of the access is updated on the server.',
    'filechg.accountGone': 'The access of {name}, whose site no longer exists, is removed.',
    'filechg.accountKept': '{name} is left as it is.',
    'filechg.group': '{name} joins the group of site accounts.',
    'filechg.shellOpen': 'The command line is opened for {name}.',
    'filechg.shellClosed': 'The command line is closed for {name}.',
    'filechg.passwordSaved': 'The new password of {name} is saved on the server.',
    'filechg.passwordLocked': 'The password of {name} is locked while access is closed.',
    'filechg.passwordUnlocked': 'The password of {name} works again.',
    'filechg.passwordEmpty': 'The empty password of {name} is removed.',
    'filechg.passwordRemoved': 'The password of {name} is removed; a new one is set when access is opened again.',
    'filechg.keysOnly': '{name} can sign in with its SSH keys.',
    'filechg.account': 'A setting of {name} changes.',
    'filechg.jailUpdate': 'The command line’s tools are prepared for this subscription.',
    'filechg.jailMissing': 'Not on this server, so not in the command line: {names}.',
    'filechg.jail': 'The command line’s folder is updated.',
    'filechg.ftpKept': 'FTP is left as it was.',
    'filechg.ftpRestart': 'FTP starts again with the new settings.',
    'filechg.sshReload': 'The SSH server reads the new settings.',
    'filechg.fail2banKept': 'Fail2ban is left as it was.',
    'filechg.fail2banReload': 'Fail2ban reads the new rule.',
    'filechg.service': 'A service on the server takes the change.',
    'filechg.other': 'One more setting changes on the server.',
} as const;

export type ConnectionDetailsScreenKey = keyof typeof enConnectionDetailsScreens;
