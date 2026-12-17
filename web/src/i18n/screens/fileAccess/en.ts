// SCREEN catalogue part "fileAccess" (alpha.117): a site's FTP, SFTP and SSH
// access (Files › FTP, SFTP and SSH) and its refusal codes.
// Key prefixes kept here: fileAccess., err.FILE_ACCESS_.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// "fileAccess" ekran parçası (alpha.117): sitenin FTP, SFTP ve SSH erişimi
// (Erişim sekmesi) ve ret kodları.

export const enFileAccessScreens = {
    'fileAccess.title': 'FTP, SFTP and SSH',
    'fileAccess.desc': 'Connect to this site’s files with a program such as FileZilla. You sign in as the site’s own account and see only this site’s folder; the rest of the server stays closed.',
    'fileAccess.checking': 'Reading this site’s access from the server…',
    'fileAccess.unknown': 'This site’s access could not be read just now. Nothing was changed. Try again.',
    'fileAccess.enable': 'File access (FTP and SFTP)',
    'fileAccess.enableHint': 'FTP is always encrypted (FTP over TLS); plain FTP is not offered. SFTP uses the same user name and password and opens no command line.',
    'fileAccess.ssh': 'Command line (SSH)',
    'fileAccess.sshHint': 'A command line closed to this site’s folder, with basic file tools only. Turn it on only if you need it.',
    'fileAccess.sshNotInPlan': 'The command line is not part of this subscription’s plan. File access is not affected; the provider can add it.',
    'fileAccess.passwordIsSet': 'A password is set. Leave this empty to keep it. CelikPanel does not store it and cannot show it again.',
    'fileAccess.passwordNone': 'No password yet. Set one, or add an SSH key below. CelikPanel does not store it.',
    'fileAccess.keys': 'SSH keys',
    'fileAccess.keysNone': 'No key yet. A key is safer than a password.',
    'fileAccess.keyRemove': 'Remove',
    'fileAccess.keyHint': 'Paste one public key (the .pub file), for example ssh-ed25519 AAAA… you@laptop. Never paste the private key.',
    'fileAccess.review': 'Review the change',
    'fileAccess.reviewNothing': 'Nothing is changed yet; change something above to review it.',
    'fileAccess.passwordAfterTick': 'Opens when File access above is ticked.',
    'fileAccess.apply': 'Apply the change',
    'fileAccess.cancel': 'Cancel',
    'fileAccess.previewTitle': 'The server will change this:',
    'fileAccess.previewNothing': 'Nothing on the server needs to change.',
    'fileAccess.previewUnknown': 'The server’s answer did not arrive, so the change was not reviewed. Nothing was changed. Try again.',
    'fileAccess.saved': 'Access is open. Connect with the details at the top of this part.',
    'fileAccess.closed': 'Access is closed. The site keeps running.',
    // A change runs in the panel's progress window (alpha.169 lab, F15): the
    // page does not say "Access is open." while a closing is being applied.
    'fileAccess.applying': 'Changing file access',
    'fileAccess.applyingStep': 'Applying the change on the server',
    // A closing whose access folder is larger than one pass removes: the
    // Agent's reason; nothing of the account needs to be ended (F15).
    'adminNext.access.rootLeftLarge': 'Sign-in for {account} is closed as asked, but its access folder {folder} is not removed yet: it is large and holds more files than one pass removes. Save again: the removal goes on from where it stopped; repeat until this note is gone.',

    'fileAccess.block.noSite': 'This domain has no website files, so there is nothing to connect to. Give it a website first, in the Site section under Site type.',
    'fileAccess.block.notInPlan': 'File access is not part of this subscription’s plan. Your provider can add it; the site’s files are still available in the File manager.',
    'fileAccess.block.suspended': 'This subscription is not active, so access cannot be opened or changed. It can still be closed. Your provider renews the subscription.',
    'fileAccess.block.agentUpgrade': 'The server’s Agent does not offer file access yet. The server administrator finishes the panel update from the panel’s own update page.',
    'fileAccess.block.agentUnavailable': 'The server’s Agent did not answer, so the access state is unknown. Nothing was changed. Try again in a moment.',
    'fileAccess.block.noAccount': 'The site’s system account is missing on the server. The server administrator checks the site in the Site section before access can be opened.',
    'fileAccess.block.accountMismatch': 'An account with this site’s name exists on the server but does not belong to this site, so CelikPanel does not touch it. The server administrator checks it.',
    'fileAccess.block.noSSHD': 'This server has no OpenSSH server, which SFTP needs. Your provider (the server’s administrator) installs it; ask them.',
    'fileAccess.block.sshOwner': 'The server administrator changed CelikPanel’s SSH access file by hand (/etc/ssh/sshd_config.d/60-celikpanel-file-access.conf). CelikPanel keeps it and changes nothing until it is removed or put back.',
    'fileAccess.block.keysOwner': 'This account’s key file was changed by hand on the server. CelikPanel keeps it and does not change the keys here.',
    'fileAccess.block.passwordAuthOff': 'This server accepts only SSH keys for SFTP and SSH. Add a key below; FTP still uses the password.',
    'fileAccess.block.ftpMissing': 'FTP is not installed on this server, so use SFTP with the same user name and password. Your provider (the server’s administrator) installs FTP; ask them if you need it.',
    'fileAccess.block.ftpMissingAdmin': 'FTP (vsftpd) is not installed, so only SFTP works. The button opens vsftpd’s install window; CelikPanel sets it up for FTP over TLS only.',
    'fileAccess.block.ftpOwner': 'The server administrator configured FTP (vsftpd) by hand, so CelikPanel does not change it. SFTP works; FTP follows the administrator’s settings.',
    'fileAccess.block.selfSigned': 'FTP uses the server’s own certificate, so FileZilla asks once whether to trust it. Trust it only if its SHA-256 fingerprint is {sha}.',
    'fileAccess.block.fail2ban': 'Fail2ban is not installed, so repeated wrong passwords are not blocked. Installing it is recommended.',
    'fileAccess.block.shells': '{count} hosting account(s) on this server still have a command line from before this release. Turning access on or off for a site closes it for that subscription.',

    'fileAccess.warn.ftp_not_installed': 'FTP is not installed on this server; SFTP works.',
    'fileAccess.warn.ftp_owner_config': 'FTP is configured by hand on this server, so CelikPanel did not change it; SFTP works.',
    'fileAccess.warn.ftp_rejected': 'FTP could not be updated; the previous FTP settings are back. SFTP works. The server administrator checks vsftpd.',
    'fileAccess.warn.ftp_self_signed': 'FTP uses the server’s own certificate; FileZilla asks once whether to trust it.',
    'fileAccess.warn.ftp_firewall_closed': 'FTP is set up, but its ports could not be opened in the server’s firewall, so FTP may not be reachable from outside; SFTP works. The server administrator installs the FTP server again in Components (its settings are kept), which opens them.',
    'fileAccess.warn.fail2ban_missing': 'Fail2ban is not installed, so repeated wrong passwords are not blocked.',
    'fileAccess.warn.fail2ban_failed': 'The FTP ban rule could not be added to Fail2ban; access works.',
    'fileAccess.warn.fail2ban_owner_config': 'Fail2ban’s FTP rule was changed by hand, so CelikPanel kept it.',
    'fileAccess.warn.ssh_password_auth_off': 'This server accepts only SSH keys for SFTP; add a key, or use FTP with the password.',
    'fileAccess.warn.jail_no_devices': 'The command line’s folder is on a disk mounted without device files, so some tools may not work.',
    'fileAccess.warn.jail_programs_missing': 'Some command-line tools are not installed on this server, so they are not in the command line. The rest of the command line works. The server’s administrator can install them with the system’s package manager and then save access here again.',
    'fileAccess.warn.jail_programs_missing_named': 'Not installed on this server, so not in the command line: {names}. The rest of the command line works. Your provider (the server’s administrator) can install them; ask them if you need them.',
    'fileAccess.sshTools.missing': 'The command line (SSH) cannot be turned on yet: this server lacks {names}, and the command line takes its tools from the server. FTP and SFTP work.',
    'fileAccess.sshTools.kept': 'This account keeps its command line meanwhile, without these tools.',
    'fileAccess.sshTools.admin': 'Install them here with one press: the distribution’s official packages {packages}. The option appears as soon as they are installed.',
    'fileAccess.sshTools.install': 'Install the tools',
    'fileAccess.sshTools.installed': 'The tools are installed. You can turn the command line on now.',
    'fileAccess.sshTools.changed': 'What is missing changed meanwhile, so nothing was installed. The list was read again; install again.',
    'fileAccess.sshTools.failed': 'The tools were not installed. The package manager said: {reason}. Fix this on the server, then press the button again.',

    'fileAccess.recipe.title': 'Connect with FileZilla',
    'fileAccess.recipe.username': 'User name',
    'fileAccess.recipe.step1': 'Open File → Site Manager and choose New site.',
    'fileAccess.recipe.step2': 'For FTP: protocol FTP, host {host}, encryption “Require explicit FTP over TLS”.',
    'fileAccess.recipe.step3': 'Logon type Normal, user {username}, and your password.',
    'fileAccess.recipe.step5': 'For SFTP instead: protocol SFTP, host {host}, port {port}, the same user and password or your key.',
    'fileAccess.recipe.note': 'FTP uses passive ports {min}–{max}.',

    'err.FILE_ACCESS_INVALID': 'CelikPanel did not accept this input, so nothing was changed.',
    'err.FILE_ACCESS_UNAVAILABLE': 'This domain has no website files, so there is nothing to connect to. Give it a website first.',
    'err.FILE_ACCESS_NOT_PERMITTED': 'File access is not part of this subscription’s plan, so nothing was changed. Your provider can add it.',
    'err.FILE_ACCESS_SSH_NOT_PERMITTED': 'The command line is not part of this subscription’s plan, so nothing was changed. File access is not affected.',
    'err.FILE_ACCESS_SUBSCRIPTION_INACTIVE': 'This subscription is not active, so access cannot be opened. Your provider renews it.',
    'err.FILE_ACCESS_AGENT_UPGRADE_REQUIRED': 'The server’s Agent does not offer file access yet, so nothing was changed. The server administrator finishes the panel update.',
    'err.FILE_ACCESS_REFUSED': 'The server did not make the change; what it had is still in place.',
    'err.FILE_ACCESS_REFUSED.sshd_include_missing': 'The server’s SSH configuration does not read CelikPanel’s access file, so nothing was opened. The server administrator puts it right.',
    'err.FILE_ACCESS_REFUSED.jail_tools_missing': 'The server lacks tools of the command line, so it was not turned on. The server administrator installs them on this page first.',
    'err.FILE_ACCESS_REFUSED.sshd_owner_config': 'CelikPanel’s SSH access file was changed by hand, so CelikPanel changed nothing. The server administrator removes it or puts CelikPanel’s version back.',
    'err.FILE_ACCESS_REFUSED.chroot_unsafe': 'A folder that holds this server’s hosting folders is not owned by root or is writable by others, so the account cannot be closed into its own folder. Nothing was opened. The server administrator puts that folder right.',
    'err.FILE_ACCESS_REFUSED.sshd_missing': 'This server has no OpenSSH server, so nothing was opened. The server administrator installs it.',
    'err.FILE_ACCESS_REFUSED.sshd_rejected': 'The SSH server refused the new configuration, so nothing was changed and access is as it was. The server administrator checks the SSH configuration; then try again.',
    'err.FILE_ACCESS_REFUSED.no_account': 'The site’s system account is missing on the server, so nothing was changed.',
    'err.FILE_ACCESS_REFUSED.account_mismatch': 'The account with this site’s name does not belong to this site, so CelikPanel did not touch it.',
};

export type FileAccessScreenKey = keyof typeof enFileAccessScreens;
