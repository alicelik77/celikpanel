import { decodeDbmEntry } from '../../lib/dbManagerState';
import { DbmFirewallNote, useDbmWords } from './DBManagerStatus';

// The database tool's own lines on its Components entry (slice S3; API file 5): the version this build carries, its
// line (the panel's state sentence, or "listening on port 1925"), the protection line and the findings and owed work
// the agent reported, and the administrator's firewall note. "It comes with the panel" is the entry's description's
// alone. All sentences are the panel's own, for the administrator, in the interface language. Its own chunk: the
// Components page loads it for this entry alone.
//
// Veritabanı aracının Bileşenler kaydındaki satırları: taşınan sürüm, durum satırı, koruma satırı, bulgular, bekleyen
// işler ve güvenlik duvarı notu. "Panelle gelir" yalnız kaydın açıklamasında söylenir. Cümleler panelindir.
export function DBManagerEntryLines({ entry: raw }: { entry: unknown }) {
    const { say, words } = useDbmWords();
    const entry = decodeDbmEntry(raw);
    if (!entry) return null;
    const line = entry.state ? words(entry.state.words) : entry.servicesLine ? words(entry.servicesLine) : null;
    const states = [
        ...(entry.protection ? [{ key: `protection-${entry.protection.code}`, mark: 'protection', state: entry.protection }] : []),
        ...entry.findings.map((state, index) => ({ key: `finding-${index}-${state.code}`, mark: 'finding', state })),
        ...entry.owed.map((state, index) => ({ key: `owed-${index}-${state.code}`, mark: 'owed', state })),
    ];
    return (
        <div className="mt-1 space-y-0.5 text-pretty text-xs" data-dbm-entry="">
            {entry.carriedVersion && <p className="text-fg-muted" data-dbm-version="">{say('dbm.entry.version', { version: entry.carriedVersion })}</p>}
            {line && <p className={entry.state ? 'font-medium text-fg' : 'text-fg-muted'} data-dbm-services-line={entry.state?.code ?? 'listening'}>{line}</p>}
            {states.map((item) => (
                <p key={item.key} className={item.state.kind === 'verified' ? 'text-danger' : 'text-fg-muted'} data-dbm-entry-state={item.mark} data-dbm-state={item.state.code}>
                    {words(item.state.words)}
                </p>
            ))}
            {entry.firewallNote && <DbmFirewallNote note={entry.firewallNote} action={entry.firewallAction} isAdmin className="text-fg-muted" />}
        </div>
    );
}
