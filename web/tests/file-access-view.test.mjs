// The site under its domain's name (13 Dec 2026; owner: FTP, SFTP and SSH must
// not show the site's number, and no exception for earlier servers may remain,
// docs/FILE-ACCESS-VIEW.md). A site's FTP, SFTP and SSH part, mounted with the
// real words: the start folder is the one the server reports and the
// FileZilla folder step is optional; the folder not attached has its own
// sentence; access that could not be opened in the account's own root tells
// the administrator the cause and the fix, and a customer or a reseller that
// the provider puts it right. A customer reads no unit, no host path and no
// number of the site.
// Site alan adıyla görünür: başlangıç klasörü sunucunun söylediğidir, klasör
// adımı isteğe bağlıdır, müşteri birim adı, sunucu yolu ya da site numarası okumaz.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';

const catalogues = { en: { ...enShell, ...enScreens }, tr: { ...trShell, ...trScreens } };
const fill = (locale) => (key, vars) => (catalogues[locale][key] === undefined ? key : String(catalogues[locale][key]).replace(/\{(\w+)\}/g, (all, name) => (vars?.[name] ?? all)));
globalThis.__fv = { locale: 'en' };

const stub = dataModule(`
  import React from '${reactURL}';
  const s = globalThis.__fv;
  export const AlertTriangle = () => null;
  export const Download = () => null;
  export const KeyRound = () => null;
  export const Plug = () => null;
  export const ShieldCheck = () => null;
  export const Trash2 = () => null;
  export const CopyPlus = () => null;
  export const Upload = () => null;
  export const Wrench = () => null;
  export const useI18n = () => ({ t: (key, vars) => s.t(key, vars), locale: s.locale });
  export const useDataToolsWords = () => ({ t: (key, vars) => s.t(key, vars), locale: s.locale });
  export const formatSize = (n) => n + ' B';
  export const useNavigate = () => () => true;
  export const showToast = (tone, text) => { (s.toasts ??= []).push([tone, text]); };
`);
const shared = sharedLayer(stub);
const { DomainFileAccess } = await import(shared.compile('components/DomainFileAccess.tsx'));

const view = ({ startDir = '/galatawave.com', layout = 'view', enabled = true, ssh = false, closing = '', lastRefused = '' } = {}) => ({
  domain: 'galatawave.com', available: true, subscription_status: 'active',
  rights: { file_access: true, ssh },
  connection: { ftp_host: 'galatawave.com', sftp_host: 'galatawave.com', server_ip: '192.0.2.10', ftp_port: 21, sftp_port: 22, username: 'galatawave', start_dir: startDir, passive_min: 40000, passive_max: 40049 },
  state: {
    account: { enabled, ssh, password: 'set', exists: true, home_matches: true, keys_file: 'panel', keys: [], start_dir: startDir, layout, closing, last_refused: lastRefused },
    server: {
      sshd_present: true, ssh_drop_in: 'panel', password_authentication: 'yes', ftp_installed: true, ftp_config: 'panel', ftp_certificate: '',
      fail2ban_installed: true, site_users_with_shell: 0, jail_missing: [], jail_packages: [], jail_unknown: [],
    },
  },
});

const originalFetch = globalThis.fetch;
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
let tree;
// answer: the access read for GET; post and put answer the review and the change.
async function mount(props, body, locale = 'en', { post, put } = {}) {
  globalThis.__fv.locale = locale;
  globalThis.__fv.t = fill(locale);
  globalThis.window = { location: { hostname: 'panel.example.net' }, setTimeout, clearTimeout };
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  globalThis.fetch = (input, init) => {
    const method = init?.method ?? 'GET';
    if (method === 'POST' && post) return Promise.resolve(post());
    if (method === 'PUT' && put) return Promise.resolve(put());
    return Promise.resolve(Response.json(body));
  };
  await act(async () => {
    tree = Renderer.create(React.createElement(DomainFileAccess, props), { createNodeMock: () => ({ marker: 'node' }) });
    await settled();
    await settled();
  });
}
async function cleanup() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.window;
  delete globalThis.document;
}
const words = (node) => (typeof node === 'string' ? node : (node?.children ?? []).map(words).join(''));
const all = () => words({ children: [].concat(tree.toJSON() ?? []) });
const byData = (name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);
const textOf = (node) => (typeof node === 'string' ? node : node.children.map(textOf).join(''));
const button = (label) => {
  const found = tree.root.findAll((node) => node.type === 'button' && textOf(node).includes(label));
  assert.ok(found.length > 0, `no button ${label}: ${all()}`);
  return found[0];
};
async function click(node) {
  await act(async () => { node.props.onClick(); await settled(); await settled(); });
}
async function openAccess() {
  const box = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'checkbox')[0];
  await act(async () => { box.props.onChange({ target: { checked: true } }); await settled(); });
}

