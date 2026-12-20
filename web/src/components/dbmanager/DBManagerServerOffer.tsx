import { useEffect, useRef } from 'react';
import { Link } from '../../router';
import { lastKnown } from '../../lib/remote';
import { useManagedServices } from '../../lib/managedServices';
import { startFollowing } from '../../lib/visibleReads';
import { dbmEntryCanTurnOn, dbmEntryClosesOpen, decodeDbmEntry, decodeDbmWords } from '../../lib/dbManagerState';
import { DbmToolStatus, useDbmWords } from './DBManagerStatus';

// The administrator's one-action offer on the server's Databases page (slice S3): "The database tool is turned off.
// Turn it on here; then Open works." with the button that starts the Components install of the entry, then the
// visible wait until the door listens. The page lists databases of many domains, so the offer reads the tool's
// Components entry (the same stored read the Components page uses; it never probes the server), and follows it while
// the tab is visible (fix round 4: startFollowing). Nothing is drawn when the offer does not apply. Loaded only for
// the administrator, as its own chunk.
//
// The page's list asks to be told whether this read already says that Open cannot work on this server
// (`onClosesOpen`, dbmEntryClosesOpen): its Open then goes to the domain's Databases section without opening a window.
// It is told from the same read; nothing more is asked.
//
// Sunucunun Veritabanları sayfasında yöneticinin tek eylemli önerisi: Bileşenler kaydını okur ve görünürken izler;
// öneri yoksa hiçbir şey çizmez. Yalnız yöneticiye, kendi paketiyle yüklenir. Sayfanın listesine, aracın burada
// açılamadığını aynı okumadan bildirir; başka bir şey sormaz.
const PHP_TOOLS: [string, string][] = [['phpmyadmin', 'phpMyAdmin'], ['phppgadmin', 'phpPgAdmin']];

export function DBManagerServerOffer({ onClosesOpen }: { onClosesOpen?: (closes: boolean) => void } = {}) {
    const { say, words } = useDbmWords();
    const services = useManagedServices();
    const latest = useRef(services);
    latest.current = services;
    useEffect(() => startFollowing(() => (latest.current.reading ? undefined : latest.current.retry())), []);
    const known = lastKnown(services.remote);
    const record = known?.value.services.find((service) => service.id === 'dbmanager');
    const entry = decodeDbmEntry(record?.dbmanager);
    const closesOpen = dbmEntryClosesOpen(entry);
    const tell = useRef(onClosesOpen);
    tell.current = onClosesOpen;
    useEffect(() => { tell.current?.(closesOpen); }, [closesOpen]);
    if (!known || !entry) return null;
    // Slice S4 (design G.5): while a PHP tool is installed, the panel's note names it and the way is its own entry on
    // Components, where its existing removal runs. Nothing is removed from here.
    const note = decodeDbmWords((record?.dbmanager as { php_tools_note?: unknown } | undefined)?.php_tools_note);
    // Each installed PHP tool the note names has its own way, named when there are two (fix round of 14 December 2026,
    // A-M10).
    const installed = PHP_TOOLS.filter(([id]) => known.value.services.some((service) => service.id === id && service.is_installed === true));
    const ways = installed.length > 0 ? installed : PHP_TOOLS.slice(0, 1);
    return (
        <div className="mb-4" data-dbm-server-offer="">
            <DbmToolStatus title={say('dbm.title')} isAdmin offerOnly reread={() => void services.retry()}
                view={{ canTurnOn: dbmEntryCanTurnOn(entry), listening: entry.listening, turning: entry.turning, state: entry.state, firewallNote: entry.firewallNote, firewallAction: entry.firewallAction, observedAt: known.observedAt }} />
            {note && (
                <div className="mt-2 text-sm text-fg-muted" data-dbm-php-tools-note="">
                    <p>{words(note)}</p>
                    <p className="mt-1 flex flex-wrap gap-x-4">
                        {ways.map(([id, name]) => (
                            <Link key={id} to={`/components?component=${id}`} className="inline-block font-semibold text-primary underline underline-offset-2 hover:no-underline">
                                {ways.length > 1 ? `${say('dbm.fix.components')}: ${name}` : say('dbm.fix.components')}
                            </Link>
                        ))}
                    </p>
                </div>
            )}
        </div>
    );
}
