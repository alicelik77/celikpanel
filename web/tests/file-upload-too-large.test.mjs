// alpha.159: a file larger than the file manager's Upload takes gets a clear
// answer. Before, a file between the Agent's 10 MiB and about 12 MiB ended in
// the generic internal error, a larger one in the "name" error. Now the screen
// says it before reading or sending the file, and maps the Panel's refusal
// code (FILE_TOO_LARGE) to the same words: larger than the Upload button takes
// (10 MB); upload it over SFTP.
// Yükle düğmesinin aldığından büyük dosya: göndermeden önce açıkça söylenir.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enSitesScreens } from '../src/i18n/screens/sites/en.ts';
import { trSitesScreens } from '../src/i18n/screens/sites/tr.ts';

const icons = ['AlertTriangle', 'Folder', 'File', 'ChevronRight', 'ChevronUp', 'RefreshCw', 'Trash2', 'Edit', 'Download', 'Upload', 'X', 'FolderPlus', 'FilePlus', 'Check', 'Save', 'Info'];
const stub = dataModule(`
  import React from '${reactURL}';
  ${icons.map((name) => `export const ${name} = () => null;`).join('\n')}
  const i18n = { t: (key) => key, locale: 'en' };
  export const useI18n = () => i18n;
  export const useNavigate = () => () => true;
  export const showToast = (kind, text) => { (globalThis.toasts ??= []).push(kind + ':' + text); };
  export const formatDateTime = (value) => String(value);
`);
const shared = sharedLayer(stub);
const { DomainFileManager } = await import(shared.compile('components/DomainFileManager.tsx'));

const MiB = 1024 * 1024;
let tree;
let posts = [];
let reads = 0;
const originalFetch = globalThis.fetch;
const settle = () => new Promise((resolve) => setTimeout(resolve, 15));
async function mount(postAnswer) {
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  globalThis.toasts = [];
  posts = [];
  reads = 0;
  globalThis.FileReader = class {
    readAsDataURL() { reads++; this.result = 'data:application/octet-stream;base64,AAAA'; setTimeout(() => this.onload?.(), 0); }
  };
  globalThis.fetch = async (input, init = {}) => {
    if (init.method === 'POST') { posts.push(JSON.parse(init.body)); return postAnswer(); }
    return new Response(JSON.stringify({ files: [] }), { status: 200, headers: { 'Content-Type': 'application/json' } });
  };
  await act(async () => { tree = Renderer.create(React.createElement(DomainFileManager, { domainId: 1, domainName: 'site.example' })); });
  await act(async () => { await settle(); });
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.document;
  delete globalThis.FileReader;
}
const choose = async (file) => {
  const input = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'file')[0];
  await act(async () => { await input.props.onChange({ target: { files: [file], value: 'C:\\fakepath\\' + file.name } }); await settle(); });
};

test('the words say the limit and SFTP in both languages', () => {
  assert.match(enSitesScreens['files.uploadTooLarge'], /larger than the Upload button takes \(10 MB\).*SFTP/);
  assert.match(trSitesScreens['files.uploadTooLarge'], /Yükle düğmesinin aldığından büyük \(10 MB\).*SFTP/);
});

test('a file over 10 MB is refused on the screen before it is read or sent', async () => {
  await mount(() => new Response('{}', { status: 200 }));
  try {
    for (const size of [10 * MiB, 11 * MiB, 13 * MiB]) {
      globalThis.toasts = [];
      await choose({ name: 'big.bin', size });
      assert.deepEqual(globalThis.toasts, ['error:files.uploadTooLarge'], String(size));
    }
    assert.equal(reads, 0, 'the file was read');
    assert.equal(posts.length, 0, 'the file was sent');
    // A file within the limit is still sent.
    await choose({ name: 'small.bin', size: 10 * MiB - 2 });
    assert.equal(posts.length, 1);
    assert.equal(posts[0].action, 'upload');
  } finally { await unmount(); }
});

test('the Panel\'s FILE_TOO_LARGE refusal reads as the same words', async () => {
  await mount(() => new Response(JSON.stringify({ error: 'This file is larger than the Upload button takes (10 MB)', code: 'FILE_TOO_LARGE' }), { status: 413, headers: { 'Content-Type': 'application/json' } }));
  try {
    await choose({ name: 'small.bin', size: 1024 });
    assert.equal(posts.length, 1);
    assert.deepEqual(globalThis.toasts, ['error:files.uploadTooLarge']);
  } finally { await unmount(); }
});
