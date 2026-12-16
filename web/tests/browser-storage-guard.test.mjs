import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';
import test from 'node:test';
import ts from 'typescript';
import { compileSource } from './fixtures/shared-layer.mjs';

// First-day corrections (16 December 2026), item 4: with site data blocked in the browser, reaching localStorage or
// sessionStorage throws (SecurityError). The theme preference was read without a guard, so the whole page showed
// "unexpected error" before anything was drawn. Every storage use now sits inside a try block or goes through the
// one helper, lib/browserStorage.ts. Test values only.

const src = fileURLToPath(new URL('../src/', import.meta.url));
const browserStorageURL = compileSource('lib/browserStorage.ts', (specifier) => { throw new Error(`browserStorage imports ${specifier}`); });
const storage = await import(browserStorageURL);
const theme = await import(compileSource('theme/ThemeProvider.tsx', (specifier) => {
  if (specifier === '../lib/browserStorage') return browserStorageURL;
  throw new Error(`ThemeProvider imports ${specifier}`);
}));

// A browser that blocks site data: reaching either storage throws.
function blockSiteData() {
  const saved = {};
  for (const name of ['localStorage', 'sessionStorage']) {
    saved[name] = Object.getOwnPropertyDescriptor(globalThis, name);
    Object.defineProperty(globalThis, name, { configurable: true, get() { throw new Error('SecurityError: access is denied for this document'); } });
  }
  return () => {
    for (const name of ['localStorage', 'sessionStorage']) {
      if (saved[name]) Object.defineProperty(globalThis, name, saved[name]);
      else delete globalThis[name];
    }
  };
}

test('with site data blocked, the theme reads as "system" and the style as the default, and nothing throws', () => {
  const restore = blockSiteData();
  try {
    assert.throws(() => globalThis.localStorage, /SecurityError/);
    assert.equal(theme.readStoredPreference(), 'system');
    assert.equal(theme.readStoredSkin(), 'celik');
    assert.equal(storage.storageArea('local'), null);
    assert.equal(storage.storageArea('session'), null);
    assert.equal(storage.storageGet('local', 'celikpanel.theme'), null);
    assert.equal(storage.storageSet('local', 'celikpanel.theme', 'dark'), false);
    assert.equal(storage.storageSet('session', 'x', 'y'), false);
  } finally {
    restore();
  }
});

test('a storage that refuses each call reads as empty and says a write did not happen', () => {
  const refusing = { getItem() { throw new Error('blocked'); }, setItem() { throw new Error('QuotaExceededError'); } };
  globalThis.localStorage = refusing;
  try {
    assert.equal(theme.readStoredPreference(), 'system');
    assert.equal(storage.storageGet('local', 'k'), null);
    assert.equal(storage.storageSet('local', 'k', 'v'), false);
  } finally {
    delete globalThis.localStorage;
  }
});

test('a working storage is read and written as before', () => {
  const store = new Map([['celikpanel.theme', 'dark']]);
  globalThis.localStorage = { getItem: (k) => (store.has(k) ? store.get(k) : null), setItem: (k, v) => store.set(k, v) };
  try {
    assert.equal(theme.readStoredPreference(), 'dark');
    store.set('celikpanel.theme', 'nonsense');
    assert.equal(theme.readStoredPreference(), 'system');
    assert.equal(storage.storageSet('local', 'celikpanel.theme', 'light'), true);
    assert.equal(store.get('celikpanel.theme'), 'light');
    assert.equal(storage.storageGet('local', 'missing'), null);
  } finally {
    delete globalThis.localStorage;
  }
});

// Where a storage use is allowed outside a try block, and why.
const allowedOutsideTry = new Map([
  // The getter is called by takeAutomaticReturn inside its own try block (offline/state.ts).
  ['offline/page.ts', ['takeAutomaticReturn(() => sessionStorage']],
  // Read inside the update record's async transaction (transactStoredRecord): a throw rejects that transaction,
  // which the provider already reads as an unread record, never the page's drawing. A storage event never fires
  // where site data is blocked.
  ['components/SystemUpdateOperation.tsx', ['legacyStorage: localStorage', 'mirrorStorage: localStorage', 'event.storageArea !== localStorage']],
]);

function sourceFiles(dir) {
  const files = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) files.push(...sourceFiles(path));
    else if (/\.tsx?$/.test(entry.name) && !entry.name.endsWith('.d.ts')) files.push(path);
  }
  return files;
}

function insideTryBlock(node) {
  for (let child = node, parent = node.parent; parent; child = parent, parent = parent.parent) {
    if (ts.isTryStatement(parent) && parent.tryBlock === child) return true;
    // A function runs later, outside the try block it is written in.
    if (ts.isFunctionLike(parent)) return false;
  }
  return false;
}

test('every use of localStorage or sessionStorage in web/src is inside a try block or in lib/browserStorage.ts', () => {
  const unguarded = [];
  let seen = 0;
  for (const file of sourceFiles(src)) {
    const name = relative(src, file).replaceAll('\\', '/');
    const text = readFileSync(file, 'utf8');
    if (!/\b(local|session)Storage\b/.test(text)) continue;
    const sourceFile = ts.createSourceFile(name, text, ts.ScriptTarget.Latest, true, name.endsWith('.tsx') ? ts.ScriptKind.TSX : ts.ScriptKind.TS);
    const visit = (node) => {
      if (ts.isIdentifier(node) && (node.text === 'localStorage' || node.text === 'sessionStorage')) {
        const parent = node.parent;
        // A name that is declared, not reached: an object key, a property in a type, an import.
        const declared = (ts.isPropertyAssignment(parent) || ts.isPropertySignature(parent) || ts.isPropertyDeclaration(parent)) && parent.name === node;
        if (!declared) {
          seen += 1;
          const line = text.split('\n')[sourceFile.getLineAndCharacterOfPosition(node.getStart()).line];
          const allowed = name === 'lib/browserStorage.ts'
            || insideTryBlock(node)
            || (allowedOutsideTry.get(name) || []).some((snippet) => line.includes(snippet));
          if (!allowed) unguarded.push(`${name}:${sourceFile.getLineAndCharacterOfPosition(node.getStart()).line + 1}: ${line.trim()}`);
        }
      }
      ts.forEachChild(node, visit);
    };
    visit(sourceFile);
  }
  assert.ok(seen > 30, `the scan saw ${seen} storage uses`);
  assert.deepEqual(unguarded, []);
});

test('the theme and the style read storage only through the helper', () => {
  const provider = readFileSync(join(src, 'theme/ThemeProvider.tsx'), 'utf8');
  assert.doesNotMatch(provider, /\blocalStorage\b/);
  assert.match(provider, /const stored = storageGet\('local', STORAGE_KEY\);/);
});
