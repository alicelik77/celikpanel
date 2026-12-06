// PostgreSQL majors side by side (v0.1.0-alpha.108): GET
// /api/v1/service/postgresql/clusters and its shapes. Every PostgreSQL major
// runs as its own cluster on its own port; another major is installed beside
// the old one, a cluster's port is changed with proof, a database is copied
// with per-table row counts as proof and the panel's record switched only as
// its own step afterwards.
// PostgreSQL ana sürümleri yan yana: kümeler, kayıtlar ve taşımalar.
export const PG_CLUSTERS_URL = '/api/v1/service/postgresql/clusters';
export const PG_MOVES_URL = '/api/v1/service/postgresql/moves';
// alpha.130: archive and remove a removed version's leftover cluster.
export const PG_LEFTOVER_URL = '/api/v1/service/postgresql/clusters/leftover';

export interface PGCluster {
    version: string;
    name: string;
    port: number;
    configured_port: number;
    status: string;
    online: boolean;
    data_directory: string;
    config_path: string;
    databases: string[];
    databases_known: boolean;
    databases_error?: string;
    /**
     * alpha.130: set only for a cluster whose PostgreSQL program was removed
     * and whose files stayed. fresh: it holds only what initdb made, and the
     * Agent removes it by itself shortly after the panel starts; otherwise it
     * may hold the owner's data and `reason` says why it is kept (English).
     * Programı kaldırılmış, dosyaları kalmış küme; fresh: yalnız initdb'nin
     * yaptığını tutar ve Agent onu kendisi kaldırır.
     */
    leftover?: PGLeftover;
}

export interface PGLeftover {
    fresh: boolean;
    reason?: string;
    data_bytes: number;
}

export interface PGOffer {
    major: string;
    package: string;
    candidate?: string;
    origin?: '' | 'distribution' | 'pgdg';
    needs_repository: boolean;
    port: number;
    kept_cluster?: boolean;
}

export interface PGRecord {
    database_id: number;
    name: string;
    domain?: string;
    subscription_id: number;
    server_id: number;
    host: string;
    port: number;
    users: string[];
    legacy?: boolean;
}

export interface PGTableCount {
    schema: string;
    table: string;
    source: number;
    target: number;
}

export interface PGProof {
    equal: boolean;
    tables_total: number;
    tables: PGTableCount[];
    mismatches: number;
    source_version?: string;
    target_version?: string;
    roles_created: string[];
    roles_kept: string[];
    owner?: string;
    size_bytes?: number;
    seconds?: number;
}

export type PGMoveState = 'copied' | 'switched' | 'switched_back' | 'source_dropped' | 'copy_dropped';

export interface PGMove {
    id: number;
    database_id: number | null;
    database: string;
    source_cluster: string;
    target_cluster: string;
    source_port: number;
    target_port: number;
    state: PGMoveState;
    proof: PGProof;
    created_at: string;
    updated_at: string;
}

export interface PGMismatch {
    cluster: string;
    record_port: number;
    cluster_port: number;
    records: number;
}

/**
 * 6 Dec 2026 (Arch only): how the cluster CelikPanel made treats local
 * sign-ins, read when the page asks. pending: not changed yet; failed: the
 * change could not be made (detail, English); owner: the file was edited by
 * hand and still lets local sign-ins in unchecked (line).
 * Arch'ta CelikPanel'in kümesinin yerel girişleri nasıl karşıladığı.
 */
export interface PGLocalAuth {
    state: 'pending' | 'failed' | 'owner';
    path: string;
    line?: number;
    detail?: string;
}

export interface PGClusters {
    supported: boolean;
    local_auth?: PGLocalAuth;
    clusters: PGCluster[];
    offers: PGOffer[];
    next_port: number;
    used_ports: number[];
    creates_cluster: boolean;
    repository_on: boolean;
    records: Record<string, PGRecord[]>;
    unplaced: PGRecord[];
    mismatches: PGMismatch[];
    moves: PGMove[];
}

const isArray = (value: unknown): value is unknown[] => Array.isArray(value);

// A leftover is read strictly: an object with a boolean `fresh` and a number
// `data_bytes`, `reason` only as a string. Anything else is not a leftover
// this screen can act on, so the cluster is shown without one.
// Kalıntı katı okunur; biçimi bozuksa küme kalıntısız gösterilir.
function decodeLeftover(value: unknown): PGLeftover | undefined {
    if (!value || typeof value !== 'object' || isArray(value)) return undefined;
    const v = value as Record<string, unknown>;
    if (typeof v.fresh !== 'boolean' || typeof v.data_bytes !== 'number' || !Number.isFinite(v.data_bytes) || v.data_bytes < 0) return undefined;
    if (v.reason !== undefined && typeof v.reason !== 'string') return undefined;
    return { fresh: v.fresh, data_bytes: v.data_bytes, ...(typeof v.reason === 'string' && v.reason ? { reason: v.reason } : {}) };
}

// alpha.159: an empty list may come as null or not at all. The Agent's
// answer travels to the Panel in Go's gob encoding, which does not carry an
// empty list, so a cluster with no database besides the system's arrived as
// "databases":null and the whole card said the clusters could not be read.
// The Panel now writes [] (pgClustersViewFrom); an older Panel, during an
// update window, may still write null. Missing or null is an empty list;
// anything else that is not a list is still refused.
// Boş liste null ya da hiç gelmeyebilir: boş liste sayılır; başka biçim reddedilir.
const listOrEmpty = (value: unknown): unknown[] | null => (value === undefined || value === null ? [] : isArray(value) ? value : null);

