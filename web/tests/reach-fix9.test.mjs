import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enReachScreens } from '../src/i18n/screens/reach/en.ts';
import { trReachScreens } from '../src/i18n/screens/reach/tr.ts';
import { enReachLinesScreens } from '../src/i18n/screens/reachLines/en.ts';
import { trReachLinesScreens } from '../src/i18n/screens/reachLines/tr.ts';
import { enReachMoreScreens } from '../src/i18n/screens/reachMore/en.ts';
import { trReachMoreScreens } from '../src/i18n/screens/reachMore/tr.ts';
import { enReachAnswersScreens } from '../src/i18n/screens/reachAnswers/en.ts';
import { trReachAnswersScreens } from '../src/i18n/screens/reachAnswers/tr.ts';
import { enWebSettings } from '../src/i18n/webSettings/en.ts';
import { trWebSettings } from '../src/i18n/webSettings/tr.ts';

// R4a fix round 9 (10 Dec 2026): the re-check's items and the lab's findings of this round, on
// the screen. A Node.js site's environment refused for any reason is said in the reader's
// language (the server's English is the administrator's only); the administrator's held port
// names its holder; the shared cache's refused line has its own sentence and a refused line no
// longer ends with the sentence about a program's answers; an alert's title names its port; the
// table loaded without the panel's record is said so.
//
// Dokuzuncu düzeltme turu: Node.js ortamının her reddi okurun dilinde; yöneticinin dolu portu
// tutanı adlandırır; ortak önbellek satırının kendi cümlesi; uyarının başlığı portu söyler.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const placeholders = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();
const fill = (words) => (key, values) => {
  const text = words[key];
  if (text === undefined) return key;
  return text.replace(/\{(\w+)\}/g, (_, name) => String(values?.[name] ?? `{${name}}`));
};
const en = { ...enWebSettings, ...enReachScreens, ...enReachLinesScreens, ...enReachMoreScreens, ...enReachAnswersScreens };
const tr = { ...trWebSettings, ...trReachScreens, ...trReachLinesScreens, ...trReachMoreScreens, ...trReachAnswersScreens };

test('the new part says the same in both languages and adds no key another part has', () => {
  assert.deepEqual(Object.keys(trReachAnswersScreens).sort(), Object.keys(enReachAnswersScreens).sort());
  for (const key of Object.keys(enReachAnswersScreens)) {
    assert.deepEqual(placeholders(trReachAnswersScreens[key]), placeholders(enReachAnswersScreens[key]), key);
    assert.ok(!(key in enWebSettings), `${key} is in webSettings too`);
  }
});

// The lab's H1. The shipped function, mounted with the shared layer (as reach-fix7.test.mjs).
const stub = dataModule(`
  import React from '${reactURL}';
  export const KeyRound = () => null; export const Play = () => null; export const Plus = () => null; export const Trash2 = () => null;
  export const AlertTriangle = () => null; export const XCircle = () => null;
  const i18n = { t: (key) => key, locale: 'en' };
  export const useI18n = () => i18n;
  export const useWebWords = () => i18n;
  export const useAuth = () => ({ role: 'admin', user: { email: '' } });
  export const useNavigate = () => () => {};
  export const showToast = () => {};
  let n = 0;
  export const newOperationID = () => 'op-' + (++n);
`);
const { nodeEnvRefusalText } = await import(sharedLayer(stub).compile('components/NodeSiteTools.tsx', {}));

