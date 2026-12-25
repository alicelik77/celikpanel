// Batch 42 (2026-12-22): the product screens of the public website's new home
// page (`site/`), from the v0.1.0-beta.5 interface: a domain's Overview, the
// application catalogue, a domain's mailboxes, a running copy of mail from
// another server, a site's backups and Security.
//
//   sitehome     each page once, written as PNG into BROWSER_INSPECT_SITE
//                (default: <out>/site) as home-<page>-<locale>-<theme>.png.
//                `whole` is the window as a person sees it; the others are one
//                part of the page (its own card or list) at its drawn size, so
//                that the site never has to shrink a whole window until its
//                words cannot be read. The phone run takes the same parts from
//                the interface's own phone layout.
//
// site/tools/shots.py makes the site's WebP files from these. `mailback`, the
// page that brings deleted mail back, was added on 25 December 2026 from the
// interface after v0.1.0-beta.10; the harness looks at a copy, opens a folder
// and ticks messages as a person does.
//
// Every name, address and number is SAMPLE data (names under celikpanel.net,
// which this harness never resolves or opens; 192.0.2.0/24). The applications
// are the ones of internal/appcatalog at that release. Nothing is contacted but
// the mock on 127.0.0.1, and no component of the interface is changed. Version
// numbers (the panel's, PHP's, the applications') are hidden in the open page
// before a picture is taken, so that the site's pictures do not age with them.
// Kırk ikinci grup: sitenin yeni ana sayfasının ekranları; hepsi örnek veri.
import { mkdir } from 'node:fs/promises';
import { join, resolve } from 'node:path';
import { batch20State } from './mock-batch20.mjs';

const MB = 1048576;
const GB = 1024 * MB;
const at = (daysAgo, hour = 2, minute = 30) => new Date(Date.UTC(2026, 11, 22 - daysAgo, hour, minute)).toISOString();
const seconds = (iso) => iso.replace('.000Z', 'Z');
const domain = (id, name, extra = {}) => ({
    id, domain_name: name, status: 'active', project_type: 'php', php_version: '8.5', ssl_enabled: true,
    created_at: at(60 - id * 3), disk_usage: 0, bandwidth: 0, ...extra,
});
const DOMAINS = [
    domain(1, 'magaza.celikpanel.net', { disk_usage: 1843 * MB, bandwidth: 412 * MB }),
    domain(2, 'odeme.celikpanel.net', { disk_usage: 5120 * MB, bandwidth: 2390 * MB }),
    domain(3, 'ajans.celikpanel.net', { project_type: 'node', php_version: '', disk_usage: 612 * MB, bandwidth: 845 * MB }),
    domain(4, 'belge.celikpanel.net', { project_type: 'static', php_version: '', disk_usage: 94 * MB, bandwidth: 120 * MB }),
    domain(5, 'studyo.celikpanel.net', { php_version: '8.4', disk_usage: 2310 * MB, bandwidth: 530 * MB }),
    domain(6, 'blog.celikpanel.net', { disk_usage: 760 * MB, bandwidth: 96 * MB }),
];
const NS = ['ns1.celikpanel.net', 'ns2.celikpanel.net'];
const CONNECTION = { domain: 'magaza.celikpanel.net', server_ip: '192.0.2.10', nameservers: NS, live_nameservers: NS, live_ips: ['192.0.2.10'], status: 'delegated', ssl_ready: true, glue_needed: false, nameservers_usable: true, propagation_pending: false, checked_at: at(0), dns_management_mode: 'local' };
const NAMES = ['magaza.celikpanel.net', 'www.magaza.celikpanel.net'];
const CERTIFICATE = {
    domain_id: 1, domain_name: NAMES[0], has_certificate: true, managed_names: NAMES,
    settings: { force_https: true, hsts_enabled: false, hsts_max_age: 300 },
    certificate: {
        id: 4, type: 'letsencrypt', provider_id: 'letsencrypt', issuer: 'R11', subject: NAMES[0], issued_at: at(12), expires_at: at(-78),
        days_until_expiry: 78, auto_renew: true, renewal_status: 'ok', status: 'active', dns_names: NAMES,
        activated: true, usable: true, trust_status: 'trusted', activation_pending: false, dependents_pending: false,
    },
};
const HEALTH = { contact: 'administrator', checks: [
    { id: 'certificate', state: 'ok', code: 'valid', days: 78, at: at(0) },
    { id: 'mail', state: 'ok', code: 'complete', at: at(0) },
    { id: 'backup', state: 'ok', code: 'recent', at: at(1) },
    { id: 'disk', state: 'ok', code: 'no_limit', used_bytes: 1843 * MB, at: at(0) },
] };
const VERSION = { version: 'v0.1.0-beta.5', commit: '366bf79', agent_commit: '366bf79', agent_matches: true, hostname: 'server1', ipv4: '192.0.2.10' };
const OS_SUMMARY = { state: 'ready', checked_at: at(0), package_family: 'apt', pending: { state: 'known', total: 0, security: 0, lists_at: at(0) }, automatic: { state: 'on', tool: 'unattended-upgrades' } };

