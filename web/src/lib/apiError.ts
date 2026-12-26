import type { TranslationKey } from '../i18n/en';

// The API error contract (B1, Jul 18): every error body is one JSON shape —
// {error, code?, action?}. `code` is a stable machine constant for a
// deliberate refusal; the UI prefers its localized text (`err.<CODE>`) over
// the server's English message. `action` is an in-panel path that fixes the
// refusal; its button label is `err.<CODE>.action`.
//
// API hata sözleşmesi (B1, 18 Tem): her hata gövdesi tek JSON biçimidir —
// {error, code?, action?}. `code` bilinçli bir reddin sabit makine
// sabitidir; UI, sunucunun İngilizce mesajı yerine yerelleştirilmiş metnini
// (`err.<CODE>`) tercih eder. `action` reti düzelten panel-içi yoldur;
// düğme etiketi `err.<CODE>.action` anahtarıdır.

export interface ApiError {
    message: string;
    code?: string;
    action?: string;
    // reason refines code. The server works out which of several things caused
    // a coded refusal and says so; a screen that has words for that reason uses
    // them, and one that does not falls back to the sentence for the code,
    // which is what every screen did before this existed.
    // reason, code'u inceltir. O gerekçe için sözü olan ekran onu kullanır;
    // olmayan, kodun cümlesine döner.
    reason?: string;
    // detail refines reason with one reviewed machine token: for a crontab that
    // could not be read, the cause the server verified itself (`cron_allow`,
    // `cron_deny`). A screen uses it only for the tokens it has words for.
    // The server's own printed line is not this; it travels in `vars.detail`.
    // detail, reason'ı gözden geçirilmiş tek bir makine belirteciyle inceltir.
    // Sunucunun kendi yazdığı satır bu değildir; o `vars.detail` içindedir.
    detail?: string;
    // These flags are proof-bearing outcome fields, not synonyms. In
    // particular, partial_success alone must never be treated as proof that a
    // host mutation happened; only mutation_applied === true carries that
    // meaning.
    partialSuccess?: boolean;
    mutationApplied?: boolean;
    // details: the refusal's evidence, one display line per item — e.g. the
    // sites that block removing a runtime version (B3d). Additive: absent on
    // older responses, safely ignored by older screens.
    // details: retin kanıtı, kalem başına bir görüntü satırı — örn. bir
    // runtime sürümünün kaldırılmasını engelleyen siteler (B3d). Eklemeli:
    // eski cevaplarda yok, eski ekranlar güvenle yok sayar.
    details?: string[];
    // vars: named values the localized sentence for code needs, e.g. the
    // blocking directory for HOSTING_ROOT_NOT_TRAVERSABLE. Additive; only
    // string values are kept.
    // vars: kodun yerel cümlesinin ihtiyaç duyduğu adlı değerler. Eklemeli.
    vars?: Record<string, string>;
    // restore: after a service refused CelikPanel's text for a site file,
    // whether putting the previous file back was confirmed ('confirmed') or
    // not ('unconfirmed'). Additive; an unconfirmed restore selects the
    // sentence `err.<CODE>[.<reason>].unconfirmed`.
    // restore: önceki dosyanın geri konduğu doğrulandı mı. Eklemeli.
    restore?: string;
    // service: after such a put-back, what happened to the service
    // ('reloaded', 'not_reloaded', 'not_running', 'reload_failed');
    // serviceReason refines not_reloaded ('config_refused_elsewhere',
    // 'check_unavailable'); serviceActive is whether it runs now ('true',
    // 'false', 'unknown'). Additive (set12 cell RP1); a confirmed restore
    // whose service was not reloaded or not running selects the sentence
    // `siteConfig.service.<file kind>.<service>[.<serviceReason>]` (screen half).
    service?: string;
    serviceReason?: string;
    serviceActive?: string;
    // state: the database tool's refusal carries its state (code, who acts, next
    // step, its words in both languages); kept as sent, decoded by the screen
    // that shows it (lib/dbManagerState). Additive.
    // state: veritabanı aracının reddi kendi durumunu taşır; gösteren ekran çözer.
    state?: unknown;
}

function stringVars(value: unknown): Record<string, string> | undefined {
    if (!value || typeof value !== 'object' || Array.isArray(value)) return undefined;
    const vars: Record<string, string> = {};
    for (const [name, item] of Object.entries(value)) {
        if (typeof item === 'string') vars[name] = item;
    }
    return Object.keys(vars).length > 0 ? vars : undefined;
}

