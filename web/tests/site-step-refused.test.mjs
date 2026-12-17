// R4c6 (17 Dec 2026, the re-read's N3): a step the server refused to start with a site's account
// (SITE_STEP_REFUSED, internal/transport/site_step_refused.go) is a server prerequisite, the
// administrator's, with the server's whole line, in English and Turkish, in D-024's order: the
// reason, who acts, the next action, how it goes on. The screens that show it (the WordPress
// tools, a cPanel import's database) word it around the line instead of showing the bare text.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSiteStepScreens as en } from '../src/i18n/screens/siteStep/en.ts';
import { trSiteStepScreens as tr } from '../src/i18n/screens/siteStep/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('a refused step is worded in both languages, the administrator’s, in D-024’s order', () => {
    assert.deepEqual(Object.keys(tr).sort(), Object.keys(en).sort());
    const keys = ['err.SITE_STEP_REFUSED', 'err.SITE_STEP_REFUSED.admin', 'err.SITE_PHP_SERVICE_FAILED.step_refused',
        'runtime.reason.step_refused', 'svcapps.reason.step_refused', 'import.detail.stepRefused'];
    for (const [lang, words, who, next] of [['en', en, /Who acts: (you, )?the server’s administrator/, /Next: /], ['tr', tr, /Kim işlem yapar: (siz, )?sunucunun yöneticisi/, /Sonraki adım: /]]) {
        for (const key of keys) {
            const text = words[key];
            assert.ok(text, `${lang}: ${key} is missing`);
            assert.match(text, who, `${lang}: ${key} does not name the administrator`);
            assert.ok(text.search(who) < text.search(next), `${lang}: ${key}: who acts does not come before the next action`);
            assert.ok(text.search(who) > 0, `${lang}: ${key}: the reason does not come first`);
            for (const wrong of [/exit status/, /MariaDB/, /fix the line named below/]) {
                assert.doesNotMatch(text, wrong, `${lang}: ${key} words it as something else`);
            }
        }
        // the administrator reads the server's own line, whole
        assert.match(words['err.SITE_STEP_REFUSED.admin'], /\{line\}/);
        assert.match(words['import.detail.stepRefused'], /\{line\}$/);
        assert.doesNotMatch(words['err.SITE_STEP_REFUSED'], /\{line\}/, `${lang}: a customer must not read the server's line`);
    }
    assert.match(en['err.SITE_STEP_REFUSED'], /Websites that run keep running/);
    assert.match(tr['err.SITE_STEP_REFUSED'], /Çalışan web siteleri çalışmaya devam eder/);
});

test('the screens word a refused step around the server’s line', () => {
    const wp = read('../src/components/WordPressToolsPanel.tsx');
    assert.match(wp, /op\.code !== 'SITE_STEP_REFUSED'/);
    assert.match(wp, /t\('err\.SITE_STEP_REFUSED\.admin', \{ line: op\.detail \}\) : t\('err\.SITE_STEP_REFUSED'\)/);
    assert.match(wp, /who=\{whoWord\(t, 'administrator'\)\}/);
    const imp = read('../src/components/ImportPage.tsx');
    assert.match(imp, /s\.code === 'SITE_STEP_REFUSED' && s\.detail\.startsWith\(stepRefusedPrefix\)/);
    assert.match(imp, /t\('import\.detail\.stepRefused', \{ line: s\.detail\.slice\(stepRefusedPrefix\.length\) \}\)/);
    assert.match(imp, /\{stepDetailText\(s, t\)\}/);
});
