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
const waits = ['busy', 'in_move', 'move_running', 'update_running', 'update_unknown', 'off_waits', 'not_read_now'];
const verified = ['write_failed', 'read_failed', 'unexpected_form', 'folder_unreadable', 'journal_unreadable', 'off_failed'];
const form = ['older', 'no_header'];
// Fix round 2: a unit that still carries the line where the block is off (the server owner acts),
// an earlier form that carries it there, and a code from a newer Agent (never a verified failure).
const roundTwo = ['still_carries', 'older_off', 'unknown', 'unknown_run'];
const reasons = ['owner_changed', 'reload', 'reload_off', ...waits, ...verified, ...form, ...roundTwo];

test('the address block line is a known kind, worded by each reason code the panel sends', () => {
    const screen = read('../src/components/ProblemsNow.tsx');
    // R4b (16 Dec 2026): the site view's kind follows it.
    assert.match(screen, /\| 'site_address_block'\n/);
    assert.match(screen, /'site_address_block',\n/);
    for (const reason of reasons) {
        assert.ok(screen.includes(`'${reason}'`), `the screen does not know ${reason}`);
    }
    const transport = read('../../internal/transport/side_doors.go');
    for (const reason of [...waits, ...verified, ...form, 'still_carries'].filter((r) => !r.startsWith('off_'))) {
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
    for (const reason of [...waits, ...verified, 'reload', 'reload_off', 'unknown', 'unknown_run']) {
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

test('fix round 2: the two notes are notes, name what they name, and say that nothing is closed', () => {
    const caps = read('../../internal/sitesandbox/caps.go');
    for (const note of ['resolver_in_block', 'container']) {
        assert.ok(caps.includes(`Note = "${note}"`), `caps.go has no note ${note}`);
        assert.ok(!caps.includes(`Gap = "${note}"`), `caps.go still makes ${note} a gap`);
        for (const [lang, words] of [['en', en], ['tr', tr]]) {
            assert.ok(words[`svcapps.sandbox.note.${note}`], `${lang}: the note ${note} has no words`);
            assert.equal(words[`svcapps.sandbox.gap.${note}`], undefined, `${lang}: ${note} is still worded as a gap`);
        }
    }
    assert.match(en['svcapps.sandbox.note.resolver_in_block'], /^This server asks names at \{address\}, which lies inside/);
    assert.match(tr['svcapps.sandbox.note.resolver_in_block'], /^Bu sunucu adları \{address\} adresinde soruyor/);
    assert.match(en['svcapps.sandbox.note.resolver_in_block'], /Where the site reach rules are in force/);
    assert.match(en['svcapps.sandbox.note.resolver_in_block'], /writes the block by itself at its next check/);
    assert.match(en['svcapps.sandbox.note.container'], /\(\{name\}\).*CelikPanel cannot confirm them/);
    assert.match(tr['svcapps.sandbox.note.container'], /\(\{name\}\).*CelikPanel bunu doğrulayamaz/);
    for (const note of ['resolver_in_block', 'container']) {
        assert.match(en[`svcapps.sandbox.note.${note}`], /[Nn]othing is closed by this/);
        assert.match(tr[`svcapps.sandbox.note.${note}`], /bu durum hiçbir işlemi kapatmaz/i);
        // A note is not something to accept and never refuses an operation.
        assert.doesNotMatch(en[`svcapps.sandbox.note.${note}`], /accept|refused|cannot be deployed|Catalog management/);
    }
    // The owner's units that still carry the line where the block is off are worded for the server owner.
    assert.match(en['pnow.site_address_block.body_still_carries'], /The server owner takes the IPAddressDeny= line.*sudo systemctl daemon-reload, which restarts nothing; or they point the server’s name lookups at a local resolver/);
    // A code from a newer Agent is never worded as a verified failure.
    for (const reason of ['unknown', 'unknown_run']) {
        assert.doesNotMatch(en[`pnow.site_address_block.body_${reason}`], /The administrator reads why/);
    }
    // Shown beside the gaps on the three screens that word them, at either level.
    const mail = read('../src/lib/mailBlock.ts');
    assert.match(mail, /export function sandboxNoteText\(/);
    for (const screen of ['AdminServiceApps', 'NodeSandboxCard', 'RuntimeAppRisk']) {
        assert.match(read(`../src/components/${screen}.tsx`), /sandboxNoteText\(note, t, [a-z]+\.resolver_in_block, [a-z]+\.container\)/, screen);
    }
    // The page asks the panel for an unknown code's words by its own reason, never a verified failure's.
    const screen = read('../src/components/ProblemsNow.tsx');
    assert.match(screen, /\(problem\.subject \? 'unknown' : 'unknown_run'\)/);
});
