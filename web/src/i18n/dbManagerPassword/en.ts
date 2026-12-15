// Route-scoped copy of "Enter current password" (design G.3, 13 December 2026): the offer beside a database user whose
// password the panel does not keep, and its window. It loads with the domain's Databases section (the database card's
// own part), never with the critical boot path or the Components page. The answers' own sentences come from the panel
// (each refusal carries its state's words for the reader, in both languages); these are the buttons, the window and
// what the page itself must say.
//
// "Şu anki parolayı gir" metni: veritabanı kartıyla yüklenir, ilk yükleme yolunu büyütmez. Ret cümleleri panelden gelir.

export const enDbManagerPassword = {
    'dbmpw.offer': 'Enter current password',
    'dbmpw.second': "Don't know it? Set a new password. Sites and programs that use the old password stop connecting until you give them the new one.",
    'dbmpw.title': 'Enter current password',
    'dbmpw.intro': 'Type the current password of the database user {user}. The panel checks it with the database and keeps it only if the database accepts it. Nothing on the database server changes.',
    'dbmpw.field': 'Current password',
    'dbmpw.check': 'Check and keep',
    'dbmpw.cancel': 'Cancel',
    'dbmpw.close': 'Close',
    'dbmpw.typeFirst': 'Type the password to check it.',
    'dbmpw.stepCheck': 'Checking the password with the database',
    'dbmpw.stepKeep': 'Keeping the password in the panel',
    'dbmpw.kept': 'The database accepted the password and the panel keeps it. Open works now.',
    'dbmpw.unknown': 'The panel did not answer, so it is not known whether the password was kept. Close this window; the database’s line shows whether Open works now.',
    'dbmpw.refused': 'The panel did not take this request, so nothing was kept. Close this window; the database’s line says what to do.',
} as const;

export type DbManagerPasswordKey = keyof typeof enDbManagerPassword;
