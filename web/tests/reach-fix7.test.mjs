import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enServiceAppsScreens } from '../src/i18n/screens/serviceApps/en.ts';
import { trServiceAppsScreens } from '../src/i18n/screens/serviceApps/tr.ts';
import { enRuntimeAppsScreens } from '../src/i18n/screens/runtimeApps/en.ts';
import { trRuntimeAppsScreens } from '../src/i18n/screens/runtimeApps/tr.ts';
import { enNameRuleScreens } from '../src/i18n/screens/nameRule/en.ts';
import { trNameRuleScreens } from '../src/i18n/screens/nameRule/tr.ts';
import { enReachScreens } from '../src/i18n/screens/reach/en.ts';
import { trReachScreens } from '../src/i18n/screens/reach/tr.ts';
import { enReachLinesScreens } from '../src/i18n/screens/reachLines/en.ts';
import { trReachLinesScreens } from '../src/i18n/screens/reachLines/tr.ts';
import { enReachWordsScreens } from '../src/i18n/screens/reachWords/en.ts';
import { trReachWordsScreens } from '../src/i18n/screens/reachWords/tr.ts';
import { enWebSettings } from '../src/i18n/webSettings/en.ts';
import { trWebSettings } from '../src/i18n/webSettings/tr.ts';

// R4a fix round 7 (9 Dec 2026): what the two reviews of round 6 found. An AI
// app's and a Node.js site's server English is the administrator's only where
// the reason has its own sentence; a server without nftables has its Problems
// now line; the sentences that send a person to Problems now say that the
// server's administrator is the one who sees it there; the port 25 advice
// names an outside provider.
//
// Yedinci düzeltme turu: sunucunun İngilizcesi cümlesi olan nedenlerde yalnız
// yöneticiye; nftables olmayan sunucunun Şu anki sorunlar satırı; o ekranı
// gören yöneticidir.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('point 1: the four AI app sentences no longer send the reader to a message only the administrator sees', () => {
  for (const reason of ['unit_edited', 'env_edited', 'sandbox_proof', 'app_folder_unreadable']) {
    const key = `svcapps.reason.${reason}`;
    assert.ok(enServiceAppsScreens[key] && trServiceAppsScreens[key], key);
    assert.doesNotMatch(enServiceAppsScreens[key], /\bthe message\b/i, key);
    assert.doesNotMatch(trServiceAppsScreens[key], /\bileti/i, key);
    assert.match(enServiceAppsScreens[key], /shown to the administrator/, key);
    assert.match(trServiceAppsScreens[key], /yöneticiye gösteril/, key);
  }
  // The screen hides the message beside a worded reason from everyone but the administrator; the
  // server leaves it out of the answer too (cmd/panel/service_apps_words.go, its Go tests).
  // Fix round 9 (the lab's H1, the sweep): the message of a reason without a sentence too.
  assert.match(read('../src/components/DomainServiceApps.tsx'), /op\.message && role === 'admin' && /);
  assert.match(read('../../cmd/panel/service_apps_words.go'), /!callerIsAdministrator\(r\)/);
});

test('point 2a: a server without nftables has its Problems now line, with Try again and no new press', () => {
  assert.match(read('../../cmd/panel/site_reach.go'), /case transport\.ReachUnsupported:\s*\n(\s*\/\/[^\n]*\n)*\s*add\("reach_unsupported", "server_owner", "", "", retry\)/);
  assert.match(read('../../cmd/panel/monitoring_problems.go'), /"reach_unsupported":\s*100,/);
  assert.match(read('../../cmd/panel/monitoring_alerts.go'), /case "reach_unsupported":/);
  const screen = read('../src/components/ProblemsNow.tsx');
  assert.match(screen, /\| 'reach_unsupported'/);
  const list = screen.match(/const KINDS: readonly ProblemKind\[\] = \[([\s\S]*?)\];/);
  assert.ok([...list[1].matchAll(/'([a-z_]+)'/g)].map((m) => m[1]).includes('reach_unsupported'));
  for (const part of ['title', 'body', 'action']) {
    const key = `pnow.reach_unsupported.${part}`;
    assert.ok(enReachWordsScreens[key] && trReachWordsScreens[key], key);
  }
  // The same press as the other reach lines: Try again.
  assert.equal(enReachWordsScreens['pnow.reach_unsupported.action'], enReachScreens['pnow.reach_missing.action']);
  assert.equal(trReachWordsScreens['pnow.reach_unsupported.action'], trReachScreens['pnow.reach_missing.action']);
  for (const words of [enReachWordsScreens, trReachWordsScreens]) {
    const body = words['pnow.reach_unsupported.body'];
    assert.ok(body.includes('sudo apt install nftables') && body.includes('sudo pacman -S nftables'), 'the owner’s command');
    assert.ok(body.includes('sudo systemctl restart celikpanel-panel'), 'what else puts the table in place');
  }
});

