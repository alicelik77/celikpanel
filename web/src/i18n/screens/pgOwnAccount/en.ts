// SCREEN catalogue part "pgOwnAccount" (R4a second fix round, 3 December
// 2026): the line of the PostgreSQL account card, and the notice of its
// press, while a system account of the server has the name of CelikPanel's
// own PostgreSQL account (err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.*: the
// reason, what keeps running, the action, how it resumes). CelikPanel does
// not make or change that account then: PostgreSQL's "peer" rule would let
// whatever runs as the system account sign in as it without a password.
// Moved out of "pgPeerNames" so no part's budget is raised.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// "pgOwnAccount" ekran parçası: CelikPanel'in kendi PostgreSQL hesabının
// adını taşıyan bir sistem hesabı varken hesap kartının satırı.

export const enPgOwnAccountScreens = {
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.site': '{account}, the name of CelikPanel’s own PostgreSQL account, is the system account of the site {domain}. PostgreSQL would let that site sign in as the account over the local socket without a password, so CelikPanel does not make or change that account. Hosted databases and sites keep running; only CelikPanel’s management of this PostgreSQL waits.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN': '{account}, the name of CelikPanel’s own PostgreSQL account, is a system account of this server that is not a site’s. PostgreSQL would let whatever runs as it sign in as the account over the local socket without a password, so CelikPanel does not make or change that account. Hosted databases and sites keep running; only CelikPanel’s management of this PostgreSQL waits.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.next_site': 'Take a backup of {domain}, remove it, and add it again under another name.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.next': 'The server’s owner removes that system account on the server or gives it another name.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.then': 'Then press “Open CelikPanel’s account”.',
} as const;

export type PgOwnAccountScreenKey = keyof typeof enPgOwnAccountScreens;
