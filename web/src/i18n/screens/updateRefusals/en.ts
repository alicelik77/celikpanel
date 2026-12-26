// SCREEN catalogue part "updateRefusals" (alpha.150 fourth fix round, split out of "errors" when
// its Turkish file filled it): the words of the panel update's own refusals and unknown results
// that the update card and the update tracker show once the screens are loaded
// (err.PANEL_UPDATE_*; the codes the shell must show before any screen loads stay in ../../en.ts),
// and since the beta bag the reasons of the update check's last result (panelUpdate.discoveryReason.).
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
    // Fifth fix round (review finding 2): the same answer to the status read of a request the page
    // follows. The start may have been accepted before, so this one does not say nothing started.
    'err.PANEL_UPDATE_STATUS_UNAVAILABLE.reading': 'The server could not read this update request’s state just now: its update service could not read its own records. This page keeps reading it and shows its result here; do not start another update meanwhile. If it stays like this for several minutes, the administrator reads why in the panel’s journal (sudo journalctl -u celikpanel-panel).',
    // Fourth fix round (review finding 4): every answer of the update's start has words of its own in
    // both languages (web/tests/update-start-words-a150.test.mjs reads the list the panel's handler can
    // give, kept by cmd/panel real_path_update_start_answers_test.go). Before the lookup:
    'err.PANEL_UPDATE_INVALID_REQUEST': 'The panel could not read this update request, so nothing was started. Reload this page, check for updates again, then start the update.',
    'err.PANEL_UPDATE_INVALID_CONFIRMATION': 'The update this page asked for is not exactly the one the panel found, or this panel changed after this page read it, so nothing was started. Check for updates again, then start the update.',
    // After the lookup (a request id that belongs to another update: the page makes a new one per press).
    'err.PANEL_UPDATE_REQUEST_CONFLICT': 'This update request’s identity already belongs to another update on this server, so nothing new was started. Check for updates again, then start the update; the page makes a new request for it.',
    // The agent did not answer: the result of a start is not known, so the page follows it.
    'err.PANEL_UPDATE_AGENT_UNAVAILABLE': 'The panel could not reach its update service on this server (CelikPanel’s agent). If an update was being started, it is not known whether it began: this page keeps reading its state and shows its result here. Otherwise check again in a minute. If it stays, the administrator reads the agent’s journal (sudo journalctl -u celikpanel-agent).',
    'err.PANEL_UPDATE_TIMEOUT': 'The panel’s update service on this server (CelikPanel’s agent) did not answer in time. If an update was being started, it is not known whether it began: this page keeps reading its state and shows its result here. Otherwise check again in a minute. If it stays, the administrator reads the agent’s journal (sudo journalctl -u celikpanel-agent).',
    // alpha.151 (boot ordering): the check on a server that has not finished starting.
    'err.PANEL_UPDATE_HOST_STARTING': 'This server has not finished starting (systemd still reports it as starting), so the update cannot be checked or started; nothing was changed. Nobody needs to act while it starts: press Check for updates again once it has started. If it stays like this, the server’s administrator runs systemctl list-jobs on the server to see what the boot is waiting for.',
    'err.PANEL_UPDATE_HOST_STARTING.systemd_no_answer': 'This server is busy: its system manager (systemd) did not answer in time, so it is not known yet whether the update can be checked or started. Nothing was changed and nothing needs repair: check for updates again in a few minutes.',
    'err.PANEL_UPDATE_HOST_STARTING.host_boot_cycle': 'This server has not finished starting: at this boot systemd dropped the start of {units} to break an ordering loop, so the update cannot be checked or started until the server has finished starting; nothing was changed. If it has not finished by itself within a few minutes, the server’s administrator runs this on the server: {command}. Then press Check for updates again.',
    // Beta bag (alpha.171 pre-candidate): the check could not read the release server. Its own
    // sentence per cause the agent names; none of them is about signed-update trust.
    'err.PANEL_UPDATE_RELEASE_UNREACHABLE': 'This server could not get an answer from the release server (celikpanel.net), so it is not known whether a newer version exists. Nothing was changed. Check the server’s network connection and name resolution (DNS); the check runs again by itself, or press Check for updates.',
    'err.PANEL_UPDATE_RELEASE_UNREACHABLE.name_not_resolved': 'This server could not look up the name of the release server (celikpanel.net), so it could not check for a newer version. Nothing was changed, and the update trust is not affected. Check the server’s name resolution (DNS) and network connection; the check runs again by itself, or press Check for updates once it works.',
    'err.PANEL_UPDATE_RELEASE_UNREACHABLE.unreachable': 'This server could not reach the release server (celikpanel.net): the connection was refused or no answer came in time. It is not known whether a newer version exists; nothing was changed. Check the server’s network connection and any firewall in front of it; the check runs again by itself, or press Check for updates.',
    'err.PANEL_UPDATE_RELEASE_UNREACHABLE.tls_failed': 'This server reached the release server (celikpanel.net), but the secure connection to it failed, so no answer was used. Nothing was changed. Check that the server’s date and time are right and that nothing on its network intercepts secure connections; the check runs again by itself, or press Check for updates.',
    'err.PANEL_UPDATE_RELEASE_UNREACHABLE.server_error': 'The release server (celikpanel.net) answered with an error or without a usable release, so it is not known whether a newer version exists. Nothing was changed, and nothing needs to be done on this server: the check runs again by itself, or press Check for updates later.',
    // The reasons of the update check's last result, shown on the update card (D-035). Moved here
    // whole from "settings" in the beta bag, when the release server's own causes filled that part.
    'panelUpdate.discoveryReason.release_unverified': 'could not get a verified answer from the release server (celikpanel.net)',
    'panelUpdate.discoveryReason.timeout': 'the check did not finish in time, so its result is not known',
    'panelUpdate.discoveryReason.not_supported': 'this panel and its Agent cannot use signed updates as they are installed',
    'panelUpdate.discoveryReason.identity_mismatch': 'the Agent reported a different running version than the panel',
    'panelUpdate.discoveryReason.invalid_answer': 'the answer was not a valid signed release for this server',
    'panelUpdate.discoveryReason.agent_unavailable': "the panel's Agent did not answer",
    'panelUpdate.discoveryReason.release_name_unresolved': 'this server could not look up the name of the release server (celikpanel.net); check its name resolution (DNS)',
    'panelUpdate.discoveryReason.release_unreachable': 'this server could not reach the release server (celikpanel.net); check its network connection',
    'panelUpdate.discoveryReason.release_tls_failed': 'the secure connection to the release server (celikpanel.net) failed; check the server’s date and time',
    'panelUpdate.discoveryReason.release_server_error': 'the release server (celikpanel.net) answered with an error; nothing needs to be done on this server',
    'panelUpdate.discoveryReason.update_active': 'an update was in progress',
    'panelUpdate.discoveryReason.server_busy': 'another change was in progress on the server',
    'panelUpdate.discoveryReason.setup_running': 'server setup was changing the server',
    'panelUpdate.discoveryReason.state_unverified': "the server's change state could not be read",
    'panelUpdate.discoveryReason.unknown': 'the result is not known',
} as const;

export type UpdateRefusalsScreenKey = keyof typeof enUpdateRefusalsScreens;
