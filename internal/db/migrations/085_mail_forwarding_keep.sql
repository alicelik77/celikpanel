-- 085 (20 Dec 2026): a forwarded address can go to several addresses, and a
-- mailbox's mail can be forwarded while it also stays in the mailbox.
--
-- email_forwardings.destination now holds one or more canonical addresses
-- joined by "," (the Panel writes and reads the list whole; at most 20). Every
-- existing row holds one address, which is a list of one: no row is rewritten.
--
-- keep_in_mailbox: 1 keeps the mail in the mailbox of the same address as well
-- as sending it to the destinations. Every existing row gets 0, which is what
-- each forwarder did until now (the alias map took the mail away from a
-- mailbox of that address), so nothing delivers differently after the update.
-- The Panel sets 1 only while a mailbox of the source exists, and clears it
-- when that mailbox is deleted.
--
-- Additive: one column. The release before this one refuses a ledger that
-- carries this entry; going back is the pre-update snapshot restore, as for
-- every migration (D-025).
--
-- Bir yönlendirme birden çok adrese gidebilir; keep_in_mailbox 1 ise posta,
-- aynı adresteki posta kutusunda da kalır. Var olan her satır 0 alır: hiçbir
-- yönlendirme güncellemeden sonra başka türlü teslim etmez.

ALTER TABLE email_forwardings ADD COLUMN keep_in_mailbox INTEGER NOT NULL DEFAULT 0
    CHECK (keep_in_mailbox IN (0, 1));
