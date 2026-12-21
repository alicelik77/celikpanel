-- Search inside messages (21 December 2026): the server's one row of the
-- search index of messages' text. enabled is the administrator's wish;
-- active says the server's settings say on. Index first, then switch on:
-- after On the settings stay off (searches read the messages, as before)
-- while the pass builds every mailbox's index, and active becomes 1 only when
-- the pass has looked at every mailbox and the server took the on settings.
-- active goes back to 0 at Off, and when the disk that keeps the mail came
-- near full (the settings are switched off then; the index files stay).
-- The pass is the background work over the mailboxes, one at a time in the
-- order of email_accounts.id: mode 'index' indexes their existing mail, mode
-- 'remove' deletes their index files after the index was turned off. pass
-- counts the passes started, so an answer that arrives after another pass
-- began is not written into it. cursor is the id of the last mailbox the pass
-- finished with (0: none yet), so a restart of the panel continues after it.
-- state 'held' waits for the administrator's Continue (a Stop, a disk near
-- full, settings that are not CelikPanel's, on settings the server refused);
-- reason_code, failure_class and detail say why. failed counts the mailboxes
-- of the pass that could not be indexed; they are not asked again within the
-- same pass. apply_* is how the server took the last change of its settings.
-- No password or other secret is stored here, and no mailbox address: the
-- mailbox being worked on is current_account_id.
-- A new table only: no existing table or row changes. The release before
-- this one refuses a ledger that carries entry 86; going back to it is the
-- pre-update snapshot restore, as for every migration.
CREATE TABLE mail_search_index (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    enabled INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
    active INTEGER NOT NULL DEFAULT 0 CHECK (active IN (0, 1)),
    mode TEXT NOT NULL DEFAULT 'index' CHECK (mode IN ('index', 'remove')),
    state TEXT NOT NULL DEFAULT 'idle' CHECK (state IN ('idle', 'running', 'held')),
    pass INTEGER NOT NULL DEFAULT 0 CHECK (pass >= 0),
    cursor INTEGER NOT NULL DEFAULT 0 CHECK (cursor >= 0),
    current_account_id INTEGER REFERENCES email_accounts(id) ON DELETE SET NULL,
    failed INTEGER NOT NULL DEFAULT 0 CHECK (failed >= 0),
    failure_class TEXT NOT NULL DEFAULT '' CHECK (failure_class IN ('', 'verified_failure', 'prerequisite', 'unknown')),
    reason_code TEXT NOT NULL DEFAULT '' CHECK (length(reason_code) <= 64),
    detail TEXT NOT NULL DEFAULT '' CHECK (length(detail) <= 400),
    apply_state TEXT NOT NULL DEFAULT '' CHECK (apply_state IN ('', 'applied', 'refused', 'failed', 'unknown')),
    apply_code TEXT NOT NULL DEFAULT '' CHECK (length(apply_code) <= 64),
    apply_detail TEXT NOT NULL DEFAULT '' CHECK (length(apply_detail) <= 1000),
    started_at TEXT,
    finished_at TEXT,
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);
INSERT INTO mail_search_index (id) VALUES (1);
