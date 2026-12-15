import { useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { RotateCcw } from 'lucide-react';
import { useI18n } from '../i18n';
import type { TranslationKey } from '../i18n/en';
import { showToast } from './Toast';
import { Field, FormSection, RemoteGate, inputClass } from './ui';
import { apiErrorText, readApiError } from '../lib/apiError';
import { invalidate, lastKnown, useRemote } from '../lib/remote';
import { confirmAction } from '../lib/confirmAction';
import { followRequestProgress, resumeRequestProgress, type StepLabel } from '../lib/requestProgress';
import { answerBody, sendSettings, unitText, whoText } from '../lib/settingLimits';
import { useDraft } from './kit/save/draft';
import { ChangedMark, SaveBar, changedRowClass } from './kit/save/SaveBar';
import { useSaveWords } from './kit/save/words';

// A site's PHP settings within its limits (alpha.128, docs/SITE-LIMITS.md):
// GET/PUT /api/v1/domains/{id}/php/settings. Each limited field is a choice of
// presets clipped to the limit, the server's value marked "(Default)", a
// custom value, and "Reset to default" when the site has its own value; the
// limit and who set it are said beside it. "Values PHP uses now" shows what
// PHP really uses and where each value comes from (what a phpinfo page is
// opened for, without publishing one). The values are a draft (alpha.132): a
// changed field is marked and only Save in the bar sends them, following the
// server's steps; Discard puts the site's values back.
//
// Sitenin sınırlar içindeki PHP ayarları: hazır değerler, "(Varsayılan)",
// özel değer, "Varsayılana dön"; sınır ve koyan yanında yazar. Kayıt
// sunucunun adımlarını izler.

type Say = (key: TranslationKey, vars?: Record<string, string | number>) => string;

interface LimitField {
    field: 'memory' | 'time' | 'upload' | 'input_vars' | 'processes';
    setting: string;
    unit: 'mb' | 's' | 'count' | 'min';
    own: number | null;
    server: number | null;
    server_text?: string;
    default: number | null;
    ceiling: number | null;
    set_by?: string;
    set_by_name?: string;
    presets: number[];
    min: number;
    max: number;
    fixed?: boolean;
    effective: number | null;
    source: 'site' | 'server' | 'plan' | 'nginx_file';
    owner_file?: string;
    server_above_ceiling?: boolean;
    clamped?: boolean;
    app_name?: string;
    app_wish_mb?: number;
}

interface FreeField {
    field: 'display_errors' | 'error_level' | 'timezone' | 'short_open_tag';
    own: string;
    server: string;
    values?: string[];
}

interface LimitsView {
    domain: string;
    php_version: string;
    can_change: boolean;
    closed_by?: string;
    admin: boolean;
    limits: LimitField[];
    free: FreeField[];
    memory_at_once_mb?: number;
}

function decodeView(raw: unknown): LimitsView {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) throw new Error('shape');
    const body = raw as Record<string, unknown>;
    if (!Array.isArray(body.limits) || !Array.isArray(body.free) || typeof body.domain !== 'string') throw new Error('shape');
    return body as unknown as LimitsView;
}

const FIELD_ORDER: LimitField['field'][] = ['memory', 'time', 'upload', 'input_vars', 'processes'];
const bodyKey: Record<LimitField['field'], string> = { memory: 'memory_mb', time: 'time_s', upload: 'upload_mb', input_vars: 'input_vars', processes: 'processes' };

// admin (alpha.169 lab, A4): the steps name PHP-FPM and nginx to the
// administrator only; a customer and a reseller read them without the names.
// Adımlar PHP-FPM ve nginx adlarını yalnız yöneticiye söyler.
const stepLabels = (t: Say, admin: boolean): StepLabel[] => [
    { id: 'check', label: t('limits.step.check'), check: true },
    { id: 'pool', label: t(admin ? 'limits.step.pool' : 'limits.step.poolPlain') },
    { id: 'web_server', label: t(admin ? 'limits.step.web_server' : 'limits.step.web_serverPlain') },
];