// The refusals of the account's own root (transport FileAccessRefusedView*)
// and what the server says with them: host paths an administrator may read.
const refusals = {
  view_failed: 'attach the folder of galatawave: celikpanel-files-galatawave.service failed; /var/www/celikpanel/sites/galatawave.com',
  view_group_shared: 'the group of galatawave has other accounts in it (7 in /var/www/celikpanel/sites/galatawave.com)',
  view_unit_owner: '/etc/systemd/system/celikpanel-files-galatawave.service was changed by hand; CelikPanel keeps it',
  view_name_invalid: 'the site\'s domain name "Galatawave.com" cannot name the folder of its file access',
};
const adminSentence = (say, reason) => ({
  view_failed: say('conndet.viewRefusedAdmin.view_failed', { unit: 'celikpanel-files-galatawave' }),
  view_group_shared: say('conndet.viewRefusedAdmin.view_group_shared', { name: 'galatawave' }),
  view_unit_owner: say('conndet.viewRefusedAdmin.view_unit_owner', { file: '/etc/systemd/system/celikpanel-files-galatawave.service' }),
  view_name_invalid: say('conndet.viewRefusedAdmin.view_name_invalid'),
})[reason];
const noHostWords = (page) => !/celikpanel-files|systemctl|\/var\/|\/etc\/|subscriptions|\b7\b|\b9\b/.test(page);

