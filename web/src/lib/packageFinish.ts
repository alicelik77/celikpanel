// The one flow behind "Finish" (26 December 2026): the server says which
// packages an installation that was cut off left unfinished, the person
// confirms once, the server's package manager finishes them.
//
// - The question (GET) only reads; the Agent says what is unfinished.
// - Confirming sends ONE POST with a request id and nothing else: no command,
//   no package name. A lost answer is looked up by that id, never sent again.
// - Afterwards the recorded operation is only read until it ends. After a
//   reload the component operation's discovery follows it here again.
//
// "Tamamla"nın tek akışı: soru yalnız okur; onay tek POST'tur, komut ya da
// paket adı taşımaz; sonra işlem bitene dek yalnız okunur.
import type { TranslationKey } from '../i18n/en';
import { packageFinishTranslation, type PackageFinishKey } from '../i18n/packageFinish';
import { apiErrorText, readApiError, type ApiError } from './apiError';
import { componentName } from './componentName';
import { confirmAction, followOperation, type OperationEnd, type OperationReport, type OperationStep } from './confirmAction';
import { decodePackageManagerHolder, type PackageManagerHolder } from './panelUpdateAdmission';
import { invalidate, readQuietly } from './remote';
import { packageFinishClosed, packageFinishOpened } from './packageFinishSignal';
import { newRequestId } from './requestIdentity';

export const PACKAGE_FINISH_URL = '/api/v1/service/packages/finish';
export const PACKAGE_FINISH_KIND = 'package_finish';
const OPERATION_URL = '/api/v1/service/operation';
const POLL_MS = 1500;
const MAX_MISSES = 40;

export type UnfinishedState = 'none' | 'unfinished' | 'busy' | 'unknown' | 'unsupported';
const STATES: ReadonlySet<unknown> = new Set(['none', 'unfinished', 'busy', 'unknown', 'unsupported']);

export interface FinishOperation {
    id: string;
    status: 'queued' | 'running' | 'succeeded' | 'failed';
    phase: string;
    result: Record<string, unknown>;
    error: ApiError | null;
}

export interface UnfinishedPackages {
    state: UnfinishedState;
    packages: string[];
    reinstall: string[];
    holder: PackageManagerHolder | null;
    operation: FinishOperation | null;
}

/** What the page says after the work: which of its buttons goes on. */
export type FinishNext = 'same' | 'setup' | 'setupWaits';

export interface FinishWords {
    locale: string;
    t: (key: TranslationKey, values?: Record<string, string | number>) => string;
    next: FinishNext;
}

const record = (value: unknown): Record<string, unknown> => (value && typeof value === 'object' && !Array.isArray(value) ? value as Record<string, unknown> : {});
const names = (value: unknown): string[] => (Array.isArray(value) ? value.filter((item): item is string => typeof item === 'string' && item !== '') : []);
const pause = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

export function decodeFinishOperation(raw: unknown): FinishOperation | null {
    const value = record(raw);
    if (typeof value.id !== 'string' || value.id === '' || value.kind !== PACKAGE_FINISH_KIND) return null;
    if (value.status !== 'queued' && value.status !== 'running' && value.status !== 'succeeded' && value.status !== 'failed') return null;
    const error = record(value.error);
    return {
        id: value.id, status: value.status, phase: typeof value.phase === 'string' ? value.phase : '', result: record(value.result),
        error: typeof error.code === 'string' || typeof error.message === 'string'
            ? { message: typeof error.message === 'string' ? error.message : '', ...(typeof error.code === 'string' ? { code: error.code } : {}), ...(typeof error.reason === 'string' ? { reason: error.reason } : {}) }
            : null,
    };
}

export function decodeUnfinishedPackages(raw: unknown): UnfinishedPackages {
    const value = record(raw);
    return {
        state: STATES.has(value.state) ? value.state as UnfinishedState : 'unknown',
        packages: names(value.packages), reinstall: names(value.reinstall),
        holder: decodePackageManagerHolder(value.holder),
        operation: decodeFinishOperation(value.operation),
    };
}

/** What is unfinished on the server; it changes nothing. A read that failed is "unknown". */
export async function readUnfinishedPackages(): Promise<UnfinishedPackages> {
    return decodeUnfinishedPackages(await readQuietly(PACKAGE_FINISH_URL));
}

async function readOperation(query: string): Promise<FinishOperation | null | 'error'> {
    try {
        const res = await fetch(`${OPERATION_URL}?${query}`, { cache: 'no-store' });
        if (res.status === 404) return null;
        if (!res.ok) return 'error';
        return decodeFinishOperation(record(await res.json()).operation);
    } catch {
        return 'error';
    }
}

type Say = (key: PackageFinishKey, values?: Record<string, string | number>) => string;
const sayIn = (locale: string): Say => (key, values) => packageFinishTranslation(locale, key, values);
const paragraphs = (...parts: string[]) => parts.filter(Boolean).join('\n\n');

// An end that is not "done" no longer stands under "Finishing …".
const named = (say: Say, end: OperationEnd): OperationEnd => (end.title ? end : { ...end, title: say('pkgfin.heading') });

