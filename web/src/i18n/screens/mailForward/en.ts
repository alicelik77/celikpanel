// SCREEN catalogue part "mailForward" (20 December 2026): a forwarded address
// goes to several addresses, and a mailbox's mail can be forwarded while it
// stays in the mailbox too. The forwarding form and list (mfwd.), the line on
// a forwarded mailbox's row (mfwd.box.), the mailbox's "Forward…" entry and
// what a mailbox deletion keeps (mail.row.forward, mail.delete.forward*), and
// the action log's words (mail.forwarding.*). A part of its own, because
// "mailWork" and "mailDatabases" are at their budgets; no part's budget is
// raised.
//
// "mailForward" ekran parçası: bir adres birden çok adrese yönlendirilir,
// posta kutusunun postası kutuda da kalabilir.

export const enMailForwardScreens = {
    'mfwd.newTitle': 'Forward an address',
    'mfwd.editTitle': 'Where mail to {source} goes',
    'mfwd.source': 'Forwarded address',
    'mfwd.destinations': 'Forward to',
    'mfwd.destinationsHint': 'One or more addresses: one per line, or separated by spaces, commas or semicolons. A pasted list works.',
    'mfwd.atMax': 'That is the most one address can be forwarded to: {max} addresses.',
    'mfwd.keep': 'Keep it in the mailbox too',
    'mfwd.says.keep': 'Mail to {source} stays in its mailbox and also goes to: {list}.',
    'mfwd.says.only': 'Mail to {source} goes only to: {list}. The mailbox {source} no longer receives mail.',
    'mfwd.says.plain': 'Mail to {source} goes to: {list}.',
    'mfwd.save': 'Save',
    'mfwd.saving': 'Saving…',
    'mfwd.saved': 'Forwarding saved.',
    'mfwd.change': 'Change…',
    'mfwd.changeNamed': 'Change the forwarding of {name}',
    'mfwd.changeExisting': 'Change that forwarding',
    'mfwd.failed': 'The forwarding was not saved',
    'mfwd.row.keep': 'Stays in the mailbox and also goes to: {list}.',
    'mfwd.row.only': 'Goes only to: {list}. It no longer reaches the mailbox.',
    'mfwd.row.plain': 'Goes to: {list}.',
    'mfwd.row.self': 'Stays in the mailbox and goes nowhere else. Change it to add addresses, or delete it.',
    'mfwd.box.also': 'Also goes to {list}.',
    'mfwd.box.only': 'Goes only to {list}; it does not reach this mailbox.',
    'mfwd.problem.none': 'Type at least one address to forward to.',
    'mfwd.problem.invalid': '"{address}" is not a mail address. Correct it or remove it.',
    'mfwd.problem.twice': '{address} is listed twice. Remove one of them.',
    'mfwd.problem.tooMany': 'One address can be forwarded to at most {max} addresses; there are {count} now. Remove some.',
    'mfwd.problem.loop': '{address} cannot be forwarded to itself: the mail would go round and reach nobody. Remove it from the list.',
    'mfwd.problem.self': '{address} is this mailbox itself. Remove it from the list: "Keep it in the mailbox too" keeps its mail here.',
    'mfwd.problem.exists': '{address} is already forwarded. Change that forwarding to add or remove addresses.',
    'mfwd.problem.keepNoMailbox': '{address} is not a mailbox here, so its mail cannot stay in one. Create the mailbox first, or forward without keeping.',
    'mfwd.problem.changed': 'This forwarding was changed meanwhile, so nothing was saved. Show the saved addresses, check them and save again.',
    'mfwd.reread': 'Show the saved addresses',
    'mfwd.problem.notFound': 'This forwarding is no longer there; it was deleted meanwhile. The list was read again.',
    'mfwd.problem.source': 'Type the address to forward, at {domain}.',
    'mail.row.forward': 'Forward…',
    'mail.delete.forwardStays': 'The forwarding of {address} stays: mail to this address keeps going to: {list}. Delete it on Forwarding if it should stop.',
    'mail.delete.forwardsStay': 'The forwardings of the selected mailboxes stay; delete them on Forwarding if their mail should stop.',
    'audit.resource.email_forwarding': 'Mail forwarding',
    'dashboard.audit.action.mail.back.look': 'looked at a copy of the mailboxes to bring mail back',
    'dashboard.audit.action.mail.back.start': 'started bringing mail back into the mailboxes',
    'dashboard.audit.action.mail.back.end': 'bringing mail back ended',
    'dashboard.audit.action.mail.back.stop': 'stopped bringing mail back',
    'dashboard.audit.action.mail.forwarding.add': 'forwarded a mail address',
    'dashboard.audit.action.mail.forwarding.change': 'changed where a forwarded mail address goes',
    'dashboard.audit.action.mail.forwarding.delete': 'removed the forwarding of a mail address',
} as const;

export type MailForwardScreenKey = keyof typeof enMailForwardScreens;