for (const locale of ['en', 'tr']) {
  const say = fill(locale);
  test(`${locale}: the start folder is the domain and the folder step is optional`, async () => {
    for (const isAdmin of [false, true]) {
      await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin }, view(), locale);
      try {
        const page = all();
        const folder = byData('data-connection-row').map((node) => node.props['data-connection-row']);
        assert.ok(folder.includes('folder'), folder.join());
        assert.ok(page.includes('/galatawave.com'), page);
        assert.ok(page.includes(say('conndet.stepFolderOptional', { folder: '/galatawave.com' })), page);
        assert.ok(!/\/5\b/.test(page), 'the site’s number was shown');
        assert.ok(!page.includes('celikpanel-files-'), 'a unit was named while nothing is wrong');
      } finally { await cleanup(); }
    }
  });

  // The lab's F4, P7 and F11 (14 Dec 2026): an account with the command line
  // starts in "/" over SFTP and SSH (and FTP), its own root that holds the
  // site's folder as /<domain> beside the command line's folders; the block
  // says so. Without the command line SFTP starts in /<domain> as before.
  test(`${locale}: with the command line the start folder is "/" and the hint names the site’s folder`, async () => {
    for (const isAdmin of [false, true]) {
      await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin }, view({ ssh: true }), locale);
      try {
        const row = byData('data-connection-row').find((node) => node.props['data-connection-row'] === 'folder');
        assert.ok(row, 'no folder row');
        const text = textOf(row);
        assert.ok(text.includes(say('conndet.folderShellHint', { folder: '/galatawave.com' })), text);
        assert.ok(text.startsWith(say('conndet.folder') + '/'), text);
        assert.ok(!text.includes(say('conndet.folderHint')), text);
        assert.ok(all().includes(say('conndet.stepFolderOptional', { folder: '/galatawave.com' })), all());
      } finally { await cleanup(); }
    }
    await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ ssh: false }), locale);
    try {
      const row = byData('data-connection-row').find((node) => node.props['data-connection-row'] === 'folder');
      const text = textOf(row);
      assert.ok(text.startsWith(say('conndet.folder') + '/galatawave.com'), text);
      assert.ok(text.includes(say('conndet.folderHint')) && !text.includes(say('conndet.folderShellHint', { folder: '/galatawave.com' })), text);
    } finally { await cleanup(); }
  });

  test(`${locale}: the folder not attached has its own sentence; only the administrator reads the unit and the command`, async () => {
    await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ layout: 'view_detached' }), locale);
    try {
      const page = all();
      assert.ok(page.includes(say('conndet.viewDetached')), page);
      assert.ok(!page.includes('celikpanel-files-') && !page.includes('systemctl') && !page.includes('/var/www'), page);
    } finally { await cleanup(); }
    await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: true }, view({ layout: 'view_detached' }), locale);
    try {
      const page = all();
      assert.ok(page.includes(say('conndet.viewDetachedAdmin', { unit: 'celikpanel-files-galatawave' })), page);
      assert.ok(page.includes('sudo systemctl status celikpanel-files-galatawave'), page);
    } finally { await cleanup(); }
  });

  test(`${locale}: without the server’s answer there is no start folder and no folder step, never a guessed one`, async () => {
    await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ startDir: '', layout: '' }), locale);
    try {
      const rows = byData('data-connection-row').map((node) => node.props['data-connection-row']);
      assert.ok(!rows.includes('folder'), rows.join());
      assert.ok(!all().includes(say('conndet.stepFolderOptional', { folder: '' })), all());
    } finally { await cleanup(); }
  });

  // Lab fix round (15 Dec 2026, F6): a change the server refused while it was
  // being made stands on the administrator's page as a note, also when the
  // customer pressed; the customer's page reads it only in the answer.
  test(`${locale}: the last change the server refused is the administrator's note`, async () => {
    for (const isAdmin of [false, true]) {
      await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin }, view({ ssh: true, lastRefused: 'sshd_rejected' }), locale);
      try {
        const page = all();
        assert.equal(page.includes(say('err.FILE_ACCESS_REFUSED.sshd_rejected')), isAdmin, page);
      } finally { await cleanup(); }
    }
  });

  test(`${locale}: the review refuses an own root that cannot be made: the administrator reads the cause and the fix, the customer that the provider puts it right`, async () => {
    for (const [reason, detail] of Object.entries(refusals)) {
      const post = () => Response.json({ preview: true, refusal: reason, detail, changes: [] });
      await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ enabled: false }), locale, { post });
      try {
        await openAccess();
        await click(button(say('fileAccess.review')));
        const page = all();
        assert.equal(byData('data-access-refusal')[0]?.props['data-access-refusal'], reason, page);
        assert.ok(page.includes(say('conndet.viewRefused')), `${reason}: ${page}`);
        assert.ok(noHostWords(page), `${reason}: a customer read the server's words: ${page}`);
      } finally { await cleanup(); }
      await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: true }, view({ enabled: false }), locale, { post });
      try {
        await openAccess();
        await click(button(say('fileAccess.review')));
        const page = all();
        assert.ok(page.includes(adminSentence(say, reason)), `${reason}: ${page}`);
        // Only an unexpected failure carries the server's own words.
        assert.equal(page.includes(detail), reason === 'view_failed', `${reason}: ${page}`);
      } finally { await cleanup(); }
    }
  });

  test(`${locale}: a change refused the same way says the same, and a customer reads no path`, async () => {
    const post = () => Response.json({ preview: true, refusal: '', detail: '', changes: [] });
    const put = () => Response.json({ error: refusals.view_unit_owner, code: 'FILE_ACCESS_REFUSED', reason: 'view_unit_owner' }, { status: 409 });
    for (const isAdmin of [false, true]) {
      await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin }, view({ enabled: false }), locale, { post, put });
      try {
        await openAccess();
        await click(button(say('fileAccess.review')));
        await click(button(say('fileAccess.apply')));
        const page = all();
        if (isAdmin) {
          assert.ok(page.includes(adminSentence(say, 'view_unit_owner')), page);
          assert.ok(!page.includes(refusals.view_unit_owner), page);
        } else {
          assert.ok(page.includes(say('conndet.viewRefused')), page);
          assert.ok(noHostWords(page), page);
        }
      } finally { await cleanup(); }
    }
  });
}

