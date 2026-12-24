// alpha.107 (D-038 §16): an audit row says what it was about: the component,
// from and to, what was confirmed, a version's security support.
// Denetim satırı neyle ilgili olduğunu söyler.
import assert from 'node:assert/strict';
import test from 'node:test';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { apiErrorURL, compileSource, dataModule } from './fixtures/shared-layer.mjs';
import { enLifecycleScreens } from '../src/i18n/screens/lifecycle/en.ts';
import { trLifecycleScreens } from '../src/i18n/screens/lifecycle/tr.ts';

const componentNameURL = compileSource('lib/componentName.ts', () => { throw new Error('componentName imports nothing at run time'); });
const { auditDetailParts } = await import(compileSource('lib/auditAction.ts', (specifier) => {
  if (specifier.endsWith('/componentName')) return componentNameURL;
  throw new Error('unexpected import ' + specifier);
}));
const labelIn = (words) => (key) => words['life.audit.key.' + key] ?? key;

test('a site PHP change says from and to, its support and the confirmation', () => {
  const parts = auditDetailParts({
    site: 'shop.example', component: 'php-fpm', from: '8.4', to: '8.1',
    support: 'unsupported', support_until: '2025-12-31', confirmed_unsupported: true,
  }, labelIn(enLifecycleScreens));
  assert.deepEqual(parts, ['php-fpm', '8.4 → 8.1', 'site: shop.example', 'security support: unsupported', 'fixes until: 2025-12-31', 'confirmed a version without security fixes']);
});

test('an install says the packages that were confirmed, in Turkish too; nothing empty is said', () => {
  const parts = auditDetailParts({ component: 'phpmyadmin', confirmed_installs: ['php8.4-common', 'php8.4-xml'], php_version: '', rolled_back: false, operation: 'service_install' }, labelIn(trLifecycleScreens));
  assert.deepEqual(parts, ['phpmyadmin', 'onaylanan paketler: php8.4-common, php8.4-xml']);
  assert.deepEqual(auditDetailParts(null, labelIn(enLifecycleScreens)), []);
  assert.deepEqual(auditDetailParts(['x'], labelIn(enLifecycleScreens)), []);
});

test('a plan’s rights and limits are said in words, never as "[object Object]" (24 Dec 2026)', async () => {
  const rightsURL = compileSource('lib/rights.ts', (specifier) => {
    if (specifier.endsWith('/apiError')) return apiErrorURL;
    if (specifier.endsWith('/decimal.ts')) return compileSource('lib/decimal.ts', () => { throw new Error('decimal imports nothing'); });
    if (specifier.endsWith('/readyPlans')) return dataModule('export const planText = (name) => name;');
    throw new Error('lib/rights.ts imports ' + specifier);
  });
  const { auditDetailLabel, auditDetailWords } = await import(compileSource('lib/auditDetails.ts', () => rightsURL));
  for (const catalogue of [enScreens, trScreens]) {
    const t = (key, vars = {}) => (catalogue[key] ?? key).replace(/\{(\w+)\}/g, (_, name) => String(vars[name] ?? ''));
    const parts = auditDetailParts({
      max_domains: 5, max_databases: 0, disk_quota_mb: 10240,
      rights: { all_permissions: false, all_software: true, permissions: ['mail', 'cron'], software: null },
      ceilings: { 'php.memory_limit_mb': 256, 'cron.max_jobs': 10 },
      limits_to: { max_domains: 3, traffic_quota_mb: 0 }, rights_added: ['permission:backups'], later: { deep: { deeper: 1 } },
    }, auditDetailLabel(t), auditDetailWords(t));
    const text = parts.join(' · ');
    assert.ok(!text.includes('[object'), text);
    for (const said of [`${t('rights.qty.domains')}: 5`, `${t('rights.qty.databases')}: ${t('rights.unlimitedShort')}`, `${t('rights.qty.disk')}: 10 GB`,
      `${t('life.audit.key.rights')}: ${t('rights.summary.permissions', { n: 2 })} · ${t('rights.summary.allSoftware')}`,
      `${t('limits.key.php.memory_limit_mb')}: 256, ${t('limits.key.cron.max_jobs')}: 10`,
      `${t('life.audit.key.limits_to')}: ${t('rights.qty.domains')}: 3, ${t('rights.qty.traffic')}: ${t('rights.unlimitedShort')}`,
      `${t('life.audit.key.rights_added')}: ${t('rights.perm.backups')}`, 'later: deep: deeper: 1']) {
      assert.ok(text.includes(said), `${said} not in ${text}`);
    }
  }
});