/** One limited field: presets within the limit, the default, a custom value. */
function LimitInput({ f, value, onChange, disabled, t }: { f: LimitField; value: number | null; onChange: (v: number | null) => void; disabled: boolean; t: Say }) {
    const isProcesses = f.field === 'processes';
    const choices = [...new Set([...(f.presets ?? []), ...(value !== null && !isProcesses ? [value] : []), ...(isProcesses && value !== null ? [value] : [])])].sort((a, b) => a - b);
    const [custom, setCustom] = useState(value !== null && !f.presets.includes(value) && !isProcesses);
    const selectValue = custom ? 'custom' : value === null ? 'default' : String(value);
    const top = f.ceiling ?? f.max;
    const invalid = value !== null && (value < f.min || value > top);
    return (
        <div>
            <div className="flex flex-wrap gap-2">
                <select
                    value={selectValue}
                    disabled={disabled}
                    className={`${inputClass} field-md`}
                    onChange={(e) => {
                        const v = e.target.value;
                        if (v === 'custom') { setCustom(true); if (value === null) onChange(f.default ?? f.min); return; }
                        setCustom(false);
                        onChange(v === 'default' ? null : Number(v));
                    }}
                >
                    {!isProcesses && <option value="default">{t('limits.php.defaultOption', { value: f.default !== null ? unitText(t, f.unit, f.default) : '—' })}</option>}
                    {choices.map((n) => (
                        <option key={n} value={String(n)}>
                            {unitText(t, f.unit, n)}{n === f.default ? ` ${t('limits.php.defaultMark')}` : ''}
                        </option>
                    ))}
                    {!isProcesses && <option value="custom">{t('limits.php.custom')}</option>}
                </select>
                {(custom || (isProcesses && !choices.includes(value ?? -1))) && (
                    <input
                        type="number"
                        aria-label={t('limits.php.customLabel')}
                        min={f.min}
                        max={top}
                        value={value ?? ''}
                        disabled={disabled}
                        onChange={(e) => onChange(e.target.value === '' ? null : Number(e.target.value))}
                        className={`${inputClass} field-sm`}
                    />
                )}
            </div>
            <p className="mt-1 text-xs text-fg-subtle">
                {f.ceiling !== null
                    ? t('limits.php.limitBy', { limit: unitText(t, f.unit, f.ceiling), who: whoText(t, f.set_by, f.set_by_name) })
                    : t('limits.php.noLimit', { max: unitText(t, f.unit, f.max) })}
            </p>
            {invalid && <p className="mt-1 text-xs text-danger">{value !== null && value < f.min ? t('limits.php.belowMin', { min: unitText(t, f.unit, f.min) }) : t('limits.php.aboveLimit', { limit: unitText(t, f.unit, top) })}</p>}
            {f.fixed && <p className="mt-1 text-xs text-fg-muted">{t('limits.php.fixed')}</p>}
            {f.clamped && f.own !== null && f.ceiling !== null && (
                <p className="mt-1 text-xs text-fg" data-limit-clamped={f.field}>{t('limits.php.clamped', { value: unitText(t, f.unit, f.own), limit: unitText(t, f.unit, f.ceiling), who: whoText(t, f.set_by, f.set_by_name) })}</p>
            )}
            {f.server_above_ceiling && f.server !== null && <p className="mt-1 text-xs text-fg-muted">{t('limits.php.serverAbove', { server: unitText(t, f.unit, f.server) })}</p>}
            {f.app_name && f.app_wish_mb && f.ceiling !== null && (
                <p className="mt-1 text-xs text-fg" data-app-wish={f.field}>{t('limits.php.appWish', { app: f.app_name, wish: unitText(t, f.unit, f.app_wish_mb), limit: unitText(t, f.unit, f.ceiling), who: whoText(t, f.set_by, f.set_by_name) })}</p>
            )}
            {f.owner_file && <p className="mt-1 text-xs text-fg-muted">{t('limits.php.ownerFile', { file: f.owner_file })}</p>}
            {!isProcesses && value !== null && !disabled && (
                <button type="button" className="mt-1 inline-flex items-center gap-1 text-xs text-accent hover:underline" onClick={() => { setCustom(false); onChange(null); }}>
                    <RotateCcw className="h-3 w-3" aria-hidden />{t('limits.php.reset')}
                </button>
            )}
        </div>
    );
}

