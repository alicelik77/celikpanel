// R4b (16 Dec 2026): the site view step's Problems now line (cmd/panel/site_view_problems.go
// siteViewProblems): one known kind, site_view, worded by its group in both languages, each with
// who acts and how it resumes; a program restarted with the new protection that does not run is
// its own title; no line names a domain of its own (the units are the subject).
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSiteViewScreens as en } from '../src/i18n/screens/siteView/en.ts';
import { trSiteViewScreens as tr } from '../src/i18n/screens/siteView/tr.ts';
// R4c6: the mount table line's body lives in the part "siteStep" (siteView's budget is full).
import { enSiteStepScreens as enStep } from '../src/i18n/screens/siteStep/en.ts';
import { trSiteStepScreens as trStep } from '../src/i18n/screens/siteStep/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const groups = ['start_failed', 'waits', 'failed', 'owner', 'older', 'unknown'];

test('the site view line is a known kind, worded by each group the panel sends', () => {
    const screen = read('../src/components/ProblemsNow.tsx');
    assert.match(screen, /\| 'site_view';/);
    assert.match(screen, /'site_view',\n\];/);
    assert.match(screen, /problem\.kind === 'site_view' && problem\.reason === 'start_failed'\) return 'pnow\.site_view\.title_start_failed'/);
    const panel = read('../../cmd/panel/site_view_problems.go');
    for (const group of groups) {
        assert.ok(screen.includes(`'${group}'`), `the screen does not know ${group}`);
        assert.ok(panel.includes(`"${group}"`), `the panel sends no group ${group}`);
    }
    // The owner's title is in the part "siteStep" (siteView's budget is nearly full; the beta.3 check, U4-1).
    for (const [lang, part, step] of [['en', en, enStep], ['tr', tr, trStep]]) {
        assert.deepEqual(Object.keys(part).sort(), Object.keys(en).sort(), `${lang}: the keys differ`);
        const words = { ...part, ...step };
        for (const key of ['title', 'title_start_failed', 'title_owner', 'action', ...groups.map((g) => `body_${g}`)]) {
            assert.ok(words[`pnow.site_view.${key}`], `${lang}: pnow.site_view.${key} is missing`);
        }
        for (const group of groups) {
            assert.ok(words[`pnow.site_view.body_${group}`].includes('{domain}'), `${lang}: body_${group} does not name the units`);
        }
    }
});

test('each group says who acts and how it resumes; a program that does not run is the administrator’s', () => {
    assert.match(en['pnow.site_view.body_waits'], /Nobody needs to act/);
    assert.match(tr['pnow.site_view.body_waits'], /Kimsenin bir şey yapması gerekmiyor/);
    for (const group of ['start_failed', 'failed']) {
        assert.match(en[`pnow.site_view.body_${group}`], /Who acts: the administrator/);
        assert.match(tr[`pnow.site_view.body_${group}`], /Kim işlem yapar: yönetici/);
    }
    assert.match(en['pnow.site_view.body_owner'], /Who acts: the server owner/);
    assert.match(tr['pnow.site_view.body_owner'], /Kim işlem yapar: sunucu sahibi/);
    for (const group of ['start_failed', 'waits', 'failed', 'unknown']) {
        assert.match(en[`pnow.site_view.body_${group}`], /next check,? within about an hour/);
        assert.match(tr[`pnow.site_view.body_${group}`], /denetim(in)?de, en geç yaklaşık bir saat içinde/);
    }
    for (const words of [en, tr]) {
        for (const text of Object.values(words)) {
            assert.doesNotMatch(text, /start_failed|account_view_failed|owner_changed|site_view/, 'a raw code is shown');
        }
    }
});

test('the tasks page says what holds for a task, and that its tasks were not made again while so', () => {
    const page = read('../src/components/DomainCronManager.tsx');
    // R4b correction round: the sentence of what holds, or while the site's tasks were not made
    // again by this release (a render that failed or has not run yet) the sentence that says so.
    assert.match(page, /\{t\('stasks\.differences'\)\} \{t\(timers\.viewPending \? 'stasks\.viewPending' : 'stasks\.view'\)\}/);
    assert.match(page, /viewPending: next\.value\.view_pending === true/);
    assert.match(en['stasks.view'], /^A task sees only its own processes, only its own account among the customers’ accounts/);
    assert.match(en['stasks.view'], /Where the server’s systemd can enforce it, a task cannot listen on any port, nor bind a local port for its own outgoing connections/);
    assert.match(en['stasks.view'], /a program that must keep running or listen belongs under the site’s Programs/);
    assert.match(en['stasks.view'], /\/tmp and \/var\/tmp are its own/);
    assert.match(tr['stasks.view'], /^Bir görev yalnız kendi süreçlerini, müşteri hesapları arasında yalnız kendi hesabını görür/);
    assert.match(tr['stasks.view'], /uygulayabiliyorsa bir görev hiçbir portta dinleyemez, kendi dış bağlantıları için de yerel bir porta bağlanamaz/);
    assert.match(tr['stasks.view'], /sitenin Programlar bölümüne aittir/);
    assert.match(en['stasks.viewPending'], /Nobody needs to act at first/);
    assert.match(tr['stasks.viewPending'], /Önce kimsenin bir şey yapması gerekmiyor/);
});

