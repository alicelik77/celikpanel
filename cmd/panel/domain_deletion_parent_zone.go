package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// A local subdomain's deletion whose DNS step waits for its parent zone
// (beta lab A.11, 17 December 2026).
//
// A subdomain has no zone of its own: its deletion takes its records out of
// its parent's zone and publishes that zone (removeSubdomainFromParentZone).
// While the operating system's package manager held the server, the Agent
// refused that publication as busy; the saved change of the parent zone was
// published by itself once the server was free (republishHeldDNSZones), but
// the status read returned early for any domain with a parent, so it said
// "stopped ... nothing more happens by itself", and no reconciler finished
// the deletion until "Retry this deletion" was pressed.
//
// Now the deletion records that it reached its DNS stage, as a joined
// server's deletion does (recordRemoteDNSDeletionStage: its site and mail are
// gone by then), and the status reads the parent zone's saved change: held
// because the server was busy (or behind another publication) it is said as
// waiting, with who acts and that it continues by itself; once a publication
// of the parent zone at or after the removal is applied (the ledger trigger
// raised its desired generation when the records went) and the records are
// gone, the DNS step is done and reconcileLocalDNSDeletionsOnce finishes the
// deletion by itself, under the lock a "Retry this deletion" holds. Every
// read here is read only (D-024).
//
// Alt alan adı silmesi ana bölgenin kayıtlı değişikliğini bekler; sunucu
// boşalınca değişiklik yayımlanır ve silme kendiliğinden biter.

// localSubdomainDeletion: a deletion whose DNS step is its parent zone on
// this server.
func localSubdomainDeletion(mode, parentName string) bool {
	return mode == setupDNSModeLocal && parentName != ""
}

// readLocalSubdomainDeletionDNS fills the snapshot's DNS state of a local
// subdomain's deletion. Without the record that the deletion reached its DNS
// stage (a deletion that stopped earlier, or one an earlier release started)
// nothing is set and the answer stays "incomplete". A parent zone whose
// publication holds a lease (sent and not settled yet) is not classified
// either. Read only.
func readLocalSubdomainDeletionDNS(ctx context.Context, tx *sql.Tx, snapshot *domainDeletionStatusSnapshot, domainID int, parentID int64) error {
	var recorded string
	err := tx.QueryRowContext(ctx, `SELECT value FROM panel_settings WHERE key = ?`, remoteDNSDeletionStageKey(domainID)).Scan(&recorded)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	name := strings.ToLower(strings.TrimSpace(snapshot.domain))
	if recorded != name {
		return nil
	}
	var parentName string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM domains WHERE id = ?`, parentID).Scan(&parentName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	parentName = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(parentName)), ".")
	var zoneID int
	if err := tx.QueryRowContext(ctx, `SELECT id FROM pdns_domains WHERE name = ?`, parentName).Scan(&zoneID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			snapshot.dnsRemoved, err = parentZoneRemovedByItsDeletion(ctx, tx, parentName)
			return err
		}
		return err
	}
	// The records removeSubdomainFromParentZone takes out: still there, the
	// removal is not saved yet.
	var left int
	if err := tx.QueryRowContext(ctx, `
		SELECT count(*) FROM pdns_records
		WHERE domain_id = ? AND (name = ? OR (name = ? AND type = 'TXT'))`,
		zoneID, name, dkimSelector+"._domainkey."+name).Scan(&left); err != nil {
		return err
	}
	if left > 0 {
		return nil
	}
	state, err := readDNSZoneSyncState(ctx, tx, parentName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := readDNSZoneEngineLease(ctx, tx, parentName); err == nil {
		return nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if state.hasLease() {
		return nil
	}
	if state.Status == "applied" && state.AppliedGeneration == state.DesiredGeneration {
		snapshot.dnsRemoved = true
		return nil
	}
	snapshot.state, snapshot.parentZone = state, true
	snapshot.dnsWaiting, snapshot.dnsHeldAlone, snapshot.dnsHostBusy, snapshot.dnsFailed, err = dnsSavedChangeWithoutLease(ctx, tx, state)
	return err
}
