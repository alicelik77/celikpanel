import type { InfrastructureZone } from './infrastructureZones';

// The order of the Domains list (25 December 2026): the server's own name
// first, then the main domains, each directly followed by its subdomains.
// A search keeps the domain above a found subdomain as context. Every domain
// and every DNS-only zone is listed exactly once, whatever the data says.
//
// Alan adları listesinin sırası: önce sunucunun kendi adı, sonra ana alan
// adları; alt alanlar bağlı oldukları adın hemen altında. Hiçbir satır kaybolmaz.

/** What the order needs to know of a domain. */
export interface OrderedDomain {
    id: number;
    domain_name: string;
    parent_id?: number | null;
}

export type DomainListRow<T> = {
    key: string;
    name: string;
    /** The name this row stands under; null for a main row. */
    parent: string | null;
    /** The end of the name that repeats the main row's name; '' for a main row. */
    suffix: string;
    /** Shown only because a found subdomain belongs to it: not counted, not selectable. */
    context: boolean;
    /** Main row: a subdomain follows. Subdomain row: another one of the same group follows. */
    more: boolean;
} & ({ domain: T; zone: null } | { domain: null; zone: InfrastructureZone });

export interface DomainListView<T> {
    rows: DomainListRow<T>[];
    /** The domains the search found, in the order of the list: what "select all" and the bulk delete take. */
    found: T[];
    /** Found domains and DNS-only zones. */
    count: number;
}

const byText = (a: string, b: string) => a.localeCompare(b, 'en');

/** What the list can be ordered by: its headings. */
export const domainSortKeys = ['name', 'kind', 'disk', 'traffic', 'added'] as const;
export type DomainSortKey = (typeof domainSortKeys)[number];
export interface DomainSort { key: DomainSortKey; descending: boolean }

/** The order a heading starts with: sizes and dates with the largest and the newest. */
export const firstSort = (key: DomainSortKey): DomainSort => ({ key, descending: key !== 'name' && key !== 'kind' });

/**
 * The order by one heading, for `domainListView`. A value that is not known,
 * or that the viewer may not see (null), stands last in either direction.
 */
export function domainOrder<T extends OrderedDomain>(sort: DomainSort, value: (domain: T, key: DomainSortKey) => string | number | null, locale: string): (a: T, b: T) => number {
    return (a, b) => {
        const [left, right] = [value(a, sort.key), value(b, sort.key)];
        const byName = byText(a.domain_name, b.domain_name);
        if (left === null || right === null) return left === right ? byName : left === null ? 1 : -1;
        const order = typeof left === 'number' && typeof right === 'number' ? left - right : String(left).localeCompare(String(right), locale);
        return (sort.descending ? -order : order) || byName;
    };
}

/**
 * `compare` orders main domains among themselves and the subdomains of one
 * domain among themselves; the server's own names stay first in any order.
 */
export function domainListView<T extends OrderedDomain>(
    domains: readonly T[],
    zones: readonly InfrastructureZone[],
    query: string,
    compare: (a: T, b: T) => number = (a, b) => byText(a.domain_name, b.domain_name),
): DomainListView<T> {
    type Entry = { key: string; name: string } & ({ domain: T; zone: null } | { domain: null; zone: InfrastructureZone });
    const own = new Set(zones.map((zone) => zone.zone));
    const sites = [...domains].sort(compare).map((domain): Entry => ({ key: `domain-${domain.id}`, name: domain.domain_name, domain, zone: null }));
    const dnsOnly = zones.filter((zone) => zone.domainId === null).map((zone): Entry => ({ key: `zone-${zone.zone}`, name: zone.zone, domain: null, zone }));
    const ownRows = [...sites.filter((entry) => own.has(entry.name)), ...dnsOnly].sort((a, b) => byText(a.name, b.name));
    const byId = new Map(sites.map((entry) => [entry.domain!.id, entry]));

    // The parent the server recorded. The server's own zone is not a domain
    // while it is DNS only, so a name inside it is recognised by its ending.
    const parentOf = (entry: Entry): Entry | null => {
        if (!entry.domain || own.has(entry.name)) return null;
        const recorded = entry.domain.parent_id ? byId.get(entry.domain.parent_id) : undefined;
        if (recorded) return recorded;
        return ownRows.filter((row) => entry.name.endsWith(`.${row.name}`)).sort((a, b) => b.name.length - a.name.length)[0] ?? null;
    };
    const parents = new Map<Entry, Entry | null>();
    const children = new Map<Entry, Entry[]>();
    for (const entry of sites) {
        const parent = parentOf(entry);
        parents.set(entry, parent);
        if (parent) children.set(parent, [...(children.get(parent) ?? []), entry]);
    }

    // A subdomain of a subdomain follows it, one step in like the others.
    const placed = new Set<Entry>();
    const groups: Entry[][] = [];
    const place = (entry: Entry, group: Entry[]) => {
        if (placed.has(entry)) return;
        placed.add(entry);
        group.push(entry);
        for (const child of children.get(entry) ?? []) place(child, group);
    };
    const start = (entry: Entry) => {
        if (placed.has(entry)) return;
        const group: Entry[] = [];
        place(entry, group);
        groups.push(group);
    };
    ownRows.forEach(start);
    sites.filter((entry) => !parents.get(entry)).forEach(start);
    // Parents that point at each other have no main row: list them all the same.
    sites.forEach(start);

    const text = query.toLowerCase();
    const hit = (entry: Entry) => entry.name.toLowerCase().includes(text);
    const rows: DomainListRow<T>[] = [];
    const found: T[] = [];
    let count = 0;
    for (const group of groups) {
        const main = group[0];
        const inGroup = new Set(group);
        const needed = new Set<Entry>();
        for (const entry of group) {
            if (!hit(entry)) continue;
            count++;
            if (entry.domain) found.push(entry.domain);
            needed.add(main);
            for (let at: Entry | null = entry; at && inGroup.has(at) && !needed.has(at); at = parents.get(at) ?? null) needed.add(at);
        }
        const shown = group.filter((entry) => needed.has(entry));
        shown.forEach((entry, index) => {
            const end = `.${main.name}`;
            rows.push({
                ...entry,
                parent: index === 0 ? null : parents.get(entry)?.name ?? main.name,
                suffix: index > 0 && entry.name.endsWith(end) ? end : '',
                context: !hit(entry),
                more: index < shown.length - 1,
            });
        });
    }
    return { rows, found, count };
}
