// R4b (16 Dec 2026): the site view step's Problems now line (cmd/panel/site_view_problems.go
// siteViewProblems): one known kind, site_view, worded by its group in both languages, each with
// who acts and how it resumes; a program restarted with the new protection that does not run is
// its own title; no line names a domain of its own (the units are the subject).
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSiteViewScreens as en } from '../src/i18n/screens/siteView/en.ts';
import { trSiteViewScreens as tr } from '../src/i18n/screens/siteView/tr.ts';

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
    for (const [lang, words] of [['en', en], ['tr', tr]]) {
        assert.deepEqual(Object.keys(words).sort(), Object.keys(en).sort(), `${lang}: the keys differ`);
        for (const key of ['title', 'title_start_failed', 'action', ...groups.map((g) => `body_${g}`)]) {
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
    for (const key of ['title', 'title_start_failed', 'body_start_failed', 'body_failed', 'body_owner', 'body_unknown']) {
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
    for (const [words, both, who, runs, again, hidden] of [
        [en, /could not be made mount points of their own, or binds stayed hidden below them: \{domain\}/, /Who acts: the administrator/, /Sites run as before/,
            /tries again at each check and at each start of a site’s program; this line goes by itself once it holds/, /for hidden binds at the latest when the server restarts/],
        [tr, /kendi bağlama noktası yapılamadı ya da altlarında bağlamalar gizli kaldı: \{domain\}/, /Kim işlem yapar: yönetici/, /Siteler eskisi gibi çalışır/,
            /her denetimde ve bir site programının her başlangıcında yeniden dener; tuttuğunda bu satır kendiliğinden kalkar/, /gizli bağlamalarda en geç sunucu yeniden başlayınca/],
    ]) {
        assert.ok(words['pnow.site_view.title_mount_table'], 'no title');
        const body = words['pnow.site_view.body_mount_table'];
        assert.match(body, both);
        assert.match(body, who);
        assert.match(body, runs);
        assert.match(body, again);
        assert.match(body, hidden);
        assert.match(body, /sudo journalctl -u celikpanel-agent/);
        assert.match(body, /findmnt -o TARGET,PROPAGATION/);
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