// Reviews A-M1 and B-S4 (14 Dec 2026): every other refusal, and the change
// list, as a customer or a reseller reads them. The Panel leaves the server's
// words out of their answers (cmd/panel/file_access_sentences.go); the screen
// never renders a server message for them either, whatever an answer carries.
for (const locale of ['en', 'tr']) {
  const say = fill(locale);
  const pathy = {
    chroot_unsafe: '/var/www is owned by uid 1001, so OpenSSH and vsftpd cannot close accounts into /var/www/celikpanel/access/galatawave',
    account_mismatch: 'its home is /var/www/celikpanel/sites/galatawave.com but the record names subscription 7',
    jail_failed: 'prepare the command-line jail in /var/www/celikpanel/access/galatawave: celikpanel-files-galatawave.service',
    sshd_include_missing: 'sshd -T: no drop-in. The server\'s /etc/ssh/sshd_config must read the drop-in folder',
    // alpha.169 join: refused in either direction, everything is put back; the
    // sentence names who acts itself, so a customer reads it once.
    sshd_rejected: 'sshd -t: /etc/ssh/sshd_config.d/50-celikpanel-files.conf line 3: Bad configuration option',
  };
  test(`${locale}: a customer reads the screen's sentence and who acts for every refusal, never the server's words`, async () => {
    for (const [reason, detail] of Object.entries(pathy)) {
      const sentence = say(`err.FILE_ACCESS_REFUSED.${reason}`) === `err.FILE_ACCESS_REFUSED.${reason}` ? say('err.FILE_ACCESS_REFUSED') : say(`err.FILE_ACCESS_REFUSED.${reason}`);
      const post = () => Response.json({ preview: true, refusal: reason, detail, changes: [] });
      const put = () => Response.json({ error: detail, code: 'FILE_ACCESS_REFUSED', reason }, { status: 409 });
      for (const isAdmin of [false, true]) {
        // The review, then the change itself.
        await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin }, view({ enabled: false }), locale, { post });
        try {
          await openAccess();
          await click(button(say('fileAccess.review')));
          const page = all();
          if (isAdmin) {
            assert.ok(page.includes(detail), `${reason}: the administrator reads the server's words: ${page}`);
          } else {
            assert.ok(page.includes(sentence), `${reason}: ${page}`);
            assert.ok(noHostWords(page), `${reason}: a customer read the server's words: ${page}`);
            assert.ok(page.includes(say('conndet.askProvider')) || /administrator|yönetici/.test(sentence), `${reason}: who acts: ${page}`);
          }
        } finally { await cleanup(); }
        const fine = () => Response.json({ preview: true, refusal: '', detail: '', changes: [] });
        await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin }, view({ enabled: false }), locale, { post: fine, put });
        try {
          await openAccess();
          await click(button(say('fileAccess.review')));
          await click(button(say('fileAccess.apply')));
          const page = all();
          assert.ok(page.includes(sentence), `${reason}: ${page}`);
          assert.equal(page.includes(detail), isAdmin, `${reason}: ${page}`);
          if (!isAdmin) assert.ok(noHostWords(page), `${reason}: ${page}`);
          if (!isAdmin && reason === 'sshd_rejected') assert.ok(!page.includes(say('conndet.askProvider')), `${reason}: who acts is said twice: ${page}`);
        } finally { await cleanup(); }
      }
    }
  });

  test(`${locale}: a customer's change list has its sentences from the Panel, without a target or a detail`, async () => {
    const post = () => Response.json({ preview: true, refusal: '', detail: '', warnings: [], changes: [
      { kind: 'file', action: 'update', say: 'sftpOpen', vars: { name: 'galatawave' } },
      { kind: 'account', action: 'set', say: 'passwordUnlocked', vars: { name: 'galatawave' } },
      { kind: 'view', action: 'create', say: 'viewMade', vars: { name: 'galatawave' } },
      { kind: 'service', action: 'reload', say: 'sshReload' },
      { kind: 'file', action: 'update', say: 'no-such-sentence' },
    ] });
    await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ enabled: false }), locale, { post });
    try {
      await openAccess();
      await click(button(say('fileAccess.review')));
      const page = all();
      for (const [key, vars] of [['filechg.sftpOpen', { name: 'galatawave' }], ['filechg.passwordUnlocked', { name: 'galatawave' }],
        ['filechg.viewMade', { name: 'galatawave' }], ['filechg.sshReload', {}], ['filechg.other', {}]]) {
        assert.ok(page.includes(say(key, vars)), `${key}: ${page}`);
      }
      assert.ok(noHostWords(page), page);
    } finally { await cleanup(); }
  });
}

