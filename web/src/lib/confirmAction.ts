// The one way a screen asks "are you sure?" and then shows the work it
// started (owner, 6 Nov 2026).
//
// Deleting a domain showed the browser's own dialogue ("<host>:1923 says —
// Delete …? OK / Cancel"). The owner: "If a message is needed, we must show it
// ourselves." Then, as a firm order: while work runs the person must never
// wait blankly; lock the page and, like the update screen, say what is being
// done, step by step, until it ends. Every confirmation goes through
// confirmAction, which the ConfirmHost mounted at the application root answers
// with the product's own dialogue. A confirmed `action` turns the same
// dialogue into the progress window: the page stays locked (no other control,
// no Escape, no backdrop) and shows the steps the action reports, or one
// honest "Working on the server…" step with the elapsed time, until the action
// ends; then "Completed" or the reason, who acts and the next step.
// window.confirm/alert/prompt are not used anywhere in web/src
// (tests/no-native-dialogs.test.mjs).
//
// One question at a time: while a question waits for its answer, a second
// request is answered "no" at once, so a double click can never queue a second
// change. A running action may ask one follow-up question of its own (the
// server asked for something more); it is shown above the progress window.
// With no host mounted nothing is asked and nothing is done (answer "no").
//
// A question may also carry, structured (alpha.132, drawing X16): what is lost
// and what stays (`lost`, `kept`), one heavier choice (`option`, e.g. "also
// delete the data"), and a name to type before the confirm button turns on
// (`typedName`, matched by typedNameMatches in components/kit/save/ConfirmDetails.tsx,
// which is fetched only for such a question). The action receives the choice
// and what was typed. Leaving unsaved changes asks through here too
// (components/kit/save/leaveGuard.ts, with `cancelLabel`).
//
// Bir ekranın "emin misiniz?" diye sormasının ve başlattığı işi göstermesinin
// tek yolu. Onaylanan iş, aynı pencereyi ilerleme penceresine çevirir: sayfa
// kilitlidir, adımlar ya da "Sunucuda çalışılıyor…" ve geçen süre gösterilir;
// sonunda "Tamamlandı" ya da neden, kimin ne yapacağı söylenir.

/** One step of a running operation, as the action reports it. */
export interface OperationStep {
    id: string;
    /** Already in the interface language. */
    label: string;
    /** waiting: the step waits for someone or something else (named in `note`). */
    state: 'done' | 'running' | 'waiting' | 'pending' | 'failed';
    /** When the current state began (ms since the epoch): the window shows the elapsed time. */
    since?: number;
    /** One plain sentence under the step: what it waits for, or why it stopped. */
    note?: string;
    /**
     * A failed check that runs before anything is changed: the operation
     * ends as an unmet prerequisite (blocked), not as a failure (D-024).
     */
    prerequisite?: boolean;
}

/**
 * How an operation ended (D-024): done, a verified failure, an unmet
 * prerequisite or someone else must act (blocked), or a result that is not
 * known. `reason` already says who acts and what happens next.
 */
export type OperationEnd =
    | {
        state: 'done'; message?: string; title?: string;
        /** What stayed, one short row each under a heading (alpha.135: a deletion's "Kept"). */
        kept?: { title: string; rows: string[] };
        /** Closed "Details" under the end, for facts only some readers need (folders, for the administrator). */
        details?: { summary: string; lines: string[] };
    }
    | {
        state: 'failed' | 'blocked' | 'unknown'; reason: string; fix?: { label: string; run: () => void }; title?: string;
        /** The line under the title in place of the state's own word, when that word would not be true (alpha.133: a blocked ending that nobody needs to act on). */
        subtitle?: string;
        /** Who acts, when the reason names them (alpha.149 lab W1): a blocked ending's line then names that actor. */
        actor?: OperationActor;
        /** A wait nobody needs to act on (13 Dec 2026): the window is drawn calm, not as a failure or a warning. */
        calm?: boolean;
    };

/** The actors a refusal's reason can name (lib/refusalActor.ts). */
export type OperationActor = 'administrator';

