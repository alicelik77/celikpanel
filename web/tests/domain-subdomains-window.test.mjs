import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { confirmActionURL, dataModule, reactURL, replaceLazyImport, sharedLayer } from './fixtures/shared-layer.mjs';
import { subdomainsOf, subdomainsRefusal, subdomainsWindow } from '../src/lib/domainSubdomains.ts';
import { enDomainSubdomainsScreens } from '../src/i18n/screens/domainSubdomains/en.ts';
import { trDomainSubdomainsScreens } from '../src/i18n/screens/domainSubdomains/tr.ts';

// 24 Dec 2026: a domain that has subdomains is not deleted. The reason stands
// in place of the delete question, with the way to the subdomains.

const words = (catalogue) => (key, vars = {}) => (catalogue[key] ?? key).replace(/\{(\w+)\}/g, (_, name) => String(vars[name] ?? `{${name}}`));
const en = words(enDomainSubdomainsScreens);
const tr = words(trDomainSubdomainsScreens);
const row = (id, domain_name, parent_id, more = {}) => ({ id, domain_name, status: 'active', parent_id, ...more });
const parent = row(1, 'example.test');

test('one subdomain is named, with what happens to it and what to do first', () => {
  const list = [parent, row(2, 'demo.example.test', 1), row(3, 'other.test')];
  assert.deepEqual(subdomainsOf(list, 1).map((item) => item.id), [2]);
  assert.deepEqual(subdomainsOf(list, 3), []);
  const window = subdomainsWindow(tr, parent, subdomainsOf(list, 1));
  assert.equal(window.title, 'example.test şimdi silinemez');
  assert.equal(window.message, 'demo.example.test adresi bu alan adının DNS’inde duruyor; example.test silinirse o da açılmaz. Önce demo.example.test alan adını silin.');
  assert.equal(window.confirmLabel, 'Listede göster');
});

test('several are named and counted; a long list says the first ones and how many more', () => {
  const of = (n) => Array.from({ length: n }, (_, i) => row(10 + i, `s${i + 1}.example.test`, 1));
  assert.match(subdomainsWindow(en, parent, of(2)).message, /has 2 subdomains: s1\.example\.test, s2\.example\.test\. .*Delete them first\.$/);
  const many = subdomainsWindow(en, parent, of(9)).message;
  assert.match(many, /has 9 subdomains: s1\.example\.test, .*s5\.example\.test and 4 more\./);
  assert.ok(!many.includes('s6.example.test'));
});

test('DNS is not named as the reason where the subdomain does not depend on it', () => {
  const keeps = { ...parent, subdomains_keep_dns: true };
  assert.ok(!subdomainsWindow(en, keeps, [row(2, 'demo.example.test', 1)]).message.includes('DNS'));
  // A deletion already begun took the domain out of DNS before.
  assert.ok(!subdomainsWindow(en, { ...parent, status: 'pending' }, [row(2, 'demo.example.test', 1)]).message.includes('DNS'));
});

test('the server’s refusal says the same words; another account’s subdomain is counted, not named', () => {
  const dns = subdomainsRefusal(en, 'example.test', { code: 'DOMAIN_HAS_SUBDOMAINS', reason: 'dns', details: ['demo.example.test'], vars: { count: '1' } });
  assert.deepEqual(dns, { named: true, text: subdomainsWindow(en, parent, [row(2, 'demo.example.test', 1)]).message });
  const hidden = subdomainsRefusal(en, 'example.test', { code: 'DOMAIN_HAS_SUBDOMAINS', reason: 'hidden', vars: { count: '2' } });
  assert.equal(hidden.named, false);
  assert.match(hidden.text, /subdomains of another account \(2\)/);
  // One seen, one not: the seen one is named, the other counted.
  const mixed = subdomainsRefusal(en, 'example.test', { code: 'DOMAIN_HAS_SUBDOMAINS', reason: 'dns_many', details: ['demo.example.test'], vars: { count: '2' } });
  assert.match(mixed.text, /has 2 subdomains: demo\.example\.test and 1 more\./);
  assert.equal(subdomainsRefusal(en, 'example.test', { code: 'SOMETHING_ELSE' }), null);
});

test('the window asks for no name, and its button is the way to the subdomain', async () => {
  const stub = dataModule(`
    import React from '${reactURL}';
    export const AlertTriangle = () => null;
    export const HelpCircle = () => null;
    export const CheckCircle2 = () => null;
    export const Clock = () => null;
    export const Loader2 = () => null;
    export const XCircle = () => null;
    export const useI18n = () => ({ t: (key) => key, locale: 'en' });
    export const useNavigate = () => () => {};
    export const captureToasts = () => () => {};
    export const showToast = () => {};
  `);
  const shared = sharedLayer(stub);
  let hostURL = replaceLazyImport(shared.compile('components/ConfirmHost.tsx'), './OperationProgress', shared.compile('components/OperationProgress.tsx'));
  hostURL = replaceLazyImport(hostURL, './kit/save/ConfirmDetails', shared.resolve('/ConfirmDetails'));
  const { ConfirmHost } = await import(hostURL);
  const { confirmAction } = await import(confirmActionURL);
  globalThis.window = { setInterval, clearInterval, setTimeout, clearTimeout };
  globalThis.document = { activeElement: null, getElementById: () => null, addEventListener() {}, removeEventListener() {} };
  const settled = async () => { for (let i = 0; i < 5; i++) await new Promise((resolve) => setTimeout(resolve, 0)); };
  let tree;
  await act(async () => { tree = Renderer.create(React.createElement(ConfirmHost)); });
  let answer;
  await act(async () => { answer = confirmAction(subdomainsWindow(en, parent, [row(2, 'demo.example.test', 1)])); await settled(); });
  const shown = JSON.stringify(tree.toJSON());
  assert.ok(shown.includes('example.test cannot be deleted now') && shown.includes('Delete demo.example.test first.'));
  assert.equal(tree.root.findAll((node) => node.type === 'input').length, 0, 'the window asks for something to be typed');
  const go = tree.root.findAll((node) => node.type === 'button' && node.props.id === 'confirm-action-confirm')[0];
  assert.equal(go.props.disabled, false);
  await act(async () => { go.props.onClick({}); await settled(); });
  assert.equal(await answer, true);
  await act(async () => tree.unmount());
});

test('the page answers with this window before any delete question, one or many', () => {
  const page = readFileSync(new URL('../src/components/Domains.tsx', import.meta.url), 'utf8');
  const one = page.slice(page.indexOf('const handleDelete ='), page.indexOf('const handleBulkDelete ='));
  assert.ok(one.indexOf('refuseForSubdomains(') > 0 && one.indexOf('refuseForSubdomains(') < one.indexOf('readDomainDatabasesForDeletion'));
  const many = page.slice(page.indexOf('const handleBulkDelete ='));
  assert.ok(many.indexOf('refuseForSubdomains(') > 0 && many.indexOf('refuseForSubdomains(') < many.indexOf('confirmAction({'));
  assert.match(many, /Number\(Boolean\(b\.parent_id\)\) - Number\(Boolean\(a\.parent_id\)\)/, 'a subdomain is not deleted before its domain');
});
