// Route-scoped copy of the database tool (database tool join, slice S3): the Open on a database's row, the
// administrator's one-action offer and the tool's Components entry. The states' own sentences come from the panel
// (each state carries its words for the reader, in both languages); these are only the button labels, the opening
// sentences and what the page itself must say. It ships with the screens that use it, so the critical boot path does
// not grow; ../dbManager.ts looks keys up in the I18nProvider's locale.
//
// Veritabanı aracının sayfaya bağlı metni: durum cümleleri panelden gelir; burada yalnız düğmeler, açılış
// cümleleri ve sayfanın kendi söylemesi gerekenler var. İlk yükleme yolunu büyütmez.

export const enDbManager = {
    'dbm.title': 'CelikDBManager',
    'dbm.hint': 'See and change this database’s tables in your browser. The tool opens as the database’s user; you do not type a password.',
    'dbm.idle': 'CelikDBManager closes after 4 hours without use.',
    'dbm.open': 'Open',
    'dbm.openLabel': 'Open {name} in CelikDBManager',
    'dbm.opening': 'Opening CelikDBManager…',
    'dbm.signingIn': 'Signing in as {user}…',
    // The left menu's Databases list opens the tool too, but it does not know the database's main user (only the
    // domain's tool-state read names it): the same step without the name.
    'dbm.signingInNoName': 'Signing in…',
    'dbm.blocked': 'Your browser did not open the window. Press the button to open CelikDBManager.',
    'dbm.policy': 'Your browser stopped the window from opening CelikDBManager. Press the button to open it.',
    'dbm.blockedButton': 'Open CelikDBManager',
    'dbm.reload': 'Your browser did not let this page open CelikDBManager. Reload the page, then press Open again.',
    'dbm.pageFailed': 'The new window did not show the panel’s page, so CelikDBManager did not open. Press Open again.',
    'dbm.noAnswer': 'The panel did not answer, so CelikDBManager did not open. Check the connection, then press Open again.',
    'dbm.badAnswer': 'The panel’s answer did not name CelikDBManager’s own address, so nothing was opened. Press Open again; if it happens again, tell your administrator.',
    'dbm.tooMany': 'Open was pressed too often in a short time. Wait a minute, then press Open again.',
    'dbm.hostInvalid': 'CelikDBManager opens only when the panel is opened at its own name. Open the panel at its name, then press Open again.',
    'dbm.refused': 'The panel did not open CelikDBManager. Sign in to the panel again, then press Open again.',
    'dbm.reading': 'Reading CelikDBManager’s state…',
    'dbm.unread': 'CelikDBManager’s state could not be read. Nothing was changed.',
    'dbm.checkAgain': 'Check again',
    'dbm.waitOver': 'It is not ready yet. Press Check again to read its state once more.',
    'dbm.fix.setNewPassword': 'Set a new password',
    'dbm.fix.components': 'Open Components',
    'dbm.fix.engine': 'Open the {engine} page',
    'dbm.offer.button': 'Turn on CelikDBManager',
    'dbm.offer.waiting': 'The panel is opening CelikDBManager’s port. You do not need to do anything; Open works as soon as it is ready.',
    'dbm.offer.ready': 'CelikDBManager is on. You can press Open now.',
    'dbm.offer.readyElsewhere': 'CelikDBManager is on. You can press Open beside each database, in this list or in the subscription’s Databases section.',
    'dbm.entry.version': 'Version {version}',
    // The action beside the administrator's firewall note (fix round 2): the panel lets port 1925 in only when the
    // administrator presses it (or turns the tool on).
    'dbm.fw.letIn': 'Let port 1925 in',
    'dbm.fw.letInFailed': 'CelikPanel’s firewall did not let port 1925 in. Nothing else was changed. The Firewall page says why.',
    'dbm.fw.noAnswer': 'The panel did not answer, so it is not known whether port 1925 was let in. The state is read again now.',
    'dbm.fw.firewallPage': 'Go to the Firewall page',
    // The operation's window while the tool is being turned on, from the card or from Components (decision f): it
    // never speaks of installing, packages or downloading.
    'dbm.op.title': 'Turning on CelikDBManager',
    'dbm.op.failedTitle': 'CelikDBManager could not be turned on',
    'dbm.op.status': 'The panel is turning on CelikDBManager on this server…',
    'dbm.op.recovering': 'Checking whether the request to turn on CelikDBManager reached the server…',
    'dbm.op.failedChecking': 'CelikDBManager was not turned on. Checking its state on the server.',
    'dbm.op.failed': 'CelikDBManager could not be turned on on the server.',
    'dbm.op.hint': 'Turning on continues on the server even if you close or reload this page. When you come back, this page finds it and shows how it is going; it never starts it a second time. Other changes in the panel wait until the result is known.',
    'dbm.op.failedHint': 'The error is recorded. The panel checks what changed before it allows another change. It does not try to turn the tool on again by itself.',
    'dbm.op.failedConnectionHint': 'CelikDBManager was not turned on, and its state cannot be checked now. Check the connection to the panel; the panel tries the check again, not the turning on.',
    'dbm.op.uncertainHint': 'The latest state is not confirmed yet. The panel is checking the same request; do not press Turn on again.',
    'dbm.op.verifyingHint': 'The server’s work ended. The panel is reading the tool’s state before it allows another change.',
    'dbm.op.reloadHelp': 'Reloading finds the same operation again; it does not turn the tool on a second time.',
    'dbm.op.done': 'CelikDBManager is on.',
    'dbm.op.dismiss': 'Close this message',
} as const;

export type DbManagerKey = keyof typeof enDbManager;
