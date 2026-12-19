// 19 December 2026 (owner: "ekleme formuna yönlendirme seçeneğini koy"): Add
// domain's third choice, Forwarding, between Website and DNS only. Its two
// fields are the hosting page's own; the button stays closed with a sentence
// while the target is empty or not an http:// or https:// address; the
// domain is created forwarding in ONE request; a refusal is a sentence in the
// form, in the reader's language. Mounted with the harness of
// add-domain-certificate-runtime.test.mjs.

import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, requestIdentityURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { screenParts, screenPartExport } from './locale-catalogue.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';

// HARNESS COPIED FROM add-domain-certificate-runtime.test.mjs. Original note:
// "Enable SSL" on Add domain used to do nothing: the site was recorded as
// having SSL while no certificate was ever requested. Now the dialog, once the
// site exists, sends ONE request to the route the SSL/TLS page uses and says
// what came of it (D-024): issued, failed with its reason and next step,
// waiting on the owner, or not known. The site stays created in every case,
// and nothing is requested twice - not by waiting, not by a lost answer.
//
// Mounted with the real shared layer (lib/remote.ts, lib/apiError.ts,
// lib/lostAnswer.ts, components/ui.tsx apart from the dialogue shell), the real
// lib/siteCertificateRequest.ts and the real catalogue in both languages.

const catalogue = { en: { ...enShell }, tr: { ...trShell } };
for (const part of screenParts) {
  for (const locale of ['en', 'tr']) {
    const module = await import(`../src/i18n/screens/${part}/${locale}.ts`);
    Object.assign(catalogue[locale], module[screenPartExport(part, locale)]);
  }
}

const source = (path) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8');
const icons = new Set(['AlertTriangle', 'XCircle']);
for (const file of ['components/AddDomainModal.tsx', 'components/ui.tsx']) {
  for (const match of source(file).matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
    for (const item of match[1].split(',')) {
      const icon = item.replace(/\btype\b/, '').trim().split(/\s+as\s+/)[0];
      if (icon && icon !== 'LucideIcon') icons.add(icon);
    }
  }
}

const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => globalThis.currentTest.i18n;
  export const useNavigate = () => (path) => { globalThis.currentTest.navigated.push(path); };
  export const useLocation = () => ({ pathname: '/domains', search: '', hash: '' });
  export const Link = ({ to, children, ...props }) => React.createElement('a', { ...props, href: to }, children);
  export const showToast = (...args) => globalThis.currentTest.toasts.push(args);
  export const useAuth = () => ({ role: globalThis.currentTest.role });
`);
const shared = sharedLayer(stub, { '/lib/requestIdentity': requestIdentityURL });
// The dialogue shell listens on `document`; this stand-in keeps its contract:
// a form with the body and the action row, busy and dismiss exposed.
const ui = dataModule(`
  import React from '${reactURL}';
  export * from '${shared.uiURL}';
  export const Dialog = (props) => React.createElement('form', { 'data-busy': props.busy ? 'yes' : 'no', 'data-dialog': props.id, onSubmit: props.onSubmit },
    React.createElement('h2', null, props.title), React.createElement('p', { 'data-description': 'yes' }, props.description), props.children, React.createElement('footer', null, props.actions));
