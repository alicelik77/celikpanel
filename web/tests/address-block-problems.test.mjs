// 10 Dec 2026: the address block step's Problems now line (cmd/panel/side_doors.go
// addressBlockProblems): one known kind, worded by its reason in both languages, with
// who acts and how it resumes; no sentence asks anyone to restart a program.
// 11 Dec 2026 (fix round): one body per reason code the Agent sends, each with its own actor
// and action (waits by itself; a verified failure the administrator looks at; not CelikPanel's
// present form; the owner's file); no English detail inside a sentence; the words of the part
// "addressBlock"; the two new sandbox gaps.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enAddressBlockScreens as en } from '../src/i18n/screens/addressBlock/en.ts';
import { trAddressBlockScreens as tr } from '../src/i18n/screens/addressBlock/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const waits = ['busy', 'in_move', 'move_running', 'update_running', 'update_unknown', 'off_waits'];
const verified = ['write_failed', 'read_failed', 'unexpected_form', 'folder_unreadable', 'journal_unreadable', 'off_failed'];
const form = ['older', 'no_header'];
const reasons = ['owner_changed', 'reload', 'reload_off', ...waits, ...verified, ...form];

test('the address block line is a known kind, worded by each reason code the panel sends', () => {
    const screen = read('../src/components/ProblemsNow.tsx');
    assert.match(screen, /\| 'site_address_block';/);
    assert.match(screen, /'site_address_block',\n\];/);
    for (const reason of reasons) {
        assert.ok(screen.includes(`'${reason}'`), `the screen does not know ${reason}`);
    }
    const transport = read('../../internal/transport/side_doors.go');
    for (const reason of [...waits, ...verified, ...form].filter((r) => !r.startsWith('off_'))) {
        assert.ok(transport.includes(`= "${reason}"`), `the Agent has no code ${reason}`);
    }
    for (const [lang, words] of [['en', en], ['tr', tr]]) {
        for (const key of ['title', 'title_off', 'action', ...reasons.map((r) => `body_${r}`)]) {
            assert.ok(words[`pnow.site_address_block.${key}`], `${lang}: pnow.site_address_block.${key} is missing`);
        }
    }
});

test('each code says who acts and how it resumes, with no English detail and no restart of a program', () => {
    for (const reason of waits) {
        assert.match(en[`pnow.site_address_block.body_${reason}`], /[Nn]obody needs to act/);
        assert.match(tr[`pnow.site_address_block.body_${reason}`], /[Kk]imsenin bir şey yapması gerekmez/);
    }
    for (const reason of verified) {
        assert.match(en[`pnow.site_address_block.body_${reason}`], /The administrator reads why in the Agent’s journal \(sudo journalctl -u celikpanel-agent\)/);
        assert.match(tr[`pnow.site_address_block.body_${reason}`], /Yönetici nedenini ajanın günlüğünde okur \(sudo journalctl -u celikpanel-agent\)/);
    }
    for (const reason of [...waits, ...verified, 'reload', 'reload_off']) {
        // A unit a move's record holds is changed at the first check after the move settles.
        assert.match(en[`pnow.site_address_block.body_${reason}`], /(next check|first check after that), within about an hour/);
        assert.match(tr[`pnow.site_address_block.body_${reason}`], /(bir sonraki|ondan sonraki ilk) denetiminde, en geç yaklaşık bir saat içinde/);
    }
    for (const reason of ['owner_changed', 'no_header']) {
        assert.match(en[`pnow.site_address_block.body_${reason}`], /The server owner adds this line to the \[Service\] part of each file.*\{other\} Then they run sudo systemctl daemon-reload, which restarts nothing\. This line leaves by itself at the next check/);
        assert.match(tr[`pnow.site_address_block.body_${reason}`], /Sunucu sahibi bu satırı her dosyanın \[Service\] bölümüne.*\{other\} Sonra sudo systemctl daemon-reload komutunu çalıştırır; bu hiçbir şeyi yeniden başlatmaz/);
    }
    // The owner's own line goes into a drop-in of the unit: the words say where.
    assert.match(en['pnow.site_address_block.body_owner_changed'], /\.conf file of their own in the folder of the same name ending in \.d/);
    // A file with no header is not said to be changed by the owner.
    assert.doesNotMatch(en['pnow.site_address_block.body_no_header'], /owner changed/);
    assert.match(en['pnow.site_address_block.body_older'], /Apply the new sandbox.*Store → Catalog management.*Components → Node\.js/);
    // The move's refusal sentence (its action: move the site after the update) is not reused.
    for (const [lang, words] of [['en', en], ['tr', tr]]) {
        for (const reason of reasons) {
            const body = words[`pnow.site_address_block.body_${reason}`];
            assert.doesNotMatch(body, /\{detail\}|nothing was moved|Move the site/, `${lang} ${reason}`);
            assert.doesNotMatch(body, /restart (it|them|the program)|systemctl restart|yeniden başlatın/i, `${lang} ${reason}`);
            assert.doesNotMatch(body, /panel’s next start|panelin bir sonraki başlangıcında/, `${lang} ${reason}: the hourly check is the next look`);
        }
    }
    // No English fragment inside a Turkish sentence.
    for (const [key, text] of Object.entries(tr)) {
        assert.doesNotMatch(text, /\b(the|could not|was|and|unit file)\b/, key);
    }
});

test('the new sandbox gaps name the address and say who acts, in both languages', () => {
    assert.match(en['svcapps.sandbox.gapMore.resolver_in_block'], /^The address is \{address\}\./);
    assert.match(tr['svcapps.sandbox.gapMore.resolver_in_block'], /^Adres: \{address\}\./);
    assert.match(en['svcapps.sandbox.gapMore.resolver_in_block'], /Where the site reach rules are in force/);
    assert.match(en['svcapps.sandbox.gapMore.resolver_in_block'], /writes the block by itself at its next check/);
    assert.match(en['svcapps.sandbox.gap.container'], /CelikPanel cannot confirm them/);
    assert.match(tr['svcapps.sandbox.gap.container'], /CelikPanel bunu doğrulayamaz/);
    const caps = read('../../internal/sitesandbox/caps.go');
    for (const gap of ['resolver_in_block', 'container']) {
        assert.ok(caps.includes(`= "${gap}"`), `caps.go has no gap ${gap}`);
    }
    const mail = read('../src/lib/mailBlock.ts');
    assert.match(mail, /say\(moreKey, \{ address \}\)/);
});
