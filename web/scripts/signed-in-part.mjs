// The signed-in part of the build (19 December 2026), read from Vite's manifest.
// Used by check-bundle-budget.mjs and by tests/signed-in-part.test.mjs.
//
// The signed-in part is src/SignedIn.tsx and what it imports statically: the
// signed-in frame, the component operation provider, the first-run redirect and
// the routes. App.tsx fetches it lazily when a verified session's pages are
// drawn, and every route is fetched from it, so every route is loaded after it.
//
// The rule, proved here from the manifest: a file is counted in the signed-in
// part only when the part's own module imports it statically (the part cannot
// run before the file is there) and nothing fetched without the part loads it;
// a lazily loaded part is measured beyond the signed-in part only when every
// file that can fetch it is loaded only after the part. Everything else is
// measured as before, beyond the boot path alone. The part is fetched in one
// place, the boot path, and never imported statically; and a part fetched
// without it must not import one of its modules (that would load the signed-in
// part's bytes outside the one loader).
//
// Kural (manifestten kanıtlanır): bir dosya yalnız src/SignedIn.tsx onu statik
// olarak içe aktarıyor ve bölüm olmadan getirilen hiçbir şey onu yüklemiyorsa
// oturum bölümüne sayılır; tembel bir parça yalnız onu getirebilen her dosya
// bölümden sonra yüklendiğinde bölümün ötesinde ölçülür. Bölüm tek yerden, açılış
// yolundan getirilir; bölüm olmadan getirilen parça onun modüllerini içe aktaramaz.
import { readFileSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';

export const SIGNED_IN_PART_SOURCE = 'src/SignedIn.tsx';
// The modules the part exists for. None of them may be reached statically by a
// part that is fetched without the signed-in part.
// Bölümün var olma nedeni olan modüller.
export const SIGNED_IN_PART_MODULES = [
  'src/SignedIn.tsx',
  'src/components/Layout.tsx',
  'src/components/ComponentOperation.tsx',
  'src/components/ServerSetupGate.tsx',
];

export function signedInPartGraph(manifest, { entryKey, partSource = SIGNED_IN_PART_SOURCE, partModulesReachedBy = () => [] }) {
  const failures = [];
  const closures = new Map();
  const closure = (key) => {
    if (closures.has(key)) return closures.get(key);
    const files = new Set();
    const seen = new Set();
    const walk = (k) => {
      if (seen.has(k)) return;
      seen.add(k);
      const item = manifest[k];
      if (!item) throw new Error(`signed-in part: missing manifest node ${k}`);
      if (item.file?.endsWith('.js')) files.add(item.file);
      for (const imported of item.imports ?? []) walk(imported);
    };
    walk(key);
    closures.set(key, files);
    return files;
  };
  const filesOf = (keys) => {
    const files = new Set();
    for (const key of keys) for (const file of closure(key)) files.add(file);
    return files;
  };

  const base = closure(entryKey);
  const partKey = Object.keys(manifest).find((key) => manifest[key].src === partSource);
  if (!partKey || !manifest[partKey].isDynamicEntry) {
    failures.push(`${partSource} is not a lazily loaded part of the build`);
    return { base, partFiles: new Set(), afterPart: new Set(), failures };
  }
  const partClosure = new Set([...closure(partKey)].filter((file) => !base.has(file)));

  const importersOf = new Map();
  for (const item of Object.values(manifest)) {
    for (const target of item.dynamicImports ?? []) {
      if (!importersOf.has(target)) importersOf.set(target, new Set());
      if (item.file) importersOf.get(target).add(item.file);
    }
  }

  // The one place that loads the part: the boot path, lazily, never statically.
  const loaders = [...(importersOf.get(partKey) ?? [])];
  if (loaders.length === 0) failures.push(`${partSource} is fetched from nowhere`);
  for (const loader of loaders) {
    if (!base.has(loader)) failures.push(`${partSource} is fetched by ${loader}, which is not on the boot path`);
  }
  for (const [key, item] of Object.entries(manifest)) {
    if ((item.imports ?? []).includes(partKey)) failures.push(`${item.src ?? key} imports ${partSource} statically`);
  }
  if (base.has(manifest[partKey].file)) failures.push(`${partSource} is on the boot path`);

  // Grow from the part: a lazy part whose every fetching file belongs to the
  // part or to a part already found. Then drop any whose fetching file can also
  // be loaded without the part, until nothing changes.
  const dynamicEntries = Object.keys(manifest).filter((key) => manifest[key].isDynamicEntry && key !== partKey);
  const afterPart = new Set();
  for (let changed = true; changed;) {
    changed = false;
    const reached = new Set([...partClosure, ...filesOf(afterPart)]);
    for (const key of dynamicEntries) {
      if (afterPart.has(key)) continue;
      const importers = [...(importersOf.get(key) ?? [])];
      if (importers.length > 0 && importers.every((file) => reached.has(file) && !base.has(file))) {
        afterPart.add(key);
        changed = true;
      }
    }
  }
  let outside = new Set();
  for (let changed = true; changed;) {
    changed = false;
    outside = new Set([...base, ...filesOf(dynamicEntries.filter((key) => !afterPart.has(key)))]);
    for (const key of [...afterPart]) {
      if ([...(importersOf.get(key) ?? [])].some((file) => outside.has(file))) {
        afterPart.delete(key);
        changed = true;
      }
    }
  }

  // A file that something fetched without the part loads too is not counted
  // in the part: those parts and the routes are charged for it, as before.
  const partFiles = new Set([...partClosure].filter((file) => !outside.has(file)));

  for (const key of dynamicEntries) {
    if (afterPart.has(key)) continue;
    const source = manifest[key].src;
    const reached = source ? partModulesReachedBy(source) : [];
    if (reached.length > 0) {
      failures.push(`${source} is fetched without the signed-in part but imports ${reached.join(', ')} statically`);
    }
  }

  return { base, partFiles, afterPart, failures };
}

// Which of the part's modules a source file reaches through static imports.
// The same walk as tests/boot-copy-contract.test.mjs: relative imports, not
// `import type`, not import().
// Bir kaynak dosyanın statik içe aktarmalarla ulaştığı bölüm modülleri.
export function staticPartModuleReach(webDir, partModules = SIGNED_IN_PART_MODULES) {
  const wanted = new Set(partModules);
  const cache = new Map();
  const resolve = (fromFile, specifier) => {
    if (!specifier.startsWith('.')) return null;
    const base = join(fromFile, '..', specifier);
    const candidates = /\.(tsx?|css)$/.test(base) ? [base] : [`${base}.tsx`, `${base}.ts`, join(base, 'index.tsx'), join(base, 'index.ts')];
    for (const candidate of candidates) {
      try {
        if (statSync(candidate).isFile()) return candidate;
      } catch {
        /* not this one */
      }
    }
    return null;
  };
  const name = (file) => relative(webDir, file).replaceAll('\\', '/');
  return (source) => {
    if (cache.has(source)) return cache.get(source);
    const seen = new Set();
    const found = new Set();
    const walk = (file) => {
      if (seen.has(file) || file.endsWith('.css')) return;
      seen.add(file);
      if (wanted.has(name(file))) found.add(name(file));
      let text;
      try {
        text = readFileSync(file, 'utf8');
      } catch {
        return;
      }
      for (const m of text.matchAll(/^(?:import|export)\s+(?!type\b)[\s\S]*?from\s+'([^']+)'/gm)) {
        const resolved = resolve(file, m[1]);
        if (resolved) walk(resolved);
      }
      for (const m of text.matchAll(/^import\s+'([^']+)'/gm)) {
        const resolved = resolve(file, m[1]);
        if (resolved) walk(resolved);
      }
    };
    walk(join(webDir, source));
    const result = [...found].sort();
    cache.set(source, result);
    return result;
  };
}
