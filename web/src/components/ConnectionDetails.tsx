import { useRef, useState, type ReactNode } from 'react';
import { useI18n } from '../i18n';

// One block of connection details (5 Dec 2026, owner: "bağlantı bilgileri
// karmakarışık ... celikpanel açık seçik user friendly olacak"): what a person
// types into a program, in labelled rows, label left and value right, each
// value selectable and with its own Copy button. The block is as wide as its
// content, not the card. A secret is never a value here: a password row says
// its state in words. Copying is the panel's usual Copy button (CopyCommand,
// the mailbox's connection window); when the browser refuses, the value is
// selected and the line under the block says to copy it by hand. No browser
// dialog.
//
// Tek bir bağlantı bilgileri kutusu: etiket solda, değer sağda, her değer
// seçilebilir ve kendi Kopyala düğmesiyle. Parola asla değer değildir.
// Tarayıcı kopyalamayı reddederse değer seçilir ve alttaki satır söyler.

export interface ConnectionValue {
    /** The value itself, as it is typed into a program. */
    text: string;
    /** A short name before the value when a row holds two (server, port). */
    caption?: string;
    /** What the Copy button copies, for its spoken name. */
    copyName: string;
}

export interface ConnectionRow {
    id: string;
    label: string;
    /** Values to copy; a row without values says its words instead. */
    values?: ConnectionValue[];
    /** Words in place of values (a state, "not installed"). */
    words?: ReactNode;
    /** A short line under the row. */
    hint?: ReactNode;
}

export function ConnectionDetails({ title, lead, rows, footer, ...rest }: {
    title: string;
    /** The first line of the block (a state), when there is one. */
    lead?: ReactNode;
    rows: ConnectionRow[];
    /** A note under the rows. */
    footer?: ReactNode;
} & { [data: `data-${string}`]: string | number | undefined }) {
    const { t } = useI18n();
    const [said, setSaid] = useState<'copied' | 'failed' | null>(null);
    const timer = useRef<number | undefined>(undefined);
    const copy = async (text: string, node: HTMLElement | null) => {
        window.clearTimeout(timer.current);
        try {
            if (!navigator.clipboard) throw new Error('clipboard');
            await navigator.clipboard.writeText(text);
            setSaid('copied');
            timer.current = window.setTimeout(() => setSaid(null), 4000);
        } catch {
            // The value stays on the screen, selected, to copy by hand.
            const selection = typeof window.getSelection === 'function' ? window.getSelection() : null;
            if (node && selection && typeof document.createRange === 'function') {
                const range = document.createRange();
                range.selectNodeContents(node);
                selection.removeAllRanges();
                selection.addRange(range);
            }
            setSaid('failed');
        }
    };
    return (
        <section className="w-fit max-w-full space-y-3 rounded-xl border border-border bg-surface p-4 text-sm" {...rest}>
            <div className="space-y-1">
                <h4 className="font-semibold text-fg">{title}</h4>
                {lead}
            </div>
            <dl className="space-y-2">
                {rows.map((row) => (
                    <div key={row.id} className="flex flex-wrap items-baseline gap-x-3 gap-y-1" data-connection-row={row.id}>
                        <dt className="w-36 shrink-0 text-fg-muted max-sm:w-full">{row.label}</dt>
                        <dd className="min-w-0 max-w-full space-y-1">
                            {row.values && row.values.length > 0 ? (
                                <span className="flex flex-wrap items-center gap-x-4 gap-y-1">
                                    {row.values.map((value) => (
                                        <CopyValue key={value.copyName} value={value} onCopy={copy} />
                                    ))}
                                </span>
                            ) : (
                                <span className="block text-fg">{row.words}</span>
                            )}
                            {row.hint && <span className="block max-w-[60ch] text-xs text-fg-subtle">{row.hint}</span>}
                        </dd>
                    </div>
                ))}
            </dl>
            {footer && <p className="max-w-[60ch] text-xs text-fg-subtle">{footer}</p>}
            {said && (
                <p role="status" className="text-xs text-fg-muted" data-connection-copy-said={said}>
                    {t(said === 'copied' ? 'conndet.copied' : 'conndet.copyFailed')}
                </p>
            )}
        </section>
    );
}

function CopyValue({ value, onCopy }: { value: ConnectionValue; onCopy: (text: string, node: HTMLElement | null) => Promise<void> }) {
    const { t } = useI18n();
    const node = useRef<HTMLElement | null>(null);
    return (
        <span className="flex min-w-0 max-w-full items-center gap-2">
            {value.caption && <span className="text-xs text-fg-muted">{value.caption}</span>}
            <code ref={node} className="min-w-0 select-all [overflow-wrap:anywhere] font-mono text-sm text-fg">{value.text}</code>
            <button
                type="button"
                onClick={() => void onCopy(value.text, node.current)}
                aria-label={t('conndet.copyLabel', { label: value.copyName })}
                data-connection-copy={value.copyName}
                className="shrink-0 rounded-md border border-border-strong px-2.5 py-1 text-xs font-medium text-fg hover:bg-surface-2 max-sm:min-h-11"
            >
                {t('common.copy')}
            </button>
        </span>
    );
}
