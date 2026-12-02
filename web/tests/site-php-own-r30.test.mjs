// R3-0 fix round (2 Dec 2026): what the screens say of a site whose PHP runs
// in a PHP service of its own, which a newer CelikPanel release set up. The
// refusals name the newer release and the owner's own way when it cannot be
// installed (an administrator's words carry the real unit, its two files and
// the commands); a newer release's unfinished move of the site's PHP is named
// as what it is, with no Try again.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSitePHPOwnScreens } from '../src/i18n/screens/sitePHPOwn/en.ts';
import { trSitePHPOwnScreens } from '../src/i18n/screens/sitePHPOwn/tr.ts';
import { keptByLaterRelease, keptUnits } from '../src/lib/siteLimits.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('the part has the same keys and placeholders in both languages and names no other product', () => {
  assert.deepEqual(Object.keys(trSitePHPOwnScreens).sort(), Object.keys(enSitePHPOwnScreens).sort());
  for (const [key, en] of Object.entries(enSitePHPOwnScreens)) {
    const want = [...en.matchAll(/\{([a-z_]+)\}/g)].map((m) => m[1]).sort();
    const got = [...trSitePHPOwnScreens[key].matchAll(/\{([a-z_]+)\}/g)].map((m) => m[1]).sort();
    assert.deepEqual(got, want, `${key} keeps its placeholders`);
    for (const text of [en, trSitePHPOwnScreens[key]]) {
      assert.ok(!/cPanel|Plesk|aaPanel|DirectAdmin|<site n/.test(text), `${key}: ${text}`);
    }
  }
});

test('the refusals say what happened and the way on; only an administrator\'s carry the unit and the commands that show it', () => {
  for (const words of [enSitePHPOwnScreens, trSitePHPOwnScreens]) {
    // Everyone's sentence has no value to fill and names no server internals.
    assert.ok(!/\{|celikphp|systemctl|\/etc\//.test(words['err.SITE_PHP_OWN_SERVICE']));
    for (const key of ['err.SITE_PHP_OWN_SERVICE.change']) {
      for (const value of ['{unit}', '{status}', '{journal}']) assert.ok(words[key].includes(value), `${key} ${value}`);
      // R3a part 4: no command that removes the service.
      assert.ok(!/\{command\}|rm -f|disable/.test(words[key]), key);
    }
    assert.ok(!/\{/.test(words['err.SITE_PHP_OWN_SERVICE.gone']));
    // R3a: a site whose PHP runs in a service of its own is deleted as any site.
    assert.equal(words['err.SITE_PHP_OWN_SERVICE.delete'], undefined);
  }
  assert.match(enSitePHPOwnScreens['err.SITE_PHP_OWN_SERVICE.gone'], /Apply the site’s PHP version again/);
  assert.match(trSitePHPOwnScreens['err.SITE_PHP_OWN_SERVICE.gone'], /PHP sürümünü yeniden uygulayın/);
});

// R3a part 4 (R3-0's screen gap): the version a site whose PHP runs in a
// service of its own already has can be applied again on its PHP settings page.
test('the version a site with its own PHP service has can be applied again', () => {
  const page = read('../src/components/DomainPHPSettings.tsx');
  assert.ok(page.includes('ownService: body.own_service === true'));
  assert.ok(page.includes("if (readOnly || !settled || (again && !ownService)) return;"));
  assert.ok(page.includes('(!pending && !shown.value.ownService)'));
  assert.ok(page.includes("t('php.reapplyConfirm', { version: selectedVersion })"));
  for (const words of [enSitePHPOwnScreens, trSitePHPOwnScreens]) {
    for (const key of ['php.reapplyConfirm', 'php.reapplied']) {
      assert.ok(words[key].includes('{version}') && !/celikphp|systemctl|\/etc\//.test(words[key]), key);
    }
  }
});

// R3a: a new PHP site whose own PHP service could not be set up was not
// created; each answer says who acts and how the work resumes, and none names
// a unit, a file or a command (an administrator reads the Agent's line in the
// details).
test('a new site refused at its own PHP service says who acts and how to go on', () => {
  for (const words of [enSitePHPOwnScreens, trSitePHPOwnScreens]) {
    for (const reason of ['program_missing', 'file_kept', 'failed', 'unconfirmed']) {
      const text = words[`err.SITE_PHP_SERVICE_FAILED.${reason}`];
      assert.ok(text && text.includes('{domain}'), reason);
      assert.ok(!/celikphp|systemctl|journalctl|\/etc\/|\/run\//.test(text), `${reason}: ${text}`);
    }
  }
  assert.match(enSitePHPOwnScreens['err.SITE_PHP_SERVICE_FAILED.failed'], /Try again/);
  assert.match(trSitePHPOwnScreens['err.SITE_PHP_SERVICE_FAILED.failed'], /Yeniden deneyin/);
  assert.match(trSitePHPOwnScreens['err.SITE_PHP_SERVICE_FAILED.unconfirmed'], /Alan adını orada silin/);
});

test('the emergency says that sites\' own PHP services were stopped, not locked, and start again after a restart', () => {
  const screen = read('../src/components/SecurityEmergency.tsx');
  assert.ok(screen.includes("effect.note === 'site_php_not_locked' && ") && screen.includes("t('emg.effect.sitePHPNotLocked')"));
  assert.match(enSitePHPOwnScreens['emg.effect.sitePHPNotLocked'], /stopped but not locked: they start again if the server restarts while the emergency lasts/);
  assert.match(trSitePHPOwnScreens['emg.effect.sitePHPNotLocked'], /durduruldu ama kilitlenmedi: acil durum sürerken sunucu yeniden başlarsa yeniden çalışırlar/);
});

test('a newer release\'s unfinished PHP move is its own line, with no program and no Try again', () => {
  const later = { move_interrupted: { at: '2026-12-02T08:00:00Z', units: {}, kept: true, reason: 'later_release' } };
  const ours = { move_interrupted: { at: '2026-12-02T08:00:00Z', units: { 'celikapp-3.service': 'unknown' }, kept: true } };
  assert.equal(keptByLaterRelease(later), true);
  assert.equal(keptByLaterRelease(ours), false);
  assert.deepEqual(keptUnits(later), []);
  assert.equal(keptUnits(ours).length, 1);

  const card = read('../src/components/SiteLimitsCard.tsx');
  const start = card.indexOf('{keptByLaterRelease(view) ? (');
  const end = card.indexOf(') : view.move_interrupted?.kept ? (', start);
  assert.ok(start > 0 && end > start, 'the card has its own branch for it, before the kept record\'s');
  const branch = card.slice(start, end);
  assert.ok(branch.includes("t('slim.kept.laterRelease')"));
  assert.ok(!branch.includes('retry') && !branch.includes('pnow.retry') && !branch.includes('<Button'), 'no Try again');

  const problems = read('../src/components/ProblemsNow.tsx');
  assert.ok(problems.includes("problem.reason === 'later_release') return 'pnow.site_move_kept.body_later_release'"));
  for (const words of [enSitePHPOwnScreens, trSitePHPOwnScreens]) {
    for (const key of ['slim.kept.laterRelease', 'pnow.site_move_kept.body_later_release']) {
      assert.ok(!/may be stopped|durmuş olabilir|Try again|Tekrar dene/.test(words[key]), `${key}: ${words[key]}`);
    }
  }
});
