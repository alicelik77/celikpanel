// SCREEN catalogue part "mailboxSize" (20 December 2026): a mailbox's size is
// typed and shown in GB, with "No limit" (mail.size.), the plan's refusal of a
// size above its largest mailbox (err.MAILBOX_SIZE_ABOVE_PLAN) and the mailbox
// row's "Copy its mail…" (mail.row.copyMail). A part of its own, because
// "mailDatabases" is at its budget; no part's budget is raised.
//
// "mailboxSize" ekran parçası: posta kutusu boyutu GB olarak ve "Sınır yok",
// planın en büyük posta kutusu reddi ve satırın "Postasını kopyala…" girdisi.

export const enMailboxSizeScreens = {
    'mail.size.noLimit': 'No limit',
    'mail.size.noLimitWarn': 'Without a limit the mailbox can grow until the server’s disk is full, and a full disk stops mail for every domain.',
    'mail.size.invalid': 'Type the size in GB, for example 0.5, 1, 10 or 100 (at most 1024).',
    'mail.size.usedNoLimit': '{used}, no limit',
    'err.MAILBOX_SIZE_ABOVE_PLAN': 'This hosting plan allows mailboxes of at most {limit}, so nothing was changed. Choose {limit} or less, or ask your provider or administrator for a larger plan.',
    'err.MAILBOX_SIZE_ABOVE_PLAN.no_limit': 'This hosting plan allows mailboxes of at most {limit}, so a mailbox without a size limit cannot be chosen and nothing was changed. Choose {limit} or less, or ask your provider or administrator.',
    'mail.row.copyMail': 'Copy its mail…',
    // 23 Dec 2026: a mailbox or a domain is not deleted while mail comes back into it.
    'err.MAIL_BACK_ACTIVE': 'Mail is being brought back into {address}, so nothing was deleted. Stop it first (the domain\'s Mail section, Mail backups, Bring mail back, Stop) or wait until it is done, then delete.',
} as const;

export type MailboxSizeScreenKey = keyof typeof enMailboxSizeScreens;