// readApiError tolerates all three generations of error bodies: the coded
// JSON envelope, legacy plain text, and an empty body. This is THE one way
// to read an error response — do not hand-roll res.text()/res.json().
// readApiError üç kuşak hata gövdesini de tolere eder: kodlu JSON zarf,
// eski düz metin ve boş gövde. Hata cevabı okumanın TEK yolu budur —
// elle res.text()/res.json() yazmayın.
export async function readApiError(res: Response): Promise<ApiError> {
    try {
        const text = (await res.text()).trim();
        if (!text) return { message: '' };
        try {
            const d = JSON.parse(text);
            if (d && typeof d === 'object' && ('error' in d || 'code' in d)) {
                // words: the server's sentence in every language (writeCodedWords),
                // by code; the document carries the language the screen is drawn in.
                const said = d.words?.[globalThis.document?.documentElement?.lang ?? ''];
                return {
                    message: (typeof said === 'string' && said) || d.error || '',
                    code: d.code,
                    action: d.action,
                    reason: typeof d.reason === 'string' && d.reason ? d.reason : undefined,
                    detail: typeof d.detail === 'string' && d.detail ? d.detail : undefined,
                    partialSuccess: d.partial_success === true ? true : undefined,
                    mutationApplied: d.mutation_applied === true ? true : undefined,
                    details: Array.isArray(d.details)
                        ? d.details.filter((item: unknown): item is string => typeof item === 'string')
                        : undefined,
                    vars: stringVars(d.vars),
                    restore: typeof d.restore === 'string' && d.restore ? d.restore : undefined,
                    service: typeof d.service === 'string' && d.service ? d.service : undefined,
                    serviceReason: typeof d.service_reason === 'string' && d.service_reason ? d.service_reason : undefined,
                    serviceActive: typeof d.service_active === 'string' && d.service_active ? d.service_active : undefined,
                    ...(d.state && typeof d.state === 'object' ? { state: d.state } : {}),
                };
            }
        } catch {
            /* legacy plain text / eski düz metin */
        }
        return { message: text };
    } catch {
        return { message: '' };
    }
}

type T = (key: TranslationKey, vars?: Record<string, string | number>) => string;

// Rights refusals (alpha.117, D-042): the server names the right and who can
// open it in English (`vars.name`, `vars.grantor`). The one place a screen
// turns them into the reader's language: the permission by its catalogue
// label, and "the administrator" or "your provider (<name>)" by the
// catalogue's words. Without those words the server's own stay.
// Hak retleri: sunucu hakkı ve kimin açabileceğini İngilizce adlandırır;
// ekran bunları burada okurun diline çevirir.
function refusalVars(e: ApiError, t: T): Record<string, string> | undefined {
    // D-049: the Programs tab's "compiles code while it runs" refusal names its grantor the same way.
    const jit = e.code === 'RUNTIME_APP' && (e.reason === 'jit_not_granted' || e.reason === 'jit_create_not_granted' || e.reason === 'jit_settings_not_granted');
    // R4a fix round 9 (the lab's D3): the administrator's held port names its holder's kind
    // (root, service, site, account) by the screen's words for it; no words, no sentence.
    if ((e.code === 'APP_REACH_ENTRY' || e.code === 'HOSTING_REACH_ENTRY') && e.vars?.holder) {
        const key = 'reach.holder.' + e.vars.holder;
        const holder = t(key as TranslationKey);
        const vars: Record<string, string> = { ...e.vars };
        delete vars.holder;
        if (holder !== key) vars.holder = holder;
        return vars;
    }
    if (e.code !== 'RIGHT_NOT_GRANTED' && e.code !== 'NOT_OFFERED' && !jit) return e.vars;
    const vars: Record<string, string> = { ...(e.vars ?? {}) };
    const say = (key: string, values?: Record<string, string>) => {
        const text = t(key as TranslationKey, values);
        return text === key ? null : text;
    };
    if (vars.right) vars.name = say('rights.perm.' + vars.right) ?? vars.name ?? vars.right;
    // 6 Dec 2026 (the lab's D2): a kind of program is named by the screen's
    // words for it, never by the server's English name.
    const kind = vars.item === 'runtime:program' ? 'program' : vars.item?.startsWith('component:python:') ? 'python' : '';
    if (kind) vars.name = say('runtime.admin.kind.' + kind) ?? vars.name;
    const provider = /^your provider \((.+)\)$/.exec(vars.grantor ?? '');
    const grantor = provider ? say('rights.grantor.provider', { name: provider[1] }) : say('rights.grantor.administrator');
    if (grantor) vars.grantor = grantor;
    return vars;
}