`);
// alpha.134: the failure is the shared guidance block the Security section shows.
const noticeURL = shared.compile('components/CertificateIssueNotice.tsx', { '/ui': ui });
const { AddDomainModal } = await import(shared.compile('components/AddDomainModal.tsx', { '/ui': ui, '/CertificateIssueNotice': noticeURL }));

const CAPABILITIES = {
  web_server: 'nginx', php_versions: [], dns_server: '', dns_identity_ready: false,
  dns_management_mode: 'external', dns_management_ready: true, mail_server: false, database_servers: [], db_tools: [],
};
const originalFetch = globalThis.fetch;
let tree;
let calls;
let succeeded;

function serve({ create, certificate, locale = 'en', role = 'customer', capabilities = CAPABILITIES }) {
  calls = [];
  succeeded = [];
  const t = (key, vars = {}) => {
    const text = key in catalogue[locale] ? catalogue[locale][key] : key;
    return text.replace(/\{(\w+)\}/g, (_, name) => String(vars[name] ?? `{${name}}`));
  };
  globalThis.currentTest = { toasts: [], navigated: [], role, i18n: { t, locale, screensReady: true, screensFailed: false } };
  globalThis.window = { location: { origin: 'http://panel.test', hostname: 'panel.test' } };
  globalThis.location = globalThis.window.location;
  globalThis.fetch = (url, options = {}) => {
    const method = options.method || 'GET';
    calls.push({ method, url, options });
    if (method === 'GET') return Promise.resolve(Response.json(capabilities));
    if (method === 'POST' && url === '/api/v1/domains/create') return Promise.resolve().then(() => create(options));
    if (method === 'POST' && /^\/api\/v1\/domains\/\d+\/ssl\/letsencrypt$/.test(url)) return Promise.resolve().then(() => certificate(options));
    return Promise.resolve(Response.json({ error: 'no such route in this test' }, { status: 404 }));
  };
}
const settled = () => new Promise((resolve) => setImmediate(resolve));
const flush = async () => { for (let i = 0; i < 6; i += 1) await settled(); };
async function mount() {
  await act(async () => {
    tree = Renderer.create(React.createElement(AddDomainModal, { onClose() {}, onSuccess: (outcome) => succeeded.push(outcome ?? null) }));
    await flush();
  });
}
async function cleanup() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.currentTest;
  delete globalThis.window;
  delete globalThis.location;
}
const text = () => JSON.stringify(tree.toJSON());
const t = (key, locale = 'en') => catalogue[locale][key];
const labelOf = (node) => node.findAll(() => true).flatMap((child) => child.children ?? []).filter((part) => typeof part === 'string').join(' ');
const buttonNamed = (label) => tree.root.findAll((node) => node.type === 'button' && labelOf(node).includes(label));
const posts = (pattern) => calls.filter((call) => call.method === 'POST' && pattern.test(call.url));
async function fillAndSubmit({ ssl }) {
  await act(async () => {
    tree.root.find((node) => node.type === 'input' && node.props.placeholder === 'example.com').props.onChange({ target: { value: 'example.com' } });
    if (ssl) tree.root.find((node) => node.props.id === 'ssl').props.onChange({ target: { checked: true } });
    await flush();
  });
  await act(async () => {
    tree.root.find((node) => node.type === 'form').props.onSubmit({ preventDefault() {} });
    await flush();
  });
}

const created = () => Response.json({ DomainID: 7, SiteID: 3, Domain: 'example.com', ProjectType: 'forwarding' });
const radios = () => tree.root.findAll((node) => node.type === 'input' && node.props.name === 'purpose');
const submit = () => tree.root.find((node) => node.type === 'button' && node.props.type === 'submit');
const targetInput = () => tree.root.findAll((node) => node.type === 'input' && node.props.placeholder === 'https://example.com');
const kindSelect = () => tree.root.findAll((node) => node.type === 'select');
async function change(fn) { await act(async () => { fn(); await flush(); }); }
async function typeDomain() {
  await change(() => tree.root.find((node) => node.type === 'input' && node.props.placeholder === 'example.com').props.onChange({ target: { value: 'example.com' } }));
}
async function choose(index) { await change(() => radios()[index].props.onChange()); }
async function submitForm() {
  await act(async () => {
    tree.root.find((node) => node.type === 'form').props.onSubmit({ preventDefault() {} });
    await flush();
  });
}

test('Forwarding is the second of three choices, in both languages, with one plain sentence', async () => {
  for (const locale of ['en', 'tr']) {
    serve({ create: created, locale });
    try {
      await mount();
      assert.equal(radios().length, 3);
      const shown = text();
      const order = ['domains.add.purpose.website', 'domains.add.purpose.forwarding', 'domains.add.purpose.dnsonly'].map((key) => shown.indexOf(`"${t(key, locale)}"`));
      assert.ok(order.every((at) => at >= 0) && order[0] < order[1] && order[1] < order[2], `${locale}: ${order}`);
      assert.ok(shown.includes(t('domains.add.purpose.forwarding.desc', locale)), locale);
      assert.equal(targetInput().length, 0, 'no fields before Forwarding is chosen');
    } finally {
      await cleanup();
    }
  }
});

test('the button stays closed with a sentence until the target is an http(s) address; one request creates it', async () => {
  serve({ create: created });
  try {
    await mount();
    await typeDomain();
    await choose(1);
    assert.equal(targetInput().length, 1, 'the target field');
    assert.equal(kindSelect().length, 1, 'the kind');
    assert.equal(kindSelect()[0].props.value, 301, '301 preselected');
    assert.match(targetInput()[0].props.className, /field-xl/);
    for (const key of ['hosting.forwardTo', 'hosting.forwardCode', 'hosting.code301', 'hosting.code302']) assert.ok(text().includes(t(key)), key);
    assert.ok(text().includes(t('domains.add.ssl')), 'the certificate question stays');
    assert.equal(submit().props.disabled, true);
    assert.ok(text().includes(t('hosting.needsTarget')));
    await change(() => targetInput()[0].props.onChange({ target: { value: 'target.example' } }));
    assert.equal(submit().props.disabled, true);
    assert.ok(text().includes(t('err.FORWARD_TARGET_INVALID')));
    await submitForm();
    assert.equal(posts(/\/domains\/create$/).length, 0, 'nothing is sent while the target is not an address');
    await change(() => targetInput()[0].props.onChange({ target: { value: ' https://target.example/shop ' } }));
    await change(() => kindSelect()[0].props.onChange({ target: { value: '302' } }));
    assert.equal(submit().props.disabled, false);
    assert.ok(!text().includes(t('err.FORWARD_TARGET_INVALID')) && !text().includes(t('hosting.needsTarget')));
    await submitForm();
    const create = posts(/\/domains\/create$/);
    assert.equal(create.length, 1, 'one request');
    assert.deepEqual(JSON.parse(create[0].options.body), {
      domain: 'example.com', project_type: 'forwarding', ssl_type: 'none', forward_to: 'https://target.example/shop', forward_code: 302,
    });
    assert.equal(succeeded.length, 1);
  } finally {
    await cleanup();
  }
});

test('a website and a DNS-only domain send no target', async () => {
  for (const [index, type] of [[0, 'static'], [2, 'dnsonly']]) {
    serve({ create: created, capabilities: { ...CAPABILITIES, dns_server: 'pdns', dns_identity_ready: true, dns_management_mode: 'local' } });
    try {
      await mount();
      await typeDomain();
      await choose(1);
      await change(() => targetInput()[0].props.onChange({ target: { value: 'https://target.example/' } }));
      await choose(index);
      assert.equal(targetInput().length, 0);
      await submitForm();
      const body = JSON.parse(posts(/\/domains\/create$/)[0].options.body);
      assert.equal(body.project_type, type);
      assert.ok(!('forward_to' in body) && !('forward_code' in body), type);
    } finally {
      await cleanup();
    }
  }
});

test('the server refusal of a target is a sentence in the form, in the reader language', async () => {
  for (const locale of ['en', 'tr']) {
    serve({ locale, create: () => Response.json({ error: 'The target address is not a whole web address', code: 'FORWARD_TARGET_INVALID', reason: 'address' }, { status: 400 }) });
    try {
      await mount();
      await typeDomain();
      await choose(1);
      await change(() => targetInput()[0].props.onChange({ target: { value: 'https://target.example/a b' } }));
      await submitForm();
      // The tree is read as JSON: the sentence's backslash is escaped there.
      assert.ok(text().includes(JSON.stringify(t('err.FORWARD_TARGET_INVALID.address', locale)).slice(1, -1)), locale);
      if (locale === 'tr') assert.ok(!text().includes('The target address is not'), 'no English line in Turkish');
      assert.equal(succeeded.length, 0);
      assert.equal(targetInput().length, 1, 'the form stays, with what was typed');
    } finally {
      await cleanup();
    }
  }
});

test('without a web server Forwarding is shown unavailable with its reason, like Website', async () => {
  serve({ create: created, capabilities: { ...CAPABILITIES, web_server: '', dns_server: 'pdns', dns_identity_ready: true, dns_management_mode: 'local' } });
  try {
    await mount();
    assert.equal(radios()[0].props.disabled, true);
    assert.equal(radios()[1].props.disabled, true);
    assert.equal(radios()[2].props.disabled, false);
    assert.equal(text().split(t('domains.add.needsWebServer')).length - 1, 2);
  } finally {
    await cleanup();
  }
});
