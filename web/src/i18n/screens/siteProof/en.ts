// SCREEN catalogue part "siteProof" (14 December 2026, D-053's last fix
// round, docs/TENANT-ISOLATION.md 3b): a step of a site that was not done
// because the site's folder could not be confirmed as this site's own, or
// because the site was deleted or its name went to another site while the
// step waited. A customer's and a reseller's sentences say that the provider
// acts; the administrator's name the folder and the next action. A part of
// its own, since "errors" and "sites" are at their budgets; no part's budget
// is raised.
//
// "siteProof" ekran parçası: sitenin klasörü bu sitenin olarak doğrulanamadığı
// ya da adım beklerken site silindiği veya adı başka bir siteye geçtiği için
// yapılmayan adımlar.

export const enSiteProofScreens = {
    'err.SITE_NOT_PROVED': 'This was not done, and nothing was read or written: the site’s files on the server could not be confirmed as this site’s own. Read the page again; if it stays, ask your provider.',
    'err.SITE_NOT_PROVED.absent_admin': 'Nothing was read or written: the folder of {name} ({folder}) is missing on this server. Delete the site and add it again, then restore its backup if it has one.',
    'err.SITE_NOT_PROVED.no_mark_admin': 'Nothing was read or written: the folder {folder} does not carry CelikPanel’s mark of this site (it was made or replaced outside CelikPanel). Check it on the server; to start again, move it aside, delete the site and add it again, then put its files back.',
    'err.SITE_NOT_PROVED.other_site_admin': 'Nothing was read or written: the folder {folder} belongs to an earlier site named {name}. Move it aside on the server, then delete this site and add it again.',
    'err.SITE_NOT_PROVED.later_site_admin': 'Nothing was read or written: this request was for an earlier site named {name}, and the folder {folder} now belongs to a later site of that name. Nothing on the server is to be moved: read the page again.',
    'err.SITE_NOT_PROVED.unreadable_admin': 'Nothing was read or written: CelikPanel could not read the mark of the folder {folder}. Check the folder and its file system on the server, then try again.',
    'err.SITE_NOT_PROVED.incomplete_admin': 'Nothing was read or written: the request did not name the site {name} completely. This is a fault in CelikPanel: try again; if it stays, report it.',
    'err.SITE_CHANGED': 'This was not done, and nothing was changed: while it waited, the site was deleted, renamed or moved to another subscription, or its name went to another site. Read the page again to see the site as it is now.',
    'err.WORDPRESS_SITE_CHANGED': 'This did not go on: while it waited for its turn, the site was deleted, renamed or moved to another subscription, or its name went to another site, so nothing more was done for it (a backup made before an update was not put back). Read the page again to see the site as it is now.',
    'err.RUNTIME_APP.site_not_proved': 'Nothing was changed: the site’s files on the server could not be confirmed as this site’s own. Read the page again; if it stays, the server’s administrator checks the site’s folder.',
    'err.SERVICE_APP.site_not_proved': 'Nothing was changed: the site’s files on the server could not be confirmed as this site’s own. Read the page again; if it stays, the server’s administrator checks the site’s folder.',
    // A deletion refused before it started, because the site's folder lacks
    // the mark or its mark cannot be read (S5).
    'err.SITE_NOT_DELETED': 'The site was not deleted, and nothing was changed: something on the server must be put right first, and your provider does that. Ask your provider, then delete the site again.',
    'err.SITE_NOT_DELETED.no_mark_admin': 'Nothing was deleted: the folder {folder} named after {name} lacks CelikPanel’s mark, so CelikPanel does not delete this site. Move that folder to another place on the server, outside the sites folder, and delete the site again: the rest of the site is then removed, and the moved folder is yours to keep or remove.',
    'err.SITE_NOT_DELETED.unreadable_admin': 'Nothing was deleted: CelikPanel could not read the mark of the folder {folder} named after {name}, so it does not delete this site. Check the folder and its file system on the server, or move the folder to another place outside the sites folder and delete the site again: the rest of the site is then removed, and the moved folder is yours.',
    // A deletion refused, or stopped at the website, because another task of
    // the site still ran (SF6); the administrator also reads the way out.
    'err.SITE_NOT_DELETED.step_running': 'The site was not deleted, and nothing was changed: another task of the site is still running (for example a restore, an update or a scan). Wait until it has finished, then delete the site again.',
    'err.SITE_NOT_DELETED.step_running_admin': 'Nothing was deleted: another task of the site is still running (for example a restore, an update or a scan). Wait until it has finished, then delete the site again. If no task of the site is shown as running and this stays, a task hangs on the server: restart the CelikPanel Agent (sudo systemctl restart celikpanel-agent; the websites keep running, and other tasks running at that moment may end unfinished), then delete the site again. If the Agent does not stop, restart the server.',
    'err.DOMAIN_DELETION_FAILED.site_step_running': 'The deletion stopped before removing the website: another task of the site was still running (for example a restore, an update or a scan), so nothing of the website was removed. Wait until it has finished, then use “Retry this deletion”: it goes on from where it stopped.',
    'err.DOMAIN_DELETION_FAILED.site_step_running_admin': 'The deletion stopped before removing the website: another task of the site was still running (for example a restore, an update or a scan), so nothing of the website was removed. Wait until it has finished, then use “Retry this deletion”. If no task of the site is shown as running and this stays, a task hangs on the server: restart the CelikPanel Agent (sudo systemctl restart celikpanel-agent; the websites keep running, and other tasks running at that moment may end unfinished), then retry. If the Agent does not stop, restart the server.',
    // A creation refused because the sites' file system does not keep the
    // site's mark (S7); "nothing was created" only after a confirmed take-back.
    'err.SITE_NOT_CREATED': 'The site could not be created, and nothing was created for it: the server must be put right first, and your provider does that. Ask your provider, then add the site again.',
    'err.SITE_NOT_CREATED.no_mark_admin': 'The site {name} could not be created, and nothing was created for it: CelikPanel could not put its mark on the new site’s folder, because the file system that holds the sites folder {folder} does not keep such marks (extended attributes). Put the sites folder on a file system that keeps them (ext4, XFS or Btrfs), then add the site again.',
    'err.SITE_NOT_CREATED.unconfirmed': 'The site {name} could not be created, and CelikPanel could not confirm that everything made for it was removed, so the domain stays in the list. Delete the domain there, then add the site again.',
    // A file access change refused while the site is being deleted, or because
    // the site's folder was not proved this site's; an account of another site
    // whose existence could not be read (its access is kept).
    'err.FILE_ACCESS_REFUSED.site_being_deleted': 'This site is being deleted, so nothing was changed.',
    'err.FILE_ACCESS_REFUSED.home_not_proved': 'The site’s folder on the server could not be confirmed as this site’s own, so nothing was changed.',
    'filechg.accountUnknown': 'Whether {name} still exists could not be read, so its access is left as it is.',
    'err.FILE_ACCESS_REFUSED.account_unreadable': 'The server could not read its list of accounts, so nothing was changed. Try again in a moment; if it stays, the server administrator checks the server.',
    // A site's log that could not be read or cleared; the server's own line
    // is the administrator's only (its details).
    'err.DOMAIN_LOG_UNREADABLE': 'This log could not be read from the server, so no lines are shown; nothing was changed. Try again in a moment. If it stays, the server administrator checks the server.',
    'err.DOMAIN_LOG_NOT_CLEARED': 'The log was not cleared. Try again; if it stays, the server administrator checks the server.',
    'err.DOMAIN_LOG_CLEAR_UNKNOWN': 'The server did not answer, so it is not known whether the log was cleared. Clearing again is safe.',
    // A deletion stopped at a program of the site's account (S6); the
    // administrator only (anybody else reads whom to ask).
    'err.DOMAIN_DELETION_FAILED.site_processes_left': 'The deletion stopped: sign-in to the site’s account {account} is closed and the site no longer answers, but a program of the account could not be ended, so the account, its files and its access folder are kept. On the server, ps -o pid,stat,args -u {account} shows what still runs; end it (sudo pkill -KILL -u {account}; a program in state D waits for its disk or network and may need the server restarted), then use “Retry this deletion”: it goes on from where it stopped.',
    'dashboard.audit.action.subscription.transfer_rotate_refused': 'the server refused to remove the earlier owner’s password and keys of a transferred subscription',
    'dashboard.audit.action.wordpress.update.site_changed': 'a failed WordPress update was not put back from its backup, because meanwhile the site was deleted, renamed or moved to another subscription, or its name went to another site',
    // A login that could not sign in, the administrator's form (it names the
    // server's programs; anybody else reads ftpLogins' plain sentence).
    'err.FTP_LOGIN_REFUSED.no_sign_in_admin': 'The login could not sign in on this server: SSH accepts only keys here (or refuses accounts without a command line) and FTP over TLS is not available, so it was not created and the earlier steps were put back. The server administrator installs the FTP server (vsftpd) from Components, or allows passwords for SSH; CelikPanel does not change the SSH settings.',
    // A start folder's temporary folder too large to count (S2), on the plan card.
    'myPlan.diskAccessTooLarge': 'The temporary folder of the command-line access of {sites} holds too many files to count, so uploads are restricted until you delete what you do not need there; the next measurement then decides.',
    // A closing whose open session could not be ended (S3): right after the
    // change, and standing while the server still shows it.
    'fileAccess.incomplete.sign_in': 'Sign-in is closed: no new FTP, SFTP or SSH session can start. One open session could not be ended, so closing is not finished; your provider ends it. Ask them, then save again.',
    'fileAccess.incomplete.command_line': 'The command line is off: it cannot be started again. One open session could not be ended, so turning it off is not finished; your provider ends it. Ask them, then save again.',
    'adminNext.access.incomplete.sign_in': 'Sign-in for {account} is closed: no new FTP, SFTP or SSH session can start. One open session of the account could not be ended, so its access folder stays attached until it ends. End it on the server (sudo loginctl terminate-user {account}), then save again.',
    'adminNext.access.incomplete.command_line': 'The command line of {account} is off and cannot be started again. One open session of the account could not be ended, so the command line’s folders stay until it ends. End it on the server (sudo loginctl terminate-user {account}), then save again.',
    'fileAccess.closingLeft': 'Sign-in is closed, but closing it is not finished on the server yet; your provider finishes it. Ask them, then save again.',
    'fileAccess.commandLineLeft': 'The command line is off and cannot be started again, but turning it off is not finished on the server yet; your provider finishes it. Ask them, then save again.',
    'adminNext.access.closingLeft': 'Sign-in for {account} is closed, but closing it is not finished on the server: a program of the account still runs (an open session, or the site’s own PHP, applications or scheduled tasks), or some of its access folder could not be removed yet. End every program of the account on the server (sudo pkill -KILL -u {account}: the site’s PHP and applications start again by themselves within seconds, its scheduled tasks at their next time, and the site may not answer for those seconds), then save again at once: it goes on from where it stopped. If it stays, ps -o pid,args -u {account} shows which program of the site keeps filling the folder; put that right in the site (for example its scheduled task), then save again.',
    'adminNext.access.commandLineLeft': 'The command line of {account} is off and cannot be started again, but its folders are still in the account’s access folder: a program of the account still uses them (an open session, or the site’s own PHP, applications or scheduled tasks), or they could not be removed yet. End every program of the account on the server (sudo pkill -KILL -u {account}: the site’s PHP and applications start again by themselves within seconds, its scheduled tasks at their next time, and the site may not answer for those seconds), then save again at once: it goes on from where it stopped. If it stays, ps -o pid,args -u {account} shows which program of the site keeps filling the folder; put that right in the site (for example its scheduled task), then save again.',
    // A removal that could not finish yet (S1): sign-in is closed already.
    'fileAccess.warn.root_left': 'Sign-in is closed as you asked. Some files the access left on the server could not be removed yet; your provider finishes this. Saving again goes on with it.',
    'adminNext.access.rootLeft': 'Sign-in for {account} is closed as asked, but its access folder {folder} could not be removed yet: a program of the account still uses it or keeps changing it (an open session, or the site’s own PHP, applications or scheduled tasks), or it holds more files than one pass removes. End every program of the account on the server (sudo pkill -KILL -u {account}: the site’s PHP and applications start again by themselves within seconds, its scheduled tasks at their next time, and the site may not answer for those seconds), then save again at once: the removal goes on from where it stopped. If it stays, ps -o pid,args -u {account} shows which program of the site keeps filling the folder; put that right in the site (for example its scheduled task), then save again.',
} as const;

export type SiteProofScreenKey = keyof typeof enSiteProofScreens;
