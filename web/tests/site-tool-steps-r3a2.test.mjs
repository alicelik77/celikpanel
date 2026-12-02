// R3a second part (2 Dec 2026): what the application catalogue and the WordPress
// tools say when a site's tool step could not be started inside the site's
// protection, or the site's memory or process limit ended it. Everyone's words
// name no unit and no command; only the administrator's carry the step's name
// and the journal command (with sudo, the C11 rule).
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSiteToolStepsScreens } from '../src/i18n/screens/siteToolSteps/en.ts';
import { trSiteToolStepsScreens } from '../src/i18n/screens/siteToolSteps/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const both = [enSiteToolStepsScreens, trSiteToolStepsScreens];
const administratorKeys = ['err.APP_STEP_NOT_STARTED.administrator', 'wpt.toolNotStartedAdmin'];

test('the part has the same keys and placeholders in both languages and names no other product', () => {
  assert.deepEqual(Object.keys(trSiteToolStepsScreens).sort(), Object.keys(enSiteToolStepsScreens).sort());
  for (const [key, en] of Object.entries(enSiteToolStepsScreens)) {
    const want = [...en.matchAll(/\{([a-z_]+)\}/g)].map((m) => m[1]).sort();
    const got = [...trSiteToolStepsScreens[key].matchAll(/\{([a-z_]+)\}/g)].map((m) => m[1]).sort();
    assert.deepEqual(got, want, `${key} keeps its placeholders`);
    for (const text of [en, trSiteToolStepsScreens[key]]) {
      assert.ok(!/cPanel|Plesk|aaPanel|DirectAdmin|CyberPanel|Virtualmin|Webmin/.test(text), `${key}: ${text}`);
    }
  }
});

test('every code the server sends has its sentence, and the catalogue\'s carry the application', () => {
  const panel = read('../../cmd/panel/app_catalog_handlers.go');
  for (const code of ['APP_STEP_NOT_STARTED', 'APP_STEP_SITE_MEMORY', 'APP_STEP_SITE_TASKS']) {
    assert.ok(panel.includes(`"${code}"`), code);
    for (const words of both) assert.ok(words[`err.${code}`].includes('{app}'), code);
  }
  const contracts = read('../../internal/transport/site_tools_contracts.go');
  for (const code of ['WORDPRESS_TOOL_NOT_STARTED', 'WORDPRESS_SITE_MEMORY_LIMIT', 'WORDPRESS_SITE_TASK_LIMIT']) {
    assert.ok(contracts.includes(`"${code}"`), code);
    for (const words of both) assert.ok(words[`err.${code}`], code);
  }
});

test('everyone\'s words name no unit or command; the administrator\'s name the step and the journal with sudo', () => {
  for (const words of both) {
    for (const [key, text] of Object.entries(words)) {
      if (administratorKeys.includes(key)) {
        assert.ok(text.includes('sudo journalctl -u {unit}'), `${key}: ${text}`);
        continue;
      }
      assert.ok(!/\{unit\}|celiktool|systemctl|journalctl|sudo/.test(text), `${key}: ${text}`);
    }
  }
});

test('the WordPress screen shows the step\'s sentence and the administrator\'s line only with the unit it was given', () => {
  const screen = read('../src/components/WordPressToolsPanel.tsx');
  assert.ok(screen.includes("const WP_STEP_CODES = ['WORDPRESS_TOOL_NOT_STARTED', 'WORDPRESS_SITE_MEMORY_LIMIT', 'WORDPRESS_SITE_TASK_LIMIT'];"));
  assert.ok(screen.includes("if (code !== 'WORDPRESS_TOOL_NOT_STARTED' || !unit) return null;"));
  assert.ok(screen.includes('<OperationGuidance op={latest} toolUnit={value.tool_unit} />'));
  assert.ok(screen.includes('<ToolUnitLine code={s.code} unit={value.tool_unit} />'));
  const handler = read('../../cmd/panel/wordpress_tools_handlers.go');
  assert.ok(handler.includes('if siteID <= 0 || !callerIsAdministrator(r) {'));
});