const OPERATION_END_WORD = {
    done: 'operation.completed',
    failed: 'operation.failed',
    blocked: 'operation.blocked',
    unknown: 'operation.unknown',
} as const;
export type OperationEndWord = typeof OPERATION_END_WORD[keyof typeof OPERATION_END_WORD] | 'operation.blocked.administrator';

/**
 * The line under a finished progress window's title: the ending's own
 * subtitle when the state's word would not be true (a wait nobody needs to
 * act on); for a blocked ending whose reason names the server's
 * administrator, that actor (alpha.149 lab W1); otherwise the state's word.
 */
export function operationEndLine(end: OperationEnd, t: (key: OperationEndWord) => string): string {
    if (end.state !== 'done' && end.subtitle) return end.subtitle;
    if (end.state === 'blocked' && end.actor === 'administrator') return t('operation.blocked.administrator');
    return t(OPERATION_END_WORD[end.state]);
}

/** What a running action can tell the window. */
export interface OperationReport {
    /** Replaces the steps shown. */
    steps(steps: OperationStep[]): void;
}

/**
 * A name the person types before the confirm button turns on (alpha.132):
 * the safeguard of a removal that cannot be undone.
 */
export interface TypedName {
    /** The exact name to type. */
    value: string;
    /** The field's label, naming what to type: "Type example.com to delete the folder too". */
    label: string;
    /** Letter case does not count (a domain name: the server compares it so too). */
    ignoreCase?: boolean;
}

/** What the person chose in the question; the action receives it. */
export interface ConfirmAnswer {
    /** The heavier choice (`option`) was ticked. */
    option: boolean;
    /** What was typed into the name field ('' without one). */
    typed: string;
}

export interface ConfirmRequest {
    /** Short heading, e.g. "Delete example.com?". Without one the message is the dialogue's text. */
    title?: string;
    /** What happens, in plain sentences. Line breaks are kept. */
    message?: string;
    /** The confirm button's label; "Continue" when not given. */
    confirmLabel?: string;
    /** The other button's label; "Cancel" when not given. */
    cancelLabel?: string;
    /** What is lost, one plain line each (drawn with a red cross). */
    lost?: string[];
    /** What stays as it is, one plain line each (drawn with a green check). */
    kept?: string[];
    /** The confirm button stays off until this name is typed. */
    typedName?: TypedName;
    /**
     * One heavier choice inside the question, off at first ("Also delete the
     * app's data"). Ticked, its `lost` and `kept` lines join the lists and its
     * `typedName` must be typed. The action receives whether it was ticked.
     */
    option?: {
        label: string; lost?: string[]; kept?: string[]; typedName?: TypedName;
        /** The choice comes before its consequences: drawn under the message, above the lists (alpha.135). */
        first?: boolean;
        /** One sentence under the box that says what happens, ticked or not (alpha.135). */
        note?: { off: string; on: string };
    };
    /** danger: the change removes or overwrites something. */
    tone?: 'default' | 'danger';
    /** The progress window's title while the action runs, e.g. "Deleting example.com". */
    progressTitle?: string;
    /**
     * Runs after the confirm button is pressed, inside the locked progress
     * window. It returns how the operation ended; without an answer (void) the
     * window closes when it ends and the page says the result itself.
     * confirmAction then answers true.
     */
    action?: (report: OperationReport, answer: ConfirmAnswer) => Promise<OperationEnd | void>;
}

/** An operation already running, followed without a question (e.g. after a reload). */
export interface FollowRequest {
    progressTitle: string;
    tone?: 'default' | 'danger';
    action: (report: OperationReport) => Promise<OperationEnd | void>;
}

type ConfirmHost = (request: ConfirmRequest & { follow?: boolean }) => Promise<boolean>;

let host: ConfirmHost | null = null;

/** The application root registers its dialogue; returns the unregister. */
export function registerConfirmHost(next: ConfirmHost): () => void {
    host = next;
    return () => {
        if (host === next) host = null;
    };
}

/** Asks the question in the product's own dialogue; true when confirmed. */
export function confirmAction(request: ConfirmRequest): Promise<boolean> {
    return host ? host(request) : Promise.resolve(false);
}

/** Shows the progress window for an operation that is already running. */
export function followOperation(request: FollowRequest): Promise<boolean> {
    return host ? host({ ...request, follow: true }) : Promise.resolve(false);
}
