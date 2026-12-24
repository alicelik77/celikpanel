// SCREEN catalogue part "mailRemoteLines" (23 December 2026): what the remote
// copy of the mail says outside its own page - its Problems now line
// (pnow.mail_remote., worded by group of reason), the activity log's words and
// the refusals. A part of its own, because "dashboard" and "errors" are near
// their budgets; no part's budget is raised. The page's words: ../mailRemote.
//
// "mailRemoteLines" ekran parçası: postaların uzak kopyasının Sorunlar satırı,
// işlem kaydı sözleri ve retleri.

export const enMailRemoteLinesScreens = {
    'pnow.source.mail_remote': 'the remote copies of the mail',
    'pnow.mail_remote.title': 'Mail is not reaching its remote place: {value} mailboxes',
    'pnow.mail_remote.title_kept': 'Older mail copies at the remote place are not being cleared: {value} mailboxes',
    'pnow.mail_remote.action': 'Open Mail backups',
    'pnow.mail_remote.body_program': 'The program that sends the copies is missing or cannot be used on this server ({domain}). Who acts: the administrator. Next: open Mail backups, Remote copy; the reason and the button are there. The nightly copies and the mail itself go on.',
    'pnow.mail_remote.body_place': 'The place “{other}” could not be used for {domain}. Who acts: whoever manages the place. Next: open Mail backups, Remote copy, for the reason, then test the destination under Settings, Remote backups. Sending is tried again by itself.',
    'pnow.mail_remote.body_passphrase': 'The passphrase of “{other}” does not open the copies there ({domain}): it was changed there, outside CelikPanel. Who acts: the person who manages that place. Next: open Mail backups, Remote copy; what can be done is there.',
    'pnow.mail_remote.body_store': 'The copies at “{other}” are missing, damaged or not the ones this server made ({domain}). Who acts: whoever manages the mail. Next: open Mail backups, Remote copy; what can be done is there. CelikPanel starts no new store by itself.',
    'pnow.mail_remote.body_foreign': 'At “{other}” there are copies of {domain} that this server did not send. No older copy is deleted because of that; sending goes on. Who acts: the administrator. Next: open Mail backups, Remote copy, and say there which server goes on.',
    'pnow.mail_remote.body_ahead': 'A copy of {domain} at “{other}” carries a later date than the one sent last. Until that date has passed no older copy is deleted; sending goes on. Who acts: the administrator. Next: check the clock of the server, then open Mail backups, Remote copy.',
    'pnow.mail_remote.body_kept': 'The newest copies of {domain} were sent; older ones at “{other}” could not be cleared. Next: open Mail backups, Remote copy; the reason and who acts are there.',
    'pnow.mail_remote.body_night': 'This server has made no new nightly copy of {domain} for two days, so nothing new was sent to “{other}”. Who acts: the administrator. Next: Mail backups says why the night was not made.',
    'pnow.mail_remote.body_slow': 'Sending {domain} to “{other}” has not finished for two days or longer. Nobody has to act: it goes on by itself. If this line stays, the line to the place is too slow for this much mail.',
    'pnow.mail_remote.body': 'The copies of {domain} could not be sent to “{other}”. Who acts: the administrator. Next: open Mail backups, Remote copy; the reason is there. It is tried again by itself.',
    'audit.resource.mail_remote_engine': 'Remote copy of the mail',
    'dashboard.audit.action.backup.remote.passphrase': 'looked at the passphrase of a remote backup destination',
    'dashboard.audit.action.mail.remote.engine': 'installed the program that sends mail copies to a remote place',
    'dashboard.audit.action.mail.remote.failed': 'a mail copy could not be sent to its remote place',
    'dashboard.audit.action.mail.remote.own': 'said that this server goes on with the mail copies at a remote place',
    'dashboard.audit.action.mail.remote.plan': 'changed where the copies of the mail are sent',
    'dashboard.audit.action.mail.remote.remove': 'asked to delete mail copies at a remote place',
    'dashboard.audit.action.mail.remote.removed': 'deleted mail copies at a remote place',
    'dashboard.audit.action.mail.remote.renew': 'started a new store for a mailbox’s remote copies',
    'dashboard.audit.action.mail.remote.send': 'sent the mail copies to their remote place',
    'dashboard.audit.action.mail.remote.unlisted': 'took remote mail copies off the list; nothing was deleted at the place',
    'err.REMOTE_DESTINATION_HAS_MAIL': 'Mail copies are sent to this destination or are being worked on there, so it was not removed. Turn the remote copy off first (Mail backups, Remote copy), then remove the destination.',
    'err.MAIL_REMOTE_UNSUPPORTED': 'Nothing was changed: the program that sends mail copies is too old in this system’s packages, or is not in them ({detail}). It works on Debian 13, Ubuntu 26.04 and later.',
    'err.MAIL_REMOTE_NOTHING_TO_SEND': 'The newest nightly copy of every mailbox is there already, or was tried within the last minute.',
    'err.MAIL_REMOTE_STILL_USED': 'This mailbox is still sent there, so nothing was deleted. Turn the remote copy off first.',
    'err.MAIL_REMOTE_CHANGED': 'This remote copy is no longer as the page showed it. The page was read again.',
    'err.PASSPHRASE_PASSWORD_WRONG': 'The password or the code is not correct.',
    'err.PASSPHRASE_TOO_MANY_TRIES': 'Too many attempts. Wait a few minutes, then try again.',
} as const;

export type MailRemoteLinesScreenKey = keyof typeof enMailRemoteLinesScreens;
