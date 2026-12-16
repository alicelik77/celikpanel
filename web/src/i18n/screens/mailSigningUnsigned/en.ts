// SCREEN catalogue part "mailSigningUnsigned" (16 December 2026, bag 1): the
// Problems now line for an opendkim.conf that is not CelikPanel's, was kept,
// and does not have OpenDKIM listen where Postfix hands it mail, or gives it
// no tables to sign with, so outgoing mail leaves unsigned
// (cmd/agent/mail_signing_bind.go, conf_kept_unsigned; judged only when
// Postfix's own list names that endpoint, correction round of the same day).
// It names neither who changed the file nor another customer's domain. A part
// of its own, because "problemsNow" and "mailDatabases" are at their budgets;
// no part's budget is raised.
//
// "mailSigningUnsigned" ekran parçası: korunan ve Postfix'in postayı verdiği
// yerde dinlemeyen opendkim.conf yüzünden giden posta imzasız çıkıyor.

export const enMailSigningUnsignedScreens = {
    "pnow.mail_signing.conf_kept_unsigned_title": "Outgoing mail leaves without a DKIM signature",
    "pnow.mail_signing.conf_kept_unsigned": "{domain} is not the panel’s text and was kept as it is. Postfix hands mail to OpenDKIM at inet:8891@127.0.0.1, but this file does not have OpenDKIM listen there, or does not give it both a key table and a signing table to sign with, so outgoing mail leaves unsigned. The server owner adds those settings to it (the panel’s full text is in {domain}.celikpanel-pending), restarts OpenDKIM and then restarts the panel, which checks it again.",
} as const;

export type MailSigningUnsignedScreenKey = keyof typeof enMailSigningUnsignedScreens;