function decodeCluster(raw: Record<string, unknown>): PGCluster {
    const { leftover, ...rest } = raw;
    const decoded = decodeLeftover(leftover);
    return { ...(rest as unknown as PGCluster), databases: listOrEmpty(raw.databases) as string[], ...(decoded ? { leftover: decoded } : {}) };
}

export function decodePGClusters(raw: unknown): PGClusters {
    const body = raw as Record<string, unknown> | null;
    const clusters = listOrEmpty(body?.clusters);
    const offers = listOrEmpty(body?.offers);
    const moves = listOrEmpty(body?.moves);
    if (!body || body.state !== 'read' || typeof body.supported !== 'boolean' || !clusters || !offers || !moves) {
        throw new Error('shape');
    }
    for (const cluster of clusters as Record<string, unknown>[]) {
        if (!cluster || typeof cluster.version !== 'string' || typeof cluster.name !== 'string' || typeof cluster.port !== 'number' || !listOrEmpty(cluster.databases)) {
            throw new Error('shape');
        }
    }
    return {
        supported: body.supported,
        clusters: (clusters as Record<string, unknown>[]).map(decodeCluster),
        offers: offers as PGOffer[],
        next_port: typeof body.next_port === 'number' ? body.next_port : 0,
        used_ports: isArray(body.used_ports) ? (body.used_ports as number[]) : [],
        creates_cluster: body.creates_cluster !== false,
        repository_on: body.repository_on === true,
        records: body.records && typeof body.records === 'object' ? (body.records as Record<string, PGRecord[]>) : {},
        unplaced: isArray(body.unplaced) ? (body.unplaced as PGRecord[]) : [],
        mismatches: isArray(body.mismatches) ? (body.mismatches as PGMismatch[]) : [],
        moves: moves as PGMove[],
        ...(decodeLocalAuth(body.local_auth) ?? {}),
    };
}

// Read strictly: a state this page knows and a path; anything else shows no line.
function decodeLocalAuth(value: unknown): { local_auth: PGLocalAuth } | undefined {
    const v = value as Record<string, unknown> | null | undefined;
    if (!v || typeof v.path !== 'string' || (v.state !== 'pending' && v.state !== 'failed' && v.state !== 'owner')) return undefined;
    return { local_auth: { state: v.state, path: v.path, line: typeof v.line === 'number' ? v.line : undefined, detail: typeof v.detail === 'string' ? v.detail : undefined } };
}

export const pgRef = (cluster: Pick<PGCluster, 'version' | 'name'>) => `${cluster.version}/${cluster.name}`;

export interface PGSession {
    database: string;
    user: string;
    client: string;
    application?: string;
    count: number;
}

export interface PGPortPreview {
    preview: {
        config_path: string;
        config_sha256: string;
        line_before: string;
        line_after: string;
        from: number;
        to: number;
        sessions: PGSession[];
        sessions_known: boolean;
        phppgadmin_port?: number;
        refusal_code?: string;
        refusal?: string;
    };
    records: PGRecord[];
}

export function decodePGPortPreview(raw: unknown): PGPortPreview {
    const body = raw as Record<string, unknown> | null;
    const preview = body?.preview as Record<string, unknown> | undefined;
    const sessions = listOrEmpty(preview?.sessions);
    if (!body || body.state !== 'read' || !preview || typeof preview.from !== 'number' || !sessions) throw new Error('shape');
    return { preview: { ...(preview as PGPortPreview['preview']), sessions: sessions as PGSession[] }, records: isArray(body.records) ? (body.records as PGRecord[]) : [] };
}

export function pgPortPreviewURL(cluster: Pick<PGCluster, 'version' | 'name'>, port: number): string {
    return `${PG_CLUSTERS_URL}/port-preview?version=${encodeURIComponent(cluster.version)}&name=${encodeURIComponent(cluster.name)}&port=${port}`;
}

// The answer of a POST, read once: the body, and the error sentence and code.
export async function pgPost(url: string, body: unknown): Promise<{ ok: boolean; body: Record<string, unknown> }> {
    const res = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: body === undefined ? undefined : JSON.stringify(body),
    });
    return { ok: res.ok, body: pgAnswerBody(await res.text()) };
}

// An answer's body as an object; text that is not a JSON object is kept as
// its error sentence (cut to 200 characters).
// Yanıt gövdesi nesne olarak; JSON nesnesi değilse hata cümlesi olarak tutulur.
export function pgAnswerBody(raw: string): Record<string, unknown> {
    try {
        const parsed: unknown = JSON.parse(raw);
        if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) return parsed as Record<string, unknown>;
    } catch {
        // Not JSON: the text itself is the answer.
    }
    return { error: raw.slice(0, 200) };
}

// A port a person typed: a whole number from 1024 to 65535.
export function pgPortValue(text: string): number | null {
    if (!/^[0-9]{4,5}$/.test(text.trim())) return null;
    const port = Number(text.trim());
    return port >= 1024 && port <= 65535 ? port : null;
}
