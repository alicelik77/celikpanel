// SCREEN catalogue part "waitingWords" (16 December 2026, the beta's corrections
// of waiting operations): what a domain's deletion says while its removal from
// DNS waits for a busy server or its result is read (domains.), who holds the
// package system on the update card (panelUpdate.holder.), and how a site's
// scheduled task differs from cron (stasks.differences, moved from "siteTasks").
// A part of its own, because "sites", "settings" and "siteTasks" are at their
// budgets; no part's budget is raised.
// Since the R7 second fix round (17 December 2026) also the Problems now line of the server's
// own account files covered by a mount the net could not take off
// (pnow.site_view.*_server_files_covered), placed here by size only.
//
// "waitingWords" ekran parçası: bekleyen işlemlerin doğru cümleleri (alan adı
// silme, güncelleme kartındaki paket sistemi, zamanlanmış görev).

export const enWaitingWordsScreens = {
    'domains.deletionReason.dns_removal_waits_for_packages': 'This domain\'s removal from DNS is saved but not published yet: the server\'s operating system is installing or updating packages, and CelikPanel changes nothing on the server until that has finished. Nobody needs to do anything: CelikPanel publishes the removal by itself once the server is free, then finishes the deletion by itself. This page updates by itself.',
    'domains.deletionReason.dns_removal_waits_for_server': 'This domain\'s removal from DNS is saved but not published yet: another change, or the operating system\'s package manager, is still running on the server, and CelikPanel makes one change at a time. Nobody needs to do anything: CelikPanel publishes the removal by itself once the server is free, then finishes the deletion by itself. This page updates by itself.',
    'domains.deletionReason.dns_removal_result_reading': 'The removal of this domain from DNS has ended on the server, but its answer did not reach the request that sent it. CelikPanel reads its result by itself at its next check, within a few minutes, and sends nothing again: if it succeeded, the deletion then finishes by itself; if it failed, this page says why and what to do. Nobody needs to do anything now; this page updates by itself.',
    'domains.step.note.serverBusy': 'Saved; waiting for the server to be free (packages are being installed or updated, or another change runs). CelikPanel publishes it by itself.',
    'domains.step.note.resultReading': 'Ended on the server; CelikPanel reads its result by itself.',
    'panelUpdate.holder.list_refresh': 'The operating system\'s periodic package list refresh (apt-daily.service) has been running for {minutes} minutes. It only refreshes the package lists and installs nothing; it can hang on a package mirror that does not answer. Who acts: you, if it keeps running. Run the command below on this server: it stops only this refresh, which runs again at its next scheduled time. CelikPanel never stops it itself; this screen sees the server free within seconds.',
    'panelUpdate.holder.automatic_upgrade': 'The operating system\'s automatic upgrade (apt-daily-upgrade.service) has been installing or updating packages for {minutes} minutes. Do not stop it: an interrupted installation can leave packages half installed. Nobody needs to do anything: wait until it finishes.',
    'panelUpdate.holder.packagekit': 'PackageKit (packagekit.service) has been installing or updating packages for {minutes} minutes. Do not stop it: an interrupted installation can leave packages half installed. Nobody needs to do anything: wait until it finishes.',
    'panelUpdate.holder.command': 'A package command ({command}) has been running on this server for {minutes} minutes. Do not stop it while it installs or updates packages. If someone on this server started it, that person lets it finish or answers its question; otherwise wait until it finishes.',
    'stasks.differences': 'Each task runs as cron ran it: the same account, folder, shell and settings, and what it starts in the background keeps running, inside the limits. What differs: its output is kept with each run instead of being mailed; it starts without a login session, so the server’s per-login limits do not apply (the site’s limits do); a program that needs extra rights (set-user-id, such as sudo, crontab, ping or the server’s sendmail, which PHP’s mail() calls) runs without them, so a task sends mail by SMTP with a login; the shell’s $0 is the task’s own file; and a % in the command is an ordinary character (cron ended the command at the first %), so date +%F works as written.',
    'pnow.site_view.title_server_files_covered': 'This server’s own account files are covered by a mount CelikPanel could not take off',
    'pnow.site_view.body_server_files_covered': 'While CelikPanel bound the sites’ own copies of the account files again, a mount appeared on the server’s own {domain}, and CelikPanel could not take it off. Until it is gone, accounts other than one site’s may not be found, and adding or removing an account (also a site or an FTP login) may fail. CelikPanel switched that repair off until the Agent starts again. Who acts: the server’s owner. Next: restart the server (sudo reboot): a restart starts with the server’s own files; this line goes at the next check after it.',
} as const;

export type WaitingWordsScreenKey = keyof typeof enWaitingWordsScreens;