// D-053 (14 Dec 2026, S3): new sign-ins are closed before the sessions are
// ended; a session that could not be ended leaves an incomplete closing. The
// screen shows access neither as open nor as fully closed: the administrator
// reads the account and the command, a customer or a reseller that the
// provider ends it, then saves again (the save stays possible).
async function setBox(index, checked) {
  const box = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'checkbox')[index];
  await act(async () => { box.props.onChange({ target: { checked } }); await settled(); });
}
const closings = [
  { closing: 'sign_in', enabled: false, ssh: false, left: 'closingLeft' },
  { closing: 'command_line', enabled: true, ssh: false, left: 'commandLineLeft' },
];
for (const locale of ['en', 'tr']) {
  const say = fill(locale);
  test(`${locale}: a closing not finished on the server is shown as such to each role, and saving again stays possible`, async () => {
    for (const c of closings) {
      for (const isAdmin of [false, true]) {
        await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin }, view({ enabled: c.enabled, ssh: c.ssh, closing: c.closing }), locale);
        try {
          const page = all();
          if (isAdmin) {
            assert.ok(page.includes(say(`adminNext.access.${c.left}`, { account: 'galatawave' })), page);
            // Review SF7: the command ends the site's own programs too, which
            // a sign-in session's ending does not.
            assert.ok(page.includes('sudo pkill -KILL -u galatawave') && !page.includes('loginctl'), page);
          } else {
            assert.ok(page.includes(say(`fileAccess.${c.left}`)), page);
            assert.ok(noHostWords(page) && !/loginctl|pkill/.test(page), `a customer read a command: ${page}`);
          }
          assert.equal(button(say('fileAccess.review')).props.disabled, false, 'the same setting cannot be saved again');
        } finally { await cleanup(); }
      }
    }
  });

  test(`${locale}: a change whose open session could not be ended says which closing applies and who ends it, never "saved"`, async () => {
    for (const c of closings) {
      for (const isAdmin of [false, true]) {
        const post = () => Response.json({ preview: true, refusal: '', detail: '', changes: [] });
        const put = () => Response.json({ success: false, incomplete: 'sessions_open', incomplete_closed: c.closing, changes: [], warnings: [],
          detail: isAdmin ? 'an open sign-in session of the account could not be ended: process 4242' : undefined,
          state: view({ enabled: c.enabled, closing: c.closing }).state });
        globalThis.__fv.toasts = [];
        await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin }, view({ enabled: true, ssh: !c.enabled ? false : true }), locale, { post, put });
        try {
          if (c.closing === 'sign_in') await setBox(0, false);
          else await setBox(1, false);
          await click(button(say('fileAccess.review')));
          await click(button(say('fileAccess.apply')));
          const want = isAdmin
            ? say(`adminNext.access.incomplete.${c.closing}`, { account: 'galatawave' })
            : say(`fileAccess.incomplete.${c.closing}`);
          const page = all();
          assert.ok(page.includes(want), page);
          // On the page, and no "saved" or "closed" pop-up.
          assert.deepEqual(globalThis.__fv.toasts, [], JSON.stringify(globalThis.__fv.toasts));
          if (!isAdmin) assert.ok(noHostWords(page) && !/loginctl|process 4242/.test(page), page);
          else assert.ok(page.includes('sudo loginctl terminate-user galatawave'), page);
        } finally { await cleanup(); }
      }
    }
  });
}

