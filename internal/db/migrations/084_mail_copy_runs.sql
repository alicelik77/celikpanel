-- Copying mail from another server (20 December 2026): one row per mailbox
-- per run. batch_id groups the mailboxes of one Start. The address is the
-- mailbox's own address taken from email_accounts when the run started; the
-- old server's name is the one the person typed (its certificate was checked
-- against it). No password, user name at the old server or other secret is
-- ever stored here: the old password lives in the Agent's memory for the run
-- only. cert_names holds the names a refused certificate carried (public).
-- A new table only: no existing table or row changes. The release before
-- this one refuses a ledger that carries entry 84; going back to it is the
-- pre-update snapshot restore, as for every migration.
CREATE TABLE mail_copy_runs (
    id TEXT PRIMARY KEY CHECK (length(id) BETWEEN 16 AND 64),
    batch_id TEXT NOT NULL CHECK (length(batch_id) BETWEEN 16 AND 64),
    domain_id INTEGER NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
    email_account_id INTEGER REFERENCES email_accounts(id) ON DELETE SET NULL,
    address TEXT NOT NULL CHECK (length(address) BETWEEN 3 AND 254),
    old_host TEXT NOT NULL CHECK (length(old_host) BETWEEN 3 AND 253),
    started_by INTEGER,
    state TEXT NOT NULL CHECK (state IN ('waiting', 'copying', 'done', 'stopped')),
    failure_class TEXT NOT NULL DEFAULT '' CHECK (failure_class IN ('', 'verified_failure', 'prerequisite', 'unknown')),
    reason_code TEXT NOT NULL DEFAULT '' CHECK (length(reason_code) <= 64),
    detail TEXT NOT NULL DEFAULT '' CHECK (length(detail) <= 400),
    cert_names TEXT NOT NULL DEFAULT '' CHECK (length(cert_names) <= 2000),
    folders_done INTEGER NOT NULL DEFAULT 0 CHECK (folders_done >= 0),
    folders_total INTEGER NOT NULL DEFAULT 0 CHECK (folders_total >= 0),
    messages_copied INTEGER NOT NULL DEFAULT 0 CHECK (messages_copied >= 0),
    messages_total INTEGER NOT NULL DEFAULT 0 CHECK (messages_total >= 0),
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    started_at TEXT,
    finished_at TEXT
);
CREATE INDEX idx_mail_copy_runs_domain ON mail_copy_runs(domain_id, created_at);
CREATE INDEX idx_mail_copy_runs_batch ON mail_copy_runs(batch_id);
CREATE UNIQUE INDEX idx_mail_copy_runs_one_active ON mail_copy_runs(address) WHERE state IN ('waiting', 'copying');
