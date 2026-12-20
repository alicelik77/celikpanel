// The database tool's states as the panel gives them (database tool join, slice S3; the API file of the slice,
// sections 0.1, 3, 5 and 6; the panel side is cmd/panel/dbmanager_*.go).
//
// Every state has one shape: a code, its kind (verified failure, unmet prerequisite or unknown result), who acts,
// the fix as a named action for THIS reader, and the sentence for this reader in English and Turkish. The page
// shows the sentence in the interface language as it is and never makes one up for a code; it maps the named
// action to a button it knows, and an action it does not know draws no button.
//
// Reading a state never starts anything: the reads here are GETs, and a "wait" state is read again on a bounded,
// visible clock.
//
// Veritabanı aracının durumları: kod, tür, kim, okurun düzeltme eylemi ve iki dilde cümle. Sayfa cümleyi olduğu
// gibi gösterir; bilmediği eylem için düğme çizmez. Okuma hiçbir şey başlatmaz.

export type DbmKind = 'verified' | 'prerequisite' | 'unknown';

export interface DbmWords {
    en: string;
    tr: string;
}

export interface DbmState {
    code: string;
    kind: DbmKind;
    who: string;
    next: string;
    words: DbmWords;
}

export interface DbmTool {
    /** This build carries the tool's screens: Open is offered to this reader. */
    offered: boolean;
    listening: boolean;
    turning: 'on' | 'off' | '';
    /** Only ever true for the administrator. */
    canTurnOn: boolean;
    state: DbmState | null;
    idleHint: boolean;
    /** The administrator's note about the server's own firewall; information, never a state. */
    firewallNote: DbmWords | null;
    /** The action the note offers (administrator only): "Let port 1925 in", or the Firewall page. */
    firewallAction: DbmFirewallAction;
}

/** The firewall note's action (fix round 2): '' offers none; an unknown value is read as none. */
export type DbmFirewallAction = 'let_port_in' | 'firewall_page' | '';

export const decodeDbmFirewallAction = (raw: unknown): DbmFirewallAction => (raw === 'let_port_in' || raw === 'firewall_page' ? raw : '');

export interface DbmRow {
    databaseId: number;
    engine: 'mariadb' | 'postgresql';
    user: string;
    databaseUserId: number;
    open: boolean;
    state: DbmState | null;
}

export interface DbmToolState {
    tool: DbmTool;
    databases: DbmRow[];
}

const KINDS: ReadonlySet<string> = new Set(['verified', 'prerequisite', 'unknown']);
const CODE = /^DBM_[A-Z0-9_]+$/;
const isObject = (value: unknown): value is Record<string, unknown> => !!value && typeof value === 'object' && !Array.isArray(value);

export function decodeDbmWords(raw: unknown): DbmWords | null {
    if (!isObject(raw) || typeof raw.en !== 'string' || typeof raw.tr !== 'string' || raw.en === '' || raw.tr === '') return null;
    return { en: raw.en, tr: raw.tr };
}

// A state, or null when the value is not one (a malformed state is never shown as a sentence).
export function decodeDbmState(raw: unknown): DbmState | null {
    if (!isObject(raw)) return null;
    const words = decodeDbmWords(raw.words);
    if (typeof raw.code !== 'string' || !CODE.test(raw.code) || typeof raw.kind !== 'string' || !KINDS.has(raw.kind)
        || typeof raw.who !== 'string' || typeof raw.next !== 'string' || !words) return null;
    return { code: raw.code, kind: raw.kind as DbmKind, who: raw.who, next: raw.next, words };
}

// `null` is the panel saying "no state"; anything else that is not a state breaks the contract.
function nullableState(raw: unknown): DbmState | null {
    if (raw === null) return null;
    const state = decodeDbmState(raw);
    if (!state) throw new Error('state');
    return state;
}

function decodeTool(raw: unknown): DbmTool {
    if (!isObject(raw) || typeof raw.offered !== 'boolean' || typeof raw.listening !== 'boolean'
        || (raw.turning !== 'on' && raw.turning !== 'off' && raw.turning !== '') || typeof raw.can_turn_on !== 'boolean'
        || typeof raw.idle_hint !== 'boolean') throw new Error('tool');
    return {
        offered: raw.offered,
        listening: raw.listening,
        turning: raw.turning,
        canTurnOn: raw.can_turn_on,
        state: nullableState(raw.state),
        idleHint: raw.idle_hint,
        // Absent (an earlier answer) or null: no note.
        firewallNote: raw.firewall_note === undefined || raw.firewall_note === null ? null : decodeDbmWords(raw.firewall_note),
        firewallAction: decodeDbmFirewallAction(raw.firewall_action),
    };
}

