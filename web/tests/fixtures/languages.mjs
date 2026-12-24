import { readFileSync } from 'node:fs';
import ts from 'typescript';

// The list of languages and the two small readers of texts (src/i18n/languages.ts,
// fill.ts, routeWords.ts), the decimal mark (src/lib/decimal.ts) and the saving parts' words, compiled for a test that maps a screen's imports by
// hand: always the shipped modules. languageModule('./routeWords.ts') is the
// module's address; undefined for any other specifier.
const modules = {};
export function languageModule(specifier) {
  const name = /(?:^|\/)(languages|fill|routeWords|saveWords\/en|saveWords\/tr|decimal)(?:\.ts)?$/.exec(specifier)?.[1];
  if (!name) return undefined;
  const file = name.endsWith('decimal') ? 'lib/decimal' : `i18n/${name}`;
  if (!modules[name]) {
    const source = ts.transpileModule(readFileSync(new URL(`../../src/${file}.ts`, import.meta.url), 'utf8'), {
      compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 },
    }).outputText.replace(/from ['"]([^'"]+)['"]/g, (_, path) => `from '${languageModule(path)}'`);
    modules[name] = 'data:text/javascript;base64,' + Buffer.from(source).toString('base64');
  }
  return modules[name];
}
