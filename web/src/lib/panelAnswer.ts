// "The panel answers": the one rule for the recovery page kept in the browser
// (src/offline/page.ts) and for a reload the application makes by itself.
// It proves only that the panel process answered its availability route, never
// an update's result, a sign-in or a permission (D-025): an answer that asks
// for a sign-in counts, since the panel gave it (alpha.166, 12 December 2026).
//
// "Panel yanit veriyor" kurali: tarayicida kayitli kurtarma sayfasi ile
// uygulamanin kendiliginden yaptigi yeniden yukleme ayni kurali kullanir.
// Yalniz panelin yanit verdigini kanitlar; guncellemenin sonucunu, oturumu ya
// da yetkiyi asla.

export function panelAnswered(status: number, ok: boolean, value: { schema?: unknown; state?: unknown; code?: unknown } | null): boolean {
    return ok && value?.schema === 'celikpanel-panel-availability/v1' && (['starting', 'ready'] as unknown[]).includes(value.state)
        || status === 401 && (['AUTH_REQUIRED', 'SIGNIN_COOKIES_DUPLICATE', 'SIGNIN_FROM_BEFORE_UPDATE', 'LOG_IN_AS_ENDED'] as unknown[]).includes(value?.code);
}

/** How often a waiting reload asks again while the panel does not answer. */
export const RELOAD_CHECK_MS = 3000;

/**
 * Reloads the page once the panel answers, asking every three seconds until
 * then. A reload made while the panel restarts would only meet the recovery
 * page; this waits for the panel instead. The request carries the page's own
 * sign-in, as every request of the application does (an omitted one would be
 * taken for a sign-out). Returns a stop for a caller that goes away first.
 */
export function reloadWhenPanelAnswers(): () => void {
    let stopped = false;
    let timer: number | undefined;
    const ask = async () => {
        let answered: boolean;
        const request = new AbortController();
        const limit = window.setTimeout(() => request.abort(), 5000);
        try {
            const response = await fetch('/api/v1/panel/availability', { cache: 'no-store', signal: request.signal });
            answered = panelAnswered(response.status, response.ok, await response.json());
        } catch {
            answered = false;
        } finally {
            window.clearTimeout(limit);
        }
        if (stopped) return;
        if (answered) window.location.reload();
        else timer = window.setTimeout(() => void ask(), RELOAD_CHECK_MS);
    };
    void ask();
    return () => { stopped = true; window.clearTimeout(timer); };
}
