// SCREEN catalogue part "dbtoolsServer" (slice C2, 1 Dec 2026): the Problems
// now lines of the database tools' local server, which answers only the
// panel's key once the side doors step turned it (cmd/panel/side_doors.go,
// dbToolsServerProblem). Each says what is wrong, who acts and the one next
// action; none ever names the key (the owner reads it from its file). A new
// part, so no existing part's budget is raised.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// EKRAN katalogu parçası "dbtoolsServer": veritabanı araçlarının yerel
// sunucusunun Şu anki sorunlar satırları; anahtar hiçbir satırda geçmez.

export const enDbtoolsServerScreens = {
    'pnow.dbtools_server_owner_config.title': 'The database tools’ local server still answers every account on this server',
    'pnow.dbtools_server_owner_config.body': '{domain} was changed on the server, so CelikPanel does not rewrite it. Until it carries the panel’s key check, a program of any site on this server can open the tools’ sign-in pages without the panel. What CelikPanel found: {other}. The server owner adds to each server block of the file, before any other if, return, rewrite, break or set there, the lines if ($http_x_celikpanel_tools != "<the key in /etc/celikpanel/dbtools-upstream.key>") { return 403 "celikpanel-dbtools-key-refused\\n"; } (the refusal text exactly so: the panel sends its key only after it) and the line add_header X-CelikPanel-Tools-Keyed 1 always; (also in every block that has an add_header of its own: without it the panel stops sending its key), adds fastcgi_param HTTP_X_CELIKPANEL_TOOLS ""; to every block that has a fastcgi_pass, makes the file root’s and readable by root only (chown root:root and chmod 600) and presses Try again. Or deletes the file and chooses the tool’s PHP version again in its Manage window: CelikPanel then writes its own form, which carries the key.',
    'pnow.dbtools_server_owner_config.action': 'Try again',
    'pnow.dbtools_server_owner_config.confirm': 'CelikPanel reads {domain} again. A file the server owner changed stays as it is; the line goes when it carries the key, keeps PHP from it and is readable by root only.',
    'pnow.dbtools_server_key.title': 'The database tools’ key file cannot be used',
    'pnow.dbtools_server_key.body': '{domain} is not as CelikPanel writes it, so CelikPanel does not use it: the panel cannot open the tools while the tools’ local server asks for the key, and nothing is closed on a server that does not ask for it yet. What CelikPanel read: {other}. The server owner deletes that file, then presses Try again: CelikPanel makes a new key and writes the tools’ file with it.',
    'pnow.dbtools_server_key.action': 'Try again',
    'pnow.dbtools_server_key.confirm': 'CelikPanel makes the key when its file is missing, then writes the database tools’ file with it, checks nginx’s configuration and reloads nginx gracefully (sites keep running). Any refusal puts the previous file back.',
    'pnow.dbtools_server_nginx_owner.title': 'nginx refuses its configuration, so the database tools’ server was not changed',
    'pnow.dbtools_server_nginx_owner.body': 'nginx refuses its configuration for a reason outside the database tools’ file, so CelikPanel did not change the tools’ server: {other}. The server owner fixes that file; then press Try again.',
    'pnow.dbtools_server_nginx_owner.action': 'Try again',
    'pnow.dbtools_server_nginx_owner.confirm': 'CelikPanel reads nginx’s configuration again; when nginx accepts it, the database tools’ file is written with the key, checked and nginx reloads gracefully (sites keep running). Any refusal puts the previous file back.',
    'pnow.dbtools_server_failed.title': 'The database tools’ local server does not answer only the panel yet',
    'pnow.dbtools_server_failed.body': 'CelikPanel could not set {domain} to answer only the panel’s key, or it no longer agrees with the key file; what was changed was put back. What happened: {other}. The administrator presses Try again; if it stays, the server administrator checks nginx with sudo nginx -t.',
    'pnow.dbtools_server_failed.action': 'Try again',
    'pnow.dbtools_server_failed.confirm': 'CelikPanel writes the database tools’ file with the key again, checks nginx’s configuration and reloads nginx gracefully (sites keep running); the tools must answer with the key. Any refusal puts the previous file back.',
    'dashboard.audit.action.dbtools.server.keyed': 'set the database tools’ local server to answer only the panel',
    'dashboard.audit.action.dbtools.server.failed': 'could not set the database tools’ local server to answer only the panel',
    // First fix round, point 3: the cause of a check whose answer did not come from the server’s own nginx.
    'component.phpTool.cause.tools_listener': 'what answers on the tools’ local address 127.0.0.1:8306 is not this server’s own nginx (or could not be told), so CelikPanel did not send it the tools’ key; the server administrator looks at what listens on port 8306 (sudo ss -ltnp), stops it and makes sure nginx runs',
};

export type DbtoolsServerScreenKey = keyof typeof enDbtoolsServerScreens;
