import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import { enScreens, trScreens } from './locale-catalogue.mjs';

// First-day corrections (16 December 2026), item 2: after a one-server setup with mail, the ready screen said the
// server was ready while webmail answered "no address yet". The ready screen now names that step, with the existing
// way to the webmail settings, only when webmail is installed and the server says it has no address. Test values only.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const dataURL = (text) => `data:text/javascript;base64,${Buffer.from(text).toString('base64')}`;
const compile = (path) => ts.transpileModule(read(path), { compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;
const webmail = await import(dataURL(compile('../src/lib/webmailAddress.ts')));
const wizard = read('../src/components/ServerSetup.tsx');

test('only a plain "no address" from the server makes it a thing left', () => {
  // The screen reads the address through lib/remote with this decoder: a known answer with no address is the task.
  assert.equal(webmail.decodeWebmailAddress({ address: null, expected: ['192.0.2.10'], suggestion: 'mail.example.test', last_operation: null, status: { present: false } }).address, null);
  assert.notEqual(webmail.decodeWebmailAddress({ address: { host: 'mail.example.test', url: 'https://mail.example.test/', enabled_at: '' }, expected: [], last_operation: null, status: { present: true } }).address, null);
  // Unreadable answers are refused by the decoder, so the read is not known and claims nothing.
  for (const raw of [null, {}, [], 'x', { address: { host: 'x' }, expected: [] }]) {
    assert.throws(() => webmail.decodeWebmailAddress(raw), undefined, JSON.stringify(raw));
  }
});

test('the ready screen asks the server only when this setup installed webmail, and links to the existing settings', () => {
  assert.match(wizard, /const readyWebmailInstalled = completed && \(setupEffectiveComponents\(snapshot\.draft, catalog\)\.has\('roundcube'\) \|\| !!execution\?\.steps\.some\(item => item\.kind === 'mail_profile' && item\.target === 'webmail' && item\.status === 'succeeded'\)\);/);
  assert.match(wizard, /const readyWebmailAddress = useRemote\(readyWebmailInstalled \? WEBMAIL_ADDRESS_URL : null, decodeWebmailAddress, \{ init: \{ cache: 'no-store' \} \}\);/);
  assert.match(wizard, /const readyWebmailNoAddress = readyWebmailInstalled && readyWebmailAddress\.remote\.state === 'known' && readyWebmailAddress\.remote\.value\.address === null;/);
  // 20 Dec 2026: while the panel gives webmail its address by itself and that needs nobody, the line says so;
  // the owner's part, no usable name or his removal keep the sentence that asks him to give one.
  assert.match(wizard, /const readyWebmailComing = !!readyWebmailAuto && \(readyWebmailAuto\.state === 'pending' \|\| readyWebmailAuto\.state === 'working' \|\| \(readyWebmailAuto\.state === 'waiting' && readyWebmailAuto\.who !== 'owner'\)\);/);
  assert.match(wizard, /if \(readyWebmailNoAddress\) readyTasks\.push\(\{ id: 'webmail-address', text: readyWebmailComing \? t\('waddr\.ready\.working', \{ host: readyWebmailAuto\?\.host \? ` \(\$\{readyWebmailAuto\.host\}\)` : '' \}\) : t\('setup\.v7\.task\.webmailAddress'\), to: '\/components\/roundcube', label: readyWebmailComing \? 'waddr\.ready\.open' : 'mail\.webmail\.setAddress' \}\);/);
  // While it comes by itself the button opens the settings (it does not ask him to set one) and the screen reads again.
  assert.match(wizard, /const timer = setTimeout\(\(\) => void readyWebmailAddress\.retry\(\), 30_000\);/);
  // It is counted with the others in the headline (readyCount reads readyTasks).
  assert.match(wizard, /const readyCount = readyTasks\.length \+/);
});

test('the sentence says what is missing, who acts and where, in both languages', () => {
  assert.equal(enScreens['setup.v7.task.webmailAddress'], 'Webmail is installed but has no address of its own yet, so mailboxes cannot open it in a browser. Give it one in the webmail settings, which suggest a name; mail apps work meanwhile.');
  assert.equal(trScreens['setup.v7.task.webmailAddress'], 'Web postası kurulu ama henüz kendi adresi yok, bu yüzden posta kutuları onu tarayıcıda açamıyor. Web postası ayarlarında ona bir adres verin, ayarlar bir ad önerir; posta uygulamaları bu arada çalışır.');
  assert.ok(enScreens['mail.webmail.setAddress'] && trScreens['mail.webmail.setAddress']);
});
