// The change list of a site's file access, in plain sentences (5 Dec 2026,
// owner: "bağlantı bilgileri karmakarışık ... insanlar kaybolur burada").
// The Agent describes each planned host change as kind, target, action and
// detail (internal/transport/file_access_contracts.go FileAccessChange,
// cmd/agent/file_access.go plan.note). Those are an operator's words: file
// paths and English. Here every kind/action pair the Agent can send becomes a
// sentence in the interface language; where one pair covers several changes
// (account/set, file/*), the fixed target or detail the Agent writes tells
// them apart. An unknown pair gets one generic sentence, never raw text. The
// target (a path, a unit, an account) is shown only to the administrator,
// after the sentence.
//
// Dosya erişiminin değişiklik listesi düz cümlelerle: Agent'ın gönderdiği her
// tür/eylem çifti arayüz dilinde bir cümle olur; bilinmeyen çift tek bir genel
// cümle alır, ham metin asla gösterilmez. Yol yalnız yöneticiye gösterilir.

export interface FileAccessChange {
    kind: string;
    target: string;
    action: string;
    detail: string;
    // The sentence the Panel named (cmd/panel/file_access_sentences.go): the
    // catalogue key without "filechg." and its values. A customer's or a
    // reseller's answer carries no target and no detail, only these (reviews
    // A-M1, B-S4).
    say?: string;
    vars?: Record<string, string>;
}

export type FileChangeKey =
    | 'filechg.sftpOpen' | 'filechg.sftpClosed' | 'filechg.keysSaved' | 'filechg.keysRemoved'
    | 'filechg.ftpServer' | 'filechg.ftpSignIn' | 'filechg.ftpList' | 'filechg.ftpFolder' | 'filechg.ftpLogin'
    | 'filechg.ftpRemoved' | 'filechg.fail2ban' | 'filechg.file'
    | 'filechg.accountGone' | 'filechg.accountKept' | 'filechg.accountUnknown' | 'filechg.group' | 'filechg.shellOpen' | 'filechg.shellClosed'
    | 'filechg.passwordSaved' | 'filechg.passwordLocked' | 'filechg.passwordUnlocked' | 'filechg.passwordEmpty'
    | 'filechg.passwordRemoved' | 'filechg.keysOnly' | 'filechg.account'
    | 'filechg.jailUpdate' | 'filechg.jailMissing' | 'filechg.jail'
    | 'filechg.jailRemoved'
    | 'filechg.viewMade' | 'filechg.viewChecked' | 'filechg.viewRemoved' | 'filechg.viewKept'
    | 'filechg.ftpKept' | 'filechg.ftpRestart' | 'filechg.sshReload' | 'filechg.fail2banKept' | 'filechg.fail2banReload'
    | 'filechg.service' | 'filechg.other';

export interface FileChangeSentence {
    key: FileChangeKey;
    vars: Record<string, string>;
}

// The fixed host paths and names of internal/fileaccess/fileaccess.go.
const SSH_DROP_IN = '/etc/ssh/sshd_config.d/60-celikpanel-file-access.conf';
const KEYS_DIR = '/etc/ssh/celikpanel-keys/';
const VSFTPD_CONF = '/etc/vsftpd.conf';
const VSFTPD_PAM = '/etc/pam.d/celikpanel-vsftpd';
const VSFTPD_USER_LIST = '/etc/vsftpd/celikpanel-users.list';
const VSFTPD_USER_CONF_DIR = '/etc/vsftpd/celikpanel-users/';
const FAIL2BAN_JAIL = '/etc/fail2ban/jail.d/celikpanel-file-access.conf';
const NO_LOGIN_SHELL = '/usr/sbin/nologin';
const JAIL_MISSING = 'not on this server: ';

const baseName = (path: string) => path.slice(path.lastIndexOf('/') + 1);

/**
 * One change as a sentence. `username` is the site's own account and
 * `enabling` whether the reviewed change leaves its access open.
 */