// The lab's F15 (alpha.169, 14 Dec 2026): a closing whose access folder could
// not be removed yet showed two sentences at once to a customer; the
// administrator was told to end the account's programs when the Agent's
// reason was a folder larger than one pass removes. One sentence at a time,
// the change's own; the administrator's follows the Agent's reason. The
// change runs in the panel's progress window, so the page does not say
// "Access is open." while a closing is being applied.
const walkBounds = readFileSync(new URL('../../cmd/agent/tree_walk_linux.go', import.meta.url), 'utf8');
for (const locale of ['en', 'tr']) {
  const say = fill(locale);
  test(`${locale}: a closing that left the access folder says one sentence, the administrator’s by the Agent’s reason`, async () => {
    assert.ok(walkBounds.includes('"the folder holds more entries than one walk goes through"'), 'the Agent’s reason changed');
    const folder = '/var/lib/celikpanel/access/galatawave';
    const reasons = {
      large: `remove ${folder}/tmp: the folder holds more entries than one walk goes through`,
      busy: `remove ${folder}: device or resource busy`,
    };
    for (const [why, detail] of Object.entries(reasons)) {
      for (const isAdmin of [false, true]) {
        let stepsAtChange = null;
        // The server's state: open, then (read again after the change) a closing not finished.
        const served = view({ enabled: true });
        const post = () => Response.json({ preview: true, refusal: '', detail: '', changes: [] });
        const put = () => {
          stepsAtChange = JSON.stringify(globalThis.operationSteps ?? []);
          Object.assign(served, view({ enabled: false, closing: 'sign_in' }));
          return Response.json({ success: true, changes: isAdmin ? [{ kind: 'view', target: folder, action: 'keep', detail }] : [{ kind: 'view', action: 'keep' }],
            warnings: ['root_left'], state: served.state });
        };
        globalThis.operationSteps = [];
        await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin }, served, locale, { post, put });
        try {
          await setBox(0, false);
          await click(button(say('fileAccess.review')));
          await click(button(say('fileAccess.apply')));
          const page = all();
          const left = isAdmin ? say('adminNext.access.closingLeft', { account: 'galatawave' }) : say('fileAccess.closingLeft');
          assert.ok(!page.includes(left), `two sentences: ${page}`);
          if (!isAdmin) {
            assert.ok(page.includes(say('fileAccess.warn.root_left')), page);
          } else if (why === 'large') {
            assert.ok(page.includes(say('adminNext.access.rootLeftLarge', { account: 'galatawave', folder })), page);
            assert.ok(!/pkill|ps -u/.test(page), page);
          } else {
            assert.ok(page.includes(say('adminNext.access.rootLeft', { account: 'galatawave', folder })), page);
          }
          assert.ok(stepsAtChange?.includes(say('fileAccess.applyingStep')), `the change was sent outside the progress window: ${stepsAtChange}`);
        } finally { await cleanup(); }
      }
    }
  });
}

