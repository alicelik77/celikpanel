-- 089: six ready plans (the owner's decision of 23 December 2026 for beta.8:
-- "Kolaylık sevilir. istemeyen değiştirir"): three reseller plans and three
-- service plans that a server owner can use, edit, rename or delete.
--
-- They are ordinary rows of reseller_plans and service_plans. This step
-- writes them once, on a new server and on an existing one alike; nothing
-- else in the panel ever writes them, so a deleted one does not come back
-- and an edited one is never changed by the panel. No existing plan,
-- account or subscription is read or changed, and nobody is put on one.
--
-- rights_sets.ready_rule: the set means "everything offered on this server
-- except the closed list" (cmd/panel/ready_plans.go), worked out when it is
-- read, as the "everything offered" flags of the Unlimited plans are. So a
-- plan written before PHP is installed gives the PHP version the
-- administrator installs and offers later. The two "all" flags of such a set
-- are 0 and it has no items: a reader that does not know the rule finds
-- nothing open (it fails closed). The first save of the plan writes an
-- ordinary set and turns the rule off.
--
-- The names are fixed and in English, as "Unlimited" and "Admin
-- Subscription" are; the screens word them in the reader's language
-- (web/src/lib/readyPlans.ts) until somebody gives the plan another name. A
-- plan of the owner's called "Starter" is another name.
--
-- Additive only: one column with a default and a CHECK, and new rows. The
-- release before this one refuses a ledger that carries entry 89; going back
-- is the pre-update snapshot restore, as for every migration. Hosted
-- services read nothing here.
--
-- Altı hazır plan bir kez yazılır; silinen geri gelmez, düzenleneni panel bir
-- daha yazmaz. "Sunulan her şey, kapalı liste dışında" kuralı okunurken
-- hesaplanır; planın ilk kaydı onu sıradan bir plana çevirir.

ALTER TABLE rights_sets ADD COLUMN ready_rule INTEGER NOT NULL DEFAULT 0 CHECK (ready_rule IN (0, 1));

INSERT INTO service_plans (owner_id, name, max_domains, max_databases, max_email_accounts, disk_quota_mb, bandwidth_quota_mb) VALUES
    (NULL, 'Ready plan: Starter', 1, 2, 10, 5120, 0),
    (NULL, 'Ready plan: Standard', 5, 10, 50, 20480, 0),
    (NULL, 'Ready plan: Pro', 20, 40, 200, 51200, 0);

INSERT INTO reseller_plans (name, max_customers, max_domains, max_databases, max_email_accounts, disk_quota_mb, traffic_quota_mb) VALUES
    ('Ready plan: Reseller Starter', 10, 20, 40, 100, 51200, 0),
    ('Ready plan: Reseller Standard', 25, 50, 100, 250, 102400, 0),
    ('Ready plan: Reseller Pro', 50, 100, 200, 500, 204800, 0);

-- The rows just written are the last three of each table (their ids are
-- AUTOINCREMENT), so a plan of the owner's that happens to carry one of
-- these names is not taken for a ready one.
INSERT INTO rights_sets (owner_kind, owner_id, ready_rule)
    SELECT 'plan', id, 1 FROM (SELECT id FROM service_plans ORDER BY id DESC LIMIT 3) ORDER BY id;
INSERT INTO rights_sets (owner_kind, owner_id, ready_rule)
    SELECT 'reseller_plan', id, 1 FROM (SELECT id FROM reseller_plans ORDER BY id DESC LIMIT 3) ORDER BY id;

-- Outgoing mail, recipients per hour: one mailbox, one domain, one hosting
-- account. Every other limit follows the level above.
INSERT INTO setting_ceilings (owner_kind, owner_id, key, value)
    SELECT rs.owner_kind, rs.owner_id, v.column1, v.column2
    FROM rights_sets rs, (VALUES
        ('mail.outgoing.mailbox', 100),
        ('mail.outgoing.domain', 200),
        ('mail.outgoing.subscription', 500)) v
    WHERE rs.ready_rule = 1;
