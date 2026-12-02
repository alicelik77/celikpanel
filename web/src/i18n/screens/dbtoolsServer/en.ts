// SCREEN catalogue part "dbtoolsServer" (slice C2, 1 Dec 2026): the Problems
// now lines of the database tools' local server, which answers only the
// panel's key once the side doors step turned it (cmd/panel/side_doors.go,
// dbToolsServerProblem). Each says what is wrong, who acts and the one next
// action; none ever names the key or asks anyone to copy it. A new
// part, so no existing part's budget is raised.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// EKRAN katalogu parçası "dbtoolsServer": veritabanı araçlarının yerel
// sunucusunun Şu anki sorunlar satırları; anahtar hiçbir satırda geçmez.

export const enDbtoolsServerScreens = {
    // Third fix round, point 1: an owner’s own file has one state, whatever it holds. Lab of 2 Dec 2026:
    // the door sends the key to a file that answers with CelikPanel’s refusal and mark, so an edited copy
    // of CelikPanel’s form keeps opening the tools; the line says so (cmd/panel/dbtool_upstream_key.go).
    'pnow.dbtools_server_owner_config.title': 'The database tools’ local server file was changed outside CelikPanel',
    'pnow.dbtools_server_owner_config.body': '{domain} was changed outside CelikPanel. CelikPanel does not manage that file and does not put its key in it, so whether other accounts on this server can reach the tools’ local server is as that file makes it. The tools keep opening through the panel while that file lets the panel in: without a key, or with CelikPanel’s key where the file still asks for it as CelikPanel’s own form does. The server owner chooses one of two ways: delete the file, then choose each tool’s PHP version again in its Manage window (CelikPanel then writes its own form, which answers only the panel) and press Try again; or keep the file as it is.',
    'pnow.dbtools_server_owner_config.action': 'Try again',
    'pnow.dbtools_server_owner_config.confirm': 'CelikPanel reads {domain} again and changes nothing in it. The line goes when the file is gone or is CelikPanel’s own form again.',
    'pnow.dbtools_server_key.title': 'The database tools’ key file cannot be used',
    'pnow.dbtools_server_key.body': '{domain} is not as CelikPanel writes it, so CelikPanel does not use it and writes nothing with it. What CelikPanel read, and what it means for the tools now: {other}. The server owner deletes that file, then presses Try again: CelikPanel makes a new key and writes the tools’ file with it.',
    'pnow.dbtools_server_key.action': 'Try again',
    'pnow.dbtools_server_key.confirm': 'CelikPanel makes the key when its file is missing, then writes the database tools’ file with it, checks nginx’s configuration and reloads nginx gracefully (sites keep running). Any refusal puts the previous file back.',
    // Third fix round, point 5(a): a key file that could not be written is not a bad key file.
    'pnow.dbtools_server_key_write.title': 'CelikPanel could not write the database tools’ key file',
    'pnow.dbtools_server_key_write.body': 'CelikPanel could not write {domain}. What the system said, and what it means for the tools now: {other}. The server owner frees space on the disk or makes /etc/celikpanel writable, then presses Try again.',
    'pnow.dbtools_server_key_write.action': 'Try again',
    'pnow.dbtools_server_key_write.confirm': 'CelikPanel writes the key file again, then the database tools’ file with it, checks nginx’s configuration and reloads nginx gracefully (sites keep running). Any refusal puts the previous file back.',
    'pnow.dbtools_server_nginx_owner.title': 'nginx refuses its configuration, so the database tools’ server was not changed',
    'pnow.dbtools_server_nginx_owner.body': 'nginx refuses its configuration for a reason outside the database tools’ file, so CelikPanel did not change the tools’ server: {other}. The server owner fixes that file; then press Try again.',
    'pnow.dbtools_server_nginx_owner.action': 'Try again',
    'pnow.dbtools_server_nginx_owner.confirm': 'CelikPanel reads nginx’s configuration again; when nginx accepts it, the database tools’ file is written with the key, checked and nginx reloads gracefully (sites keep running). Any refusal puts the previous file back.',
    'pnow.dbtools_server_failed.title': 'The database tools’ local server does not answer only the panel yet',
    'pnow.dbtools_server_failed.body': '{domain} does not answer only the panel’s key as it should. What CelikPanel found: {other}. The administrator presses Try again: CelikPanel writes the file with the key again where it must change, or reloads nginx once where nginx has not loaded it yet, and a write that fails puts the previous file back; if this stays, the server administrator checks nginx with sudo nginx -t.',
    'pnow.dbtools_server_failed.action': 'Try again',
    'pnow.dbtools_server_failed.confirm': 'CelikPanel writes the database tools’ file with the key again, checks nginx’s configuration and reloads nginx gracefully (sites keep running); the tools must answer with the key. Any refusal puts the previous file back.',
    'dashboard.audit.action.dbtools.server.keyed': 'set the database tools’ local server to answer only the panel',
    'dashboard.audit.action.dbtools.server.failed': 'could not set the database tools’ local server to answer only the panel',
    // First fix round, point 6: the cause of a check the tools’ local server refused for its key (the
    // check sends the key the file on disk names, so nginx has not loaded that file).
    'component.phpTool.cause.key_refused': 'the tools’ local web server refused the key its own file on disk asks for, so nginx runs another configuration than that file; the server administrator checks it with sudo nginx -t and reloads nginx (sudo systemctl reload nginx), which loads the file',
    // First fix round, point 3: the cause of a check whose answer did not come from the server’s own nginx.
    'component.phpTool.cause.tools_listener': 'what answers on the tools’ local address 127.0.0.1:8306 is not this server’s own nginx (or could not be told), so CelikPanel did not send it the tools’ key; the server administrator looks at what listens on port 8306 (sudo ss -ltnp), stops it and makes sure nginx runs',
};

export type DbtoolsServerScreenKey = keyof typeof enDbtoolsServerScreens;
