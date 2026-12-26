import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import test from 'node:test';
import { englishCatalogue, turkishCatalogue } from './locale-catalogue.mjs';

// The browser round of 4 September 2026, run against a real panel on a host
// this project had never scanned, found four things no test could see. This
// file pins them.
//
// 1. The components list probes the host when the operator opens it. That is
//    correct and stays: this IS the inventory page. The rule it makes true is
//    that NO OTHER screen may probe as a side effect of being opened.
// 2. On a fresh host, the per-component page was reachable only by typing its
//    URL: the only link to it was Manage, drawn for an installed non-tool.
// 3. The sidebar badge asked the API once, on mount, so a check the operator
//    ran on another screen left it showing a dash until a full page load.
// 4. The dashboard mail card told the operator the scan was older than five
//    minutes on a host where no scan had ever run.
//
// 4 Eylul 2026 tarayici turu, bu projenin hic taramadigi gercek bir makinede
// kosuldu ve hicbir testin goremedigi dort sey buldu. Bu dosya onlari civiler.

const src = new URL('../src/', import.meta.url);
const read = (relative) => readFileSync(new URL(relative, src), 'utf8');

const serviceList = read('components/ServiceList.tsx');
const serviceShell = read('components/ServiceShell.tsx');
const dashboard = read('components/Dashboard.tsx');
const layout = read('components/Layout.tsx');
const componentDetail = read('components/ComponentDetail.tsx');
const componentOperation = read('components/ComponentOperation.tsx');
const census = read('lib/componentCensus.ts');
const english = englishCatalogue;
const turkish = turkishCatalogue;

const SCAN = '/api/v1/managed-services/scan';

/**
 * Every React effect body in a source file, matched by walking parentheses
 * from `useEffect(` / `useLayoutEffect(` to the call's own closing paren.
 * Crude on purpose: it reads what actually runs when a component mounts.
 */
