import { readFileSync } from 'node:fs';
import ts from 'typescript';

// The list of languages and the two small readers of texts (src/i18n/languages.ts,
// fill.ts, routeWords.ts) and the saving parts' words, compiled for a test that maps a screen's imports by
// hand: always the shipped modules. languageModule('./routeWords.ts') is the
// module's address; undefined for any other specifier.
const modules = {};
export function languageModule(specifier) {
  const name = /(?:^|\/)(languages|fill|routeWords|saveWords\/en|saveWords\/tr)(?:\.ts)?$/.exec(specifier)?.[1];
  if (!name) return undefined;
  if (!modules[name]) {
    const source = ts.transpileModule(readFileSync(new URL(`../../src/i18n/${name}.ts`, import.meta.url), 'utf8'), {
      compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 },
    }).outputText.replace(/from ['"]([^'"]+)['"]/g, (_, path) => `from '${languageModule(path)}'`);
    modules[name] = 'data:text/javascript;base64,' + Buffer.from(source).toString('base64');
  }
  return modules[name];
}
