// Written by scripts/translations.mjs; do not edit by hand.
import type { Locale } from '../languages.ts';

type Words = Record<string, string>;
export interface MoreLanguage {
    shell: () => Promise<{ shell: Words }>;
    screens: () => Promise<{ screens: Words }>;
    routes: () => Promise<{ routes: Record<string, Words> }>;
    help: () => Promise<{ help: Words }>;
}

export const moreLanguages: Partial<Record<Locale, MoreLanguage>> = {
    de: {
        shell: () => import('./de/shell.ts'),
        screens: () => import('./de/screens.ts'),
        routes: () => import('./de/routes.ts'),
        help: () => import('./de/help.ts'),
    },
    es: {
        shell: () => import('./es/shell.ts'),
        screens: () => import('./es/screens.ts'),
        routes: () => import('./es/routes.ts'),
        help: () => import('./es/help.ts'),
    },
    fr: {
        shell: () => import('./fr/shell.ts'),
        screens: () => import('./fr/screens.ts'),
        routes: () => import('./fr/routes.ts'),
        help: () => import('./fr/help.ts'),
    },
    pt: {
        shell: () => import('./pt/shell.ts'),
        screens: () => import('./pt/screens.ts'),
        routes: () => import('./pt/routes.ts'),
        help: () => import('./pt/help.ts'),
    },
    ru: {
        shell: () => import('./ru/shell.ts'),
        screens: () => import('./ru/screens.ts'),
        routes: () => import('./ru/routes.ts'),
        help: () => import('./ru/help.ts'),
    },
    zh: {
        shell: () => import('./zh/shell.ts'),
        screens: () => import('./zh/screens.ts'),
        routes: () => import('./zh/routes.ts'),
        help: () => import('./zh/help.ts'),
    },
};
