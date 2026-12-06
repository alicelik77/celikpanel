-- 082: an uploaded program that compiles code while it runs (Node.js, Java
-- and similar) can be allowed per program (D-049, owner's decision of
-- 5 December 2026: "Node gibi ortamlar betada olmalı").
--
-- runtime_apps.jit is the program's own setting, off by default: when it is
-- 1, the next deploy renders the program's unit without
-- MemoryDenyWriteExecute=yes and proves it against that record. Every other
-- protection of the program stays. The setting is the program kind's only;
-- the Panel refuses it for a Python app.
--
-- The permission program_jit ("Uploaded programs that compile code while
-- they run") is open by default where uploaded programs are: it is added to
-- every explicit rights set (all_permissions = 0) that holds
-- permission:program_apps, as migration 066 did for php_settings and
-- php_version. A set that leaves uploaded programs out gets nothing, so
-- opening uploaded programs there later does not bring this permission
-- unasked. Unlimited sets (all_permissions = 1) take it by themselves and
-- are not touched. The administrator can leave it out of a plan or hide it
-- server-wide like any permission; a reseller can only narrow.
--
-- Schema transition 81 -> 82: additive only. One column with a default and a
-- CHECK, and rows inserted with INSERT OR IGNORE (nothing changes for a set
-- that already names the permission). No row is changed or removed, so no
-- running program is affected: a unit changes only through a Deploy the
-- person presses. A release before this one refuses a ledger that carries
-- entry 82; going back is the pre-update snapshot restore, as for every
-- migration.
--
-- Calisirken kod derleyen yuklenmis program, program basina acilabilir. Yeni
-- sutun varsayilan olarak kapali; yeni izin, yuklenen programlari iceren
-- acik planlarin hepsine eklenir, sinirsiz planlar onu kendiliginden alir.
-- Yalniz ekleme yapilir.

ALTER TABLE runtime_apps ADD COLUMN jit INTEGER NOT NULL DEFAULT 0 CHECK (jit IN (0, 1));

INSERT OR IGNORE INTO rights_set_items (set_id, item)
    SELECT s.id, 'permission:program_jit' FROM rights_sets s
    WHERE s.all_permissions = 0
      AND EXISTS (SELECT 1 FROM rights_set_items i WHERE i.set_id = s.id AND i.item = 'permission:program_apps');
