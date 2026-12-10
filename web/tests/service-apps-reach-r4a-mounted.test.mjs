// R4a, 9 December 2026: an AI or automation app's install or update refused
// because CelikPanel could not give it its port on this server. Everyone who
// opened the domain read the Agent's English sentence beside the worded
// svcapps.reason.reach_entry. Now, as on the Programs tab since alpha.161, a
// failed operation whose reason has its own sentence is said in the reader's
// language, and the server's message beside it is the administrator's only,
// marked as the server's answer; since fix round 9 a reason without a
// sentence shows the message to the administrator only as well.
//
// The real DomainServiceApps is mounted (shared layer), as a customer and as
// the administrator, in both languages.
//
// Yapay zekâ uygulamasının reddedilen kurulumu: cümlesi olan nedende
// sunucunun İngilizce iletisini yalnız yönetici görür.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { en } from '../src/i18n/en.ts';
import { tr } from '../src/i18n/tr.ts';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const icons = new Set(['AlertTriangle', 'Check', 'Info', 'X', 'Save', 'RotateCcw', 'Copy']);
for (const match of read('../src/components/DomainServiceApps.tsx').matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
  for (const item of match[1].split(',')) if (item.trim()) icons.add(item.trim());
}
const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => globalThis.svcappsI18n;
  export const useNavigate = () => () => true;
  export const useAuth = () => ({ role: globalThis.svcappsRole });
  export const AdminInstallLink = (props) => globalThis.svcappsRole === 'admin' ? (props.admin ?? null) : (props.fallback ?? null);
  export const showToast = () => {};
  export const ServiceAppRisk = () => null;
  export const hasRuntimeLine = () => false;
  export const runtimeLine = () => null;
  export const decodeDomainServiceApps = (raw) => raw;
  export const newOperationID = () => 'op-test';
`);
const shared = sharedLayer(stub);
const { DomainServiceApps } = await import(shared.compile('components/DomainServiceApps.tsx'));

const words = { en: { ...en, ...enScreens }, tr: { ...tr, ...trScreens } };
const fill = (text, vars) => String(text).replace(/\{(\w+)\}/g, (all, name) => (vars && vars[name] !== undefined ? String(vars[name]) : all));
const i18nIn = (locale) => ({ locale, t: (key, vars) => (words[locale][key] === undefined ? key : fill(words[locale][key], vars)) });

// The Agent's sentence of a refused reach entry (cmd/agent/site_reach.go), as the operation stores it.
const AGENT_REACH = 'CelikPanel could not give this program its port on this server, so it was not started and nothing else was changed';
const view = (operation) => ({
  domain: 'example.com', permission_granted: true, suspended: false, has_site: true, certificate: true,
  availability_known: true, apps: [], install: null,
  operation: { id: 'op-1', install_id: 3, kind: 'install', state: 'failed', step: 'activate', ...operation },
});

let domainId = 700;
async function shownAs(role, locale, operation) {
  globalThis.svcappsRole = role;
  globalThis.svcappsI18n = i18nIn(locale);
  globalThis.fetch = async (input, init) => {
    if (init?.method && init.method !== 'GET') throw new Error('a change was sent: ' + init.method + ' ' + input);
    return Response.json(view(operation));
  };
  let tree;
  // A new domain each time: the shared reads are kept by address.
  await act(async () => { tree = Renderer.create(React.createElement(DomainServiceApps, { domainId: ++domainId, domainName: 'example.com' })); });
  await act(async () => { await new Promise((resolve) => setTimeout(resolve, 15)); });
  const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
  const text = walk(tree.toJSON());
  const said = tree.root.findAll((node) => typeof node.type === 'string' && node.props['data-svcapps-server-said'] !== undefined);
  await act(async () => tree.unmount());
  delete globalThis.fetch;
  return { text, said: said.length };
}

test('a refused reach entry is said in the reader’s language; the Agent’s English is the administrator’s only, as the server’s answer', async () => {
  for (const locale of ['en', 'tr']) {
    const op = { class: 'unknown', reason: 'reach_entry', message: AGENT_REACH };
    const customer = await shownAs('customer', locale, op);
    assert.ok(customer.text.includes(words[locale]['svcapps.reason.reach_entry']), `${locale}: the worded sentence: ${customer.text}`);
    assert.ok(!customer.text.includes(AGENT_REACH), `${locale}: a customer read the Agent’s English: ${customer.text}`);
    assert.equal(customer.said, 0, `${locale}: a customer was shown the server’s answer`);
    for (const role of ['reseller', 'customer']) {
      assert.ok(!(await shownAs(role, locale, op)).text.includes(AGENT_REACH), `${locale}: a ${role} read the Agent’s English`);
    }
    const admin = await shownAs('admin', locale, op);
    assert.ok(admin.text.includes(words[locale]['svcapps.reason.reach_entry']), `${locale}: the administrator’s worded sentence`);
    assert.ok(admin.text.includes(fill(words[locale]['svcapps.op.serverSaid'], { message: AGENT_REACH })), `${locale}: the administrator sees the server’s answer, marked so: ${admin.text}`);
    assert.equal(admin.said, 1);
  }
});

test('every reason with its own sentence keeps the server’s message from a person who is not the administrator', async () => {
  const worded = Object.keys(words.en).filter((key) => key.startsWith('svcapps.reason.')).map((key) => key.slice('svcapps.reason.'.length));
  assert.ok(worded.includes('reach_entry') && worded.includes('port_taken') && worded.length >= 25, worded.join(','));
  for (const reason of ['port_taken', 'exposed', 'sandbox_helper', 'build_mismatch']) {
    assert.ok(worded.includes(reason), reason);
    const op = { class: 'verified_failure', reason, message: 'the server’s own words for ' + reason };
    for (const locale of ['en', 'tr']) {
      const customer = await shownAs('customer', locale, op);
      assert.ok(customer.text.includes(words[locale]['svcapps.reason.' + reason]), `${reason} ${locale}: worded`);
      assert.ok(!customer.text.includes(op.message), `${reason} ${locale}: a customer read the server’s message`);
      assert.ok((await shownAs('admin', locale, op)).text.includes(op.message), `${reason} ${locale}: the administrator lost the server’s message`);
    }
  }
});

// R4a fix round 9 (the lab's H1, the sweep): a reason without its own sentence no longer shows the
// server's English to a person who is not the administrator; they read that the administrator
// sees why, in their language. The administrator still reads the server's answer, marked so.
test('a reason without its own sentence: the administrator reads the server’s answer, anyone else that the administrator sees why', async () => {
  for (const reason of ['systemctl', 'unit_write', 'not_installable']) {
    assert.equal(words.en['svcapps.reason.' + reason], undefined, `${reason} has a sentence now: move it to the test above`);
    const op = { class: 'unknown', reason, message: 'the server’s own words for ' + reason };
    for (const locale of ['en', 'tr']) {
      for (const role of ['customer', 'reseller']) {
        const shown = await shownAs(role, locale, op);
        assert.ok(!shown.text.includes(op.message) && shown.said === 0, `${reason} ${locale} ${role}: ${shown.text}`);
        assert.ok(shown.text.includes(words[locale]['svcapps.op.askAdmin']), `${reason} ${locale} ${role}: ${shown.text}`);
      }
      const admin = await shownAs('admin', locale, op);
      assert.ok(admin.text.includes(fill(words[locale]['svcapps.op.serverSaid'], { message: op.message })), `${reason} ${locale} admin: ${admin.text}`);
      assert.ok(!admin.text.includes(words[locale]['svcapps.op.askAdmin']), `${reason} ${locale}: the administrator is not sent to himself`);
    }
  }
});
