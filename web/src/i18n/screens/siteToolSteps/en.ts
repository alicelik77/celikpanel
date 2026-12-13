// SCREEN catalogue part "siteToolSteps" (R3a second part, 2 Dec 2026): what the
// application catalogue and the WordPress tools say when a step of a site whose PHP
// runs in a service of its own did not end by its own program - the server could not
// start it inside the site's protection, or the site's memory or process limit ended
// it. Only the administrator's sentences (".administrator", "wpt.toolNotStartedAdmin")
// carry the step's name and the command that shows why. A part of its own, so the two
// screens' words for a tool step stay together; no existing part's budget changes.
//
// EKRAN katalogu parçası "siteToolSteps": uygulama kataloğunun ve WordPress
// araçlarının, sitenin koruması içinde başlamayan ya da sitenin sınırına takılan
// adımı için söyledikleri.

export const enSiteToolStepsScreens = {
    // The application catalogue (setup and removal).
    'err.APP_STEP_NOT_STARTED': 'This step of {app} did not run: the server could not start it inside the site’s protection. The server’s administrator reads why in the server’s journal and fixes it; then start the same action again, and it continues where it stopped.',
    'err.APP_STEP_NOT_STARTED.administrator': 'This step of {app} did not run: the server could not start it inside the site’s protection. Read why with sudo journalctl -u {unit} -n 50 and fix that; then start the same action again, and it continues where it stopped.',
    'err.APP_STEP_SITE_MEMORY': 'This step of {app} was ended because the site reached the memory its plan gives. Nothing else was stopped. Start the same action again when the site uses less memory, or ask for a plan with more memory; it continues where it stopped.',
    'err.APP_STEP_SITE_TASKS': 'This step of {app} stopped because the site reached the number of processes its plan gives. Start the same action again when the site runs fewer processes, or ask for a larger plan; it continues where it stopped.',
    // 14 Dec 2026: a failed setup as a reseller or a customer reads it; the
    // installer's own last messages are the administrator's only (Details),
    // so this sentence does not say they are shown below.
    'err.APP_SETUP_FAILED.reader': '{app}’s files are in place but its own setup did not finish. The site shows “being set up” so nobody else can finish it. Press Retry setup in the list; it continues where it stopped.',
    // The WordPress tools (status, update, copy).
    'err.WORDPRESS_TOOL_NOT_STARTED': 'The server could not start this WordPress step inside the site’s protection, so it did not run. The server’s administrator reads why in the server’s journal; once it is fixed, check or start it again.',
    'err.WORDPRESS_SITE_MEMORY_LIMIT': 'The WordPress step was ended because the site reached the memory its plan gives. Start it again when the site uses less memory, or ask for a plan with more memory.',
    'err.WORDPRESS_SITE_TASK_LIMIT': 'The WordPress step stopped because the site reached the number of processes its plan gives. Start it again when the site runs fewer processes, or ask for a larger plan.',
    'wpt.toolNotStartedAdmin': 'For the administrator: sudo journalctl -u {unit} -n 50 shows why.',
    'wpt.toolLimitNext': 'Check again',
} as const;

export type SiteToolStepsScreenKey = keyof typeof enSiteToolStepsScreens;
