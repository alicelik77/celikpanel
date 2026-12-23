-- Remote copies of mailboxes (23 December 2026): the newest nightly copy of a
-- mailbox is sent, encrypted, to a remote backup destination.
--
-- mail_remote_plans says which domains' mailboxes go where: one row for a
-- domain (its own place), and one with domain_id NULL for every domain, set by
-- the administrator. enabled = 0 is also the answer "no" to the question
-- whether mail joins an existing schedule: it is not asked again.
--
-- mail_remote_stores has one row for each store at a place: one mailbox, one
-- store. It stays when the mailbox or the domain is deleted, because the
-- copies stay; so account_id, domain_id, the names and the mailbox's creation
-- time are kept without a reference. folder is the store's folder at the
-- place. identity is a checksum that tells this store from every other: a
-- known store that is missing or another one is never replaced by itself.
-- retired = 1: a person had a new store started beside it. locks are the
-- names of the locks this server put into the store and may take back.
-- newest_at is the newest copy that lies there, night_at the nightly copy
-- sent last, sent_at when that was proven to be there; the two differ after
-- a night with the clock ahead. code says why the last run did not do its
-- work, next_try_at when it is tried again. broken_at: since when an upload
-- may have left a half file there; it is removed a day later.
--
-- mail_remote_copies is the list of a store's copies as last read there.
-- own = 0: this server did not send it (a cloned machine writes there too);
-- while there is one, no copy is taken away.
--
-- mail_remote_engine is the server's one row about the backup program:
-- program is its name, wanted_at is a person's wish to have it installed (it is never installed
-- otherwise), install_tried_at when that was last begun, installed_once stops
-- a program its owner removed from coming back without the administrator. runs are the engine's runs going on, so
-- that a restarted panel can end them.
--
-- No passphrase or credential is stored here; they stay in
-- remote_backup_destinations. New tables only: no existing table or row
-- changes. The release before this one refuses a ledger that carries entry
-- 88; going back to it is the pre-update snapshot restore, as for every
-- migration. What was sent stays at the place then.
CREATE TABLE mail_remote_plans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    destination_id INTEGER NOT NULL REFERENCES remote_backup_destinations(id) ON DELETE CASCADE,
    domain_id INTEGER REFERENCES domains(id) ON DELETE CASCADE,
    keep_daily INTEGER NOT NULL CHECK (keep_daily BETWEEN 0 AND 90),
    keep_weekly INTEGER NOT NULL CHECK (keep_weekly BETWEEN 0 AND 104),
    enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
    created_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    CHECK (keep_daily + keep_weekly > 0)
);

CREATE UNIQUE INDEX idx_mail_remote_plans_domain ON mail_remote_plans(domain_id) WHERE domain_id IS NOT NULL;
CREATE UNIQUE INDEX idx_mail_remote_plans_all ON mail_remote_plans((1)) WHERE domain_id IS NULL;

CREATE TABLE mail_remote_stores (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    destination_id INTEGER NOT NULL REFERENCES remote_backup_destinations(id) ON DELETE CASCADE,
    account_id INTEGER NOT NULL CHECK (account_id > 0),
    account_created_at TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL CHECK (address <> ''),
    domain_id INTEGER NOT NULL CHECK (domain_id > 0),
    domain TEXT NOT NULL CHECK (domain <> ''),
    folder TEXT NOT NULL CHECK (folder <> ''),
    identity TEXT NOT NULL DEFAULT '' CHECK (length(identity) IN (0, 64)),
    retired INTEGER NOT NULL DEFAULT 0 CHECK (retired IN (0, 1)),
    locks TEXT NOT NULL DEFAULT '',
    copies INTEGER NOT NULL DEFAULT 0 CHECK (copies >= 0),
    newest_at TEXT NOT NULL DEFAULT '',
    oldest_at TEXT NOT NULL DEFAULT '',
    bytes INTEGER NOT NULL DEFAULT 0 CHECK (bytes >= 0),
    night_at TEXT NOT NULL DEFAULT '',
    sent_at TEXT NOT NULL DEFAULT '',
    broken_at TEXT NOT NULL DEFAULT '',
    checked_at TEXT NOT NULL DEFAULT '',
    check_part INTEGER NOT NULL DEFAULT 0 CHECK (check_part >= 0),
    code TEXT NOT NULL DEFAULT '' CHECK (length(code) <= 64),
    detail TEXT NOT NULL DEFAULT '' CHECK (length(detail) <= 400),
    tries INTEGER NOT NULL DEFAULT 0 CHECK (tries >= 0),
    tried_at TEXT NOT NULL DEFAULT '',
    next_try_at TEXT NOT NULL DEFAULT '',
    requested_at TEXT NOT NULL DEFAULT '',
    removing INTEGER NOT NULL DEFAULT 0 CHECK (removing IN (0, 1)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (destination_id, folder)
);

CREATE UNIQUE INDEX idx_mail_remote_stores_mailbox ON mail_remote_stores(destination_id, account_id, account_created_at, address) WHERE retired = 0;
CREATE INDEX idx_mail_remote_stores_domain ON mail_remote_stores(domain_id);

CREATE TABLE mail_remote_copies (
    store_id INTEGER NOT NULL REFERENCES mail_remote_stores(id) ON DELETE CASCADE,
    copy_id TEXT NOT NULL CHECK (length(copy_id) = 64),
    at TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT '',
    files INTEGER NOT NULL DEFAULT 0,
    bytes INTEGER NOT NULL DEFAULT 0,
    own INTEGER NOT NULL DEFAULT 1 CHECK (own IN (0, 1)),
    PRIMARY KEY (store_id, copy_id)
);

CREATE TABLE mail_remote_engine (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    wanted_at TEXT NOT NULL DEFAULT '',
    install_tried_at TEXT NOT NULL DEFAULT '',
    program TEXT NOT NULL DEFAULT '' CHECK (length(program) <= 100),
    installed_once INTEGER NOT NULL DEFAULT 0 CHECK (installed_once IN (0, 1)),
    version TEXT NOT NULL DEFAULT '' CHECK (length(version) <= 100),
    code TEXT NOT NULL DEFAULT '' CHECK (length(code) <= 64),
    detail TEXT NOT NULL DEFAULT '' CHECK (length(detail) <= 400),
    looked_at TEXT NOT NULL DEFAULT '',
    runs TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

INSERT INTO mail_remote_engine (id) VALUES (1);