function effectBodies(source) {
    const bodies = [];
    const opener = /use(?:Layout)?Effect\(/g;
    let match;
    while ((match = opener.exec(source)) !== null) {
        let depth = 0;
        let i = match.index + match[0].length - 1;
        for (; i < source.length; i += 1) {
            if (source[i] === '(') depth += 1;
            else if (source[i] === ')') {
                depth -= 1;
                if (depth === 0) break;
            }
        }
        bodies.push(source.slice(match.index, i + 1));
    }
    return bodies;
}

// ---------------------------------------------------------------------------
// 1. One rule about probing the host, true everywhere
// ---------------------------------------------------------------------------

test('the inventory page probes the host on open; the dashboard only asks for a scan younger than its window', () => {
    // Opening the components list runs a host-wide check when the cache is
    // missing or stale. This is deliberate and stays: the page's whole
    // purpose is "what is on this server", and the probe is read-only.
    // Bileşenler listesini açmak, önbellek yoksa ya da bayatsa sistem geneli
    // bir kontrol çalıştırır. Bu kasıtlıdır ve kalır.
    assert.match(
        serviceList,
        /`\/api\/v1\/managed-services\/scan\?max_age_seconds=\$\{AUTO_SCAN_MAX_AGE_SECONDS\}`/,
    );
    const listEffects = effectBodies(serviceList);
    assert.ok(
        listEffects.some((body) => body.includes('void loadServices()')),
        'the inventory page must still check the host when it is opened',
    );

    // And nowhere else unconditionally. A page visit that probes the machine
    // turns every screen into an inventory page and makes the operator's own
    // check meaningless, because something already ran one.
    // Ve başka hiçbir yerde koşulsuz değil. Makineyi yoklayan bir sayfa
    // ziyareti, her ekranı envanter sayfasına çevirir.
    const triggers = /managed-services\/scan|scanComponents\(|runComponentScan\(|runCheck\(|\bscan\(\)/;
    for (const [name, source] of [
        ['ServiceShell.tsx', serviceShell],
        ['ComponentDetail.tsx', componentDetail],
        ['Layout.tsx', layout],
    ]) {
        for (const body of effectBodies(source)) {
            assert.doesNotMatch(
                body,
                triggers,
                `${name} must not scan the host as a side effect of being opened`,
            );
        }
    }

    // The dashboard (owner decision, 12 Oct 2026): it no longer says
    // "Unknown" and sends the owner elsewhere once its scan is five minutes
    // old. It asks, from one effect, for a scan no older than that window -
    // the same conditional, single-flight request the inventory page makes,
    // which the server answers from its stored scan when that is young
    // enough. No other dashboard effect starts a scan, and its unconditional
    // scan stays behind the operator's own button.
    // Pano (sahip kararı, 12 Eki 2026): taraması beş dakikalık olunca artık
    // "Bilinmiyor" deyip sahibi başka sayfaya göndermez; tek bir etkiden,
    // pencereden eski olmayan bir tarama ister. Koşulsuz taraması operatörün
    // kendi düğmesinin arkasında kalır.
    const dashboardScans = effectBodies(dashboard).filter((body) => triggers.test(body));
    assert.equal(dashboardScans.length, 1, 'exactly one dashboard effect may ask for a scan');
    assert.match(dashboardScans[0], /if \(autoCheckDue\) void runComponentScan\('auto'\);/);
    assert.match(dashboard, /mode === 'auto'\s*\? `\/api\/v1\/managed-services\/scan\?max_age_seconds=\$\{SCAN_WINDOW_SECONDS\}`\s*: '\/api\/v1\/managed-services\/scan'/);
    assert.match(dashboard, /const SCAN_WINDOW_SECONDS = 300;/);
    assert.match(dashboard, /const scanComponents = \(\) => void runComponentScan\('operator'\);/);

    // The per-service page and the dashboard keep their operator checks,
    // reached from a control the operator presses.
    assert.match(serviceShell, /onClick=\{\(\) => void runCheck\(\)\}/);
    assert.match(dashboard, /onClick=\{scanComponents\}/);
    // A component page must not scan on open, and never has to: its state
    // comes from the read-only cached snapshot.
    assert.doesNotMatch(componentDetail, /managed-services\/scan/);
});

test('the one scan outside a page open belongs to an operation already running', () => {
    // The operation controller rescans after a privileged operation reaches a
    // terminal state. That is not a page side effect: it is the operator's own
    // install or uninstall confirming what it did to the machine, and it is
    // gated on an operation being in flight.
    // İşlem denetleyicisi, ayrıcalıklı bir işlem sonlandığında yeniden tarar.
    // Bu bir sayfa yan etkisi değildir: operatörün kendi kurulumunun makineye
    // ne yaptığını doğrulamasıdır ve koşan bir işleme bağlıdır.
    const scanning = effectBodies(componentOperation).filter((body) => body.includes(SCAN));
    assert.equal(scanning.length, 1, 'exactly one operation effect may rescan');
    assert.match(scanning[0], /if \(!operation\?\.id\) return;/);
});

// ---------------------------------------------------------------------------
// 2. Every row is a door to its own page
// ---------------------------------------------------------------------------

test('every component row links to its component page, whatever its state', () => {
    // The link is on the row itself, unconditionally: not behind
    // `is_installed`, not behind `kind`, and not behind having been checked.
    // On a fresh host none of those are true of anything, and that is exactly
    // where the page has the most to say.
    // Bağlantı, koşulsuz olarak satırın kendisindedir. Taze bir makinede
    // bunların hiçbiri hiçbir şey için doğru değildir.
    const rowStart = serviceList.indexOf('{group.map((s) => {');
    assert.ok(rowStart > 0, 'the component rows must stay in one place');
    const rows = serviceList.slice(rowStart, serviceList.indexOf('</ul>', rowStart));

    const link = rows.indexOf('<Link');
    assert.ok(link > 0, 'each row needs a real link, not a click handler');
    assert.match(rows.slice(link), /to=\{`\/components\/\$\{s\.id\}`\}/);
    // A real anchor: the keyboard and middle-click reach it, which a div with
    // an onClick never does.
    assert.match(serviceList, /import \{ Link, useLocation, useNavigate \} from '\.\.\/router';/);
    assert.match(read('router.tsx'), /return <a \{\.\.\.rest\} href=\{to\}/);

    // The accessible name is the component's own name.
    assert.match(rows.slice(link), /<KeepWords text=\{componentName\(s, t\)\} \/>\s*\n\s*<\/Link>/);
    // Keyboard users must see where they are.
    assert.match(rows.slice(link), /focus-visible:ring-2/);

    // The whole row is the target, and every real control still sits above it.
    assert.match(rows.slice(link), /after:absolute after:inset-0/);
    assert.match(rows, /<li key=\{s\.id\} className=\{`relative /);
    assert.match(rows, /className="relative ml-auto flex min-w-0 flex-wrap items-center justify-end/);

    // Manage stays the primary action where it exists; the row link is not a
    // replacement for it.
    assert.match(rows, /onManageService\?\.\(s\.id, s\.versions\)/);
});

// ---------------------------------------------------------------------------
// 3. The badge follows the operator's check
// ---------------------------------------------------------------------------

test('the sidebar badge reads the census every screen publishes, and never fetches twice', () => {
    // One store, written by whichever screen received a host-wide payload.
    // Tek depo; sistem geneli yükü hangi ekran aldıysa o yazar.
    for (const [name, source] of [
        ['ServiceList.tsx', serviceList],
        ['ServiceShell.tsx', serviceShell],
        ['Dashboard.tsx', dashboard],
    ]) {
        assert.match(
            source,
            /publishComponentCensus\(/,
            `${name} already holds the answer and must publish it`,
        );
    }

    // The shell subscribes; it does not ask again and it does not poll.
    assert.match(layout, /const serviceCensus = useComponentCensus\(\);/);
    assert.match(layout, /services: serviceCensus/);
    assert.match(census, /useSyncExternalStore\(/);
    // Its one read seeds the store instead of owning a private count.
    assert.match(layout, /api\.getServices\(\)\s*\n\s*\.then\(publishComponentCensus\)/);
    assert.equal(
        layout.match(/managed-services|getServices\(/g)?.length,
        1,
        'the shell must not gain a second components request',
    );
    assert.doesNotMatch(layout, /setInterval[\s\S]{0,200}getServices/);
});

// ---------------------------------------------------------------------------
// 4. The mail card knows unknown from stale
// ---------------------------------------------------------------------------

test('the dashboard bundles card says unknown on a host nobody has checked, and carries the check', () => {
    // "Older than five minutes" is a claim about a scan. On a host where no
    // scan has ever run there is no scan to be old, so the card says what is
    // true and carries the same check as the card beside it (the Mail stacks
    // card's rule, kept by the Ready bundles card of alpha.94).
    // Hiç tarama koşmamış makinede eskiyecek tarama yoktur.
    assert.match(dashboard, /hostNeverChecked=\{hostNeverChecked\}/);
    assert.match(dashboard, /onCheck=\{scanComponents\}/);
    const card = dashboard.slice(dashboard.indexOf('function ReadyBundlesCard'));
    const body = card.slice(0, card.indexOf('\n}\n'));
    // Unknown is decided before staleness, or the fold comes straight back.
    assert.match(body, /const state = hostNeverChecked\s*\n\s*\? \(/);
    assert.match(body, /t\('dashboard\.bundles\.notChecked'\)[\s\S]{0,300}onClick=\{onCheck\}[\s\S]{0,120}t\('services\.scanNow'\)/);
    // Held, failed and stale each have their own sentence.
    assert.match(body, /card === 'held'\s*\n\s*\? t\('dashboard\.systemServicesCheckHeld'\)/);
    assert.match(body, /card === 'failed' \|\| card === 'unread'\s*\n\s*\? t\('dashboard\.bundles\.checkFailed'\)/);
    assert.match(body, /: t\('dashboard\.systemServicesNotRecent'\)/);
    // Neutral: not yet looked at is not a fault.
    assert.doesNotMatch(body, /text-warning|bg-warning/);
});

// ---------------------------------------------------------------------------
// Copy
// ---------------------------------------------------------------------------

test('the new copy exists in both locales and claims nothing about the host', () => {
    for (const [locale, catalogue] of [['en', english], ['tr', turkish]]) {
        for (const key of [
            // the list's own check, while it runs and when it fails
            'services.checkingNow',
            'services.showingLastSeen',
            'services.autoCheckFailed',
            // the bundles card's unknown and failed states
            'dashboard.bundles.notChecked',
            'dashboard.bundles.checkFailed',
            // the two counts, reconciled
            'dashboard.svcNoneUnitlessOne',
            'dashboard.svcNoneUnitless',
        ]) {
            assert.match(
                catalogue,
                new RegExp(`'${key.replace(/\./g, '\\.')}': '`),
                `${locale} is missing ${key}`,
            );
        }
    }
    // Neither locale may describe a scan's age on a host that has none.
    assert.doesNotMatch(
        english.slice(english.indexOf("'dashboard.bundles.notChecked'")).split('\n')[0],
        /five minutes|older/,
    );
});

test('no screen was left behind: every managed-services scan caller is accounted for', () => {
    // A new screen that starts probing on open would otherwise slip in
    // unnoticed. This list is the audit, kept honest by failing when it grows.
    // Açılışta yoklamaya başlayan yeni bir ekran fark edilmeden sızardı.
    const allowed = new Set([
        'components/ServiceList.tsx',   // the inventory page: on open and on click
        'components/ServiceShell.tsx',  // the operator's check, from a button
        'components/Dashboard.tsx',     // the operator's check, and its own conditional check (12 Oct 2026)
        'components/ComponentOperation.tsx', // after an operation the operator started
        'components/SetupMailChoice.tsx', // the first setup's "Remove Exim…", its conditional check when the owner opens it (19 Dec 2026)
        'components/VPNPage.tsx',       // once, after the VPN right was refused for an old record, on the operator's press (26 Dec 2026)
        'lib/packageFinish.ts',         // once, after the operator's press found the packages finished by something else (26 Dec 2026)
        'lib/managedServices.ts',       // a component page's own conditional check on an unverifiable record (15 Oct 2026, D-032)
        'lib/api.ts',                   // the client method those callers share
    ]);
    const found = new Set();
    const walk = (dir, prefix) => {
        for (const entry of readdirSync(new URL(dir, src), { withFileTypes: true })) {
            if (entry.isDirectory()) {
                walk(`${dir}${entry.name}/`, `${prefix}${entry.name}/`);
            } else if (/\.tsx?$/.test(entry.name)) {
                if (read(`${dir}${entry.name}`).includes('managed-services/scan')) {
                    found.add(`${prefix}${entry.name}`);
                }
            }
        }
    };
    walk('', '');
    assert.deepEqual([...found].sort(), [...allowed].sort());
});

// 13 Oct 2026: the Components page decides whether to ask for the conditional
// check from the age the server reports on its own clock (scan_age_seconds),
// the clock the server judges that check on; only without the field does it
// compare the stamp with the browser's clock, as before.
test('the components list judges staleness from the age the server reports', () => {
    assert.match(serviceList, /scanAgeSeconds: typeof payload\.scan_age_seconds === 'number' \? payload\.scan_age_seconds : null,/);
    assert.match(
        serviceList,
        /const cacheIsStale = snapshot\.scanAgeSeconds !== null\s*\? snapshot\.scanAgeSeconds < 0 \|\| snapshot\.scanAgeSeconds > AUTO_SCAN_MAX_AGE_SECONDS\s*: !Number\.isFinite\(scannedTimestamp\)\s*\|\| Date\.now\(\) - scannedTimestamp > AUTO_SCAN_MAX_AGE_SECONDS \* 1000;/,
    );
});

// set14b O2 (13 Oct 2026): with the Agent stopped, the Components page said
// "A server action may have completed" although no action had run. A failed
// read (the automatic check, a load, Rescan) now says the state could not be
// read, with the read's own reason and Rescan; the "may have completed"
// wording stays for an action that was sent. A later failed read never
// replaces an action's unknown outcome.
// Agent durmuşken sayfa hiçbir işlem koşmadığı halde "bir sunucu işlemi
// tamamlanmış olabilir" diyordu. Başarısız okuma artık durumun okunamadığını,
// nedeniyle ve Yeniden tara ile söyler; "tamamlanmış olabilir" yalnız
// gönderilen işlem içindir.
test('a failed read is not drawn as an action that may have completed', () => {
    const loadFlow = serviceList.slice(serviceList.indexOf('const loadServices = async'), serviceList.indexOf('const scan = async'));
    const scanFlow = serviceList.slice(serviceList.indexOf('const scan = async'), serviceList.indexOf('const [openDrawers'));
    // Every failure inside a read marks a read, with the answer when there is one.
    assert.match(loadFlow, /if \(markUnverifiedOnFailure\) markStateUnverified\(\{ kind: 'read', error \}\)/);
    assert.match(loadFlow, /const error = await readApiError\(scanResponse\);[\s\S]*?return failAutoCheck\(error\);/);
    assert.match(loadFlow, /const error = await readApiError\(res\);[\s\S]*?return failVerification\(error\);/);
    assert.doesNotMatch(scanFlow, /markStateUnverified\(\)/, 'Rescan only reads');
    assert.equal((scanFlow.match(/markStateUnverified\(\{ kind: 'read', error(: null)? \}\)/g) || []).length, 3);
    // An action's unknown outcome is kept; the default cause is an action.
    assert.match(serviceList, /const markStateUnverified = \(cause: UnverifiedCause = unverifiedByAction\) =>/);
    assert.match(serviceList, /cause: previous\.unverified && previous\.cause\.kind === 'action' \? previous\.cause : cause,/);
    // Two banners, one per cause; the read banner names the reason and offers Rescan.
    assert.match(serviceList, /\{stateUnverified && verification\.cause\.kind === 'action' && \([\s\S]*?t\('services\.stateUnverifiedHint'\)/);
    const readBanner = serviceList.slice(serviceList.indexOf("{stateUnverified && verification.cause.kind === 'read' && ("));
    assert.match(readBanner.slice(0, 1200), /t\('services\.stateUnreadTitle'\)[\s\S]*t\('services\.stateUnreadHint', \{\s*reason: verification\.cause\.error \? apiErrorText\(verification\.cause\.error, t, 'services\.scanFailed'\) : t\('services\.scanFailed'\),/);
    assert.match(readBanner.slice(0, 1200), /onClick=\{scan\}[\s\S]*t\('services\.rescan'\)/);
    // The copy: the read sentence carries the reason and says no action was sent;
    // it never claims an action may have completed.
    for (const [locale, catalogue] of [['en', english], ['tr', turkish]]) {
        const line = key => catalogue.slice(catalogue.indexOf(`'${key}': '`)).split('\n')[0];
        assert.ok(catalogue.includes("'services.stateUnreadTitle': '"), `${locale} title`);
        assert.match(line('services.stateUnreadHint'), /\{reason\}/, `${locale} reason`);
        assert.doesNotMatch(line('services.stateUnreadHint'), /may have completed|tamamlanmış olabilir/);
    }
    assert.match(english.slice(english.indexOf("'services.stateUnreadHint'")).split('\n')[0], /did not send any component action/);
    assert.match(turkish.slice(turkish.indexOf("'services.stateUnreadHint'")).split('\n')[0], /hiçbir bileşen işlemi göndermedi/);
});

// D-032: the banner for an action whose outcome is unknown no longer tells the
// owner to press Rescan; it says what CelikPanel does by itself and when the
// lock lifts. The sentence stays true to the page: the load flow re-checks when
// the stored check is older than AUTO_SCAN_MAX_AGE_SECONDS.
// D-032: sonucu bilinmeyen işlemin şeridi artık Yeniden tara'ya basmayı
// söylemez; CelikPanel'in kendiliğinden ne yaptığını ve kilidin ne zaman
// kalktığını söyler.
test('the unknown-outcome banner names what the panel does by itself, not a button', () => {
    const line = (catalogue, key) => catalogue.slice(catalogue.indexOf(`'${key}': '`)).split('\n')[0];
    const en = line(english, 'services.stateUnverifiedHint');
    const tr = line(turkish, 'services.stateUnverifiedHint');
    assert.match(en, /may have completed, but the latest state could not be verified/);
    assert.match(en, /checks the components again by itself/);
    assert.match(en, /lock lifts/);
    assert.doesNotMatch(en, /rescan|run |press |click /i);
    assert.match(tr, /tamamlanmış olabilir ancak güncel durum doğrulanamadı/);
    assert.match(tr, /kendiliğinden yeniden denetler/);
    assert.match(tr, /kilit/);
    assert.doesNotMatch(tr, /yeniden tara|çalıştırın|basın|tıklayın/i);
    // The claim rests on the load flow's conditional check.
    assert.match(serviceList, /const AUTO_SCAN_MAX_AGE_SECONDS = 300;/);
    assert.match(serviceList, /managed-services\/scan\?max_age_seconds=\$\{AUTO_SCAN_MAX_AGE_SECONDS\}/);
});

// The Panel refuses the audit actor's name for a user; the page says why.
// Panel, denetim aktörünün adını kullanıcıya vermez; sayfa nedenini söyler.
test('USERNAME_RESERVED has an EN and TR sentence that names the reason and the way on', () => {
    const line = (catalogue, key) => catalogue.slice(catalogue.indexOf(`'${key}': '`)).split('\n')[0];
    const en = line(english, 'err.USERNAME_RESERVED');
    const tr = line(turkish, 'err.USERNAME_RESERVED');
    assert.match(en, /reserved/);
    assert.match(en, /choose a different username/);
    assert.match(tr, /ayrılmıştır/);
    assert.match(tr, /başka bir kullanıcı adı seçin/);
});