function decodeRow(raw: unknown): DbmRow {
    if (!isObject(raw) || typeof raw.database_id !== 'number' || !Number.isInteger(raw.database_id) || raw.database_id <= 0
        || (raw.engine !== 'mariadb' && raw.engine !== 'postgresql') || typeof raw.user !== 'string'
        || typeof raw.database_user_id !== 'number' || typeof raw.open !== 'boolean') throw new Error('row');
    const state = nullableState(raw.state);
    // `state` is null exactly when Open is pressable.
    if (raw.open !== (state === null)) throw new Error('row state');
    return { databaseId: raw.database_id, engine: raw.engine, user: raw.user, databaseUserId: raw.database_user_id, open: raw.open, state };
}

// The answer of GET /api/v1/domains/{id}/databases/tool-state; it throws when the answer is not the contract (the
// read is then "could not be read", never an empty list or a closed Open).
export function decodeDbmToolState(raw: unknown): DbmToolState {
    if (!isObject(raw) || !Array.isArray(raw.databases)) throw new Error('shape');
    return { tool: decodeTool(raw.tool), databases: raw.databases.map(decodeRow) };
}

export const dbmToolStateURL = (domainId: number) => `/api/v1/domains/${domainId}/databases/tool-state`;
export const dbmPassURL = (domainId: number, databaseId: number) => `/api/v1/domains/${domainId}/databases/${databaseId}/tool-pass`;
// The existing "set a new password" route of a database's user (the window the Databases section already uses).
export const dbmUserPasswordURL = (domainId: number, databaseId: number, userId: number) => `/api/v1/domains/${domainId}/databases/${databaseId}/users/${userId}/password`;
// Components at the tool's entry (its line there is the Services line of the API file).
export const DBM_COMPONENTS_PATH = '/components?component=dbmanager';

export function dbmWordsIn(words: DbmWords, locale: string | undefined): string {
    return locale === 'tr' ? words.tr : words.en;
}

export const dbmWaits = (state: DbmState | null | undefined): boolean => state?.next === 'wait';

// Whether the database tool is on or off as a domain's Databases page tells it beside "From your computer" (the
// small last round of 14 December 2026): on when this build offers it and it has no state; off only for the states
// that mean off (the off code, and the general answer a reader who is not the administrator receives); not known for
// every other state (being turned on or off, not reachable, state not known) and before a read, so nothing then says
// it is turned on later.
const DBM_OFF_CODES: ReadonlySet<string> = new Set(['DBM_OFF', 'DBM_NOT_AVAILABLE']);
export function dbmToolOnOff(tool: DbmTool | undefined): 'on' | 'off' | undefined {
    if (!tool?.offered) return undefined;
    if (!tool.state) return 'on';
    return DBM_OFF_CODES.has(tool.state.code) ? 'off' : undefined;
}

// A "wait" state is read again every few seconds for at most two minutes (API file 3.2); then the person reads it
// once more with a button. Reads only.
export const DBM_WAIT_READ_MS = 4_000;
export const DBM_WAIT_FOR_MS = 120_000;
// After the install of the entry: the door is read every two seconds for at most a minute (API file 4).
export const DBM_LISTEN_READ_MS = 2_000;
export const DBM_LISTEN_FOR_MS = 60_000;

// The fix the page draws for a state's `next` (API file 6). Only these draw a button; every other value (and every
// administrator's action for someone who is not the administrator) draws none, and the sentence stays.
export type DbmFix =
    | { kind: 'turn_on' }
    | { kind: 'set_new_password' }
    | { kind: 'link'; to: string; label: 'components' | 'engine' }
    | { kind: 'wait' }
    | { kind: 'none' };

const ENGINE_COMPONENT: Record<string, string> = { mariadb: 'mariadb', postgresql: 'postgresql' };

