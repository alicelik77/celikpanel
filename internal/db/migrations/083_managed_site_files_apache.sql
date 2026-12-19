-- D-055 (slice A1a): the ledger of the files the Panel writes for a site
-- (044, D-031) records Apache's site file under its own kind, apache_vhost.
-- The kind's CHECK is part of the table, so the table is built again with the
-- new kind allowed and everything else exactly as 044 made it: the same
-- columns, defaults, checks, foreign keys and uniqueness, the same index.
-- Every row is copied as it is, its id included, and the AUTOINCREMENT
-- counter carries over, so no id is ever given twice. Nothing references this
-- table, so dropping the old one touches no other row. The release before
-- this one refuses a ledger that carries entry 83; going back to it is the
-- pre-update snapshot restore, as for every migration.
CREATE TABLE managed_site_files_083 (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    domain_id INTEGER NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK(kind IN ('nginx_vhost', 'php_pool', 'app_unit', 'apache_vhost')),
    path TEXT NOT NULL CHECK(length(path) BETWEEN 1 AND 4096),
    file_format TEXT NOT NULL DEFAULT '' CHECK(file_format IN ('', 'celikpanel-render v2')),
    body_sha256 TEXT NOT NULL DEFAULT '' CHECK(body_sha256 = '' OR length(body_sha256) = 64),
    written_release TEXT NOT NULL DEFAULT '',
    written_at INTEGER NOT NULL DEFAULT 0,
    adopted_from TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL CHECK(state IN (
        'absent', 'managed_unchanged', 'owner_edited', 'foreign',
        'unreadable', 'unknown_origin', 'missing', 'unknown'
    )),
    state_reason TEXT NOT NULL DEFAULT '',
    file_sha256 TEXT NOT NULL DEFAULT '' CHECK(file_sha256 = '' OR length(file_sha256) = 64),
    observed_at INTEGER NOT NULL DEFAULT 0,
    pending_path TEXT NOT NULL DEFAULT '',
    pending_sha256 TEXT NOT NULL DEFAULT '' CHECK(pending_sha256 = '' OR length(pending_sha256) = 64),
    backup_path TEXT NOT NULL DEFAULT '',
    decision TEXT NOT NULL DEFAULT '' CHECK(decision IN ('', 'keep_mine', 'take_celikpanel', 'recreate')),
    decision_file_sha256 TEXT NOT NULL DEFAULT '' CHECK(decision_file_sha256 = '' OR length(decision_file_sha256) = 64),
    decided_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    decided_at INTEGER NOT NULL DEFAULT 0,
    UNIQUE(site_id, kind, path)
);

INSERT INTO managed_site_files_083 (
    id, site_id, domain_id, kind, path, file_format, body_sha256, written_release, written_at,
    adopted_from, state, state_reason, file_sha256, observed_at, pending_path, pending_sha256,
    backup_path, decision, decision_file_sha256, decided_by, decided_at
)
SELECT
    id, site_id, domain_id, kind, path, file_format, body_sha256, written_release, written_at,
    adopted_from, state, state_reason, file_sha256, observed_at, pending_path, pending_sha256,
    backup_path, decision, decision_file_sha256, decided_by, decided_at
FROM managed_site_files;

-- The counter: the old table's, never lower than the copied rows'.
DELETE FROM sqlite_sequence WHERE name = 'managed_site_files_083';
INSERT INTO sqlite_sequence (name, seq)
SELECT 'managed_site_files_083', MAX(
    COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'managed_site_files'), 0),
    COALESCE((SELECT MAX(id) FROM managed_site_files_083), 0)
);

DROP TABLE managed_site_files;
ALTER TABLE managed_site_files_083 RENAME TO managed_site_files;
CREATE INDEX managed_site_files_domain ON managed_site_files(domain_id);
