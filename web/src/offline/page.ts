import { savedRecoveryRequestId, UPDATE_MARKER_KEY } from '../lib/recoveryObservation';
import { panelAnswered } from '../lib/panelAnswer';
import { firstLocale, languageOf, readyLanguages, type Locale } from '../i18n/languages';
import { moreOffline } from '../i18n/more/offline';
import { copy } from './copy';
import { checkDelay, offlineState, restartNamed, takeAutomaticReturn } from './state';
import './style.css';

const read = (key: string) => { try { return localStorage.getItem(key); } catch { return null; } };
let locale: Locale = firstLocale(read('celikpanel.lang'), navigator.language);
const marker = read(UPDATE_MARKER_KEY);
const id = savedRecoveryRequestId(marker);
const get = <T extends HTMLElement>(name: string) => document.getElementById(name) as T;
// The browser's own list: this page brings no component of the panel.
const language = get<HTMLSelectElement>('language');
language.innerHTML = readyLanguages.map(({ code, name }) => `<option value="${code}" lang="${code}">${name}</option>`).join('');
// The page's three states are counted from the moment it appeared, or was
// shown again (state.ts).
let shownAt = Date.now();
let checking = false;
// The last check's answer, and whether the automatic return was refused for it.
let answered = false;
let returnRefused = false;
let leaving = false;
let pending: AbortController | null = null;
let timer: number | undefined;

const state = () => offlineState(Date.now() - shownAt, answered && returnRefused);

function render() {
    const current = state();
    // With the record of an update this browser started less than 30 minutes
    // ago, the wait names the restart an update makes; it says what usually
    // happens, never what did. An older record gives the neutral wait.
    const restarting = !!id && restartNamed(marker, Date.now());
    const headings = { waiting: restarting ? 'restartingTitle' : 'waitingTitle', answering: 'answeringTitle', unavailable: 'unavailableTitle' } as const;
    const said = locale === 'tr' ? copy.tr : { ...copy.en, ...moreOffline[locale] };
    const words = { ...said, title: said[headings[current]], waitingWords: said[restarting ? 'restartingText' : 'waitingText'] };
    document.documentElement.lang = locale;
    document.documentElement.dir = languageOf(locale).dir;
    document.title = `${words.title} | CelikPanel`;
    document.querySelectorAll<HTMLElement>('[data-copy]').forEach(el => {
        el.textContent = words[el.dataset.copy as keyof typeof words];
    });
    language.value = locale;
    get('waiting').hidden = current !== 'waiting';
    get('answering').hidden = current !== 'answering';
    get('unavailable').hidden = current !== 'unavailable';
    get<HTMLButtonElement>('check').disabled = checking;
    get('check').textContent = checking ? words.checking : words.check;
    get('connection').textContent = checking ? words.checking : words.noAnswer;
    get('reference').hidden = !id;
    get('no-reference').hidden = !!id;
    get('operation-command').hidden = !id;
    if (id) {
        // The recovery tool speaks English and Turkish.
        const toolLocale = locale === 'tr' ? 'tr' : 'en';
        get('operation-id').textContent = id;
        get('status-command').textContent = `sudo /usr/libexec/celikpanel/recovery status --request-id ${id} --lang ${toolLocale}`;
        // Owner-operated SSH view (docs/RECOVERY-ACCESS.md); the panel address names the server.
        const server = location.hostname.replace(/^\[|\]$/g, '') || 'SERVER';
        get('view-command').textContent = `ssh -t -o ExitOnForwardFailure=yes -L 127.0.0.1:2084:127.0.0.1:2084 USER@${server} sudo /usr/libexec/celikpanel/recovery view --request-id ${id} --lang ${toolLocale}`;
    }
    get('page').hidden = false;
}

// Back to the panel: its start page from the page's own address, otherwise the address that failed.
function returnToPanel() {
    leaving = true;
    window.clearTimeout(timer);
    if (location.pathname === '/recovery-offline.html') location.replace('/');
    else location.reload();
}

// The page asks on its timer whether the tab is shown or not (a browser slows
// the timers of a tab that is not shown by itself), and an answer takes even
// such a tab back to the panel.
function schedule() {
    window.clearTimeout(timer);
    if (!leaving) timer = window.setTimeout(() => void check(), checkDelay(state()));
}

// A tab shown again, or a kept page the browser shows again (Back): the wait
// starts again from this moment and the page asks at once. A page already on
// its way back to the panel stays on its way.
function shownAgain() {
    if (leaving) return;
    shownAt = Date.now();
    render();
    void check();
}

async function check() {
    if (checking || leaving) return;
    checking = true;
    render();
    const request = new AbortController(); pending = request;
    const timeout = window.setTimeout(() => request.abort(), 5000);
    try {
        // Without the sign-in (security lane A2, S1): the check proves only that the panel answers, as the update's own
        // probe does (401 AUTH_REQUIRED), and never meets a refusal of a sign-in this page knows nothing about.
        const response = await fetch('/api/v1/panel/availability', { method: 'GET', credentials: 'omit', cache: 'no-store', redirect: 'error', signal: request.signal });
        // This proves only a response, never an update result or authorization (lib/panelAnswer.ts).
        answered = panelAnswered(response.status, response.ok, await response.json());
    } catch { answered = false; }
    finally { window.clearTimeout(timeout); pending = null; checking = false; }
    // An answer takes the page back by itself, at most twice in two minutes in this tab (state.ts).
    returnRefused = answered && !takeAutomaticReturn(() => sessionStorage, Date.now());
    if (answered && !returnRefused) { returnToPanel(); return; }
    render();
    schedule();
}
language.addEventListener('change', () => { locale = languageOf(language.value).code; render(); });
get('check').addEventListener('click', () => void check());
get('open').addEventListener('click', returnToPanel);
window.addEventListener('pagehide', () => { window.clearTimeout(timer); pending?.abort(); });
window.addEventListener('pageshow', event => { if (event.persisted) { leaving = false; shownAgain(); } });
document.addEventListener('visibilitychange', () => { if (document.visibilityState === 'visible') shownAgain(); });
render();
void check();