// The catalogue of internal/appcatalog at v0.1.0-beta.5 (its offerable entries).
const app = (id, name, version, license, homepage, php, en, tr, extra = {}) => ({
    id, kind: 'php-site', offering_id: `app:${id}`, name, version, license, homepage, description: en, source: '', pinned: version !== 'latest',
    checked: '', php, extensions: [], databases: ['mariadb'], disk_mb: 100, risk: '', tr: { description: tr, checked: '', risk: '' }, offered: true,
    available: true, requirements: { state: 'ok', php_ok: true, database_ok: true, disk_ok: true, missing: [], php_line: '8.5' }, ...extra,
});
const APPS = [
    app('wordpress', 'WordPress', 'latest', 'GPL-2.0-or-later', 'https://wordpress.org', '7.4+', 'Blogs, company sites and shops (WooCommerce).', 'Bloglar, şirket siteleri ve mağazalar (WooCommerce).'),
    app('prestashop', 'PrestaShop', '9.2.1', 'OSL-3.0 (core), AFL-3.0 (modules)', 'https://prestashop.com', '8.1 – 8.5', 'An online shop: catalogue, cart, orders and payments.', 'Çevrim içi mağaza: ürün kataloğu, sepet, siparişler ve ödemeler.'),
    app('nextcloud', 'Nextcloud', '35.0.4', 'AGPL-3.0-or-later', 'https://nextcloud.com', '8.3 – 8.5', 'Files, calendars and contacts in your own cloud.', 'Dosyalarınız, takvimleriniz ve kişileriniz kendi bulutunuzda.'),
    app('drupal', 'Drupal', '11.5.0', 'GPL-2.0-or-later', 'https://www.drupal.org', '8.3+', 'A content management system for structured sites.', 'Düzenli yapıda içerik barındıran siteler için içerik yönetim sistemi.'),
    app('joomla', 'Joomla', '5.4.12', 'GPL-2.0-or-later', 'https://www.joomla.org', '8.1+', 'A content management system for sites and portals.', 'Siteler ve portallar için içerik yönetim sistemi.'),
    app('mediawiki', 'MediaWiki', '1.43.14', 'GPL-2.0-or-later', 'https://www.mediawiki.org', '8.1+', 'The wiki software behind Wikipedia (long-term support release).', "Wikipedia'nın da kullandığı viki yazılımı (uzun süreli destek sürümü)."),
];

