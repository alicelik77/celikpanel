// Redirects (Site) and Protected folders (Security), 13 Dec 2026 (owner: a
// page shows one job; a form opens when its button is pressed). The shipped
// screens are mounted against a server that answers like the site-feature
// handlers: the list or its empty line comes first with one button; the form
// opens on the press, has Cancel, and closes empty after a successful add; a
// reader who may only look sees no button. The title and the describing
// sentence are said once (the Site card already says them for Redirects). The
// web server's program is named for the server's administrator only, and a
// redirect's kind is said in words with its number.
//
// Yönlendirmeler ve Korumalı klasörler: önce liste ve tek düğme; form basınca
// açılır, Vazgeç'i vardır, başarılı eklemeden sonra boş kapanır; nginx yalnız
// yöneticiye adıyla söylenir.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';

const stub = dataModule(`
  import React from '${reactURL}';
  export const ArrowRight = () => null, KeyRound = () => null, Lock = () => null, Plus = () => null, Trash2 = () => null;
  export const AlertTriangle = () => null, XCircle = () => null;
  // A refusal's sentence exists for every code here, as in the catalogue.
  const i18n = { t: (key, vars) => (vars ? key + JSON.stringify(vars) : key.startsWith('err.') ? 'said ' + key : key), locale: 'en' };
  export const useI18n = () => i18n;
  export const useNavigate = () => () => true;
  export const useAuth = () => ({ role: 'customer' });
  export const showToast = (...args) => { (globalThis.toasts ??= []).push(args); };
`);
const shared = sharedLayer(stub);
const { DomainSiteRedirects, DomainSiteProtect } = await import(shared.compile('components/DomainSiteFeatures.tsx'));

let tree;
let sent = [];
const originalFetch = globalThis.fetch;
const json = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
const settle = async () => { await act(async () => { for (let i = 0; i < 4; i++) await new Promise((resolve) => setTimeout(resolve, 5)); }); };

// The server: one list for both screens; a POST answers `post` (a body or a Response).
function serve(state, post = () => ({ success: true })) {
  sent = [];
  globalThis.toasts = [];
  globalThis.fetch = async (input, init = {}) => {
    const method = init.method || 'GET';
    const path = String(input).split('?')[0];
    if (method !== 'GET') {
      sent.push({ method, path, body: typeof init.body === 'string' ? JSON.parse(init.body) : undefined });
      const answer = post();
      return answer instanceof Response ? answer : json(answer);
    }
    return json({ protect_available: true, redirects_available: true, https_enforced: true, ...state });
  };
}
async function mount(element) {
  globalThis.document ??= { addEventListener() {}, removeEventListener() {} };
  await act(async () => { tree = Renderer.create(element); });
  await settle();
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
}
const words = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(words).join(' ') : words(node.children));
const text = () => words(tree.toJSON()).replace(/\s+/g, ' ');
const host = (node) => typeof node.type === 'string';
const marked = (data) => tree.root.findAll((node) => host(node) && node.props[data] !== undefined);
const addButton = () => tree.root.findAll((node) => node.type === 'button' && node.props['data-feature-add'] !== undefined)[0];
const cancelButton = () => tree.root.findAll((node) => node.type === 'button' && node.props['data-feature-cancel'] !== undefined)[0];
const input = (placeholder) => tree.root.findAll((node) => node.type === 'input' && node.props.placeholder === placeholder)[0];
const type = async (field, value) => { await act(async () => { field.props.onChange({ target: { value } }); }); };
const press = async (node) => { assert.ok(node, 'no such button'); assert.ok(!node.props.disabled, 'the button is off'); await act(async () => { node.props.onClick({ preventDefault() {} }); }); await settle(); };
const submit = (key) => tree.root.findAll((node) => node.type === 'button' && words(node.children).includes(key))[0];

const redirect = { id: 1, match: 'exact', source: '/old', target: '/new', code: 301, keep_query: false };

test('redirects: the list and one button; the form opens on the press, Cancel closes it empty, an added redirect closes it empty', async () => {
  serve({ dirs: [], redirects: [redirect] });
  await mount(React.createElement(DomainSiteRedirects, { domainId: 1, domainName: 'example.com' }));
  try {
    // Said once: the Site card carries the title and the sentence.
    assert.ok(!text().includes('siteFeatures.redirect.title'), 'the title is said a second time');
    // The kind in words with its number, not the bare code.
    assert.ok(text().includes('siteFeatures.redirect.code.301 · siteFeatures.redirect.badge.exact'), 'the kind is not said in words');
    assert.ok(!/(^|\s)301 ·/.test(text()), 'the bare code is shown');
    assert.equal(marked('data-feature-form').length, 0, 'the form is open before the button is pressed');
    assert.ok(words(addButton().children).includes('siteFeatures.redirect.addTitle'));
    await press(addButton());
    assert.equal(marked('data-feature-form').length, 1);
    assert.equal(addButton(), undefined, 'the button stays beside its open form');
    // A customer reads what happens in plain words; nginx is the administrator's word.
    assert.ok(text().includes('siteFeatures.applyNote') && !text().includes('nginxNote'));
    await type(input('/old-page'), '/blog');
    await type(input('https://example.org/new'), '/news');
    await press(cancelButton());
    assert.equal(marked('data-feature-form').length, 0, 'Cancel left the form open');
    assert.deepEqual(sent, [], 'Cancel sent something');
    await press(addButton());
    assert.equal(input('/old-page').props.value, '', 'Cancel kept what was typed');
    await type(input('/old-page'), '/blog');
    await type(input('https://example.org/new'), '/news');
    await press(submit('siteFeatures.redirect.add'));
    assert.deepEqual(sent, [{ method: 'POST', path: '/api/v1/domains/1/redirects', body: { match: 'exact', source: '/blog', target: '/news', code: 301, keep_query: false } }]);
    assert.equal(marked('data-feature-form').length, 0, 'the form stays open after the redirect was added');
    await press(addButton());
    assert.equal(input('/old-page').props.value, '', 'the added redirect stays in the form');
  } finally { await unmount(); }
});

