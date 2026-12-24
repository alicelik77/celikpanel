-- 091 (beta.10): a site's program may ask the server's virus scanner
-- (D-058). One new table; no table or row there is changes.
--
-- A row is a site whose own page allowed it; no row means off, which is what
-- every site starts with. The right is the site's, because its programs run
-- with the site's one account: it stays when the program is installed anew
-- and goes with the site. The server's side is made from these rows by the
-- Agent (cmd/agent/virus_door.go).
--
-- 091 (beta.10): bir sitenin programı sunucunun virüs tarayıcısına sorabilir
-- (D-058). Tek yeni tablo; var olan tablo ve satır değişmez. Satır yoksa
-- kapalıdır. İzin sitenindir ve site silinince gider.
CREATE TABLE program_virus_scan (
    site_id INTEGER PRIMARY KEY REFERENCES sites(id) ON DELETE CASCADE,
    allowed_at TEXT NOT NULL DEFAULT (datetime('now'))
);
