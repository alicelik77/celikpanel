import { decodeDbmEntry } from '../../lib/dbManagerState';
import { useDbmWords } from './DBManagerStatus';

// The database tool's own lines on its Components entry (slice S3; API file 5): it comes with the panel and nothing
// is downloaded, the version this build carries, its line (the panel's state sentence, or "listening on port 1925"),
// the protection line and the findings and owed work the agent reported, and the administrator's firewall note. All
// sentences are the panel's own, for the administrator, in the interface language. The entry's install and removal
// are the ordinary ones of every entry. Its own chunk: the Components page loads it for this entry alone.
//
// Veritabanı aracının Bileşenler kaydındaki satırları: panelle gelir, taşınan sürüm, durum satırı, koruma satırı,
// bulgular, bekleyen işler ve güvenlik duvarı notu. Cümleler panelindir.
export function DBManagerEntryLines({ entry: raw, description = '' }: { entry: unknown; description?: string }) {
    const { say, words } = useDbmWords();
    const entry = decodeDbmEntry(raw);
    if (!entry) return null;
    // "It comes with the panel" is said once: not again when the entry's description above already says it.
    const comes = entry.comesWithPanel ? words(entry.comesWithPanel) : '';
    const comesShown = comes !== '' && !description.toLocaleLowerCase().includes(comes.replace(/\.$/, '').toLocaleLowerCase());
    const line = entry.state ? words(entry.state.words) : entry.servicesLine ? words(entry.servicesLine) : null;
    const states = [
        ...(entry.protection ? [{ key: `protection-${entry.protection.code}`, mark: 'protection', state: entry.protection }] : []),
        ...entry.findings.map((state, index) => ({ key: `finding-${index}-${state.code}`, mark: 'finding', state })),
        ...entry.owed.map((state, index) => ({ key: `owed-${index}-${state.code}`, mark: 'owed', state })),
    ];
    return (
        <div className="mt-1 space-y-0.5 text-pretty text-xs" data-dbm-entry="">
            {comesShown && <p className="text-fg-subtle" data-dbm-comes-with-panel="">{comes}</p>}
            {entry.carriedVersion && <p className="text-fg-muted" data-dbm-version="">{say('dbm.entry.version', { version: entry.carriedVersion })}</p>}
            {line && <p className={entry.state ? 'font-medium text-fg' : 'text-fg-muted'} data-dbm-services-line={entry.state?.code ?? 'listening'}>{line}</p>}
            {states.map((item) => (
                <p key={item.key} className={item.state.kind === 'verified' ? 'text-danger' : 'text-fg-muted'} data-dbm-entry-state={item.mark} data-dbm-state={item.state.code}>
                    {words(item.state.words)}
                </p>
            ))}
            {entry.firewallNote && <p className="text-fg-muted" data-dbm-firewall-note="">{words(entry.firewallNote)}</p>}
        </div>
    );
}