// The owner's rule of 13 Dec 2026: the five limits stay in sight with the
// Save bar that saves every value here; "Other PHP settings" and "Values PHP
// uses now" are drawn into the PHP part's "Advanced" fold (`advanced`, the
// fold's body), and the fold is told whether they are there and how many of
// their changes are not saved.
// Beş sınır ve Kaydet çubuğu görünür kalır; diğer ayarlar ve şu anki
// değerler "Gelişmiş" katlamasının içine çizilir.
export function SitePHPLimits({ domainId, domainName, readOnly = false, advanced, onAdvanced }: {
    domainId: number; domainName: string; readOnly?: boolean;
    advanced?: HTMLElement | null;
    onAdvanced?: (state: { shown: boolean; changes: number }) => void;
}) {
    const { t } = useI18n();
    const url = `/api/v1/domains/${domainId}/php/settings`;
    const view = useRemote(url, decodeView);
    const say = useSaveWords();
    // The site's own values as the server last gave them: the draft's base.
    const answer = lastKnown(view.remote)?.value;
    // Whether the reader is the administrator, for a window resumed after a reload.
    const admin = useRef(false);
    admin.current = !!answer?.admin;
    const known = useMemo(() => {
        if (!answer) return null;
        const own: Record<string, number | string | null> = {};
        for (const name of FIELD_ORDER) {
            const f = answer.limits.find((item) => item.field === name);
            if (f) own[f.field] = f.own;
        }
        for (const f of answer.free) own[f.field] = f.own || null;
        return own;
    }, [answer]);
    const draft = useDraft<Record<string, number | string | null>>(known);
    // Discard also resets each field's own "custom value" choice.
    const [resets, setResets] = useState(0);
    // What the fold holds: these parts whenever the answer is drawn, and the
    // changes of its fields that are not saved yet.
    const folded = answer ? answer.free.filter((f) => draft.isChanged(f.field)).length : 0;
    useEffect(() => {
        onAdvanced?.({ shown: !!answer, changes: folded });
    }, [onAdvanced, answer, folded]);
    useEffect(() => () => onAdvanced?.({ shown: false, changes: 0 }), [onAdvanced]);

    useEffect(() => {
        resumeRequestProgress({
            key: `phplimits.${domainId}`, labels: () => stepLabels(t, admin.current), t,
            progressTitle: () => t('limits.step.title', { name: domainName }), refusedSentence: 'limits.php.saveFailed',
            ended: () => { void view.retry(); },
        });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [domainId]);

    return (
        <RemoteGate remote={view.remote} checking={t('limits.php.checking')} failed={t('limits.php.unknown')} onRetry={() => void view.retry()} busy={view.reading}>
            {(shown) => {
                const v = shown.value;
                const fields = FIELD_ORDER.map((name) => v.limits.find((f) => f.field === name)).filter((f): f is LimitField => !!f);
                const current: Record<string, number | string | null> = {};
                for (const f of fields) current[f.field] = f.own;
                for (const f of v.free) current[f.field] = f.own || null;
                const values = draft.values ?? current;
                const disabled = readOnly || !v.can_change || draft.saving;
                const invalid = fields.some((f) => {
                    const value = values[f.field] as number | null;
                    return value !== null && (value < f.min || value > (f.ceiling ?? f.max));
                });
                const memory = fields.find((f) => f.field === 'memory');
                const processes = fields.find((f) => f.field === 'processes');
                const memoryNow = (values.memory as number | null) ?? memory?.default ?? null;
                const processesNow = (values.processes as number | null) ?? processes?.effective ?? null;

                const save = () => void draft.save(async (_changes, values) => {
                    const body: Record<string, number | string> = {};
                    for (const f of fields) body[bodyKey[f.field]] = (values[f.field] as number | null) ?? 0;
                    for (const f of v.free) body[f.field] = (values[f.field] as string | null) ?? '';
                    const end: { outcome: 'saved' | 'refused' | 'unknown' } = { outcome: 'refused' };
                    await confirmAction({
                        message: t('limits.php.save') + ' — ' + domainName,
                        progressTitle: t('limits.step.title', { name: domainName }),
                        action: async (report) => {
                            const progress = followRequestProgress(report, stepLabels(t, v.admin), t, `phplimits.${domainId}`);
                            let res: Response | null = null;
                            try {
                                res = await sendSettings(url, 'PUT', body, progress.headers);
                                progress.settle(res);
                                if (!res) {
                                    end.outcome = 'unknown';
                                    return { state: 'unknown', reason: t('common.resultUnknown') };
                                }
                                if (!res.ok) return { state: 'failed', reason: apiErrorText(await readApiError(res), t, 'limits.php.saveFailed') };
                                const answer = await answerBody(res);
                                end.outcome = 'saved';
                                invalidate('domains');
                                if (answer.nginx === 'kept') showToast('info', t('limits.php.keptNginx'));
                                return { state: 'done', message: t('limits.php.saved', { name: domainName }) };
                            } finally {
                                progress.settle(res);
                            }
                        },
                    });
                    if (end.outcome === 'saved') await view.retry();
                    return end.outcome;
                });
                const marked = (field: string) => (draft.isChanged(field) ? `-ml-2 rounded-r pl-2 ${changedRowClass}` : '');

                const main = (
                    <div data-php-limits="">
                        <FormSection title={t('limits.php.title')} description={t('limits.php.intro')}>
                            {!v.can_change && v.closed_by && (
                                <div className="mb-4 rounded-lg border border-warning-mark/60 bg-warning-mark/20 p-3 text-sm text-fg">
                                    {t('limits.php.closed', { who: v.closed_by === 'administrator' ? t('limits.who.server') : t('limits.who.reseller') })}
                                </div>
                            )}
                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                {fields.map((f) => (
                                    <div key={f.field} className={marked(f.field)}>
                                    <Field label={t(`limits.php.field.${f.field}` as TranslationKey)}>
                                        <LimitInput key={`${shown.observedAt}-${resets}-${f.field}`} f={f} t={t} disabled={disabled || (!!f.fixed && !v.admin)}
                                            value={values[f.field] as number | null}
                                            onChange={(next) => draft.set(f.field, next)} />
                                        {draft.isChanged(f.field) && <p className="mt-1 -ml-2"><ChangedMark /></p>}
                                        {f.field === 'upload' && <p className="mt-1 text-xs text-fg-subtle">{t('limits.php.hint.upload')}</p>}
                                        {f.field === 'time' && <p className="mt-1 text-xs text-fg-subtle">{t('limits.php.hint.time')}</p>}
                                        {f.field === 'processes' && memoryNow && processesNow && (
                                            <p className="mt-1 text-xs text-fg-subtle">{t('limits.php.processesHint', { n: processesNow, memory: unitText(t, 'mb', memoryNow), total: unitText(t, 'mb', memoryNow * processesNow) })}</p>
                                        )}
                                    </Field>
                                    </div>
                                ))}
                            </div>
                            {!readOnly && v.can_change && (
                                <SaveBar
                                    count={draft.count}
                                    saving={draft.saving}
                                    blockedBy={shown.stale ? say('stale') : invalid ? t('limits.php.fixValues') : undefined}
                                    onSave={save}
                                    onDiscard={() => { draft.reset(); setResets((n) => n + 1); }}
                                />
                            )}
                        </FormSection>
                    </div>
                );
                const rare = (
                    <>
                        <FormSection title={t('limits.php.free.title')}>
                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                {v.free.map((f) => {
                                    const value = (values[f.field] as string | null) ?? '';
                                    const serverOption = f.server ? t('limits.php.opt.server', { value: f.server }) : t('limits.php.opt.serverUnset');
                                    return (
                                        <div key={f.field} className={marked(f.field)}>
                                        <Field label={t(`limits.php.free.${f.field}` as TranslationKey)}>
                                            {f.field === 'timezone' ? (
                                                <input value={value} disabled={disabled} placeholder={t('limits.php.timezonePlaceholder')} className={`${inputClass} field-md`}
                                                    onChange={(e) => draft.set(f.field, e.target.value.trim() || null)} />
                                            ) : (
                                                <select value={value} disabled={disabled} className={`${inputClass} field-md`} onChange={(e) => draft.set(f.field, e.target.value || null)}>
                                                    <option value="">{serverOption}</option>
                                                    {(f.values ?? []).map((option) => (
                                                        <option key={option} value={option}>
                                                            {t((f.field === 'error_level' ? `limits.php.level.${option}` : `limits.php.opt.${option}`) as TranslationKey)}
                                                        </option>
                                                    ))}
                                                </select>
                                            )}
                                            {draft.isChanged(f.field) && <p className="mt-1 -ml-2"><ChangedMark /></p>}
                                        </Field>
                                        </div>
                                    );
                                })}
                            </div>
                        </FormSection>
                        <FormSection title={t('limits.php.effective.title')} description={t('limits.php.effective.intro')}>
                            <dl className="grid grid-cols-1 gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
                                {fields.map((f) => (
                                    <div key={f.field} className="flex justify-between gap-3 border-b border-border/60 py-1">
                                        <dt className="text-fg-muted">{t(`limits.php.field.${f.field}` as TranslationKey)}</dt>
                                        <dd className="text-fg">
                                            {f.effective !== null ? unitText(t, f.unit, f.effective) : '—'}{' '}
                                            <span className="text-xs text-fg-subtle">({t(`limits.php.source.${f.source}` as TranslationKey)})</span>
                                        </dd>
                                    </div>
                                ))}
                            </dl>
                        </FormSection>
                    </>
                );
                // Drawn into the fold's body; without one (no fold) beside the limits.
                return (
                    <>
                        {main}
                        {advanced === undefined ? rare : advanced ? createPortal(rare, advanced) : null}
                    </>
                );
            }}
        </RemoteGate>
    );
}
