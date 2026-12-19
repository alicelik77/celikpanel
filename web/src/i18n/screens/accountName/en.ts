// SCREEN catalogue part "accountName" (19 December 2026): an account's user
// name is changed. My account's User name card and its window (the person's own
// name, asked with the current password), the manager's window on Users, and
// the coded refusals of both. A part of its own, because "settings" and "errors"
// are at their budgets; no part's budget is raised.
//
// "accountName" ekran parçası: bir hesabın kullanıcı adının değiştirilmesi
// (Hesabım kartı ve penceresi, Kullanıcılar sayfasındaki yönetici penceresi ve
// ikisinin kodlu retleri).

export const enAccountNameScreens = {
    'users.rename': 'Change user name',
    'users.rename.dialogTitle': 'Change the user name of {name}',
    'users.rename.desc': 'The account signs in with the new name from now on, and every sign-in it has now ends. Tell the person their new user name.',
    'users.rename.save': 'Save user name',
    'users.rename.saving': 'Saving the new user name. Nothing else is needed; this takes a few seconds.',
    'users.rename.outcomeUnknown': 'It is not known yet whether the new user name was saved. This is not a failure. The list was read again; if it still shows the old name, try again.',
    'users.renamed': 'The user name was changed to {name}. Tell the person to sign in with it.',
    'account.username.title': 'User name',
    'account.username.desc': 'The name you sign in with. After a change you sign in with the new name; this browser stays signed in and every other sign-in of your account ends.',
    'account.username.change': 'Change user name',
    'account.username.dialogTitle': 'Change your user name',
    'account.username.current': 'Current user name',
    'account.username.new': 'New user name',
    'account.username.rule': '3 to 32 characters: English letters, digits, dot (.), hyphen (-) or underscore (_). It begins with a letter or a digit.',
    'account.username.password': 'Current password',
    'account.username.passwordHint': 'Your password is asked so that only you can change your user name.',
    'account.username.save': 'Save user name',
    'account.username.saving': 'Saving your new user name. Nothing else is needed; this takes a few seconds.',
    'account.username.outcomeUnknown': 'It is not known yet whether your new user name was saved. This is not a failure. The name shown on this page was read again; if it is still the old one, try again.',
    'account.username.changed': 'Your user name was changed. From now on you sign in with {name}.',
    // A refusal that carries no code the window knows (D-024 order).
    'account.username.refusedNotFound': 'This account is not one you can change now, or it no longer exists, so nothing was changed. Reload the page to see the accounts as they are now.',
    'account.username.refusedForbidden': 'Your account may not change this user name, so nothing was changed. An administrator, or the reseller the account belongs to, can change it.',
    'account.username.refusedOther': 'The user name could not be saved, so nothing was changed. Try again; if it keeps happening, the server\'s administrator can read the reason under Details.',
    'err.account_username_request_invalid': 'The request could not be read, so nothing was changed. Reload the page and try again.',
    'err.account_username_invalid': 'This user name cannot be used, so nothing was changed. A user name has 3 to 32 characters: English letters, digits, dot (.), hyphen (-) or underscore (_), and begins with a letter or a digit.',
    'err.account_username_reserved': 'This user name is kept for the panel itself, so nothing was changed. Enter a different name.',
    'err.account_username_unchanged': 'This is already the account’s user name, so nothing was changed.',
    'err.account_username_taken': 'Another account already uses this user name, so nothing was changed. Enter a different name.',
    'err.account_username_wrong_password': 'Your current password is not correct, so nothing was changed. Enter the password you sign in with.',
    'err.account_username_too_many_attempts': 'Too many attempts, so nothing was changed. Wait a few minutes, then try again.',
    'err.account_username_changed_elsewhere': 'The account was changed somewhere else while this was being saved, so nothing was changed. Reload the page and try again.',
} as const;

export type AccountNameScreenKey = keyof typeof enAccountNameScreens;
