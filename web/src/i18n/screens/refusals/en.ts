// SCREEN catalogue part "refusals": what a refused change says on its screen,
// the database forms in words (dbm., ddb.) and a password shown once
// (secret.), owner feedback 2026-10-31.
// "refusals" ekran parcasi: reddedilen degisikligin cumleleri, veritabani
// formlari ve bir kez gosterilen parola.

export const enRefusalsScreens = {
    "users.createFailed": "The user was not created",
    "users.changeFailed": "The change was not made",
    "plans.saveFailed": "The plan was not saved",
    "plans.deleteFailed": "The plan was not deleted",
    "dnssec.signFailed": "The zone was not signed",
    "domains.deleteFailed": "The domain was not deleted",
    "backup.createFailed": "The backup was not made",
    "backup.restoreFailed": "The backup was not restored",
    "backup.deleteFailed": "The backup was not deleted",
    "backup.downloadFailed": "The backup could not be downloaded",
    "backup.auto.saveFailed": "The backup schedule was not saved",
    "mailauth.autoFailed": "Automatic mail setup was not queued",
    "mailauth.keyFailed": "The DKIM key was not created",
    "mailauth.applyFailed": "The record was not added",
    "mail.quotaFailed": "The mailbox's largest size was not changed",
    "mail.deleteAccountFailed": "The mailbox was not deleted",
    "mail.deleteForwarderFailed": "The forwarder was not deleted",
    "databases.deleteDbFailed": "The database was not deleted",
    "addons.grantFailed": "The add-on was not given",
    "addons.revokeFailed": "The add-on was not taken back",
    "panelCert.failedTechnical": "The certificate for {domain} was not issued. The Panel keeps serving its current certificate. The reason is under Technical details: correct it, then request the certificate again.",

    "secret.shownOnce": "This password is shown only now. Copy it and keep it somewhere safe: it is not stored and cannot be shown again.",
    "secret.copy": "Copy password",
    "secret.saved": "I saved it, close",
    "secret.copied": "Copied.",
    "secret.copyFailed": "Could not copy. Select the password and copy it by hand.",


    "ddb.title": "Databases",
    "ddb.subtitle": "The databases of {domain}",
    "ddb.create": "Create database",
    "ddb.creating": "Creating…",
    "ddb.formTitle": "New database",
    "ddb.name": "Database name",
    "ddb.prefix": "Its full name will be {name}",
    "ddb.tooLong": "This name is too long by {over}: make it shorter.",
    "ddb.tooLongUnderscores": "This name is too long by {over}: make it shorter, or use fewer underscores (each underscore counts as two characters).",
    "ddb.nameCharacters": "The name may hold only the letters a–z, digits and underscores (no accented letters, hyphens or spaces).",
    "ddb.type": "Database engine",
    "ddb.password": "Password",
    "ddb.passwordPlaceholder": "A strong password",
    "ddb.createdAt": "Created:",
    "ddb.namePasswordRequired": "Enter a name and a password.",
    "ddb.created": "Database {name} created",
    "ddb.createFailed": "The database was not created",
    "ddb.confirmDelete": "Delete the database {name}? All its data is lost; this cannot be undone.",
    "ddb.deleted": "Database {name} deleted",
    "ddb.deleteFailed": "The database was not deleted",

    // alpha.145 lab, D1: a change refused while the previous one's end is
    // being recorded, or could not be (reason of service_operation_busy).
    "err.service_operation_busy.settling": "Nothing was started: the panel could not yet record the end of the previous server change and is reading what the server did (an interrupted install is first run once more). Nobody needs to act: this ends by itself once that change has finished. Then press the same button again.",
    // 26 Dec 2026: the start after a power cut; it ends by itself. And the
    // closed state a start leaves when it could not finish the check.
    "err.service_operation_busy.startup_deciding": "Nothing was started: the server restarted while a change was running. The panel waits until the server has finished starting and has checked what was done. Nothing is needed from you: this ends by itself within a few minutes. Then press the same button again.",
    "err.SUBSYSTEM_DEGRADED": "Nothing was started: when the panel started it could not finish a server change that had been interrupted, so further changes of this kind wait. Websites, mail and DNS keep running. You, the server owner: first check the server agent (sudo systemctl status celikpanel-agent; start it if it is stopped), then run sudo systemctl restart celikpanel-panel (only the panel’s web process restarts). At its start the panel checks the interrupted change again. Then press the same button again.",
    "err.SUBSYSTEM_DEGRADED.unfinished_packages": "Nothing was started: a package installation on this server was cut off, for example by a power cut, so the panel cannot check yet what became of the server change that was interrupted with it. Further changes of this kind wait; websites, mail and DNS keep running. You, the server owner: press Finish where Setup or Components shows it, or run the command shown beside it on the server. Once nothing is unfinished, the panel checks by itself, usually within half a minute; a restart is not needed. Then press the same button again.",
    // After a restart, the run again of an interrupted change that the server
    // kept refusing as busy: what is known, who checks, and that other
    // changes can be made again.
    "err.service_operation_rerun_host_busy": "The interrupted change could not be run again because the server stayed busy (the package manager or another change); what its first run did is not known. You, the administrator: check the component’s state on its page and start the change again if needed. Other changes can be made again.",
    "err.service_operation_reread_host_busy": "The result of the interrupted change could not be read because the server stayed busy; whether it was made is not known. You, the administrator: check its state on its page and start it again if needed. Other changes can be made again.",
    "err.service_operation_busy.unsettled": "Nothing was started: the panel could not record the end of the previous server change. You, the server owner: first check the server agent (sudo systemctl status celikpanel-agent; start it if it is stopped), then run sudo systemctl restart celikpanel-panel (only the panel’s web process restarts; websites, mail and DNS keep running). At its start the panel records what was done. Then press the same button again.",
} as const;

export type RefusalsScreenKey = keyof typeof enRefusalsScreens;