// dpkg refuses every package change until the server's owner has run one
// command (cmd/panel package_repair.go sends the state as `reason` and the
// command as `vars.command`). The same two sentences serve every place that
// can meet it; they end with the command.
// dpkg'nin beklediği tek komut: iki cümle, rastlanabilecek her yerde aynıdır.
const PACKAGE_REPAIR: Record<string, TranslationKey> = {
    package_manager_interrupted: 'services.operation.packageInterrupted',
    package_reinstall_required: 'services.operation.packageReinstall',
    package_dependencies_missing: 'services.operation.packageMissing',
};

/** The same reason and command in an answer that only read (cmd/panel packageRepairNote), as the refusal it stands for. */
export function packageRepairNote(raw: unknown): ApiError | undefined {
    const { reason, command } = (raw ?? {}) as Record<string, unknown>;
    return typeof reason === 'string' && PACKAGE_REPAIR[reason] && typeof command === 'string'
        ? { message: '', code: 'PACKAGE_REPAIR', reason, vars: { command } } : undefined;
}

const UNFILLED = /\{\w+\}/;

// apiErrorText prefers the localized text of a coded refusal and falls back
// to the server message, then to a generic error.
// apiErrorText, kodlu reddin yerelleştirilmiş metnini tercih eder; sunucu
// mesajına, o da yoksa genel hataya düşer.
export function apiErrorText(e: ApiError, t: T, fallbackKey: TranslationKey = 'common.error'): string {
    const repair = PACKAGE_REPAIR[e.reason ?? ''];
    if (e.code && repair && e.vars?.command !== undefined) {
        const what = t(('err.' + e.code) as TranslationKey);
        return [what === 'err.' + e.code ? '' : what, t(repair), e.vars.command].filter(Boolean).join(' ');
    }
    if (e.code) {
        const vars = refusalVars(e, t);
        // The refined sentence first: a refusal that named which of several
        // causes it was deserves the words for that cause, not the words that
        // cover all of them. R-068 is the case this was written for - "another
        // server change or package-manager task" was one sentence for three
        // situations, one of which does not end by waiting.
        // Önce inceltilmiş cümle: hangi sebep olduğunu adlandıran bir ret, o
        // sebebin sözlerini hak eder; hepsini kapsayanları değil.
        // A restore that was not confirmed has its own sentence: the one for
        // the confirmed case would say the previous file is back.
        if (e.restore === 'unconfirmed') {
            const keys = [e.reason ? 'err.' + e.code + '.' + e.reason + '.unconfirmed' : '', 'err.' + e.code + '.unconfirmed'];
            for (const candidate of keys) {
                if (!candidate) continue;
                const named = t(candidate as TranslationKey, e.vars);
                if (named !== candidate) return named;
            }
            // No sentence for it: the server's own words say it.
            if (e.message) return e.message;
        }
        // The previous file is back and the service was deliberately not
        // reloaded (its check refused the configuration elsewhere) or was
        // not running: the sentence for the confirmed case would say it
        // keeps running with the file. A sentence that names the check's
        // line is used only when the answer carries it (administrators).
        // These sentences belong to the site-file screens (the screen half
        // of the catalogue, `siteConfig.service.<file kind>.<service>…`): such
        // a refusal is only answered on a screen, and while the screen half
        // is not loaded the server's own sentence stands.
        const fileKind = e.code === 'SITE_CONFIG_NGINX_REFUSED' ? 'nginx_vhost' : e.code === 'SITE_CONFIG_SERVICE_REFUSED' ? e.reason : undefined;
        if (fileKind && e.restore === 'confirmed' && (e.service === 'not_reloaded' || e.service === 'not_running')) {
            const prefix = 'siteConfig.service.' + fileKind + '.' + e.service;
            // A service that is not running now (service_active 'false') was
            // not reloaded, but it does not "keep running": its own sentences
            // come first, and never the ones that say it does. 'unknown' and
            // 'true' keep the sentences above.
            // Şu anda çalışmayan hizmet "çalışmaya devam etmiyor": önce onun
            // cümleleri gelir; çalıştığını söyleyenler hiç seçilmez.
            const stopped = e.service === 'not_reloaded' && e.serviceActive === 'false';
            const keys = stopped
                ? [
                      ...(e.serviceReason === 'check_unavailable' ? [prefix + '.check_unavailable.stopped'] : []),
                      prefix + '.stopped',
                      prefix + '.stopped.plain',
                  ]
                : e.serviceReason ? [prefix + '.' + e.serviceReason, prefix] : [prefix];
            for (const candidate of keys) {
                const named = t(candidate as TranslationKey, e.vars);
                if (named !== candidate && !named.includes('{line}')) return named;
            }
            if (e.message) return e.message;
        }
        // A sentence whose value did not come with the answer would show its
        // "{name}" to the reader: it is not used (alpha.133 round 5).
        if (e.reason) {
            const refined = ('err.' + e.code + '.' + e.reason) as TranslationKey;
            const named = t(refined, vars);
            if (named !== refined && !UNFILLED.test(named)) return named;
        }
        const key = ('err.' + e.code) as TranslationKey;
        const s = t(key, vars);
        if (s !== key && !UNFILLED.test(s)) return s;
    }
    return e.message || t(fallbackKey);
}

