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
};