const protocol = (port, security) => ({ host: 'mail.magaza.celikpanel.net', port, security });
const SETUP = { mail_host: 'mail.magaza.celikpanel.net', imap: protocol(993, 'SSL/TLS'), pop3: protocol(995, 'SSL/TLS'), smtp: protocol(587, 'STARTTLS'), username_is_full_email: true, webmail_available: true, webmail_url: 'https://webmail.celikpanel.net/' };
const box = (id, local, name = 'magaza.celikpanel.net', gigabytes = 1) => ({ id, address: `${local}@${name}`, quota_mb: gigabytes * 1024 });
const BOXES = [box(5, 'bilgi', undefined, 5), box(6, 'siparis', undefined, 5), box(7, 'muhasebe', undefined, 2), box(8, 'destek', undefined, 2)];
const used = [1290, 2214, 486, 122];
const QUOTA = { plugin_enabled: true, usages: BOXES.map((item, index) => ({ email: item.address, used_kb: used[index] * 1024, limit_kb: item.quota_mb * 1024, available: true })) };
const FORWARDINGS = { forwardings: [{
    id: 1, source: 'siparis@magaza.celikpanel.net', destination: 'depo@ajans.celikpanel.net,muhasebe@magaza.celikpanel.net',
    destinations: ['depo@ajans.celikpanel.net', 'muhasebe@magaza.celikpanel.net'], keep_in_mailbox: true, source_is_mailbox: true, version: '1',
}] };
const OUTGOING = { enforced: false, state: 'off', domain_limit: 0, domain_used_hour: 0, subscription_limit: 0, subscription_used_hour: 0, domain_refused_7d: 0, subscription_refused_7d: 0, ceiling: 0, default: 0, may_exceed_ceiling: true, mailboxes: [] };

const run = (id, local, state, extra) => ({
    id: `r${id}`, batch_id: 'b1', account_id: id, address: `${local}@studyo.celikpanel.net`, old_host: 'eski-posta.celikpanel.net', state, class: '', code: '', cert_names: [],
    folders_done: 0, folders_total: 0, messages_copied: 0, messages_total: 0, created_at: '2026-12-22 08:00:00', started_at: '2026-12-22 08:00:05', finished_at: '', ...extra,
});
const COPY = { runs: [
    run(11, 'bilgi', 'done', { folders_done: 9, folders_total: 9, messages_copied: 4812, messages_total: 4812, finished_at: '2026-12-22 08:21:40' }),
    run(12, 'teklif', 'copying', { folders_done: 4, folders_total: 7, messages_copied: 2140, messages_total: 3655, bytes_read: 486 * MB }),
    run(13, 'ayse', 'copying', { folders_done: 2, folders_total: 6, messages_copied: 918, messages_total: 6204, bytes_read: 231 * MB }),
    run(14, 'muhasebe', 'waiting', {}),
] };
const COPY_BOXES = [box(11, 'bilgi', 'studyo.celikpanel.net', 5), box(12, 'teklif', 'studyo.celikpanel.net', 5), box(13, 'ayse', 'studyo.celikpanel.net', 5), box(14, 'muhasebe', 'studyo.celikpanel.net', 2)];

