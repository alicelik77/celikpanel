import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import { setupCatalogFixture } from './fixtures/server-setup-components.mjs';

const dataURL = text => `data:text/javascript;base64,${Buffer.from(text).toString('base64')}`;
const compile = path => ts.transpileModule(readFileSync(new URL(path, import.meta.url), 'utf8'), {
    compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 },
}).outputText;
const setupURL = dataURL(compile('../src/lib/serverSetup.ts'));
const helpers = await import(dataURL(compile('../src/lib/serverSetupComponents.ts').replace(/from ['"]\.\/serverSetup['"]/g, `from '${setupURL}'`)));
const setup = await import(setupURL);

test('catalogue accepts reciprocal dependencies and external conflict providers', () => {
    const catalog = setupCatalogFixture();
    catalog.components.find(row => row.id === 'nginx').conflicts.push('apache');
    assert.ok(helpers.decodeSetupComponentCatalog(catalog));
});

test('catalogue rejects contradictory inventory, duplicate choices and unresolved dependencies', () => {
    const corruptions = [
        value => { value.version = 2; },
        value => { value.inventory_state = 'guess'; },
        value => { value.components.push({ ...value.components[0] }); },
        value => { value.components[0].installed = 'yes'; },
        value => { value.components[0].supported = null; },
        value => { value.components[0].dependencies = ['missing-provider']; },
        value => { value.presets.web = ['missing-provider']; },
        value => { value.required_components = ['missing-provider']; },
    ];
    for (const corrupt of corruptions) {
        const catalog = setupCatalogFixture();
        corrupt(catalog);
        assert.equal(helpers.decodeSetupComponentCatalog(catalog), null);
    }
});

test('dependency closure terminates the mail cycle and resolves webmail requirements once', () => {
    const catalog = setupCatalogFixture();
    const pair = helpers.setupComponentClosure(['postfix'], catalog);
    assert.ok(pair instanceof Set);
    assert.deepEqual([...pair].sort(), ['dovecot', 'postfix']);
    const webmail = helpers.setupComponentClosure(['roundcube', 'roundcube'], catalog);
    assert.deepEqual([...webmail].sort(), ['dovecot', 'nginx', 'php-fpm', 'postfix', 'roundcube']);
    assert.deepEqual([...helpers.setupComponentClosure([], catalog)], []);
});

test('reciprocal mail lifecycle is one selectable group; one-way dependencies remain separate', () => {
    const groups = helpers.setupComponentGroups(setupCatalogFixture());
    const ids = groups.map(group => group.map(row => row.id).sort());
    assert.deepEqual(ids.find(group => group.includes('postfix')), ['dovecot', 'postfix']);
    assert.deepEqual(ids.find(group => group.includes('roundcube')), ['roundcube']);
    assert.equal(new Set(ids.flat()).size, setupCatalogFixture().components.length);
    assert.equal(ids.flat().length, setupCatalogFixture().components.length);
});

test('purpose changes clear the previous component selection without mutating the previous draft', () => {
    const draft = { purpose: 'web', dns_mode: 'external', database: 'mariadb', customization: { components: ['redis'] } };
    const changed = setup.chooseSetupPurpose(draft, 'custom');
    assert.equal(changed.purpose, 'custom');
    assert.deepEqual(changed.customization, { components: [] });
    assert.equal(setup.chooseSetupPurpose(draft, 'application').customization, undefined);
    assert.deepEqual(draft.customization, { components: ['redis'] });
});


test('completion destinations use the prepared services and preserve untouched profile routing', () => {
    assert.equal(setup.setupNextPath('web', new Set(['fail2ban'])), '/components');
    assert.equal(setup.setupNextPath('custom', new Set()), '/dns-infrastructure');
    assert.equal(setup.setupNextPath('custom', new Set(['nginx', 'postgresql'])), '/domains');
    assert.equal(setup.setupNextPath('custom', new Set(['node'])), '/domains');
    for (const id of ['phpmyadmin', 'phppgadmin', 'roundcube']) {
        assert.equal(setup.setupNextPath('custom', new Set([id])), '/domains', `${id} implies web access even without a loaded catalogue`);
    }
    assert.equal(setup.setupNextPath('web', new Set(['postfix', 'dovecot'])), '/components');
    assert.equal(setup.setupNextPath('web'), '/domains');
    assert.equal(setup.setupNextPath('application'), '/domains');
    assert.equal(setup.setupNextPath('dns'), '/dns-infrastructure');
});

// Bag 1: what blocks a choice, and the owner's command, come only from the
// catalogue's contract; anything else is dropped, never shown.
test('bag 1: a blocking program keeps its command only inside the contract, and blocks the role it holds', () => {
    const blocked = (extra = {}) => {
        const catalog = setupCatalogFixture();
        catalog.components.push({ id: 'exim', name: 'Exim', category: 'email', dependencies: [], conflicts: ['postfix'], supported: false, installed: true, wizard: 'unavailable',
            blocks: ['postfix', 'roundcube', 'rspamd'], remove_command: 'apt-get purge exim4-base exim4-config exim4-daemon-light', ...extra });
        return catalog;
    };
    const exim = catalog => catalog.components.find(row => row.id === 'exim');
    const good = helpers.decodeSetupComponentCatalog(blocked());
    assert.deepEqual(exim(good).blocks, ['postfix', 'roundcube', 'rspamd']);
    assert.equal(exim(good).remove_command, 'apt-get purge exim4-base exim4-config exim4-daemon-light');
    assert.deepEqual(helpers.setupRoleBlockers('mail', good).map(row => row.id), ['exim']);
    assert.deepEqual(helpers.setupRoleBlockers('web', good), []);
    assert.equal(exim(helpers.decodeSetupComponentCatalog(blocked({ remove_command: 'pacman -R exim' }))).remove_command, 'pacman -R exim');
    for (const command of ['apt-get purge exim4-base; rm -rf /', 'apt-get -y purge exim4-base', 'rm -rf /var/spool/exim4', 'apt-get purge $(cat x)', 'pacman -Rns --noconfirm exim', 42]) {
        const decoded = helpers.decodeSetupComponentCatalog(blocked({ remove_command: command }));
        assert.ok(decoded, 'the catalogue still reads');
        assert.equal(exim(decoded).remove_command, undefined, `${command} is not shown`);
    }
    for (const extra of [{ installed: false }, { blocks: ['missing-provider'] }, { blocks: [] }, { blocks: 'postfix' }]) {
        const decoded = helpers.decodeSetupComponentCatalog(blocked(extra));
        assert.ok(decoded);
        assert.equal(exim(decoded).blocks, undefined);
        assert.equal(exim(decoded).remove_command, undefined);
        assert.deepEqual(helpers.setupRoleBlockers('mail', decoded), []);
    }
    const unknown = helpers.decodeSetupComponentCatalog(blocked());
    unknown.inventory_state = 'unknown';
    assert.deepEqual(helpers.setupBlockers(unknown), [], 'an unread inventory blocks nothing');
});

// Correction round, S2: what the removal command also deletes is kept only with a command and
// only as a plain absolute directory; it never stands alone.
test('bag 1 fix: what the removal command also deletes is kept only with a command and as a plain directory', () => {
    const blocked = (extra = {}) => {
        const catalog = setupCatalogFixture();
        catalog.components.push({ id: 'exim', name: 'Exim', category: 'email', dependencies: [], conflicts: ['postfix'], supported: false, installed: true, wizard: 'unavailable',
            blocks: ['postfix'], remove_command: 'apt-get purge exim4-base exim4-config exim4-daemon-light', remove_deletes: '/etc/exim4', ...extra });
        return catalog;
    };
    const exim = catalog => catalog.components.find(row => row.id === 'exim');
    assert.equal(exim(helpers.decodeSetupComponentCatalog(blocked())).remove_deletes, '/etc/exim4');
    for (const extra of [{ remove_command: undefined }, { remove_command: 'apt-get -y purge exim4-base' }, { remove_deletes: '/etc/../root' }, { remove_deletes: 'etc/exim4' },
        { remove_deletes: '/etc/exim4; rm -rf /' }, { remove_deletes: '/etc/exim4 /var' }, { remove_deletes: 7 }, { blocks: ['missing-provider'] }]) {
        const decoded = helpers.decodeSetupComponentCatalog(blocked(extra));
        assert.ok(decoded, JSON.stringify(extra));
        assert.equal(exim(decoded).remove_deletes, undefined, JSON.stringify(extra));
    }
});