export function fileChangeSentence(change: FileAccessChange, username: string, enabling: boolean): FileChangeSentence {
    const { kind, target, action, detail } = change;
    const name = target || username;
    const say = (key: FileChangeKey, vars: Record<string, string> = {}): FileChangeSentence => ({ key, vars });
    if (change.say) {
        const named = `filechg.${change.say}` as FileChangeKey;
        return FILE_CHANGE_KEYS.includes(named) ? say(named, change.vars ?? {}) : say('filechg.other');
    }
    if (kind === 'file') {
        if (action !== 'create' && action !== 'update' && action !== 'remove') return say('filechg.other');
        if (target === SSH_DROP_IN) return say(enabling && action !== 'remove' ? 'filechg.sftpOpen' : 'filechg.sftpClosed', { name: username });
        if (target.startsWith(KEYS_DIR)) {
            const account = baseName(target);
            if (action === 'remove') return say('filechg.keysRemoved', { name: account });
            return say('filechg.keysSaved', { name: account, count: /^\d+/.exec(detail)?.[0] ?? '' });
        }
        if (target === VSFTPD_CONF) return say('filechg.ftpServer');
        if (target === VSFTPD_PAM) return say('filechg.ftpSignIn');
        if (target === VSFTPD_USER_LIST) return say('filechg.ftpList');
        if (target.startsWith(VSFTPD_USER_CONF_DIR)) {
            if (action === 'remove') return say('filechg.ftpRemoved');
            const account = baseName(target);
            return say(detail.startsWith('FTP login ') ? 'filechg.ftpLogin' : 'filechg.ftpFolder', { name: account });
        }
        if (target === FAIL2BAN_JAIL) return say('filechg.fail2ban');
        return say('filechg.file');
    }
    if (kind === 'account') {
        if (action === 'remove') return say('filechg.accountGone', { name });
        if (action === 'keep') return say('filechg.accountKept', { name });
        if (action === 'unknown') return say('filechg.accountUnknown', { name });
        if (action !== 'set') return say('filechg.other');
        if (detail.startsWith('group ')) return say('filechg.group', { name });
        if (detail.startsWith('login shell ')) {
            return say(detail.slice('login shell '.length).trim() === NO_LOGIN_SHELL ? 'filechg.shellClosed' : 'filechg.shellOpen', { name });
        }
        if (detail === 'new password') return say('filechg.passwordSaved', { name });
        if (detail === 'password locked') return say('filechg.passwordLocked', { name });
        if (detail === 'password unlocked') return say('filechg.passwordUnlocked', { name });
        if (detail === 'empty password replaced by no password') return say('filechg.passwordEmpty', { name });
        if (detail.startsWith('password removed')) return say('filechg.passwordRemoved', { name });
        if (detail === 'locked account opened for keys only') return say('filechg.keysOnly', { name });
        return say('filechg.account', { name });
    }
    // 13 Dec 2026 (docs/FILE-ACCESS-VIEW.md): the account's own folder, where
    // the site's folder carries the site's name, and the jail inside it.
    if (kind === 'view') {
        // The target is the account's own root, named after the account.
        const owner = target ? baseName(target) : username;
        if (action === 'create') return say('filechg.viewMade', { name: owner });
        if (action === 'update') return say('filechg.viewChecked', { name: owner });
        if (action === 'remove') return say('filechg.viewRemoved', { name: owner });
        if (action === 'keep') return say('filechg.viewKept', { name: owner });
        return say('filechg.other');
    }
    if (kind === 'jail') {
        if (action === 'remove') return say('filechg.jailRemoved');
        if (action === 'update') return say('filechg.jailUpdate');
        if (action === 'keep' && detail.startsWith(JAIL_MISSING)) {
            const names = detail.slice(JAIL_MISSING.length).trim();
            if (names) return say('filechg.jailMissing', { names });
        }
        return say('filechg.jail');
    }
    if (kind === 'service') {
        const fail2ban = target.startsWith('fail2ban');
        const ftp = target.startsWith('vsftpd');
        if (action === 'keep') return say(ftp ? 'filechg.ftpKept' : fail2ban ? 'filechg.fail2banKept' : 'filechg.service');
        if (action === 'restart' && ftp) return say('filechg.ftpRestart');
        if (action === 'reload') return say(fail2ban ? 'filechg.fail2banReload' : /^sshd?\.service$/.test(target) ? 'filechg.sshReload' : 'filechg.service');
        return say('filechg.service');
    }
    return say('filechg.other');
}