export function dbmFixFor(state: DbmState | null | undefined, reader: { isAdmin: boolean; engine?: string }): DbmFix {
    if (!state) return { kind: 'none' };
    switch (state.next) {
        case 'turn_on':
            return reader.isAdmin ? { kind: 'turn_on' } : { kind: 'none' };
        case 'set_new_password':
            return { kind: 'set_new_password' };
        case 'services_steps':
        case 'components':
            return reader.isAdmin ? { kind: 'link', to: DBM_COMPONENTS_PATH, label: 'components' } : { kind: 'none' };
        case 'start_engine': {
            const id = reader.engine ? ENGINE_COMPONENT[reader.engine] : undefined;
            if (!reader.isAdmin) return { kind: 'none' };
            return id ? { kind: 'link', to: `/components/${id}`, label: 'engine' } : { kind: 'link', to: '/components', label: 'components' };
        }
        case 'install_engine':
            return reader.isAdmin ? { kind: 'link', to: '/components', label: 'components' } : { kind: 'none' };
        case 'wait':
            return { kind: 'wait' };
        default:
            // try_again (the ordinary Open is the action), sign_in_again, none and every value this page does not know.
            return { kind: 'none' };
    }
}

export const DBM_ENGINE_NAMES: Record<string, string> = { mariadb: 'MariaDB', postgresql: 'PostgreSQL' };

// The Components entry's own block (API file 5): what the entry adds to the ordinary component record. "It comes
// with the panel" is the entry's description's alone (said once).
export interface DbmEntry {
    carriedVersion: string;
    carried: boolean;
    screens: boolean;
    listening: boolean;
    turning: 'on' | 'off' | '';
    state: DbmState | null;
    protection: DbmState | null;
    findings: DbmState[];
    owed: DbmState[];
    firewallNote: DbmWords | null;
    firewallAction: DbmFirewallAction;
    removalNote: DbmWords | null;
    servicesLine: DbmWords | null;
    /** The panel's own rule, the same as the card read's `tool.can_turn_on`; only `true` offers the switch. */
    canTurnOn: boolean;
}

const states = (raw: unknown): DbmState[] => (Array.isArray(raw) ? raw.map(decodeDbmState).filter((s): s is DbmState => s !== null) : []);

// The entry's block, or null when the entry carries none or it is not the contract (the entry then shows only what
// every entry shows).
export function decodeDbmEntry(raw: unknown): DbmEntry | null {
    if (!isObject(raw) || typeof raw.carried !== 'boolean' || typeof raw.screens !== 'boolean' || typeof raw.listening !== 'boolean'
        || (raw.turning !== 'on' && raw.turning !== 'off' && raw.turning !== '')) return null;
    return {
        carriedVersion: typeof raw.carried_version === 'string' ? raw.carried_version : '',
        carried: raw.carried,
        screens: raw.screens,
        listening: raw.listening,
        turning: raw.turning,
        state: decodeDbmState(raw.state),
        protection: decodeDbmState(raw.protection),
        findings: states(raw.findings),
        owed: states(raw.owed),
        firewallNote: decodeDbmWords(raw.firewall_note),
        firewallAction: decodeDbmFirewallAction(raw.firewall_action),
        removalNote: decodeDbmWords(raw.removal_note),
        servicesLine: decodeDbmWords(raw.services_line),
        canTurnOn: raw.can_turn_on === true,
    };
}

// Whether the administrator's one-action offer applies to the entry: the panel says it with the block's
// `can_turn_on`, by the same rule as the card read's; absent or anything but `true` offers nothing.
export function dbmEntryCanTurnOn(entry: DbmEntry | null): boolean {
    return entry?.canTurnOn === true;
}

// Whether the entry already says that Open cannot work on this server (the left menu's Databases list then goes to
// the domain's Databases section without opening a window). The entry's state is the tool-wide state the card's read
// gives the administrator, which closes every row's Open there; the entry adds one state of its own, the agent's last
// reading that failed, which does not close Open and so does not count here.
const DBM_AGENT_NOT_ANSWERING = 'DBM_AGENT_NOT_ANSWERING';
export function dbmEntryClosesOpen(entry: DbmEntry | null): boolean {
    return !!entry?.state && entry.state.code !== DBM_AGENT_NOT_ANSWERING;
}