test('redirects: a refusal is said beside the open form and keeps it; a reader who may only look sees no button; the administrator reads nginx', async () => {
  serve({ dirs: [], redirects: [] }, () => json({ error: 'duplicate', code: 'SITE_FEATURE_DUPLICATE' }, 409));
  await mount(React.createElement(DomainSiteRedirects, { domainId: 1, domainName: 'example.com', isAdmin: true }));
  try {
    assert.ok(text().includes('siteFeatures.redirect.empty'));
    await press(addButton());
    assert.ok(text().includes('siteFeatures.protect.nginxNote') && !text().includes('siteFeatures.applyNote'));
    await type(input('/old-page'), '/blog');
    await type(input('https://example.org/new'), '/news');
    await press(submit('siteFeatures.redirect.add'));
    assert.equal(marked('data-feature-form').length, 1, 'a refusal closed the form');
    assert.equal(input('/old-page').props.value, '/blog', 'a refusal lost what was typed');
    assert.ok(tree.root.findAll((node) => node.type === 'p' && node.props.role === 'alert' && words(node.children).includes('err.SITE_FEATURE_DUPLICATE')).length === 1);
  } finally { await unmount(); }
  serve({ dirs: [], redirects: [redirect] });
  await mount(React.createElement(DomainSiteRedirects, { domainId: 1, domainName: 'example.com', readOnly: true }));
  try {
    assert.equal(addButton(), undefined, 'a reader who may only look got the button');
    assert.equal(marked('data-feature-form').length, 0);
    assert.ok(text().includes('/old'));
  } finally { await unmount(); }
});

test('protected folders: title once with a plain sentence; the form opens on the press, has Cancel and closes empty after the folder is protected', async () => {
  serve({ dirs: [], redirects: [] });
  await mount(React.createElement(DomainSiteProtect, { domainId: 1, domainName: 'example.com' }));
  try {
    assert.equal(tree.root.findAll((node) => node.type === 'h3' && words(node.children).includes('siteFeatures.protect.title')).length, 1);
    assert.ok(text().includes('siteFeatures.protect.descPlain') && !text().includes('siteFeatures.protect.desc '), 'a customer reads the sentence that names nginx');
    assert.ok(text().includes('siteFeatures.protect.empty'));
    assert.equal(marked('data-feature-form').length, 0);
    await press(addButton());
    assert.ok(text().includes('siteFeatures.applyNote'));
    // The sign-in title's example is a word of the interface language, not English.
    assert.ok(input('siteFeatures.protect.realmExample'), 'the example of the sign-in title is not translated');
    await type(input('/private'), '/members');
    await press(cancelButton());
    assert.equal(marked('data-feature-form').length, 0);
    await press(addButton());
    assert.equal(input('/private').props.value, '');
    await type(input('/private'), '/members');
    const fields = tree.root.findAll((node) => node.type === 'input' && node.props.placeholder === undefined && node.props.type !== 'checkbox');
    await type(fields[0], 'reader');
    const secret = tree.root.findAll((node) => node.type === 'input' && (node.props.type === 'password' || node.props.type === 'text') && node.props.autoComplete === 'new-password')[0] ?? fields[1];
    await type(secret, 'A-long-enough-pass-2026');
    await press(submit('siteFeatures.protect.add'));
    assert.equal(sent.length, 1);
    assert.equal(sent[0].path, '/api/v1/domains/1/protected-dirs');
    assert.equal(sent[0].body.path, '/members');
    assert.equal(marked('data-feature-form').length, 0, 'the form stays open after the folder was protected');
    await press(addButton());
    assert.equal(input('/private').props.value, '');
  } finally { await unmount(); }
});

test('protected folders: a kept password file is said to a customer without the web server\'s folder; the administrator reads the server\'s own sentence', async () => {
  for (const isAdmin of [false, true]) {
    serve({ dirs: [{ id: 3, path: '/members', realm: '', users: [{ username: 'reader' }] }], redirects: [] },
      () => json({ error: 'kept', code: 'SITE_AUTH_FILE_KEPT' }, 409));
    await mount(React.createElement(DomainSiteProtect, { domainId: 1, domainName: 'example.com', isAdmin }));
    try {
      assert.ok(text().includes(isAdmin ? 'siteFeatures.protect.desc' : 'siteFeatures.protect.descPlain'));
      const card = tree.root.findAll((node) => node.type === 'li' && words(node.children).includes('/members'))[0];
      const [name, secret] = card.findAll((node) => node.type === 'input');
      await type(name, 'second');
      await type(secret, 'A-long-enough-pass-2026');
      await press(submit('siteFeatures.protect.saveUser'));
      const said = tree.root.findAll((node) => node.type === 'p' && node.props.role === 'alert').map((node) => words(node.children)).join(' ');
      assert.ok(said.includes(isAdmin ? 'err.SITE_AUTH_FILE_KEPT' : 'siteFeatures.authFileKept'), `the refusal said: ${said}`);
    } finally { await unmount(); }
  }
});