// What a night's copy holds and the mailbox no longer does: by folder, newest first.
const BACK_BOX = 'bilgi@magaza.celikpanel.net';
const BACK_COPY = { at: seconds(at(2, 23)), messages: 4812 };
const backMessages = (tr) => [
    ['Selin Aksoy <selin@ajans.celikpanel.net>', tr ? 'Ocak kampanyası görselleri' : 'Pictures for the January campaign', at(2, 13, 5)],
    ['Mert Yalın <mert@studyo.celikpanel.net>', tr ? 'Teklifiniz hakkında iki soru' : 'Two questions about your offer', at(3, 8, 42)],
    ['Deniz Koru <deniz@belge.celikpanel.net>', tr ? 'İmzalanan sözleşme ektedir' : 'The signed contract is attached', at(4, 11, 18)],
    ['Kargo <kargo@odeme.celikpanel.net>', tr ? 'Gönderiniz teslim edildi' : 'Your parcel was delivered', at(5, 7, 30)],
    ['Ece Tunalı <ece@blog.celikpanel.net>', tr ? 'Toplantı notları' : 'Notes from the meeting', at(6, 14, 55)],
].map(([from, subject, date], row) => ({ row, at: seconds(date), from, subject, bytes: 48000 }));
const backJob = (tr) => ({ known: true, state: 'ready', done: 4812, total: 4812, current: '', parts: [{
    address: BACK_BOX, copy_at: BACK_COPY.at, missing: 17, unlisted: 0, chosen: 0, restored: 0, skipped: 0, needed_bytes: 0, room_bytes: 0,
    folders: [{ name: '', missing: 5 }, { name: tr ? 'Teklifler' : 'Offers', missing: 8 }, { name: tr ? 'Sözleşmeler' : 'Contracts', missing: 4 }],
}] });
const NIGHTS = {
    nights: 14, paused: null, night_running: false, next_night_at: seconds(at(-1)), may_start: true, press_again_at: '',
    mailboxes: BOXES.map((item, index) => ({ id: item.id, address: item.address, copies: 14, newest_at: seconds(at(0)), oldest_at: seconds(at(13)), bytes: used[index] * MB, messages: 4812, left_out: 0, state: 'done' })),
};

const backup = (daysAgo, type, origin, size, hour = 3) => ({
    name: `${type}-${at(daysAgo, hour).slice(0, 10).replaceAll('-', '')}-0${hour}0000.tar.gz`, size, type, origin, legacy: false, restorable: true, created_at: at(daysAgo, hour, 0), format: 3, areas: [], left_out: [],
});
const BACKUPS = { backups: [
    backup(0, 'full', 'scheduled', 1424 * MB), backup(1, 'full', 'scheduled', 1421 * MB), backup(1, 'files', 'manual', 1402 * MB, 9),
    backup(2, 'full', 'scheduled', 1419 * MB), backup(3, 'full', 'scheduled', 1417 * MB),
] };
const SCHEDULE = { enabled: true, frequency: 'daily', backup_type: 'full', retention: 7, last_run: at(0, 3, 0), last_attempt: at(0, 3, 0), last_status: 'success', last_error: null, version: 'v1' };

const pass = (code) => ({ status: 'pass', code });
const AUDIT = {
    contract_version: 1, generated_at: seconds(at(0)),
    agent: {
        contract_version: 1, capability: 'security_audit_v1', build_version: 'v0.1.0-beta.5', build_commit: `366bf79${'0'.repeat(33)}`, generated_at: seconds(at(0)),
        firewall: { engine: pass('firewall_engine_available'), default_drop: pass('firewall_policy_drop'), persistence: { status: 'unknown', code: 'firewall_persistence_unverified' }, tcp_allowlist: [22, 25, 53, 80, 443, 465, 587, 993, 995, 1923, 1925], udp_allowlist: [53] },
        listeners: { check: pass('listeners_match_allowlist'), findings: [] },
        ssh: { check: { status: 'unknown', code: 'ssh_policy_live_unverified' }, password_authentication: 'no', keyboard_interactive_authentication: 'no', permit_root_login: 'prohibit-password', pubkey_authentication: 'yes', hostbased_authentication: 'no', gssapi_authentication: 'no' },
        reboot: { check: pass('reboot_not_required'), required: false },
        signed_update: { check: { status: 'unknown', code: 'platform_unsupported' }, enrolled: false },
    },
    tls: { certificate: pass('panel_tls_certificate_valid'), self_signed: { status: 'unknown', code: 'panel_tls_chain_unverified' }, expiry: pass('panel_tls_valid'), key_match: pass('panel_tls_key_match'), is_self_signed: false, expires_at: seconds(at(-78)) },
};
const FIREWALL = { enabled: true, engine_available: true, tcp_ports: [22, 25, 53, 80, 443, 465, 587, 993, 995, 1923, 1925], udp_ports: [53], ssh_ports: [22], persistence_state: 'ready', snapshot_version: 1 };
const OS_UPDATES = {
    state: 'read', package_family: 'apt', automatic: { state: 'on', tool: 'unattended-upgrades' }, last_run: at(0, 6, 12), last_run_source: 'log',
    pending: { state: 'known', total: 0, security: 0, security_names: [], lists_at: at(0, 5) }, vendors: [], outside: [], needrestart_auto_restart: false,
};
const ok = (body) => ({ method: 'GET', status: 200, body });

