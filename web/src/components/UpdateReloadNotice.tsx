import { useEffect, useRef, useState } from 'react';
import { useI18n } from '../i18n';
import { useAccessGuidance } from '../lib/accessGuidance';
import { reloadWhenPanelAnswers } from '../lib/panelAnswer';

export const UPDATE_RELOAD_EVENT = 'celikpanel:update-reload';
/** Long enough to read why, and that unsaved input is lost, before the page is replaced. */
export const UPDATE_RELOAD_DELAY_MS = 7000;

// A tab kept open across an update can ask for a part of the interface that the
// server no longer has. The entry point then reloads the page once. That used to
// happen without a word, also on a page with unsaved input. This component
// claims the reload when it can say why: it shows the reason and what is lost,
// then reloads. Before the interface and its wording have arrived there is
// nothing typed to lose and nothing to say it with, so the entry point reloads
// at once, as before.
//
// Guncelleme sirasinda acik kalan sekme, sunucuda artik bulunmayan bir arayuz
// parcasini isteyebilir. Giris noktasi o zaman sayfayi bir kez yeniden yukler.
// Bu bilesen, nedenini soyleyebildiginde yeniden yuklemeyi ustlenir: nedeni ve
// neyin kayboldugunu gosterir, sonra yukler. Arayuz ve metni gelmeden once giris
// noktasi eskisi gibi hemen yeniden yukler.
export function UpdateReloadNotice() {
    const { screensReady } = useI18n();
    const guidance = useAccessGuidance();
    const [reloading, setReloading] = useState(false);
    const able = useRef(false);
    able.current = !!guidance && screensReady;
    useEffect(() => {
        let timer: number | undefined;
        let stopWaiting: (() => void) | undefined;
        const announce = (event: Event) => {
            if (!able.current) return;
            event.preventDefault();
            if (timer !== undefined) return;
            setReloading(true);
            // The part may have failed because the panel is restarting for an
            // update: the reload waits for the panel's answer (alpha.166).
            timer = window.setTimeout(() => { stopWaiting = reloadWhenPanelAnswers(); }, UPDATE_RELOAD_DELAY_MS);
        };
        window.addEventListener(UPDATE_RELOAD_EVENT, announce);
        return () => { window.removeEventListener(UPDATE_RELOAD_EVENT, announce); window.clearTimeout(timer); stopWaiting?.(); };
    }, []);
    return reloading && guidance ? <guidance.UpdateReloadLine /> : null;
}