// The Agent's detail for an account's password change (cmd/agent/file_access.go addAccountChange).
const NEW_PASSWORD = 'new password';
const GRANTS_A_PASSWORD_REPLACES = new Set(['password unlocked', 'locked account opened for keys only']);
const GRANTS_SAY = new Set(['passwordUnlocked', 'keysOnly']);

/**
 * alpha.159 (lab): the Panel never sends a typed password to a preview
 * (cmd/panel/file_access_handlers.go), so the Agent's list cannot name it.
 * When the request carries a new password, the Agent sets it on the site's
 * own account in place of unlocking it or opening it for keys only
 * (buildFileAccessPlan: a given password is the grant); the list then says so
 * once, with the account as its target. A list that already names a new
 * password is left as it is. Never the password itself.
 *
 * Önizleme parolasız okunur; istek yeni bir parola taşıyorsa liste bunu bir
 * cümleyle söyler. Parolanın kendisi asla gösterilmez.
 */
export function withNewPassword(changes: readonly FileAccessChange[], username: string, newPassword: boolean): FileAccessChange[] {
    // The Panel's sentence names the change where the Agent's words are left
    // out (a customer's or a reseller's answer).
    const ownAccount = (change: FileAccessChange) => change.kind === 'account' && change.action === 'set'
        && (change.target || change.vars?.name) === username;
    const isNew = (change: FileAccessChange) => change.detail === NEW_PASSWORD || change.say === 'passwordSaved';
    const grants = (change: FileAccessChange) => GRANTS_A_PASSWORD_REPLACES.has(change.detail) || GRANTS_SAY.has(change.say ?? '');
    if (!newPassword || username === '' || changes.some((change) => ownAccount(change) && isNew(change))) return [...changes];
    const line: FileAccessChange = { kind: 'account', target: username, action: 'set', detail: NEW_PASSWORD };
    const replaced = changes.findIndex((change) => ownAccount(change) && grants(change));
    if (replaced >= 0) return changes.map((change, index) => (index === replaced ? line : change));
    let last = -1;
    changes.forEach((change, index) => { if (ownAccount(change)) last = index; });
    return last >= 0 ? [...changes.slice(0, last + 1), line, ...changes.slice(last + 1)] : [...changes, line];
}

/** Every key the function can answer, for the catalogue test. */
export const FILE_CHANGE_KEYS: readonly FileChangeKey[] = [
    'filechg.sftpOpen', 'filechg.sftpClosed', 'filechg.keysSaved', 'filechg.keysRemoved',
    'filechg.ftpServer', 'filechg.ftpSignIn', 'filechg.ftpList', 'filechg.ftpFolder', 'filechg.ftpLogin',
    'filechg.ftpRemoved', 'filechg.fail2ban', 'filechg.file',
    'filechg.accountGone', 'filechg.accountKept', 'filechg.accountUnknown', 'filechg.group', 'filechg.shellOpen', 'filechg.shellClosed',
    'filechg.passwordSaved', 'filechg.passwordLocked', 'filechg.passwordUnlocked', 'filechg.passwordEmpty',
    'filechg.passwordRemoved', 'filechg.keysOnly', 'filechg.account',
    'filechg.jailUpdate', 'filechg.jailMissing', 'filechg.jail',
    'filechg.jailRemoved',
    'filechg.viewMade', 'filechg.viewChecked', 'filechg.viewRemoved', 'filechg.viewKept',
    'filechg.ftpKept', 'filechg.ftpRestart', 'filechg.sshReload', 'filechg.fail2banKept', 'filechg.fail2banReload',
    'filechg.service', 'filechg.other',
];
