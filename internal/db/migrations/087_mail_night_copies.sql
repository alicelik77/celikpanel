-- Nightly copies of mailboxes on the server itself (23 December 2026).
--
-- mail_night_settings is the server's one row: how many nights are kept and
-- the background pass that copies every mailbox once a night, one at a time in
-- the order of email_accounts.id. cursor is the id of the last mailbox the
-- pass finished with, so a restart of the panel goes on after it; it is
-- current_account_id that is being copied. pause_* say why no mailbox can be
-- copied at the moment (the disk is nearly full, the mail server or the file
-- system cannot do it) and when it is tried again by itself. last_step is
-- 'press' after a mailbox copied by a press, so that presses and the night
-- take turns. floor_next_at is when the free space is looked at again between
-- the nights. thin_* is the administrator's confirmed "delete all copies but
-- the newest": when it was pressed (empty when none is running), how far it
-- is, and how the last one ended.
--
-- mail_night_copies has one row for each mailbox that was copied or whose copy
-- failed: what copies it has and how the last run ended. requested_at is a
-- press of "Back up now" that waits for its turn, pressed_at when the last press
-- was worked on, retry_kind what the try at next_try_at is: the night's copy or
-- the press again. account_id and domain_id are kept without a reference on
-- purpose: a mailbox put back after a deletion that failed finds its row
-- again, and the copies of a deleted mailbox are named by them until they are
-- removed. The pass removes the rows of mailboxes that no longer exist.
--
-- No password or other secret is stored here, and no mailbox address.
-- New tables only: no existing table or row changes. The release before this
-- one refuses a ledger that carries entry 87; going back to it is the
-- pre-update snapshot restore, as for every migration. The copies on the
-- disk stay as they are then.
CREATE TABLE mail_night_settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    nights INTEGER NOT NULL DEFAULT 14 CHECK (nights BETWEEN 3 AND 60),
    state TEXT NOT NULL DEFAULT 'idle' CHECK (state IN ('idle', 'running')),
    cursor INTEGER NOT NULL DEFAULT 0 CHECK (cursor >= 0),
    current_account_id INTEGER NOT NULL DEFAULT 0,
    started_at TEXT NOT NULL DEFAULT '',
    finished_at TEXT NOT NULL DEFAULT '',
    pause_code TEXT NOT NULL DEFAULT '' CHECK (length(pause_code) <= 64),
    pause_detail TEXT NOT NULL DEFAULT '' CHECK (length(pause_detail) <= 400),
    paused_at TEXT NOT NULL DEFAULT '',
    retry_at TEXT NOT NULL DEFAULT '',
    last_step TEXT NOT NULL DEFAULT '' CHECK (last_step IN ('', 'press')),
    floor_next_at TEXT NOT NULL DEFAULT '',
    thin_requested_at TEXT NOT NULL DEFAULT '',
    thin_cursor INTEGER NOT NULL DEFAULT 0 CHECK (thin_cursor >= 0),
    thin_removed INTEGER NOT NULL DEFAULT 0 CHECK (thin_removed >= 0),
    thin_failed INTEGER NOT NULL DEFAULT 0 CHECK (thin_failed >= 0),
    thin_finished_at TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

INSERT INTO mail_night_settings (id) VALUES (1);

CREATE TABLE mail_night_copies (
    account_id INTEGER PRIMARY KEY CHECK (account_id > 0),
    domain_id INTEGER NOT NULL CHECK (domain_id > 0),
    copies INTEGER NOT NULL DEFAULT 0 CHECK (copies >= 0),
    newest_at TEXT NOT NULL DEFAULT '',
    oldest_at TEXT NOT NULL DEFAULT '',
    bytes INTEGER NOT NULL DEFAULT -1 CHECK (bytes >= -1),
    messages INTEGER NOT NULL DEFAULT 0 CHECK (messages >= 0),
    left_out INTEGER NOT NULL DEFAULT 0 CHECK (left_out >= 0),
    webmail TEXT NOT NULL DEFAULT '' CHECK (webmail IN ('', 'copied', 'none', 'failed')),
    reason_code TEXT NOT NULL DEFAULT '' CHECK (length(reason_code) <= 64),
    detail TEXT NOT NULL DEFAULT '' CHECK (length(detail) <= 400),
    unanswered INTEGER NOT NULL DEFAULT 0 CHECK (unanswered >= 0),
    tried_at TEXT NOT NULL DEFAULT '',
    next_try_at TEXT NOT NULL DEFAULT '',
    retry_kind TEXT NOT NULL DEFAULT '' CHECK (retry_kind IN ('', 'night', 'now')),
    requested_at TEXT NOT NULL DEFAULT '',
    pressed_at TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX idx_mail_night_copies_domain ON mail_night_copies(domain_id);
