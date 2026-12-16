// SCREEN catalogue part "mailSigningUnsigned" (16 December 2026, bag 1): the
// Problems now line for an opendkim.conf that is not CelikPanel's, was kept,
// and does not have OpenDKIM listen where Postfix hands it mail, so outgoing
// mail leaves unsigned (cmd/agent/mail_signing_bind.go, conf_kept_unsigned).
// It names neither who changed the file nor another customer's domain. A part
// of its own, because "problemsNow" and "mailDatabases" are at their budgets;
// no part's budget is raised.
//
// "mailSigningUnsigned" ekran parçası: korunan ve Postfix'in postayı verdiği
// yerde dinlemeyen opendkim.conf yüzünden giden posta imzasız çıkıyor.

export const enMailSigningUnsignedScreens = {
    "pnow.mail_signing.conf_kept_unsigned_title": "Outgoing mail leaves without a DKIM signature",
    "pnow.mail_signing.conf_kept_unsigned": "{domain} is not the panel’s text and was kept as it is. It does not have OpenDKIM listen at inet:8891@127.0.0.1, where Postfix hands it mail, with a key table and a signing table, so outgoing mail leaves unsigned. The server owner adds those settings to it (the panel’s full text is in {domain}.celikpanel-pending), restarts OpenDKIM and then restarts the panel, which checks it again.",
} as const;

export type MailSigningUnsignedScreenKey = keyof typeof enMailSigningUnsignedScreens;
