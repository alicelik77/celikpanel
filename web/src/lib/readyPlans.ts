import type { TranslationKey } from '../i18n/en';

// The six plans a panel comes with (migration 089). They are stored under
// fixed English names; a subscription made from one carries the same name.
// Every screen words these names in the reader's language through planText,
// until somebody gives the plan another name. A plan of the owner's called
// "Starter" has another stored name and is shown as it was written.
//
// Panelle gelen altı plan sabit İngilizce adlarla saklanır; ekranlar bu
// adları okuyanın dilinde planText ile gösterir.

type Say = (key: TranslationKey, vars?: Record<string, string | number>) => string;

const READY_NAMES = new Map<string, TranslationKey>([
    ['Ready plan: Starter', 'ready.starter'],
    ['Ready plan: Standard', 'ready.standard'],
    ['Ready plan: Pro', 'ready.pro'],
    ['Ready plan: Reseller Starter', 'ready.reseller.starter'],
    ['Ready plan: Reseller Standard', 'ready.reseller.standard'],
    ['Ready plan: Reseller Pro', 'ready.reseller.pro'],
]);

/** The name of a plan, or of a subscription made from it, as the reader sees it. */
export function planText(name: string | undefined, t: Say): string {
    const key = name === undefined ? undefined : READY_NAMES.get(name);
    return key ? t(key) : name ?? '';
}

/** A plan in a list of choices: a ready one says so, beside a plan of the owner's with the same name. */
export function planChoice(plan: { name: string; rights?: { ready?: boolean } }, t: Say): string {
    const name = planText(plan.name, t);
    return plan.rights?.ready ? t('ready.choice', { name }) : name;
}

/** What the name field of a plan form keeps: the shown name typed back is the stored one. */
export function plannedName(typed: string, stored: string, t: Say): string {
    return typed === planText(stored, t) ? stored : typed;
}