function busyEnd(say: Say, holder: PackageManagerHolder | null): OperationEnd {
    const named = holder ? say('pkgfin.busyHolder', { holder: say(`pkgfin.holder.${holder.kind}`, { name: holder.unit ?? holder.command ?? '' }) }) : '';
    return { state: 'blocked', reason: paragraphs([say('pkgfin.busy'), named].filter(Boolean).join(' '), say('pkgfin.busyNext')) };
}

/** How a finished run is told: done, a verified failure, someone must act, or not known (D-024). */
export function finishEnd(operation: FinishOperation, words: FinishWords): OperationEnd {
    const say = sayIn(words.locale);
    const { result } = operation;
    const listed = (key: string) => names(result[key]).join(', ');
    const said = typeof result.reason === 'string' && result.reason ? say('pkgfin.said', { reason: result.reason }) : '';
    const added = listed('added') ? say('pkgfin.added', { packages: listed('added') }) : '';
    const next = say(`pkgfin.next.${words.next}`);
    if (operation.status === 'succeeded') {
        if (result.outcome === 'nothing') return { state: 'done', title: say('pkgfin.nothing.title'), message: `${say('pkgfin.nothing')} ${next}` };
        if (result.outcome === 'finished') {
            const held = names(result.held).map((id) => componentName(id, words.t)).join(', ');
            const done = listed('packages') ? say('pkgfin.done', { packages: listed('packages') }) : say('pkgfin.doneUnnamed');
            return { state: 'done', title: say('pkgfin.done.title'), message: [done, added, next].filter(Boolean).join(' '), ...(held ? { kept: { title: say('pkgfin.heldTitle', { programs: held }), rows: [say('pkgfin.held')] } } : {}) };
        }
        return { state: 'unknown', reason: say('pkgfin.unknown') };
    }
    switch (result.outcome) {
    case 'still_unfinished': {
        const left = listed('remaining');
        if (result.recovered === true && left) return { state: 'failed', reason: say('pkgfin.cutOff', { packages: left }) };
        return { state: 'failed', reason: paragraphs(left ? say('pkgfin.still', { packages: left }) : say('pkgfin.stillUnnamed'), added, said, say('pkgfin.stillNext')) };
    }
    case 'needs_more':
        return { state: 'blocked', reason: paragraphs(say('pkgfin.more'), [
            listed('removes') ? say('pkgfin.moreRemoves', { packages: listed('removes') }) : '',
            listed('changes') ? say('pkgfin.moreChanges', { packages: listed('changes') }) : '',
        ].filter(Boolean).join(' '), say('pkgfin.moreNext')) };
    case 'busy':
        return busyEnd(say, decodePackageManagerHolder(result.holder));
    case 'not_started':
        return { state: 'blocked', reason: paragraphs(say('pkgfin.notStarted'), said, say('pkgfin.notStartedNext')) };
    case 'unsupported':
        return { state: 'blocked', reason: say('pkgfin.unsupported') };
    }
    // No outcome of the work itself: the panel's own refusal, or not known.
    if (operation.error?.code && !operation.error.code.startsWith('package_finish_')) {
        return { state: 'failed', reason: apiErrorText(operation.error, words.t) };
    }
    return { state: 'unknown', reason: say('pkgfin.unknown') };
}

function finishSteps(say: Say, phase: string, since: number, end?: OperationEnd): OperationStep[] {
    const scanning = phase === 'scanning' || end?.state === 'done';
    const at: OperationStep['state'] = !end ? 'running' : end.state === 'unknown' ? 'waiting' : 'failed';
    return [
        { id: 'read', label: say('pkgfin.reading'), state: 'done' },
        { id: 'finish', label: say('pkgfin.step.finish'), state: end && end.state !== 'done' ? at : scanning ? 'done' : 'running', since, ...(!end && !scanning ? { note: say('pkgfin.step.finishNote') } : {}) },
        { id: 'scan', label: say('pkgfin.step.scan'), state: end?.state === 'done' ? 'done' : !end && scanning ? 'running' : 'pending', since },
    ];
}

let following = false;

/** Reads the recorded operation until it ends; it never sends a change. */
async function followToEnd(first: FinishOperation, report: OperationReport, words: FinishWords): Promise<OperationEnd> {
    const say = sayIn(words.locale);
    let since = Date.now();
    let misses = 0;
    following = true;
    try {
        for (let operation = first; ;) {
            if (operation.status === 'succeeded' || operation.status === 'failed') {
                const end = finishEnd(operation, words);
                report.steps(finishSteps(say, operation.phase, since, end));
                return named(say, end);
            }
            report.steps(finishSteps(say, operation.phase, since));
            await pause(POLL_MS);
            const read = await readOperation(`id=${encodeURIComponent(first.id)}`);
            if (read && read !== 'error') {
                misses = 0;
                if (read.phase !== operation.phase && read.phase === 'scanning') since = Date.now();
                operation = read;
            } else if (++misses >= MAX_MISSES) {
                const end: OperationEnd = { state: 'unknown', reason: say('pkgfin.lostSight') };
                report.steps(finishSteps(say, operation.phase, since, end));
                return named(say, end);
            }
        }
    } finally {
        following = false;
        // Installed programs, their services and the DNS server may read differently now.
        invalidate('components', 'dns', 'mail');
    }
}

