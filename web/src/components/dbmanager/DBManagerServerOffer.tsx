import { useEffect, useRef } from 'react';
import { Link } from '../../router';
import { lastKnown } from '../../lib/remote';
import { useManagedServices } from '../../lib/managedServices';
import { startFollowing } from '../../lib/visibleReads';
import { dbmEntryCanTurnOn, decodeDbmEntry, decodeDbmWords } from '../../lib/dbManagerState';
import { DbmToolStatus, useDbmWords } from './DBManagerStatus';

// The administrator's one-action offer on the server's Databases page (slice S3): "The database tool is turned off.
// Turn it on here; then Open works." with the button that starts the Components install of the entry, then the
// visible wait until the door listens. The page lists databases of many domains, so the offer reads the tool's
// Components entry (the same stored read the Components page uses; it never probes the server), and follows it while
// the tab is visible (fix round 4: startFollowing). Nothing is drawn when the offer does not apply. Loaded only for
// the administrator, as its own chunk.
//
// Sunucunun Veritabanları sayfasında yöneticinin tek eylemli önerisi: Bileşenler kaydını okur ve görünürken izler;
// öneri yoksa hiçbir şey çizmez. Yalnız yöneticiye, kendi paketiyle yüklenir.
export function DBManagerServerOffer() {
    const { say, words } = useDbmWords();
    const services = useManagedServices();
    const latest = useRef(services);
    latest.current = services;
    useEffect(() => startFollowing(() => (latest.current.reading ? undefined : latest.current.retry())), []);
    const known = lastKnown(services.remote);
    const record = known?.value.services.find((service) => service.id === 'dbmanager');
    const entry = decodeDbmEntry(record?.dbmanager);
    if (!known || !entry) return null;
    // Slice S4 (design G.5): while a PHP tool is installed, the panel's note names it and the way is its own entry on
    // Components, where its existing removal runs. Nothing is removed from here.
    const note = decodeDbmWords((record?.dbmanager as { php_tools_note?: unknown } | undefined)?.php_tools_note);
    const phpTool = known.value.services.find((service) => (service.id === 'phpmyadmin' || service.id === 'phppgadmin') && service.is_installed === true)?.id;
    return (
        <div className="mb-4" data-dbm-server-offer="">
            <DbmToolStatus title={say('dbm.title')} isAdmin offerOnly reread={() => void services.retry()}
                view={{ canTurnOn: dbmEntryCanTurnOn(entry), listening: entry.listening, turning: entry.turning, state: entry.state, firewallNote: entry.firewallNote, firewallAction: entry.firewallAction, observedAt: known.observedAt }} />
            {note && (
                <div className="mt-2 text-sm text-fg-muted" data-dbm-php-tools-note="">
                    <p>{words(note)}</p>
                    <Link to={`/components?component=${phpTool === 'phppgadmin' ? 'phppgadmin' : 'phpmyadmin'}`} className="mt-1 inline-block font-semibold text-primary underline underline-offset-2 hover:no-underline">
                        {say('dbm.fix.components')}
                    </Link>
                </div>
            )}
        </div>
    );
}