test('the sentences exist in both languages with the same holes; the earlier layout’s sentences are gone', () => {
  const holes = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join();
  for (const key of ['conndet.stepFolderOptional', 'conndet.viewDetached', 'conndet.viewDetachedAdmin', 'conndet.viewRefused', 'conndet.askProvider',
    'conndet.viewRefusedAdmin.view_failed', 'conndet.viewRefusedAdmin.view_group_shared', 'conndet.viewRefusedAdmin.view_unit_owner',
    'conndet.viewRefusedAdmin.view_name_invalid',
    'fileAccess.incomplete.sign_in', 'fileAccess.incomplete.command_line', 'adminNext.access.incomplete.sign_in', 'adminNext.access.incomplete.command_line',
    'fileAccess.closingLeft', 'fileAccess.commandLineLeft', 'adminNext.access.closingLeft', 'adminNext.access.commandLineLeft',
    'fileAccess.warn.root_left', 'adminNext.access.rootLeft']) {
    assert.ok(enScreens[key] && trScreens[key], key);
    assert.equal(holes(trScreens[key]), holes(enScreens[key]), key);
  }
  // Review SF7: what keeps the access folder busy includes the site's own
  // programs, and the administrator's action ends them (a session's ending
  // does not); each says that they start again by themselves.
  for (const key of ['adminNext.access.closingLeft', 'adminNext.access.commandLineLeft', 'adminNext.access.rootLeft']) {
    assert.match(enScreens[key], /PHP, applications or scheduled tasks/, key);
    assert.match(trScreens[key], /PHP’si, uygulamaları veya zamanlanmış görevleri/, key);
    for (const text of [enScreens[key], trScreens[key]]) {
      assert.match(text, /sudo pkill -KILL -u \{account\}/, key);
      assert.doesNotMatch(text, /loginctl/, key);
    }
  }
  // A login that could not sign in: only the administrator's form names the
  // server's programs.
  for (const text of [enScreens['err.FTP_LOGIN_REFUSED.no_sign_in'], trScreens['err.FTP_LOGIN_REFUSED.no_sign_in']]) {
    assert.doesNotMatch(text, /vsftpd|SSH|sshd/, text);
  }
  for (const text of [enScreens['err.FTP_LOGIN_REFUSED.no_sign_in_admin'], trScreens['err.FTP_LOGIN_REFUSED.no_sign_in_admin']]) {
    assert.match(text, /vsftpd/, text);
  }
  // A customer's sentences name no unit, no host path and no command.
  for (const key of ['conndet.viewDetached', 'conndet.viewRefused', 'conndet.askProvider', 'err.FILE_ACCESS_REFUSED',
    'fileAccess.incomplete.sign_in', 'fileAccess.incomplete.command_line', 'fileAccess.closingLeft', 'fileAccess.commandLineLeft', 'fileAccess.warn.root_left',
    ...Object.keys(enScreens).filter((name) => name.startsWith('err.FILE_ACCESS_REFUSED.'))]) {
    for (const text of [enScreens[key], trScreens[key]]) assert.doesNotMatch(text, /systemctl|celikpanel-files|\/var\/|\/etc\/|named below|adı geçen/, key);
  }
  // One layout: no "/ is closed", no required folder step, no kept account.
  for (const key of ['conndet.folderRoot', 'fileAccess.recipe.step4', 'conndet.layoutKept', 'conndet.viewFailedAdmin', 'filechg.jailUpdateOwn',
    'err.FILE_ACCESS_REFUSED.view_failed', 'dashboard.audit.action.file_access.view_moved']) {
    assert.equal(enScreens[key], undefined, key);
    assert.equal(trScreens[key], undefined, key);
  }
  for (const [key, text] of [...Object.entries(enScreens), ...Object.entries(trScreens)]) {
    if (key.startsWith('conndet.') || key.startsWith('filechg.')) assert.doesNotMatch(text, /numarası|under its number|earlier name|eski adıyla/, key);
  }
  assert.match(enScreens['conndet.stepFolderOptional'], /^Optional: /);
  assert.match(trScreens['conndet.stepFolderOptional'], /^İsteğe bağlı: /);
  assert.match(enScreens['fileAccess.desc'], /only this site’s folder/);
  assert.match(trScreens['fileAccess.desc'], /yalnız bu sitenin klasörünü/);
  assert.doesNotMatch(enScreens['fileAccess.sshHint'], /subscription/);
  assert.doesNotMatch(trScreens['fileAccess.sshHint'], /abonelik/);
});
