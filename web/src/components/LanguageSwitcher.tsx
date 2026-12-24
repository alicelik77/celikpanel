import { useEffect, useRef, useState, type KeyboardEvent } from 'react';
import { Check, ChevronDown } from 'lucide-react';
import { useI18n } from '../i18n';
import { readyLanguages } from '../i18n/languages.ts';

// The choice of language: a button with the present language's own name, and a
// menu of the languages offered (src/i18n/languages.ts), each in its own name.
// Arrow keys, Home and End move in the menu; Escape and Tab close it and give
// the focus back. `inline` opens it in the flow, for a place that would cut a
// floating menu off (the personal menu on a phone).
//
// Dil seçimi: üzerinde şimdiki dilin kendi adı olan düğme ve sunulan dillerin
// menüsü. Klavyeyle de kullanılır.
export function LanguageSwitcher({ inline = false }: { inline?: boolean }) {
    const { locale, setLocale, t } = useI18n();
    const [open, setOpen] = useState(false);
    const root = useRef<HTMLDivElement>(null);
    const button = useRef<HTMLButtonElement>(null);
    const items = () => Array.from(root.current?.querySelectorAll<HTMLElement>('[role=menuitemradio]') ?? []);
    const close = () => {
        setOpen(false);
        button.current?.focus();
    };

    useEffect(() => {
        if (!open) return;
        items().find((item) => item.lang === locale)?.focus();
        const outside = (event: Event) => {
            if (!root.current?.contains(event.target as Node)) setOpen(false);
        };
        document.addEventListener('pointerdown', outside, true);
        return () => document.removeEventListener('pointerdown', outside, true);
    }, [open]);

    const onMenuKey = (event: KeyboardEvent) => {
        const list = items();
        const at = list.indexOf(document.activeElement as HTMLElement);
        const to = { ArrowDown: at + 1, ArrowUp: at - 1, Home: 0, End: -1 }[event.key];
        if (to === undefined && event.key !== 'Escape' && event.key !== 'Tab') return;
        event.preventDefault();
        event.stopPropagation();
        if (to === undefined) close();
        else list[(to + list.length) % list.length]?.focus();
    };

    return (
        <div ref={root} className="relative">
            <button
                ref={button}
                type="button"
                onClick={() => setOpen(!open)}
                onKeyDown={(event) => {
                    if (open || (event.key !== 'ArrowDown' && event.key !== 'ArrowUp')) return;
                    event.preventDefault();
                    setOpen(true);
                }}
                title={t('lang.label')}
                aria-label={`${t('lang.label')}: ${readyLanguages.find(({ code }) => code === locale)?.name}`}
                aria-haspopup="menu"
                aria-expanded={open}
                className={`relative flex items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-2.5 text-sm text-fg-muted transition-colors hover:text-fg ${
                    inline ? 'h-11 w-full justify-between' : 'h-8 max-sm:before:absolute max-sm:before:-inset-1.5'
                }`}
            >
                {readyLanguages.find(({ code }) => code === locale)?.name}
                <ChevronDown className="h-4 w-4" aria-hidden="true" />
            </button>

            {open && (
                <div
                    role="menu"
                    aria-label={t('lang.label')}
                    onKeyDown={onMenuKey}
                    className={`mt-1.5 rounded-xl border border-border bg-surface p-1.5 ${inline ? '' : 'absolute end-0 z-50 max-h-[70vh] w-44 overflow-auto'}`}
                >
                    {readyLanguages.map(({ code, name, dir }) => (
                        <button
                            key={code}
                            type="button"
                            role="menuitemradio"
                            aria-checked={code === locale}
                            tabIndex={-1}
                            lang={code}
                            dir={dir}
                            onClick={() => {
                                setLocale(code);
                                close();
                            }}
                            className={`flex w-full items-center gap-2.5 rounded-lg px-2 py-1.5 text-start text-sm transition-colors -outline-offset-2 max-sm:min-h-11 ${
                                code === locale ? 'bg-surface-2 font-medium text-fg' : 'text-fg-muted hover:bg-surface-2'
                            }`}
                        >
                            <span className="flex-1">{name}</span>
                            {code === locale && <Check className="h-4 w-4 text-primary" aria-hidden="true" />}
                        </button>
                    ))}
                </div>
            )}
        </div>
    );
}
