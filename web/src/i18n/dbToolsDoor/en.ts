// Route-scoped copy of the database tools' card (security lane A2, slice B1, 30 November 2026): the tools open
// on their own door, port 1924. It ships with the databases screen's own chunk, so the critical boot path does not
// grow; ../dbToolsDoor.ts looks keys up in the I18nProvider's locale.
//
// Veritabanı araçları kartının metni: ekranın paketiyle gelir, ilk yükleme yolunu büyütmez.

export const enDbToolsDoor = {
    'dbtd.opening': 'Opening {name}…',
    'dbtd.oneAtATime': 'One tool at a time in a browser: opening phpMyAdmin closes an open phpPgAdmin window, and the other way round.',
    'dbtd.where': 'The tools open in a window of their own, at {address}.',
    'dbtd.import': 'Large files: use the panel’s own Import of the database on this page. The tools take only smaller files; phpMyAdmin’s Import page names its limit, and a file above what this server takes gets the tools’ own page that says so.',
    'dbtd.blocked': 'The browser did not let the panel open a new window. Open {name} with this link within a minute:',
    'dbtd.blockedLink': 'Open {name}',
    'dbtd.linkOld': 'That link is more than a minute old. Press Open {name} again.',
    'dbtd.noAnswer': 'The panel did not answer, so {name} did not open. Check the connection, then press Open {name} again.',
    'dbtd.refused': '{name} did not open: {reason}',
    'dbtd.notInstalled': '{name} is not installed on this server. The server administrator installs it under Components; then press Open {name} again.',
    'dbtd.removing': '{name} is being removed from this server, so it does not open. The server administrator can install it again under Components.',
    'dbtd.stateUnknown': 'The panel could not check whether {name} is installed, so it did not open. Press Open {name} again in a moment.',
    'dbtd.tooMany': 'Open was pressed too often in a short time. Wait a minute, then press Open {name} again.',
    'dbtd.starting': 'The panel is still starting, so the tools cannot open yet. Press Open again in a moment.',
    'dbtd.port.panel': 'The tools cannot open: they need port 1924, which the panel itself uses. Change the panel port; then the tools open.',
    'dbtd.port.panelAction': 'Open the panel port setting',
    'dbtd.port.site': 'The tools cannot open: the Node.js site {site} uses port 1924, which they need. Save that site’s Node.js settings again (it gets a free port, and its program must listen on it), then press Try again.',
    'dbtd.port.siteAction': 'Open {site}',
    'dbtd.port.other': 'The tools cannot open: another program on this server listens on port 1924. The server owner stops it or moves it (the command below shows which), then presses Try again.',
    'dbtd.port.unchecked': 'The tools cannot open: the panel could not check which site uses port 1924, so it did not take the port. Press Try again: the panel checks again.',
    'dbtd.port.uncheckedNotAdmin': 'The database tools cannot open right now: the panel could not check port 1924. Press Open again in a moment; if it stays so, the server’s administrator presses Try again.',
    'dbtd.port.notAdmin': 'The database tools cannot open on this server right now: their port 1924 is not free. The server’s administrator fixes it; then press Open again.',
    'dbtd.port.retry': 'Try again',
    'dbtd.port.retrying': 'Opening port 1924 in the panel…',
    'dbtd.port.stillClosed': 'Port 1924 is still held, so the tools cannot open yet. The line above says what to do.',
    'dbtd.fw.off': 'CelikPanel’s firewall is off. If a firewall on this server or at your provider blocks port 1924, let TCP 1924 in there.',
    'dbtd.fw.notApplied': 'CelikPanel’s firewall does not let port 1924 in. Open the port lets it in (the same firewall update an install makes: it sets the firewall to CelikPanel’s own rules). The panel does this by itself only once, a few minutes after its start, and only when nothing else in the firewall differs from its own rules.',
    'dbtd.fw.failed': 'CelikPanel’s firewall could not let port 1924 in. Check the Firewall page, then press Open the port.',
    'dbtd.fw.unknown': 'Whether CelikPanel’s firewall lets port 1924 in could not be read just now; the card reads it again when it is opened again.',
    'dbtd.fw.open': 'Open the port',
    'dbtd.fw.opening': 'Letting port 1924 in through the firewall…',
    'dbtd.fw.openFailed': 'The firewall did not let port 1924 in: {reason}',
    'dbtd.check': 'Check port 1924 from this browser',
    'dbtd.checking': 'Checking port 1924 from this browser…',
    'dbtd.check.answers': 'Port 1924 answers from this browser.',
    'dbtd.check.noAnswer': 'This browser cannot reach port 1924, so a tool would not open now. The check cannot tell two causes apart: a firewall in front of the server (at the provider or on your own network) closes the port - the server’s owner lets TCP 1924 in there; or this browser has not yet accepted the panel’s certificate for this port - open the tools’ address below once, accept the certificate as you did for the panel, then check again.',
    'dbtd.check.opening': 'The database tools become reachable a few minutes after the panel starts: CelikPanel’s firewall lets their port in by itself then. Nobody needs to do anything; press Open again in a few minutes.',
    'dbtd.check.notLetIn': 'The database tools cannot be reached yet: the server’s firewall does not let their port in. The server’s administrator lets it in from Problems now.',
    'dbtd.check.certLink': 'Open {address} to accept its certificate',
    'dbtd.off': 'The database tools open only when the panel itself is served over HTTPS, and this panel runs without it. The server’s owner sets CELIKPANEL_TLS=1 in /etc/celikpanel/panel.env and restarts the panel (sudo systemctl restart celikpanel-panel); then the tools open.',
    'dbtd.check.notHttps': 'This browser could not check port 1924 because the panel is not open over HTTPS, so whether it answers is not known.',
    'dbtd.check.blocked': 'This browser did not let the page check port 1924, so whether it answers is not known. Open a tool: if it does not open, let TCP 1924 in at the provider.',
} as const;

export type DbToolsDoorKey = keyof typeof enDbToolsDoor;