// apiErrorActionLabel: the fix-it button's label for a coded refusal that
// carries an action path; '' when there is nothing to render.
// apiErrorActionLabel: action yolu taşıyan kodlu ret için düğme etiketi;
// çizilecek bir şey yoksa ''.
export function apiErrorActionLabel(e: ApiError, t: T): string {
    if (!e.code || !e.action) return '';
    const key = ('err.' + e.code + '.action') as TranslationKey;
    const s = t(key);
    return s !== key ? s : t('common.goFix');
}

// refusalParts: a refusal split into the sentence a person reads and the
// server's own words, when those are all there is (alpha.132, principle P5).
// A coded refusal with words of its own is `text` alone. Otherwise `text` is
// the screen's sentence (or, without one, a plain generic sentence) and `raw`
// keeps the server's message, which the screen shows under a closed "Details"
// (ErrorBanner) instead of printing it inline in another language.
// refusalParts: okunacak cümle ve yalnız sunucunun sözü varsa onun metni;
// ham metin satır içinde değil, kapalı "Ayrıntı" altında gösterilir.
export function refusalParts(e: ApiError, t: T, sentenceKey?: TranslationKey): { text: string; raw?: string } {
    const text = apiErrorText(e, t, sentenceKey ?? 'common.error');
    const raw = e.message.trim();
    if (!raw || text !== e.message) return { text };
    return { text: t(sentenceKey ?? 'kit.detail.generic'), raw };
}

// The server's own words may be shown to everyone only when they name no
// server internals: no file path, no service unit and no command. Otherwise
// only an administrator reads them (ErrorBanner); others are told who can.
// Sunucunun sözü yalnız yol, birim adı ya da komut içermiyorsa herkese gösterilir.
// Any slash (a path; addresses count too), a quoted command line, a service unit or a command.
const SERVER_INTERNALS = /[/`]|\.(service|timer)\b|\b(sudo|systemctl|journalctl|apt)\b/;
export const serverTextForEveryone = (raw: string) => !SERVER_INTERNALS.test(raw);

// refusalText: what a refused change says in one string (a toast, a progress
// window's reason). The screen's sentence keeps the server's reason beside it
// (owner feedback 2026-10-31); a coded refusal with words says them.
// refusalText: tek dizgede reddin cümlesi; sunucunun nedeni atılmaz.
export function refusalText(e: ApiError | null, t: T, sentenceKey: TranslationKey): string {
    if (!e) return t(sentenceKey);
    const { text, raw } = refusalParts(e, t, sentenceKey);
    return raw ? t('problem.failedBecause', { sentence: text, reason: raw }) : text;
}

// What a toast carries beside the sentence: the refusal's fix (its action
// path, opened with the screen's navigate) and its code under Technical
// details. Undefined when there is neither.
// Bildirimin cumle yaninda tasidiklari: duzeltme dugmesi ve kod.
export function refusalToast(e: ApiError | null, t: T, navigate?: (to: string) => void) {
    if (!e) return undefined;
    const label = navigate && e.action ? apiErrorActionLabel(e, t) : '';
    const action = label && navigate && e.action ? { label, run: () => navigate(e.action!) } : undefined;
    const details = e.code ? { label: t('problem.details'), text: e.code } : undefined;
    return action || details ? { action, details } : undefined;
}