test('point 2b: every sentence that sends a person to Problems now says the administrator sees it there', () => {
  const en = { ...enServiceAppsScreens, ...enRuntimeAppsScreens, ...enNameRuleScreens, ...enReachWordsScreens };
  const tr = { ...trServiceAppsScreens, ...trRuntimeAppsScreens, ...trNameRuleScreens, ...trReachWordsScreens };
  for (const key of ['runtime.risk.inside_services', 'svcapps.risk.loopback_reachable', 'err.SERVICE_APP.no_port', 'err.RUNTIME_APP.port_taken', 'err.APP_NO_FREE_PORT', 'life.app.reach']) {
    assert.match(en[key], /server’s administrator (sees|removes)/, key);
    assert.match(en[key], /Problems now/, key);
    assert.match(tr[key], /[Ss]unucunun yöneticisi/, key);
    assert.match(tr[key], /Şu anki sorunlar’da görür/, key);
  }
  assert.equal(enRuntimeAppsScreens['runtime.risk.inside_services'], undefined, 'moved to reachWords');
  // The first minutes after the update are said in the documents, both languages.
  assert.match(read('../../docs/RUNTIME-APPS.md'), /Problems now says so to the server's\s+administrator, from the panel's first step a few minutes after the update/);
  assert.match(read('../../docs/RUNTIME-APPS.tr.md'), /güncellemeden birkaç\s+dakika sonraki ilk panel adımından itibaren Şu anki sorunlar bunu sunucunun\s+yöneticisine söyler/);
  assert.match(read('../../docs/TENANT-ISOLATION.md'), /Problems now says so to the server's administrator, from the panel's first step a few minutes after the update/);
  assert.match(read('../../docs/TENANT-ISOLATION.tr.md'), /güncellemeden birkaç dakika sonraki ilk panel adımından itibaren Şu anki sorunlar bunu sunucunun yöneticisine söyler/);
});

test('point 5: the port 25 advice names an outside provider on 465 or 587, on the screen and in the documents', () => {
  for (const key of ['pnow.reach_seen.mail', 'slim.reachMail.body']) {
    assert.match(enReachLinesScreens[key], /outside (mail )?provider on (port )?465 or 587/, key);
    assert.match(trReachLinesScreens[key], /465 ya da 587|465 veya 587/, key);
  }
  for (const doc of ['../../docs/SITE-SANDBOX.md', '../../docs/SITE-SANDBOX.tr.md']) {
    assert.match(read(doc), /465/, doc);
  }
});

// Point 4: a Node.js site's refused save after the values were saved. The shipped function, mounted
// with the shared layer; words are the shipped webSettings part.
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
const shared = sharedLayer(stub);
const { nodeEnvRefusalText } = await import(shared.compile('components/NodeSiteTools.tsx', {}));
const fill = (words) => (key, values) => {
  const text = words[key];
  if (text === undefined) return key;
  return text.replace(/\{(\w+)\}/g, (_, name) => String(values?.[name] ?? `{${name}}`));
};

test('point 4: a Node.js refusal after the save is said by its reason; the server’s English is the administrator’s', () => {
  for (const [words, lang] of [[enWebSettings, 'en'], [trWebSettings, 'tr']]) {
    const t = fill(words);
    for (const reason of ['unit', 'restart', 'reach_entry']) {
      const key = `err.NODE_ENV_REFUSED.${reason}`;
      assert.ok(words[key], `${lang} ${key}`);
      const error = { code: 'NODE_ENV_REFUSED', reason, message: 'restart app: systemctl said no' };
      for (const role of ['customer', 'reseller', undefined]) {
        const text = nodeEnvRefusalText(error, t, role);
        assert.equal(text, words[key], `${lang} ${reason} ${role}`);
        assert.ok(!text.includes('systemctl said no'), `${lang} ${reason} ${role}`);
      }
      const admin = nodeEnvRefusalText(error, t, 'admin');
      assert.ok(admin.startsWith(words[key]) && admin.includes(t('node.env.serverSaid', { message: error.message })), `${lang} ${reason} admin`);
    }
    // Fix round 9 (the lab's H1): a reason without a sentence is said by the plain generic sentence,
    // never by the server's English; the administrator also reads the server's answer, marked as such.
    const other = { code: 'NODE_ENV_REFUSED', reason: 'other', message: 'plain words' };
    for (const role of ['customer', 'reseller', undefined]) {
      assert.equal(nodeEnvRefusalText(other, t, role), words['err.NODE_ENV_REFUSED'], `${lang} other ${role}`);
    }
    assert.equal(nodeEnvRefusalText(other, t, 'admin'), `${words['err.NODE_ENV_REFUSED']} ${t('node.env.serverSaid', { message: 'plain words' })}`);
    // An answer without a code (a server error the screen has no words for) is never shown in English either.
    assert.equal(nodeEnvRefusalText({ message: 'site not found' }, t, 'customer'), words['err.NODE_ENV_REFUSED'], `${lang} uncoded`);
  }
  // The reach case is a reason of its own, and only the restart step gives it.
  const go = read('../../cmd/panel/node_site_env.go');
  assert.match(go, /resp\.Sandbox\.Reason == "reach_entry"/);
  assert.match(go, /writeNodeEnvRefusal\(w, r, http\.StatusConflict, "reach_entry"/);
});
