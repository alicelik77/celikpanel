import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, databaseDeleteWordsURL, dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';

// The database tool lane's small last round (14 December 2026), item 4: what a domain's Databases page tells the
// "From your computer" sentence about the database tool. The page is the real DomainDatabaseManager with the real
// tool-state read, decoder and mapping (lib/dbManagerState.ts dbmToolOnOff); the database's tools are a stand-in that
// records the value it was given. On when the build offers the tool and it has no state; off only for the off code
// and the general answer a reader who is not the administrator receives; not known for every other state, so no
// sentence says the tool is turned on later. Test values only.
//
// Alan adının Veritabanları sayfası, veritabanı aracını yalnız gerçekten kapalıyken "kapalı" sayar; diğer durumlarda
// bilinmiyor der.

const stub = dataModule(`
  import React from '${reactURL}';
  export const AlertTriangle = () => null, Database = () => null, Plus = () => null, Trash2 = () => null;
  export const ExternalLink = () => null, Power = () => null;
  export const useI18n = () => ({ t: (key) => key, locale: 'en' });
  export const useNavigate = () => () => {};
  export const useLocation = () => ({ pathname: '/domains/' + globalThis.page.domainId, search: '' });
  export const replaceCurrentRouterURL = () => {};
  export const Link = (props) => React.createElement('a', { href: props.to }, props.children);
  export const useAuth = () => ({ role: globalThis.page.role });
  export const showToast = () => {};
  export const componentName = (id) => 'component:' + id;
  export const useComponentOperation = () => ({ locked: false, checking: false, failure: null, startInstall: async () => false });
  export const DatabaseUserPassword = () => null;
  export const DatabaseEncodingWarning = () => null;
  export const DBToolsCard = () => null;
  export const DatabaseRemoteAccess = () => null;
  export const DatabaseUsers = () => null;
  export const EngineMark = () => null;
  export const DatabaseTools = (props) => {
    globalThis.page.dbTool.set(props.db.id, props.dbTool);
    return React.createElement('div', { 'data-tools-stand-in': props.db.id });
  };
`);
const unexpected = (file) => (specifier) => { throw new Error(`${file} imports ${specifier}`); };
const stateURL = compileSource('lib/dbManagerState.ts', unexpected('lib/dbManagerState.ts'));
const openURL = compileSource('lib/dbManagerOpen.ts', (specifier) => (specifier === './dbManagerState' ? stateURL : unexpected('lib/dbManagerOpen.ts')(specifier)));
const enURL = compileSource('i18n/dbManager/en.ts', unexpected('i18n/dbManager/en.ts'));
const trURL = compileSource('i18n/dbManager/tr.ts', unexpected('i18n/dbManager/tr.ts'));
const wordsURL = compileSource('i18n/dbManager.ts', (specifier) => (specifier === './dbManager/en' ? enURL : specifier === './dbManager/tr' ? trURL : unexpected('i18n/dbManager.ts')(specifier)));
const shared = sharedLayer(stub, {
  '/lib/dbManagerState': stateURL, '/lib/dbManagerOpen': openURL, '/i18n/dbManager': wordsURL, '/lib/databaseDeleteWords': databaseDeleteWordsURL,
});
const statusURL = shared.compile('components/dbmanager/DBManagerStatus.tsx');
const cardURL = shared.compile('components/dbmanager/DBManagerCard.tsx', { '/DBManagerStatus': statusURL });
const { DomainDatabaseManager } = await import(shared.compile('components/DomainDatabaseManager.tsx', { '/dbmanager/DBManagerCard': cardURL }));

const DOMAIN = 812;
const DATABASES = { databases: [{ id: 41, name: 'shop_db', type: 'mysql', engine: 'mariadb', created_at: '2026-12-01T10:00:00Z', users: [{ id: 141, username: 'shop_user' }] }] };
// A state as the panel gives it (its words stand in for the panel's own).
const state = (code, next = 'none') => ({ code, kind: 'prerequisite', who: 'administrator', next, words: { en: `EN ${code}`, tr: `TR ${code}` } });
const toolState = (tool) => ({
  tool: { offered: true, listening: false, turning: '', can_turn_on: false, state: null, idle_hint: false, firewall_note: null, firewall_action: '', ...tool },
  databases: [],
});

let tree;
const settled = async () => { for (let i = 0; i < 8; i++) await new Promise((resolve) => setImmediate(resolve)); };
async function mount(role, answer) {
  globalThis.page = { role, domainId: DOMAIN, dbTool: new Map() };
  globalThis.document = { addEventListener() {}, removeEventListener() {}, visibilityState: 'visible' };
  globalThis.window = { location: { origin: 'https://panel.example.test', hostname: 'panel.example.test', search: '' }, open: () => null };
  globalThis.fetch = async (url, init = {}) => {
    const method = init.method || 'GET';
    if (method === 'GET' && url === `/api/v1/domains/${DOMAIN}/databases/tool-state`) return Response.json(answer);
    if (method === 'GET' && url === `/api/v1/domains/${DOMAIN}/databases`) return Response.json(DATABASES);
    return Response.json({ error: 'no such route' }, { status: 404 });
  };
  await act(async () => {
    tree = Renderer.create(React.createElement(DomainDatabaseManager, { domainId: DOMAIN, domainName: 'shop.example.test' }));
    await settled();
  });
}
async function cleanup() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  delete globalThis.page;
}

// What each reader's page gives the database's tools for each state the panel may send in the tool's place.
const CASES = [
  { name: 'on (offered, no state)', answer: toolState({ listening: true }), want: 'on' },
  { name: 'off', answer: toolState({ state: state('DBM_OFF', 'turn_on') }), want: 'off' },
  { name: 'the general answer', answer: toolState({ state: state('DBM_NOT_AVAILABLE') }), want: 'off' },
  { name: 'being turned on', answer: toolState({ turning: 'on', state: state('DBM_INSTALLING', 'wait') }), want: undefined },
  { name: 'being turned off', answer: toolState({ turning: 'off', state: state('DBM_REMOVING', 'wait') }), want: undefined },
  { name: 'getting ready', answer: toolState({ state: state('DBM_PREPARING', 'wait') }), want: undefined },
  { name: 'state not known', answer: toolState({ state: state('DBM_STATE_UNKNOWN', 'components') }), want: undefined },
  { name: 'port in use (not reachable)', answer: toolState({ state: state('DBM_PORT_IN_USE', 'free_port') }), want: undefined },
  { name: 'a build without the tool', answer: toolState({ offered: false, state: state('DBM_NO_SCREENS') }), want: undefined },
];

for (const role of ['customer', 'admin']) {
  test(`the ${role}'s page says the tool is off only when it is off, and not known otherwise`, async () => {
    for (const { name, answer, want } of CASES) {
      try {
        await mount(role, answer);
        const given = globalThis.page.dbTool;
        assert.ok(given.has(41), `${name}: the database's tools were drawn`);
        assert.equal(given.get(41), want, `${role}, ${name}`);
      } finally { await cleanup(); }
    }
  });
}