// R4b correction round: no sentence claims a site sees no other customer: each names what is
// hidden, other customers' processes and accounts. (R4c, 17 Dec 2026, closed the folder names in
// the kernel's mount table; the rule stays, as other ways a customer is known are not all listed.)
test('no sentence claims that a site sees no other customer', () => {
    for (const words of [en, tr]) {
        for (const [key, text] of Object.entries(words)) {
            assert.doesNotMatch(text, /no other customer|the server’s other customers|başka hiçbir müşteri|sunucunun diğer müşterilerini/, key);
        }
    }
    for (const key of ['title', 'title_start_failed', 'body_start_failed', 'body_failed', 'body_unknown']) {
        assert.match(en[`pnow.site_view.${key}`], /other customers’ processes and accounts/, key);
        assert.match(tr[`pnow.site_view.${key}`], /diğer müşterilerin süreçlerini ve hesaplarını/, key);
    }
});

test('a program that does not run again: its unit’s status and journal, then written again, a PHP applied again', () => {
    assert.doesNotMatch(en['pnow.site_view.body_start_failed'], /press Start/);
    assert.doesNotMatch(tr['pnow.site_view.body_start_failed'], /Başlat’a basın/);
    assert.match(en['pnow.site_view.body_start_failed'], /sudo systemctl status <unit> and sudo journalctl -u <unit> say why; once the cause is dealt with, write the program again from its page/);
    assert.match(en['pnow.site_view.body_start_failed'], /open its PHP settings and press Apply beside its PHP version/);
    assert.match(tr['pnow.site_view.body_start_failed'], /sudo systemctl status <birim> ve sudo journalctl -u <birim> nedenini söyler; neden giderilince programı sayfasından yeniden yazdırıp/);
    assert.match(tr['pnow.site_view.body_start_failed'], /PHP sürümünün yanındaki Uygula’ya basın/);
});

test('a failure says what is tried again by itself and what needs the administrator', () => {
    assert.match(en['pnow.site_view.body_failed'], /tries again by itself at its next check/);
    assert.match(en['pnow.site_view.body_failed'], /a site’s tasks \(celikcron-<site>-\*\)/);
    assert.match(en['pnow.site_view.body_failed'], /always for a unit whose form CelikPanel does not recognise, which retrying does not change/);
    assert.match(tr['pnow.site_view.body_failed'], /kendiliğinden yeniden dener/);
    assert.match(tr['pnow.site_view.body_failed'], /tanımadığı bir biçimdeki bir birim için her zaman, çünkü yeniden denemek böyle bir birimi değiştirmez/);
});

