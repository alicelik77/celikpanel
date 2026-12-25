import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { languages, readyLanguages } from '../src/i18n/languages.ts';
import { compileSource, dataModule } from './fixtures/shared-layer.mjs';
import { languageModule } from './fixtures/languages.mjs';

// The choice of language: one menu, each language in its own name, worked with
// the keyboard as well.
const stub = dataModule(`export const useI18n = () => globalThis.page;
export const Check = () => null, ChevronDown = () => null;`);
const { LanguageSwitcher } = await import(compileSource('components/LanguageSwitcher.tsx', (specifier) => languageModule(specifier) ?? stub));

globalThis.IS_REACT_ACT_ENVIRONMENT = true;
globalThis.document = { addEventListener() {}, removeEventListener() {}, activeElement: null };
const items = readyLanguages.map(({ code }) => ({ lang: code, focus() { globalThis.document.activeElement = this; } }));
const button = { focus() { globalThis.document.activeElement = this; } };
const key = (name) => ({ key: name, preventDefault() {}, stopPropagation() {} });

async function menu(props) {
    const chosen = [];
    globalThis.page = { locale: 'tr', setLocale: (locale) => chosen.push(locale), t: () => 'Dil' };
    globalThis.document.activeElement = null;
    let page;
    await act(async () => {
        page = Renderer.create(React.createElement(LanguageSwitcher, props), {
            createNodeMock: (element) => (element.type === 'button' ? button : { querySelectorAll: () => items, contains: () => false }),
        });
    });
    return { page, chosen, opener: () => page.root.find((node) => node.props['aria-haspopup'] === 'menu'), list: () => page.root.findAll((node) => node.props.role === 'menu'),
        entries: () => page.root.findAll((node) => node.props.role === 'menuitemradio') };
}

test('the button says the present language in its own name; the menu lists the offered ones, no others', async () => {
    const { opener, entries, list, chosen } = await menu();
    assert.equal(opener().children[0], 'Türkçe');
    assert.equal(opener().props['aria-label'], 'Dil: Türkçe');
    assert.equal(list().length, 0);
    await act(async () => opener().props.onClick());
    assert.equal(opener().props['aria-expanded'], true);
    assert.deepEqual(entries().map((entry) => [entry.props.lang, entry.findByType('span').children[0], entry.props['aria-checked']]),
        languages.filter(({ ready }) => ready).map(({ code, name }) => [code, name, code === 'tr']));
    assert.deepEqual(entries().map((entry) => entry.props.lang), ['tr', 'en']);
    await act(async () => entries().find((entry) => entry.props.lang === 'en').props.onClick());
    assert.deepEqual(chosen, ['en']);
    assert.equal(list().length, 0);
    assert.equal(document.activeElement, button, 'the focus is back on the button');
});

test('the menu is used with the keyboard', async () => {
    const { opener, list } = await menu({ inline: true });
    await act(async () => opener().props.onKeyDown(key('ArrowDown')));
    assert.equal(document.activeElement.lang, 'tr', 'it opens on the present language');
    const press = (name) => act(async () => list()[0].props.onKeyDown(key(name)));
    await press('End');
    assert.equal(document.activeElement, items.at(-1));
    await press('ArrowDown');
    assert.equal(document.activeElement, items[0]);
    await press('ArrowUp');
    assert.equal(document.activeElement, items.at(-1));
    await press('Home');
    assert.equal(document.activeElement, items[0]);
    await press('Escape');
    assert.equal(list().length, 0);
    assert.equal(document.activeElement, button);
});
