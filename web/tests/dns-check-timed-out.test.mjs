// 25 December 2026: the DNS program did not answer in time. Every language the
// panel offers has the sentence for a request that wrote nothing and the one
// for a request that may have, and only the first says that nothing was done.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const files = {
  en: ['../src/i18n/screens/errors/en.ts', /created, changed and deleted nothing/, /same button/],
  tr: ['../src/i18n/screens/errors/tr.ts', /oluşturmadı, değiştirmedi ve silmedi/, /aynı düğmeye/],
  es: ['../src/i18n/more/es/screens.ts', /no creó, cambió ni eliminó nada/, /el mismo botón/],
  de: ['../src/i18n/more/de/screens.ts', /nichts erstellt, geändert oder gelöscht/, /dieselbe Schaltfläche/],
};
const go = readFileSync(new URL('../../cmd/panel/dns_readiness_timeout.go', import.meta.url), 'utf8');

test('the DNS check that ran out of time has its words in every offered language', () => {
  assert.match(go, /errCodeDNSCheckTimedOut = "DNS_CHECK_TIMED_OUT"/);
  assert.match(go, /dnsCheckTimedOutNothingChanged = "nothing_changed"/);
  for (const [language, [path, nothing, press]] of Object.entries(files)) {
    const lines = readFileSync(new URL(path, import.meta.url), 'utf8').split('\n');
    const plain = lines.find((line) => line.includes("'err.DNS_CHECK_TIMED_OUT':"));
    const unchanged = lines.find((line) => line.includes("'err.DNS_CHECK_TIMED_OUT.nothing_changed':"));
    assert.ok(plain && unchanged, language);
    assert.match(unchanged, nothing, language);
    assert.match(unchanged, press, language);
    assert.doesNotMatch(plain, nothing, language);
  }
});