// The one POST of one confirmed question.
async function start(report: OperationReport, words: FinishWords): Promise<OperationEnd> {
    const say = sayIn(words.locale);
    report.steps(finishSteps(say, 'queued', Date.now()));
    const stopped = (end: OperationEnd) => { report.steps(finishSteps(say, 'queued', Date.now(), end)); return named(say, end); };
    const id = newRequestId();
    let accepted: FinishOperation | null = null;
    try {
        const res = await fetch(PACKAGE_FINISH_URL, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ request_id: id }) });
        if (res.status !== 202) {
            const refusal = await readApiError(res);
            return stopped({ state: res.status < 500 ? 'blocked' : 'failed', reason: apiErrorText(refusal, words.t) });
        }
        accepted = decodeFinishOperation(record(await res.json()).operation);
    } catch (error) {
        console.error(error);
    }
    // An answer that was lost: the request may have arrived. It is looked up, never sent again.
    const found = accepted ?? await readOperation(`request_id=${id}`);
    return found && found !== 'error' ? followToEnd(found, report, words) : stopped({ state: 'unknown', reason: say('pkgfin.unknown') });
}

/**
 * The button's press: reads, asks, does. It answers whether nothing is
 * unfinished any more, as far as this press found out.
 */
export async function finishPackages(words: FinishWords): Promise<boolean> {
    let settled = false;
    packageFinishOpened();
    try {
        settled = await askAndFinish(words);
    } finally {
        packageFinishClosed(settled);
    }
    return settled;
}

/**
 * The packages were finished by something else (the server's owner, the operating
 * system): the stored list of programs is older than that. The server looks once
 * more, which only reads, and every open list follows.
 */
export async function rereadPrograms(): Promise<void> {
    try {
        await fetch('/api/v1/managed-services/scan', { method: 'POST', cache: 'no-store' });
    } catch (error) {
        console.error(error); // The lists below still read what is stored.
    }
    invalidate('components', 'dns', 'mail');
}

async function askAndFinish(words: FinishWords): Promise<boolean> {
    const say = sayIn(words.locale);
    let found: UnfinishedPackages | null = null;
    let settled = false;
    const keep = (end: OperationEnd) => { settled = end.state === 'done'; return end; };
    await followOperation({
        progressTitle: say('pkgfin.heading'),
        action: async (report) => {
            const since = Date.now();
            report.steps([{ id: 'read', label: say('pkgfin.reading'), state: 'running', since }]);
            const read = await readUnfinishedPackages();
            const running = read.operation;
            if (running && (running.status === 'queued' || running.status === 'running')) return keep(await followToEnd(running, report, words));
            const stopped = (end: OperationEnd, state: OperationStep['state']) => { report.steps([{ id: 'read', label: say('pkgfin.reading'), state, since }]); return keep(end); };
            switch (read.state) {
            case 'none':
                void rereadPrograms();
                return stopped({ state: 'done', title: say('pkgfin.nothing.title'), message: `${say('pkgfin.nothing')} ${say(`pkgfin.next.${words.next}`)}` }, 'done');
            case 'busy': return stopped(busyEnd(say, read.holder), 'waiting');
            case 'unsupported': return stopped({ state: 'blocked', reason: say('pkgfin.unsupported') }, 'done');
            case 'unknown': return stopped({ state: 'unknown', reason: say('pkgfin.unread') }, 'waiting');
            }
            found = read;
        },
    });
    const unfinished = found as UnfinishedPackages | null;
    if (!unfinished) return settled;
    await confirmAction({
        title: say('pkgfin.title'),
        message: paragraphs(unfinished.packages.length > 0 ? say('pkgfin.ask', { packages: unfinished.packages.join(', ') }) : say('pkgfin.askUnnamed'),
            unfinished.reinstall.length > 0 ? say('pkgfin.askReinstall', { packages: unfinished.reinstall.join(', ') }) : '',
            say('pkgfin.askMissing')),
        kept: [say('pkgfin.keptSettings'), say('pkgfin.keptPackages')],
        confirmLabel: say('pkgfin.finish'),
        progressTitle: say('pkgfin.progress'),
        action: async (report) => keep(await start(report, words)),
    });
    return settled;
}

/** A finishing run that is still going on (after a reload, or started in another tab) is shown again; once at a time. */
export async function followPackageFinish(raw: unknown, words: FinishWords): Promise<void> {
    const operation = decodeFinishOperation(raw);
    if (!operation || following) return;
    let settled = false;
    packageFinishOpened();
    try {
        await followOperation({ progressTitle: sayIn(words.locale)('pkgfin.progress'), action: async (report) => {
            const end = await followToEnd(operation, report, words);
            settled = end.state === 'done';
            return end;
        } });
    } finally {
        packageFinishClosed(settled);
    }
}
