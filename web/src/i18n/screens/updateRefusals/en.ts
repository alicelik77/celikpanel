// SCREEN catalogue part "updateRefusals" (alpha.150 fourth fix round, split out of "errors" when
// its Turkish file filled it): the words of the panel update's own refusals and unknown results
// that the update card and the update tracker show once the screens are loaded
// (err.PANEL_UPDATE_*; the codes the shell must show before any screen loads stay in ../../en.ts).
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived. apiErrorText
// never shows a key it cannot resolve: until this part is here it says the
// server's own sentence.
//
// EKRAN katalogu parçası "updateRefusals": panel güncellemesinin kendi retlerinin ve
// bilinmeyen sonuçlarının sözleri ("errors" parçasından ayrıldı).

export const enUpdateRefusalsScreens = {
    'err.PANEL_UPDATE_SITE_MOVE_RUNNING': 'A site is being moved into its limits or its scheduled tasks are being changed, so the update was not started: it would stop the panel’s agent in the middle of that. Wait until it has finished, then start the update again.',
    // alpha.150 fix round G3: the panel's own worker is moving one site; its move's bound, then the update again.
    'err.PANEL_UPDATE_SITE_AUTO_MOVE_RUNNING': 'One site is being moved into its limits right now, so the update was not started: it would stop the panel’s agent in the middle of that move. That move ends within about 12 minutes, and the panel starts no other site meanwhile. Start the update again then.',
    // alpha.150 lab D5: the update service's own refusal before anything started. Fourth fix round
    // (review finding 3): another browser's update may be running (the agent's refusal is not typed),
    // so the sentence says to wait for it first; every path of it logs its reason in the panel's journal.
    'err.PANEL_UPDATE_START_REFUSED': 'The update service on this server did not accept this update, so nothing was started. If another update is running (for example one started from another browser), wait until it has finished. Then check for updates again and start the update; if it is refused again, the administrator reads why in the panel’s journal (sudo journalctl -u celikpanel-panel).',
    // alpha.150 fourth fix round: the server's own unknown result of the start (it could not read
    // whether this request already exists); the page keeps following it. ".checked": shown once the
    // server's negative receipt proved nothing was started.
    'err.PANEL_UPDATE_STATUS_UNAVAILABLE': 'The server could not check whether this update request already exists: its update service could not read its own records. Nothing is known to have started. This page keeps reading this request’s state and shows its result here; do not start another update meanwhile. If it stays like this for several minutes, the administrator reads why in the panel’s journal (sudo journalctl -u celikpanel-panel).',
    'err.PANEL_UPDATE_STATUS_UNAVAILABLE.checked': 'The server could not check at first whether this update request already existed; it has since confirmed that nothing was started for it and that it cannot start later. Start the update again. If the same answer comes back, the administrator reads why in the panel’s journal (sudo journalctl -u celikpanel-panel).',
} as const;

export type UpdateRefusalsScreenKey = keyof typeof enUpdateRefusalsScreens;