// Runs in the page: takes the version elements out of the layout and returns
// the version texts that are still drawn.
function hideVersions(versions) {
    const hide = (node) => { if (node) node.style.display = 'none'; };
    document.querySelectorAll('[data-build-stamp]').forEach((node) => hide(node.parentElement));
    document.querySelectorAll('[data-catalog-app] .font-semibold > span').forEach(hide);
    // The fact "PHP version 8.5" under the domain's name, with the divider after it.
    for (const node of document.querySelectorAll('main span > span:last-child')) {
        if (node.children.length || !/^\d+\.\d+$/.test(node.textContent)) continue;
        hide(node.parentElement);
        if (node.parentElement.nextElementSibling?.getAttribute('aria-hidden')) hide(node.parentElement.nextElementSibling);
    }
    const drawn = document.body.innerText;
    return [...versions, 'v0.1.0', '366bf79', '8.5'].filter((text) => new RegExp(`(^|\\s)${text.replaceAll('.', '\\.')}(\\s|$)`, 'm').test(drawn));
}

export default function batch42(scenarios, { base, locale, theme, out, viewport, ctl, reset, drainLog, newPage, closePage, shot, waitFor, pause, quiet }) {
    const site = resolve(process.env.BROWSER_INSPECT_SITE || join(out, 'site'));
    const phone = viewport.width <= 600;
    const open = async (path, width, height) => {
        const page = await newPage();
        // A phone's cuts are taken from a tall window: the page scrolls inside
        // the interface, and a cut must not end where the window does.
        await page.setViewport(phone ? { ...viewport, height, deviceScaleFactor: 2 } : { width, height, deviceScaleFactor: 2 });
        await page.goto(`${base}${path}`, { waitUntil: 'domcontentloaded' });
        await page.waitForSelector('main', { timeout: 20000 });
        await quiet(page); await pause(1500);
        const left = await page.evaluate(hideVersions, APPS.map((entry) => entry.version).filter((version) => version !== 'latest'));
        if (left.length) throw new Error(`sitehome: ${path} still shows ${left.join(', ')}`);
        return page;
    };
    const save = async (page, name, options = {}) => {
        await shot(page, `y42-${name}`, { requests: await drainLog() });
        await mkdir(site, { recursive: true });
        await page.screenshot({ path: join(site, `home-${name}-${locale}-${theme}.png`), ...options });
    };
    // The drawn rectangle of the parts `find` returns, in page coordinates.
    const rectangle = (page, find, margin = 0) => page.evaluate(`(() => {
        const nodes = [].concat((${find.toString()})()).filter(Boolean).map((node) => node.getBoundingClientRect());
        if (!nodes.length) return null;
        const left = Math.min(...nodes.map((r) => r.left)), top = Math.min(...nodes.map((r) => r.top));
        const right = Math.max(...nodes.map((r) => r.right)), bottom = Math.max(...nodes.map((r) => r.bottom));
        return { x: Math.round(left - ${margin}), y: Math.round(top - ${margin}), width: Math.round(right - left + 2 * ${margin}), height: Math.round(bottom - top + 2 * ${margin}) };
    })()`);
    // Looks at the night's copy, opens the inbox, ticks three messages and one folder.
    const lookBack = async (page) => {
        const press = async (selector) => {
            await page.waitForSelector(selector, { timeout: 20000 });
            await page.evaluate((one) => document.querySelector(one).click(), selector);
        };
        const tab = locale === 'tr' ? 'Posta yedekleri' : 'Mail backups';
        await page.evaluate((label) => [...document.querySelectorAll('main button')].find((node) => node.textContent.trim() === label).click(), tab);
        await press('[data-mail-back-open]');
        await press('[data-mail-back-look]');
        await press('[data-mail-back-folder=""] button');
        for (const row of [0, 1, 2]) await press(`[data-mail-back-message="${row}"] input`);
        await press(`[data-mail-back-folder="${locale === 'tr' ? 'Sözleşmeler' : 'Contracts'}"] input`);
        await page.evaluate(() => document.activeElement?.blur());
        await quiet(page); await pause(500);
    };
    // [name, address, window width and height, the parts to cut out, how much of
    // the page round them stays on a desktop, how much of a phone's cut is kept
    // (0: all), what is done on the page first]
    const parts = [
        ['overview', '/domains/magaza.celikpanel.net', 1280, 800, null, 0, 0],
        ['apps', '/domains/blog.celikpanel.net?section=apps', 1100, 1500, () => {
            const catalogue = document.querySelector('[data-app-catalog]');
            if (window.innerWidth > 600) return catalogue;
            return [...catalogue.querySelectorAll('button')].filter((node) => node.className.includes('bg-')).slice(0, 2).map((node) => node.parentElement.closest('[class*=border]'));
        }, 16, 0],
        ['mail', '/domains/magaza.celikpanel.net?section=mail', 1400, 1500, () => {
            const cell = document.querySelector('[data-mail-aliases], [data-mail-forwarded]');
            const table = cell.closest('table');
            return window.innerWidth > 600 ? table.parentElement : [...table.tBodies[0].rows].slice(1, 2);
        }, 10, 0],
        ['copy', '/domains/studyo.celikpanel.net?section=mail', 1100, 1500, () => document.querySelector('[data-mail-copy-runs]'), 10, 0],
        ['backups', '/domains/magaza.celikpanel.net?section=backups', 1130, 1900, () => {
            // The schedule's own card, and on a desktop the first three backups under it.
            const card = [...document.querySelectorAll('main section')].filter((node) => node.querySelector('select') && node.querySelector('input[type=number]') && node.querySelector('input[type=checkbox]')).pop();
            if (window.innerWidth <= 600) return card;
            const names = [...document.querySelectorAll('main *')].filter((node) => !node.children.length && /^(full|files)-2026/.test(node.textContent || ''));
            return [card, ...names.slice(0, 3).map((node) => node.closest('[class*=border]'))];
        }, 8, 0],
        ['security', '/security', 1030, 1500, () => [document.querySelector('[data-security-section="firewall"]').firstElementChild, window.innerWidth > 600 && document.querySelector('[data-security-section="updates"]')], 16, 0],
        ['mailback', '/domains/magaza.celikpanel.net?section=mail', 1100, 1500, () => {
            const part = document.querySelector('[data-mail-back-part]');
            const page = document.querySelector('[data-mail-back]');
            return window.innerWidth > 600 ? [page.querySelector('h2'), part, document.querySelector('[data-mail-back-put]')] : part;
        }, 16, 0, lookBack],
    ];
    scenarios.sitehome = async () => {
        await reset();
        await ctl({ clearAll: true, b19: null, b12: null, b16: null, managedScan: null, componentOperation: null, infrastructureZones: [] });
        const override = {
            '/api/v1/notifications': ok({ items: [] }), '/api/v1/security/os-updates/summary': ok(OS_SUMMARY),
            '/api/v1/panel/version': ok(VERSION), '/api/v1/domains/1/usage': ok({ disk_usage: 1843 * MB, bandwidth: 412 * MB, traffic_state: 'measured' }),
            '/api/v1/domains/1/health': ok(HEALTH), '/api/v1/domains/6/apps': ok({ apps: APPS, installed: [], site: { occupied: false, php_version: '8.5', administrator: true } }),
            '/api/v1/wordpress/6': ok({ project_type: 'php', auto_minor_core: true, operations: [], status: { detected: false, plugins: [], themes: [], updates_checked: true } }),
            '/api/v1/domains/1/mail/accounts': ok({ accounts: BOXES }), '/api/v1/domains/1/mail/forwardings': ok(FORWARDINGS), '/api/v1/domains/1/mail/quota': ok(QUOTA),
            '/api/v1/domains/1/mail/setup': ok(SETUP), '/api/v1/domains/1/mail/outgoing': ok(OUTGOING), '/api/v1/domains/1/mail/copy': ok({ runs: [] }),
            '/api/v1/domains/1/mail/backups': ok(NIGHTS),
            '/api/v1/domains/1/mail/restore': { status: 200, body: { copies: [BACK_COPY], places: [], running: '', accepted: true, job: 'b1' } },
            '/api/v1/domains/1/mail/restore/status': ok(backJob(locale === 'tr')), '/api/v1/domains/1/mail/restore/messages': ok({ messages: backMessages(locale === 'tr') }),
            '/api/v1/domains/5/mail/accounts': ok({ accounts: COPY_BOXES }), '/api/v1/domains/5/mail/forwardings': ok({ forwardings: [] }),
            '/api/v1/domains/5/mail/quota': ok({ plugin_enabled: true, usages: [] }), '/api/v1/domains/5/mail/setup': ok(SETUP), '/api/v1/domains/5/mail/outgoing': ok(OUTGOING), '/api/v1/domains/5/mail/copy': ok(COPY),
            '/api/v1/domains/1/backups': ok(BACKUPS), '/api/v1/domains/1/backups/schedule': ok(SCHEDULE),
            '/api/v1/domains/1/backups/contents': ok({ site_bytes: 1402 * MB, areas: [], left_out: [], left_out_more: 0, backup_free_bytes: 48 * GB, complete: true, program: null }),
            '/api/v1/domains/1/backups/remote': ok({ destinations: [], policies: [], operations: [], can_add_destination: true, add_refused_by: '' }),
            '/api/v1/firewall': ok(FIREWALL), '/api/v1/security/os-updates': ok(OS_UPDATES), '/api/v1/security/audit': ok(AUDIT), '/api/v1/security/emergencies': ok({ emergencies: [] }),
            '/api/v1/maintenance/restarts': ok({ state: 'read', needs: { source: 'needrestart', services_known: true, reboot_known: true, reboot_required: false, services: [] } }),
        };
        await ctl({
            b20: batch20State('frankfurt', { extra: ['clamav'] }), domains: DOMAINS, dashboard: { databases: 5, mail_accounts: 14, expiring_certs: [] },
            capabilities: { dns_server: 'powerdns', dns_identity_ready: true, dns_management_mode: 'local', dns_management_ready: true, web_server: 'nginx', php_versions: ['8.5', '8.4'], mail_server: true, database_servers: ['mariadb', 'postgresql'], db_tools: [] },
            domainDatabases: { databases: [{ id: 2, name: 'magaza_wp', engine: 'MariaDB', users: [{ username: 'magaza_wp' }] }], available_types: ['mysql', 'postgresql'] },
            override, connection: CONNECTION, ssl: CERTIFICATE,
        });
        await drainLog();
        for (const [name, path, width, height, find, margin, phoneHeight, first] of parts) {
            const page = await open(path, width, phone ? (find ? 2600 : 612) : height);
            if (first) await first(page);
            if (process.env.SITEHOME_WHOLE || !find) await save(page, name);
            else {
                const clip = await rectangle(page, find, phone ? 0 : margin);
                if (!clip) throw new Error(`sitehome: ${name} has nothing to cut out`);
                if (phone && phoneHeight) clip.height = Math.min(clip.height, phoneHeight);
                await save(page, name, { clip, captureBeyondViewport: true });
            }
            await closePage(page);
        }
        await reset(); await ctl({ clearAll: true, b20: null, domains: [], connection: null, ssl: null });
    };
}
