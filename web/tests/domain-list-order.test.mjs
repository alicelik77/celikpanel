import assert from 'node:assert/strict';
import test from 'node:test';
import { domainListView, domainOrder, firstSort } from '../src/lib/domainList.ts';

// 25 Dec 2026: the Domains list shows a subdomain under its domain, the
// server's own name first, and a search keeps the domain above a found one.

const site = (id, domain_name, parent_id = null) => ({ id, domain_name, parent_id });
const zone = (name, domainId = null) => ({ zone: name, domainId, records: 1, peerRecords: 0 });
const LIST = [
  site(1, 'zebra.test'), site(2, 'shop.kapsora.test', 3), site(3, 'kapsora.test'), site(4, 'own.test'),
  site(5, 'blog.kapsora.test', 3), site(6, 'apple.test'), site(7, 'demo.kapsora.test', 3),
];
const names = (view) => view.rows.map((row) => row.name);
const complete = (view, domains, zones = []) => assert.deepEqual(
  [...names(view)].sort(), [...domains.map((d) => d.domain_name), ...zones.filter((z) => z.domainId === null).map((z) => z.zone)].sort(),
);

test('the server’s own name first, then main domains in order, each followed by its subdomains', () => {
  const zones = [zone('own.test', 4)];
  const view = domainListView(LIST, zones, '');
  assert.deepEqual(names(view), ['own.test', 'apple.test', 'kapsora.test', 'blog.kapsora.test', 'demo.kapsora.test', 'shop.kapsora.test', 'zebra.test']);
  assert.deepEqual(view.rows.map((row) => row.more), [false, false, true, true, true, false, false]);
  assert.deepEqual(view.rows.map((row) => row.parent), [null, null, null, 'kapsora.test', 'kapsora.test', 'kapsora.test', null]);
  assert.equal(view.rows[3].suffix, '.kapsora.test');
  assert.equal(view.count, 7);
  complete(view, LIST, zones);
});

test('DNS-only zones of the server come first, and a name inside one stands under it', () => {
  const domains = [site(1, 'a.test'), site(2, 'www2.own.test'), site(3, 'notown.test')];
  const zones = [zone('own.test'), zone('c-own.test')];
  const view = domainListView(domains, zones, '');
  assert.deepEqual(names(view), ['c-own.test', 'own.test', 'www2.own.test', 'a.test', 'notown.test']);
  assert.equal(view.rows[2].parent, 'own.test');
  assert.deepEqual(view.found.map((d) => d.id), [2, 1, 3]);
  assert.equal(view.count, 5);
  const search = domainListView(domains, zones, 'www2');
  assert.deepEqual(search.rows.map((row) => [row.name, row.context]), [['own.test', true], ['www2.own.test', false]]);
  assert.equal(search.count, 1);
});

test('a subdomain whose domain is not in the list is a main row at its place', () => {
  const view = domainListView([site(1, 'zebra.test'), site(2, 'demo.hidden.test', 99), site(3, 'apple.test')], [], '');
  assert.deepEqual(names(view), ['apple.test', 'demo.hidden.test', 'zebra.test']);
  assert.deepEqual([view.rows[1].parent, view.rows[1].suffix, view.rows[1].context], [null, '', false]);
});

test('a found subdomain keeps its domain above it as context, which nothing counts or selects', () => {
  for (const query of ['demo', 'DEMO']) {
    const view = domainListView(LIST, [], query);
    assert.deepEqual(view.rows.map((row) => [row.name, row.context, row.more]), [['kapsora.test', true, true], ['demo.kapsora.test', false, false]]);
    assert.deepEqual(view.found.map((d) => d.id), [7]);
    assert.equal(view.count, 1);
  }
  // "Show in the list" of the refused delete.
  const all = domainListView(LIST, [], '.kapsora.test');
  assert.deepEqual(all.found.map((d) => d.id), [5, 7, 2]);
  assert.deepEqual(all.rows.filter((row) => row.context).map((row) => row.name), ['kapsora.test']);
});

test('a domain found by its name brings its subdomains, all of them found', () => {
  const view = domainListView(LIST, [], 'kapsora.test');
  assert.deepEqual(view.found.map((d) => d.id), [3, 5, 7, 2]);
  assert.ok(view.rows.every((row) => !row.context));
  assert.deepEqual(domainListView(LIST, [], 'nothing'), { rows: [], found: [], count: 0 });
});

test('no row is lost or doubled when the chain is deeper or broken', () => {
  const deep = [site(1, 'x.test'), site(2, 'b.x.test', 1), site(3, 'a.b.x.test', 2), site(4, 'c.x.test', 1)];
  const view = domainListView(deep, [], '');
  assert.deepEqual(names(view), ['x.test', 'b.x.test', 'a.b.x.test', 'c.x.test']);
  assert.deepEqual([view.rows[2].parent, view.rows[2].suffix], ['b.x.test', '.x.test']);
  assert.deepEqual(domainListView(deep, [], 'a.b').rows.map((row) => [row.name, row.context]), [['x.test', true], ['b.x.test', true], ['a.b.x.test', false]]);
  const broken = [site(1, 'one.test', 2), site(2, 'two.test', 1), site(3, 'self.test', 3), site(4, 'three.test', 1)];
  complete(domainListView(broken, [], ''), broken);
  assert.deepEqual(domainListView(broken, [], 'three').found.map((d) => d.id), [4]);
  // An own name that is itself recorded as a subdomain stays first.
  const own = [site(1, 'x.test'), site(2, 'srv.x.test', 1), site(3, 'app.srv.x.test', 2)];
  assert.deepEqual(names(domainListView(own, [zone('srv.x.test', 2)], '')), ['srv.x.test', 'app.srv.x.test', 'x.test']);
});

// 25 Dec 2026, second part: the headings order the list.
const SIZED = [
  { ...site(1, 'small.test'), disk: 1 }, { ...site(2, 'b.big.test', 3), disk: 5 }, { ...site(3, 'big.test'), disk: 900 },
  { ...site(4, 'a.big.test', 3), disk: 700 }, { ...site(5, 'hidden.test'), disk: null }, { ...site(6, 'own.test'), disk: 2 }, { ...site(7, 'also-small.test'), disk: 1 },
];
const byDisk = (descending) => domainOrder({ key: 'disk', descending }, (domain, key) => (key === 'disk' ? domain.disk : domain.domain_name), 'en');

test('another order keeps the own name first and every subdomain under its domain; an unknown value stands last either way', () => {
  const zones = [zone('own.test', 6)];
  assert.deepEqual(names(domainListView(SIZED, zones, '', byDisk(true))), ['own.test', 'big.test', 'a.big.test', 'b.big.test', 'also-small.test', 'small.test', 'hidden.test']);
  assert.deepEqual(names(domainListView(SIZED, zones, '', byDisk(false))), ['own.test', 'also-small.test', 'small.test', 'big.test', 'b.big.test', 'a.big.test', 'hidden.test']);
});

test('sizes and dates begin with the largest and the newest, words with A; words follow the language', () => {
  assert.deepEqual(['name', 'kind', 'disk', 'traffic', 'added'].map((key) => firstSort(key).descending), [false, false, true, true, true]);
  const words = [site(1, 'x.test'), site(2, 'y.test')];
  const kind = { 1: 'Şablon', 2: 'Statik' };
  const order = (descending) => names(domainListView(words, [], '', domainOrder({ key: 'kind', descending }, (d) => kind[d.id], 'tr')));
  assert.deepEqual([order(false), order(true)], [['y.test', 'x.test'], ['x.test', 'y.test']]);
});
