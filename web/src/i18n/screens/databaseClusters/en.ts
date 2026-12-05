// SCREEN catalogue part "databaseClusters": PostgreSQL majors side by side
// (v0.1.0-alpha.108): every cluster on its own port, installing another
// major beside the others, changing a cluster's port, finishing a move made
// earlier (the copy itself is closed since alpha.158), and the MariaDB
// page's one sentence that this is not possible for MariaDB. Key prefix
// kept here: pgc.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// EKRAN katalogu parçası "databaseClusters": PostgreSQL ana sürümleri yan
// yana (alpha.108). Önek: pgc.

export const enDatabaseClustersScreens = {
    // ---- alpha.108 PostgreSQL majors side by side ----
    'pgc.title': 'PostgreSQL clusters',
    'pgc.desc': 'Each PostgreSQL major version runs as its own cluster on its own port. A database stays on the cluster it is on, and CelikPanel manages it there. The server’s administrator can move one to another major on the server: make its user and the database on the other cluster and load a dump of it there signed in as that user, not as postgres; the one made by hand is managed on the server. Nothing is converted in place.',
    'pgc.checking': 'Reading the PostgreSQL clusters…',
    'pgc.unknown': 'CelikPanel could not read the PostgreSQL clusters, so none are shown. Nothing was changed. Try again.',
    'pgc.unsupported': 'Several PostgreSQL major versions side by side need Debian or Ubuntu’s postgresql-common, which runs each major as its own cluster. It is not offered on this system, or PostgreSQL is not installed yet.',
    'pgc.failed': 'It did not happen: {reason}',
    'pgc.lost': 'The answer did not arrive, so whether it happened is not known. The clusters are read again; nothing is sent a second time.',
    'pgc.firewall': 'The firewall is not changed: PostgreSQL stays reachable only from this server unless you open the port yourself.',

    // alpha.127: a PostgreSQL change refused because its cluster cannot answer
    // (any screen that creates or drops a PostgreSQL database says it).
    'err.PG_CLUSTER_UNAVAILABLE': 'Nothing was changed: no running PostgreSQL can take this change. The server administrator starts PostgreSQL from Components, then try again.',
    'err.PG_CLUSTER_UNAVAILABLE.removed': 'Nothing was changed: PostgreSQL {version} was removed from this server. Its data is kept in {data} (cluster {cluster}, port {port}), but nothing can answer there. Next, the server administrator installs a PostgreSQL version from Components (PostgreSQL {version} again to reach the kept data); then try again.',
    'err.PG_CLUSTER_UNAVAILABLE.stopped': 'Nothing was changed: PostgreSQL {version} (cluster {cluster}, port {port}) is installed but not running. Next, the server administrator starts it from Components → PostgreSQL, or with sudo systemctl start {unit}; then try again.',
    'err.PG_CLUSTER_UNAVAILABLE.none': 'Nothing was changed: there is no PostgreSQL cluster on this server. Next, the server administrator installs PostgreSQL from Components; then try again.',
    'err.PG_CLUSTER_UNAVAILABLE.major_mismatch': 'Nothing was restored: this backup was made from PostgreSQL {backup_version}, and the database now lives on PostgreSQL {version} (cluster {cluster}, port {port}). CelikPanel never loads one major’s dump into another without you choosing it. Next, the server administrator installs PostgreSQL {backup_version} beside it to restore there, or restores this dump into the new version by hand; the backup is kept.',
    'err.PG_CLUSTER_UNAVAILABLE.unplaced': 'Nothing was restored: this backup was made from PostgreSQL {backup_version}, and no PostgreSQL cluster runs on port {port}, where CelikPanel’s record says the database lives. Next, the server administrator checks the PostgreSQL page and updates CelikPanel’s records to the cluster’s port; then try again. The backup is kept.',
    'err.PG_CLUSTER_UNAVAILABLE.action': 'Open PostgreSQL',

    // alpha.127: phpPgAdmin's server list against the running clusters.
    'pga.server': 'PostgreSQL {version} on port {port}',
    'pga.serverPort': 'port {port}',
    'pga.servers.aligned': 'phpPgAdmin connects to {running}.',
    'pga.servers.differs': 'phpPgAdmin names {configured}, but PostgreSQL runs as {running}. Moving phpPgAdmin to a PHP version here sets its list to the running PostgreSQL.',
    'pga.servers.owner': 'phpPgAdmin names {configured}, but PostgreSQL runs as {running}. Its server list in {path} was edited on this server, so CelikPanel leaves it as it is: set the port there yourself (for example $conf[\'servers\'][0][\'port\'] = {first};).',
    'pga.servers.none': 'phpPgAdmin names {configured}, but no PostgreSQL runs now; start PostgreSQL from its page, then phpPgAdmin can connect.',

    'pgc.cluster.name': 'PostgreSQL {version} — cluster {cluster}',
    'pgc.cluster.online': 'Running',
    'pgc.cluster.down': 'Not running ({status})',
    'pgc.cluster.downHint': 'Start it from this page’s Start, or with sudo systemctl start {unit}; its port and databases are read once it runs.',
    'pgc.cluster.removed': 'Program removed, data kept',
    'pgc.cluster.removedHint': 'PostgreSQL {version}’s program was removed from this server; this cluster’s data stays untouched in {data}, and its settings in /etc/postgresql/{version}/{name}. It cannot be started, and it keeps port {port} reserved, so a newly installed version takes the next free port. To use this data again, install PostgreSQL {version} here. To delete it yourself, once you have a copy you trust: sudo pg_dropcluster {version} {name}. That deletes the data permanently; CelikPanel never does it for you.',
    'pgc.cluster.port': 'Port',
    'pgc.cluster.data': 'Data',
    'pgc.cluster.databases': 'Databases',
    'pgc.cluster.databasesUnknown': 'Not known: {reason}',
    'pgc.cluster.noDatabases': 'None (only PostgreSQL’s own).',
    'pgc.cluster.databaseList': '{count}: {names}',
    'pgc.cluster.records': 'CelikPanel’s records',
    'pgc.cluster.noRecords': 'None: no site or database CelikPanel knows of is on this cluster.',
    'pgc.cluster.record': '{name} (site {domain}, connects to {host}:{port}, user {users})',

    'pgc.records.mismatch': 'CelikPanel’s records of cluster {cluster} say port {record}, but the cluster runs on port {port} (changed outside CelikPanel). New databases and the database tools would use the wrong port. Update the records, or set the cluster’s port back.',
    'pgc.records.sync': 'Update CelikPanel’s records to the cluster’s port',
    'pgc.records.synced': 'CelikPanel’s records of cluster {cluster} now say port {port}.',
    'pgc.records.unplaced': 'CelikPanel records databases on a port no cluster runs on now: {names}. Their cluster may be stopped or removed; start it on the server. A record can be removed on the Databases page once its cluster answers.',

    'pgc.offers.title': 'Install another major beside these',
    'pgc.offers.distribution': 'PostgreSQL {major} ({candidate}, from the operating system) — its cluster would get port {port}.',
    'pgc.offers.pgdg': 'PostgreSQL {major} ({candidate}, from the PGDG repository) — its cluster would get port {port}.',
    'pgc.offers.needsRepo': 'PostgreSQL {major} comes from PGDG, not from the operating system; it stays locked until the administrator chooses PGDG with “Use PGDG…” on this page.',
    'pgc.offers.notOffered': 'PostgreSQL {major} is not offered for this system by the enabled repositories.',
    'pgc.offers.install': 'Install PostgreSQL {major}…',

    'pgc.install.title': 'Install PostgreSQL {major} as its own cluster',
    'pgc.install.port': 'Its cluster {major}/main gets port {port}: the first port from 5432 that no cluster is set to and nothing listens on (taken now: {used}). The clusters already here are not touched.',
    'pgc.install.keptCluster': 'A cluster {major}/main is still on disk from an earlier removal: the install uses it as it is, with its data, on its own port {port}.',
    'pgc.install.noCluster': 'Your /etc/postgresql-common/createcluster.conf says create_main_cluster = false: the install makes no cluster for PostgreSQL {major}. Create one yourself with pg_createcluster afterwards.',
    'pgc.install.fromDistribution': 'Package {pkg} {candidate}, from the operating system: its security updates come with the operating system’s own.',
    'pgc.install.fromPgdg': 'Package {pkg} {candidate}, from the PGDG repository: its updates come from PGDG, not from the operating system.',
    'pgc.install.after': 'After the install CelikPanel proves the cluster answers on its port and says the port it really got. Your databases stay on the cluster they are on now.',
    'pgc.install.confirm': 'Install PostgreSQL {major}',
    'pgc.install.asShown': 'PostgreSQL {major} runs as cluster {major}/main on port {port}, as shown before the install.',
    'pgc.install.otherPort': 'PostgreSQL {major} runs as cluster {major}/main on port {port}, not on {shown} as shown before the install: something took port {shown} in between. Use port {port}.',

    'pgc.port.offer': 'Change port…',
    'pgc.port.title': 'Change the port of cluster {cluster}',
    'pgc.port.intro': 'Cluster {cluster} runs on port {port}. Choose the new port, then look at what changes before anything is written.',
    'pgc.port.label': 'New port',
    'pgc.port.show': 'Show what changes',
    'pgc.port.invalid': 'Enter a port from 1024 to 65535.',
    'pgc.port.checking': 'Reading the cluster’s configuration and who is connected…',
    'pgc.port.unknown': 'What would change could not be read, so nothing can be changed now. Nothing was changed. Show it again.',
    'pgc.port.refused': 'This port cannot be used: {reason}',
    'pgc.port.line': 'In {path} only this line changes: “{before}” becomes “{after}”. Every other line stays as it is.',
    'pgc.port.restart': 'Cluster {cluster} restarts: every connection to it is interrupted for a few seconds. If it does not answer on the new port, CelikPanel writes the previous file back, restarts it on the old port and says so.',
    'pgc.port.records': 'CelikPanel’s records that connect to this cluster: {list}. They are set to port {to} only after the cluster answers there.',
    'pgc.port.noRecords': 'No site or database CelikPanel knows of connects to this cluster.',
    'pgc.port.sessions': 'Connected now: {list}.',
    'pgc.port.noSessions': 'Nothing is connected to the cluster now.',
    'pgc.port.sessionsUnknown': 'Who is connected now could not be read.',
    'pgc.port.tool': 'phpPgAdmin’s own configuration (/etc/phppgadmin/config.inc.php) connects to port {port}; CelikPanel does not change it. After the change, phpPgAdmin reaches whatever runs on port {port}, or nothing.',
    'pgc.port.apps': 'Applications you configured yourself (a site’s own configuration file, a cron job) keep their port; change it there.',
    'pgc.port.confirm': 'Change to port {port}',
    'pgc.port.busy': 'Changing the port of cluster {cluster} and proving it answers. This takes up to two minutes; you do not need to do anything.',
    'pgc.port.done': 'Cluster {cluster} answers on port {to} (was {from}). CelikPanel’s records set to the new port: {records}.',
    'pgc.port.rolledBack': 'Cluster {cluster} did not answer on port {to}, so the previous configuration was written back and it answers on port {from} again. Nothing else changed. Reason: {reason}',
    'pgc.port.rolledBackDown': 'Cluster {cluster} did not answer on port {to}; the previous configuration was written back, but the cluster does not answer on port {from} either. Read its log and start it. Reason: {reason}',

    // alpha.158: the copy to another cluster is closed; the Agent and the
    // panel refuse it (COPY_CLOSED, PG_COPY_CLOSED); this quiet line says the
    // same without "Nothing was changed." (nothing was asked).
    'pgc.move.closed': 'CelikPanel does not copy a PostgreSQL database to another cluster: the copy would read and load the database with the rights of PostgreSQL’s administrator. The server’s administrator can move one on the server: make its user and the database on the other cluster and load a dump of it there signed in as that user, not as postgres. CelikPanel keeps managing the database on the cluster it is on; the one made by hand is managed on the server.',

    'pgc.proof.equal': 'Proof: all {tables} tables have the same number of rows on PostgreSQL {from} and PostgreSQL {to}.',
    'pgc.proof.differs': 'Not proved: {mismatches} of {tables} tables do not have the same rows on both sides.',
    'pgc.proof.table': 'Table',
    'pgc.proof.source': 'Rows on the source',
    'pgc.proof.target': 'Rows on the copy',
    'pgc.proof.capped': 'The first {shown} of {tables} tables are listed; all were counted.',
    'pgc.proof.rolesCreated': 'Roles created on the target from the source: {roles}.',
    'pgc.proof.rolesKept': 'These roles already existed on the target and were kept as they are, with the target’s own password: {roles}. If your application signs in with one of them, check its password there before you switch.',

    'pgc.moves.title': 'Database moves',
    'pgc.moves.history': 'Finished moves ({count})',
    'pgc.moves.state.copied': '{database}: copied from {from} to {to}, proved.',
    'pgc.moves.state.switched': '{database}: CelikPanel’s record now points at the copy on {to}.',
    'pgc.moves.state.switched_back': '{database}: switched back to {from}; the copy on {to} is still there.',
    'pgc.moves.state.source_dropped': '{database}: moved from {from} to {to}; the source was removed.',
    'pgc.moves.state.copy_dropped': '{database}: the copy on {to} was removed; the database stays on {from}.',
    'pgc.moves.next.copied': 'Next, yours: switch CelikPanel’s record to the copy on {to}, or remove the copy if you do not want it. Nothing happens by itself.',
    'pgc.moves.next.switched': 'Your application must now connect to {to}. When it works there, remove the source on {from}; until then you can switch back.',
    'pgc.moves.next.switched_back': 'The record points at {from} again. Writes made on {to} since the switch are only on {to}. Switch again, or remove the copy.',
    'pgc.moves.action.switch': 'Switch to the copy…',
    'pgc.moves.action.switch-back': 'Switch back…',
    'pgc.moves.action.drop-source': 'Remove the source…',
    'pgc.moves.action.drop-copy': 'Remove the copy…',
    'pgc.moves.dialog.switch.title': 'Switch {database} to the copy on {to}?',
    'pgc.moves.dialog.switch.body': 'CelikPanel’s record of {database}, and of the users it grants, then points at {to}: new connections CelikPanel makes, its database tools and the record you see use port {port}. The source on {from} stays, so you can switch back. Your application’s own connection settings are yours: change its port to {port} there.',
    'pgc.moves.dialog.switch-back.title': 'Switch {database} back to {from}?',
    'pgc.moves.dialog.switch-back.body': 'CelikPanel’s record points at {from} again (port {port}). Whatever was written to the copy on {to} since the switch is not on {from}. The copy stays until you remove it.',
    'pgc.moves.dialog.drop-source.title': 'Remove {database} from {from}?',
    'pgc.moves.dialog.drop-source.body': 'This deletes the database on {from} for good; the copy on {to} stays and is the only one. It is refused while anything is connected to the source. There is no switching back afterwards.',
    'pgc.moves.dialog.drop-copy.title': 'Remove the copy of {database} on {to}?',
    'pgc.moves.dialog.drop-copy.body': 'This deletes the copy on {to}; {database} stays on {from}, where CelikPanel’s record points.',
    'pgc.moves.done.switch': 'CelikPanel’s record of {database} now points at {to} (port {port}). Change your application’s port to {port}.',
    'pgc.moves.done.switch-back': 'CelikPanel’s record of {database} points at {from} again (port {port}).',
    'pgc.moves.done.drop-source': '{database} was removed from {from}; it lives on {to}.',
    'pgc.moves.sourceChanged': '{database} was written on {from} after the copy, so the copy no longer has everything. Nothing was changed. Remove the copy (switch back first if CelikPanel’s record points at it). Then the server’s administrator can move the database on the server: make its user and the database on {to} and load a dump of it there signed in as that user, not as postgres. CelikPanel keeps managing the database on the cluster it is on; the one made by hand is managed on the server.',
    'pgc.moves.sourceUnknown': 'Whether {database} on {from} was written after the copy could not be proved, so nothing was changed. Try again; if it stays so, remove the copy (switch back first if CelikPanel’s record points at it). Then the server’s administrator can move the database on the server: make its user and the database on {to} and load a dump of it there signed in as that user, not as postgres. CelikPanel keeps managing the database on the cluster it is on; the one made by hand is managed on the server.',
    // alpha.158 review: the removal of the source has its own way on;
    // CelikPanel's record already uses the copy, so the copy stays.
    'pgc.moves.dropSourceChanged': '{database} was written on {from} after the copy. CelikPanel’s record already uses the copy, and the copy may hold what was written since the switch, so neither is removed. The server’s administrator compares the source with the copy on the server and carries over what only the source has; when nothing on the source is needed any more, he removes it there, and Remove the source then records it.',
    'pgc.moves.dropSourceUnknown': 'Whether {database} on {from} was written after the copy could not be proved, so nothing was changed. Try again; if it stays so: CelikPanel’s record already uses the copy, and the copy may hold what was written since the switch, so neither is removed. The server’s administrator compares the source with the copy on the server and carries over what only the source has; when nothing on the source is needed any more, he removes it there, and Remove the source then records it.',
    'pgc.moves.done.drop-copy': 'The copy of {database} on {to} was removed.',

    // ---- the removal dialogue and the MariaDB page ----
    'pgc.removal.holds': 'Refused while a cluster still holds databases: {list}. Nothing is removed while they are there. A database CelikPanel records is backed up and deleted on the Databases page; the server’s administrator can instead move one on the server: make its user and the database on another cluster and load a dump of it there signed in as that user, not as postgres, then remove the old one there. CelikPanel’s record stays with the cluster the database was on; the one made by hand is managed on the server.',
    'pgc.removal.unknown': 'Refused: cluster {list} is not running, so which databases it holds cannot be seen. Start it, then look again.',
    'pgc.mariadb.noSideBySide': 'MariaDB cannot run two major versions side by side from the operating system’s packages, so CelikPanel offers no second MariaDB and no move between versions; a MariaDB major change converts data in place and is not offered.',

    // ---- the audit trail's words for these steps ----
    'dashboard.audit.action.postgresql.cluster.port': 'changed a PostgreSQL cluster’s port ({target})',
    'dashboard.audit.action.postgresql.cluster.port.failed': 'could not change a PostgreSQL cluster’s port ({target})',
    'dashboard.audit.action.postgresql.records.port': 'set CelikPanel’s records to a PostgreSQL cluster’s port ({target})',
    'dashboard.audit.action.postgresql.database.copy': 'copied a PostgreSQL database to another cluster, with proof ({target})',
    'dashboard.audit.action.postgresql.database.copy.failed': 'could not copy a PostgreSQL database to another cluster ({target})',
    'dashboard.audit.action.postgresql.database.copy.refused': 'asked to copy a PostgreSQL database to another cluster; refused, CelikPanel no longer makes that copy ({target})',
    'dashboard.audit.action.postgresql.database.switch': 'switched a PostgreSQL database’s record to its copy ({target})',
    'dashboard.audit.action.postgresql.database.switch.failed': 'could not switch a PostgreSQL database’s record to its copy ({target})',
    'dashboard.audit.action.postgresql.database.switch_back': 'switched a PostgreSQL database’s record back ({target})',
    'dashboard.audit.action.postgresql.database.drop_source': 'removed a moved PostgreSQL database’s source ({target})',
    'dashboard.audit.action.postgresql.database.drop_copy': 'removed a PostgreSQL database’s copy ({target})',
    'dashboard.audit.action.postgresql.database.drop.failed': 'could not remove a PostgreSQL database after a move ({target})',

    // ---- audit details of these steps ----
    'life.audit.key.cluster': 'cluster',
    'life.audit.key.database': 'database',
    'life.audit.key.tables': 'tables',
    'life.audit.key.proved': 'proved',
    'life.audit.key.records': 'records updated',
} as const;

export type DatabaseClustersScreenKey = keyof typeof enDatabaseClustersScreens;