test('every refusal of a Node.js site’s environment is said in the reader’s language, never in the server’s English (lab H1)', () => {
  // The route's reasons, as cmd/panel/node_site_env.go names them (its Go test holds them equal
  // to these words in both languages).
  const go = read('../../cmd/panel/node_site_env.go');
  const route = [...go.slice(go.indexOf('var nodeEnvRefusalReasons'), go.indexOf('}', go.indexOf('var nodeEnvRefusalReasons'))).matchAll(/"([a-z_]+)": true/g)].map((m) => m[1]);
  assert.ok(route.length >= 18, route.join(','));
  const cases = {
    env_twice: { name: 'GREETING' }, env_name: { name: 'greeting' }, env_reserved: { name: 'PATH' }, env_secret_new: { name: 'API_KEY' },
    env_secret_short: { name: 'API_KEY', min: '8' }, env_value: { name: 'API_URL' }, env_too_many: { max: '64' },
  };
  for (const [words, lang] of [[en, 'en'], [tr, 'tr']]) {
    const t = fill(words);
    for (const reason of route) {
      const key = `err.NODE_ENV_REFUSED.${reason}`;
      assert.ok(words[key], `${lang} ${key}`);
      const vars = cases[reason];
      assert.deepEqual(placeholders(words[key]), Object.keys(vars ?? {}).sort(), `${lang} ${key}`);
      const english = 'Nothing was changed: the server’s own words.';
      const said = { code: 'NODE_ENV_REFUSED', reason, vars };
      for (const role of ['customer', 'reseller', undefined]) {
        const text = nodeEnvRefusalText(said, t, role);
        assert.equal(text, t(key, vars), `${lang} ${reason} ${role}`);
        assert.doesNotMatch(text, /\{\w+\}/, `${lang} ${reason} ${role}`);
      }
      const admin = nodeEnvRefusalText({ ...said, message: english }, t, 'admin');
      assert.equal(admin, `${t(key, vars)} ${t('node.env.serverSaid', { message: english })}`, `${lang} ${reason} admin`);
    }
    // A name the person did not give (an empty one): the generic sentence, no empty placeholder.
    assert.equal(nodeEnvRefusalText({ code: 'NODE_ENV_REFUSED', reason: 'env_name' }, t, 'customer'), words['err.NODE_ENV_REFUSED'], `${lang} no name`);
  }
  assert.equal(fill(en)('err.NODE_ENV_REFUSED.env_twice', { name: 'GREETING' }), 'The name GREETING is given twice; nothing was changed. Remove one and save again.');
  assert.equal(fill(tr)('err.NODE_ENV_REFUSED.env_twice', { name: 'GREETING' }), 'GREETING adı iki kez girilmiş; hiçbir şey değiştirilmedi. Birini kaldırıp yeniden kaydedin.');
  // Only the administrator's answer carries the English (the server blanks it for everyone else).
  assert.match(go, /func writeNodeEnvRefusal[\s\S]*?if !callerIsAdministrator\(r\) \{\n\t\tmessage = ""/);
  assert.doesNotMatch(go, /writeClientError|writeNodeEnvWorded/);
});

test('a held port: the person who is not the administrator is told the administrator frees it; the administrator is told who holds it (lab D3)', async () => {
  const { apiErrorText } = await import('../src/lib/apiError.ts');
  for (const [words, lang, admin] of [[en, 'en', /Free that port on the server/], [tr, 'tr', /O portu sunucuda boşaltın/]]) {
    const t = fill(words);
    for (const [code, again] of [['APP_REACH_ENTRY', lang === 'en' ? /start it again\.$/ : /yeniden başlatın\.$/], ['HOSTING_REACH_ENTRY', lang === 'en' ? /save again\.$/ : /yeniden kaydedin\.$/]]) {
      const held = words[`err.${code}.held`];
      // No screen lets a customer choose the port: the sentence does not say so.
      assert.doesNotMatch(held, /Choose another port|left empty|başka bir port seçin|boş bırakılırsa/, `${lang} ${code}`);
      assert.match(held, lang === 'en' ? /The server’s administrator must free that port/ : /O portu sunucunun yöneticisi boşaltmalıdır/, `${lang} ${code}`);
      assert.match(held, again, `${lang} ${code}`);
      assert.equal(apiErrorText({ status: 409, code, reason: 'held', vars: { port: '3100' } }, t), t(`err.${code}.held`, { port: '3100' }));
      // The administrator: the holder's kind in words, and what he does himself.
      const sentence = words[`err.${code}.held_admin`];
      assert.deepEqual(placeholders(sentence), ['holder', 'port']);
      assert.match(sentence, admin, `${lang} ${code}`);
      assert.doesNotMatch(sentence, /administrator must|yöneticisi boşaltmalıdır|ask the server’s administrator|yöneticisinden/, `${lang} ${code}: not sent to himself`);
      for (const holder of ['root', 'service', 'site', 'account']) {
        const text = apiErrorText({ status: 409, code, reason: 'held_admin', vars: { port: '3100', holder } }, t);
        assert.equal(text, t(`err.${code}.held_admin`, { port: '3100', holder: words[`reach.holder.${holder}`] }), `${lang} ${code} ${holder}`);
        assert.ok(!text.includes(`{`), text);
      }
      // A holder this screen has no words for: the code's own sentence, never the raw kind.
      assert.equal(apiErrorText({ status: 409, code, reason: 'held_admin', vars: { port: '3100', holder: 'someone' } }, t), words[`err.${code}`]);
    }
  }
  const handlers = read('../../cmd/panel/hosting_handlers.go');
  assert.match(handlers, /body\.Reason, body\.Vars\["holder"\] = "held_admin", sandbox\.Holder/);
  assert.match(read('../../cmd/panel/hosting_transition.go'), /writeHostingReachRefusal\(w, reachRefused, callerIsAdministrator\(r\)\)/);
});

// Problems now's helpers, with the pieces drawn beside the list stubbed (as monitoring-alerts-alpha127).
const problemsStub = dataModule(`
  import React from '${reactURL}';
  export const AlertTriangle = () => null, Bell = () => null, CheckCircle2 = () => null, XCircle = () => null, Loader2 = () => null;
  export const useI18n = () => ({ t: (key) => key, locale: 'en' });
  export const Link = ({ to, children, ...rest }) => React.createElement('a', { href: to, ...rest }, children);
  export const componentName = ({ id, name }) => name || id;
  export const ServiceActionNotice = () => null, isServiceActionOutcome = () => false, showToast = () => {};
  export const useNavigate = () => () => true, X = () => null, Info = () => null, RotateCw = () => null;
`);
const problems = await import(sharedLayer(problemsStub).compile('components/ProblemsNow.tsx'));

test('the table loaded without the panel’s record is said so, never as “not limited” (lab D5)', () => {
  const loaded = { kind: 'reach_not_installed', name: 'loaded', value: 0 };
  assert.equal(problems.problemTitleKey(loaded), 'pnow.reach_not_installed.title_loaded');
  assert.equal(problems.problemBodyKey(loaded), 'pnow.reach_not_installed.body_loaded');
  assert.equal(problems.problemBodyKey({ ...loaded, subject: 'permission denied' }), 'pnow.reach_not_installed.body_loaded_why');
  assert.equal(problems.problemActionKey(loaded), 'pnow.reach_not_installed.action');
  // Not loaded: the line it always was.
  assert.equal(problems.problemTitleKey({ kind: 'reach_not_installed', value: 0 }), 'pnow.reach_not_installed.title');
  for (const [words, limits] of [[en, /limits websites/], [tr, /web sitelerini sınırlıyor/]]) {
    for (const key of ['title_loaded', 'body_loaded', 'body_loaded_why']) {
      assert.match(words[`pnow.reach_not_installed.${key}`], limits, key);
      assert.doesNotMatch(words[`pnow.reach_not_installed.${key}`], /not yet limited|henüz sınırlanmadı/, key);
    }
    assert.deepEqual(placeholders(words['pnow.reach_not_installed.body_loaded_why']), ['domain']);
  }
  // The Agent names it; the panel words it (cmd/panel/site_reach.go).
  assert.match(read('../../cmd/panel/site_reach.go'), /case state\.Loaded:[\s\S]*?add\("reach_not_installed", "administrator", state\.LoadError, "loaded", retry\)/);
  assert.match(read('../../internal/transport/reach.go'), /Loaded bool `json:"loaded,omitempty"`/);
});

test('the shared cache’s refused line has its own sentence, and a refused line does not end with the answers’ sentence (lab W1, W2)', () => {
  const screen = read('../src/components/ProblemsNow.tsx');
  // The panel names the kind (cmd/panel/site_reach.go); the screen keeps no list of ports.
  assert.match(screen, /const kindKey = `pnow\.reach_seen\.kind_\$\{problem\.reason\}`;/);
  assert.match(screen, /problem\.reason !== 'closed_cache'/);
  assert.match(read('../../cmd/panel/site_reach.go'), /if kind == transport\.ReachPortClosed && reachCachePorts\[port\.Port\] \{\n\t+kind = reachPortClosedCache/);
  assert.match(screen, /t\(dropped \? 'pnow\.reach_seen\.leaves_dropped' : 'pnow\.reach_seen\.leaves'\)/);
  for (const words of [en, tr]) {
    const cache = words['pnow.reach_seen.kind_closed_cache'];
    assert.deepEqual(placeholders(cache), ['file', 'port']);
    assert.match(cache, /Redis/);
    assert.doesNotMatch(cache, /SSH/);
    assert.ok(words['pnow.reach_seen.leaves_dropped'].startsWith(words['pnow.reach_seen.leaves']));
    assert.ok(words['pnow.reach_seen.leaves_dropped'].includes('32768') && !words['pnow.reach_seen.leaves'].includes('32768'));
  }
});

test('an alert of a refused or dropped port names its port in its title (lab W4)', () => {
  const alert = { id: 1, kind: 'reach_seen', key: 'reach_seen:shop_test:refused:6379', subject: 'shop.test', value: 1012 };
  assert.deepEqual(problems.alertProblem(alert), { ...alert, way: 'refused', port: 6379 });
  const dropped = problems.alertProblem({ ...alert, key: 'reach_seen:shop_test:dropped:40001' });
  assert.equal(dropped.port, 40001);
  assert.equal(problems.problemTitleKey(dropped), 'pnow.reach_seen.title_dropped');
  assert.equal(problems.problemVars(problems.alertProblem(alert), (key) => key).port, 6379);
  // Another kind, or a key of another shape, is left as it is.
  for (const other of [{ id: 2, kind: 'disk_full', key: 'reach_seen:a:refused:1' }, { ...alert, key: 'reach_seen:shop_test:unlisted' }, { ...alert, key: undefined }]) {
    assert.equal(problems.alertProblem(other), other);
  }
  assert.match(read('../src/components/MonitoringDetail.tsx'), /t\(problemTitleKey\(alertProblem\(alert\)\), problemVars\(alertProblem\(alert\), t\)\)/);
});