// R4c (17 Dec 2026): a folder below which sites' folders are bound that the Agent could not make a
// mount point of its own, or below which binds stayed hidden (a helper killed in the middle), is one
// line of the administrator's, its own title, naming the folders, true for both causes, saying that
// sites run as before and how it goes on (hidden binds at the latest at the server's restart). The
// tasks page says what a task cannot do with the other sites' folders (list or read them), not that
// it cannot learn their names (review A's F1: a task keeps the real hosting tree, whose 0711 sites
// folder lets it confirm a guessed domain).
test('a folder that could not be made a mount point of its own is the administrator’s line', () => {
    const screen = read('../src/components/ProblemsNow.tsx');
    const panel = read('../../cmd/panel/site_view_problems.go');
    assert.ok(screen.includes(`'mount_table'`), 'the screen does not know mount_table');
    assert.ok(panel.includes('"mount_table"'), 'the panel sends no group mount_table');
    assert.match(screen, /problem\.kind === 'site_view' && problem\.reason === 'mount_table'\) return 'pnow\.site_view\.title_mount_table'/);
    // R4c6 (N4, N6): the body also names the owner's own mount, which is left as it is, and says
    // what stops while it holds (every step with a site's account is refused).
    for (const [words, step, both, who, runs, stops, again, hidden] of [
        [en, enStep, /could not be made mount points of their own, binds stayed hidden below them, or a mount of the server owner’s own is there, which CelikPanel leaves as it is: \{domain\}/, /Who acts: the administrator/, /Sites run as before/,
            /CelikPanel runs nothing with a site’s account on this server: database imports, restores and moves, application installs, new PHP sites, PHP settings and the PHP version switch stop/,
            /tries again at each check and at each start of a site’s program; this line goes by itself once it holds/, /for hidden binds at the latest when the server restarts/],
        [tr, trStep, /kendi bağlama noktası yapılamadı, altlarında bağlamalar gizli kaldı ya da orada sunucu sahibinin kendi bağlaması var ve CelikPanel onu olduğu gibi bırakıyor: \{domain\}/, /Kim işlem yapar: yönetici/, /Siteler eskisi gibi çalışır/,
            /CelikPanel bu sunucuda bir sitenin hesabıyla hiçbir şey çalıştırmaz: veritabanı içe aktarma, geri yükleme ve taşıma, uygulama kurulumları, yeni PHP siteleri, PHP ayarları ve PHP sürümü değişimi bu nedenle durur/,
            /her denetimde ve bir site programının her başlangıcında yeniden dener; tuttuğunda bu satır kendiliğinden kalkar/, /gizli bağlamalarda en geç sunucu yeniden başlayınca/],
    ]) {
        assert.ok(words['pnow.site_view.title_mount_table'], 'no title');
        assert.equal(words['pnow.site_view.body_mount_table'], undefined, 'the body is in two parts');
        const body = step['pnow.site_view.body_mount_table'];
        assert.match(body, both);
        assert.match(body, who);
        assert.match(body, runs);
        assert.match(body, stops);
        assert.match(body, again);
        assert.match(body, hidden);
        assert.match(body, /sudo journalctl -u celikpanel-agent/);
        assert.match(body, /findmnt -o TARGET,SOURCE,PROPAGATION/);
        // D-024 order: the reason comes before who acts, who acts before the next action
        assert.ok(body.search(both) < body.search(who), 'the reason is not first');
        assert.ok(body.search(who) < body.search(/findmnt/), 'who acts does not come before the next action');
    }
    assert.match(en['stasks.view'], /it cannot list or read the other sites’ folders/);
    assert.match(tr['stasks.view'], /diğer sitelerin klasörlerini listeleyemez, okuyamaz/);
    for (const words of [en, tr]) {
        assert.doesNotMatch(words['stasks.view'], /nor their names|ve adlarını/);
    }
});

// The beta.3 check (19 Dec 2026, U4-1): a unit the owner changed by hand keeps ProtectProc and its
// account files and lacks only this release's new hidden folders, yet the line said it did not hide
// other customers' processes and accounts. The Agent does not read what such a unit carries
// (cmd/agent/site_view_step.go names it before reading its lines), so its title and body say only
// that it was changed, left as it is and not given this release's list; the owner's next action stays.
test('a unit changed by hand is said to be changed and left as it is, not to lack the protection', () => {
    const screen = read('../src/components/ProblemsNow.tsx');
    assert.match(screen, /problem\.kind === 'site_view' && problem\.reason === 'owner'\) return 'pnow\.site_view\.title_owner'/);
    const agent = read('../../cmd/agent/site_view_step.go');
    assert.match(agent, /if !ours \{\n\t\tif !siteUnitHasHeader\(u\.unit, text\) \{\n\t\t\treturn siteViewNamed, transport\.AddressBlockNoHeader\n\t\t\}\n\t\treturn siteViewNamed, transport\.SiteViewOwnerChanged/);
    for (const [words, claim, said, next] of [
        [{ ...en, ...enStep }, /hide other customers’ processes and accounts/, /were changed on the server .*keeps them as they are and did not give them this release’s form, with its current list of folders hidden from sites: \{domain\}/,
            /let CelikPanel write the program again from the site’s page, or add to the unit yourself the two lines/],
        [{ ...tr, ...trStep }, /diğer müşterilerin süreçlerini ve hesaplarını gizle/, /sunucuda değiştirilmiş .*olduğu gibi tutuyor ve onlara bu sürümün biçimini, sitelerden gizlenen klasörlerin güncel listesiyle birlikte vermedi: \{domain\}/,
            /programı sitenin sayfasından CelikPanel’e yeniden yazdırın ya da bu sürümün bir programının taşıdığı iki satırı/],
    ]) {
        for (const key of ['pnow.site_view.title_owner', 'pnow.site_view.body_owner']) assert.doesNotMatch(words[key], claim, key);
        assert.match(words['pnow.site_view.body_owner'], said);
        assert.match(words['pnow.site_view.body_owner'], next);
    }
    assert.notEqual(trStep['pnow.site_view.title_owner'], enStep['pnow.site_view.title_owner']);
});
