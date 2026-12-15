import { ShieldAlert, ShieldCheck } from 'lucide-react';
import { useI18n } from '../i18n';
import type { TranslationKey } from '../i18n/en';
import type { RuntimeLimits, RuntimeRisk, RuntimeSandboxLevel } from '../lib/runtimeApps';
import { riskCodes, riskKey, riskMailState, sandboxGapText, sandboxNoteText } from '../lib/mailBlock';

// The risk summary of uploaded programs, the same for the administrator who
// offers them and the customer who deploys one: what a program can do, what
// the sandbox blocks, how it reaches the network, what remains a risk; the
// limits; this server's sandbox level with its named gaps; and what is not
// covered at all (docs/RUNTIME-APPS.md).
//
// Yüklenen programların risk özeti; sunan yönetici ve kuran müşteri aynısını
// görür: yapabildikleri, korumalı alanın engelledikleri, ağ, kalan riskler,
// sınırlar, sunucunun koruma düzeyi ve kapsam dışı olanlar.

const sections: { field: keyof RuntimeRisk; title: TranslationKey; tone: string }[] = [
    { field: 'can_do', title: 'runtime.risk.canDo', tone: 'text-fg' },
    { field: 'blocked', title: 'runtime.risk.blocked', tone: 'text-success' },
    { field: 'network', title: 'runtime.risk.network', tone: 'text-fg' },
    { field: 'remains', title: 'runtime.risk.remains', tone: 'text-warning' },
];

// above (Catalog management, 6 Dec 2026): the page names the reduced sandbox
// once, in full, above the kinds; each kind says in one line that it applies.
// above: Katalog yönetimi eksik korumayı bir kez, yukarıda tam anlatır.
// admin (alpha.169 lab, S5): the gaps and the notes are said in the server's
// own terms (systemd, BPF, a container) to the administrator only; a customer
// and a reseller read one plain sentence and who puts it right.
// admin: eksikler ve notlar yalnız yöneticiye; müşteri ve bayi tek düz cümle okur.
export function RuntimeSandboxLine({ sandbox, above = false, admin = false }: { sandbox: RuntimeSandboxLevel; above?: boolean; admin?: boolean }) {
    const { t } = useI18n();
    if (!sandbox.known) return <p className="text-sm text-fg-muted">{t('runtime.sandbox.unknown')}</p>;
    const reduced = sandbox.level === 'reduced';
    // Above the kinds on Catalog management the page's own sandbox card says the notes once.
    const notes = above || !admin ? [] : (sandbox.notes ?? []).map((note) => sandboxNoteText(note, t, sandbox.resolver_in_block, sandbox.container)).filter(Boolean);
    if (reduced && !admin) {
        return (
            <p className="flex items-center gap-2 text-sm font-medium text-fg" data-runtime-sandbox-plain="">
                <ShieldAlert className="h-4 w-4 text-warning" />{t('svcapps.sandbox.reducedPlain')}
            </p>
        );
    }
    if (reduced && above) {
        return (
            <p className="flex items-center gap-2 text-sm font-medium text-fg" data-runtime-sandbox-above="">
                <ShieldAlert className="h-4 w-4 text-warning" />{t('runtime.sandbox.reducedAbove')}
            </p>
        );
    }
    return (
        <div className="space-y-1 text-sm">
            <p className="flex items-center gap-2 font-medium text-fg">
                {reduced ? <ShieldAlert className="h-4 w-4 text-warning" /> : <ShieldCheck className="h-4 w-4 text-success" />}
                {t(reduced ? 'runtime.sandbox.reduced' : 'runtime.sandbox.full')}
            </p>
            {reduced && (
                <ul className="list-disc space-y-0.5 pl-5 text-warning">
                    {sandbox.gaps.map((gap) => <li key={gap}>{sandboxGapText(gap, t, true)}</li>)}
                </ul>
            )}
            {/* Notes (fix round 2, 11 Dec 2026): not gaps, nothing to accept, nothing closed; shown at either level. */}
            {notes.length > 0 && (
                <ul className="list-disc space-y-0.5 pl-5 text-fg-muted" data-sandbox-notes="">
                    {notes.map((text) => <li key={text}>{text}</li>)}
                </ul>
            )}
        </div>
    );
}

export function RuntimeAppRisk({ risk, limits, sandbox, sandboxAbove = false, admin = false }: { risk: RuntimeRisk; limits: RuntimeLimits; sandbox: RuntimeSandboxLevel; sandboxAbove?: boolean; admin?: boolean }) {
    const { t } = useI18n();
    // The mail sentences follow this server's state (lib/mailBlock.ts).
    const mail = riskMailState(sandbox);
    return (
        <div className="space-y-3 text-sm">
            <div className="grid gap-3 sm:grid-cols-2">
                {sections.map((section) => {
                    const codes = riskCodes(section.field, risk?.[section.field] ?? [], mail);
                    if (codes.length === 0) return null;
                    return (
                        <div key={section.field}>
                            <div className={`mb-1 text-xs font-semibold uppercase tracking-wide ${section.tone}`}>{t(section.title)}</div>
                            <ul className="list-disc space-y-0.5 pl-5 text-fg-muted">
                                {codes.map((code) => <li key={code}>{t(riskKey(code, mail) as TranslationKey)}</li>)}
                            </ul>
                        </div>
                    );
                })}
            </div>
            <p className="text-xs text-fg-subtle">{t('runtime.limits', { memory: limits.memory_mb, cpu: limits.cpu_percent, tasks: limits.tasks_max })}</p>
            <RuntimeSandboxLine sandbox={sandbox} above={sandboxAbove} admin={admin} />
            <p className="text-xs text-warning">{t('runtime.notCovered')}</p>
        </div>
    );
}
