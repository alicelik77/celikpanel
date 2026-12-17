package main

import (
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// siteViewDue (R4b): the kept answer of the site view part still names a unit
// or a whole run that did not happen, or has units a later check must look at
// again (Pending: restarted and not yet seen running at a later check, still
// starting, or owed a restart; the correction round), so the Panel's hourly
// check runs the address block scope (which runs the site view part too)
// again.
func siteViewDue(kept *transport.SideDoorsSiteView) bool {
	return kept != nil && (len(kept.Units) > 0 || kept.Run != "" || kept.ReloadFailed != "" || len(kept.Pending) > 0 || len(kept.MountTable) > 0 || kept.ServerAccountFiles != nil)
}

// siteViewProblems are the Problems now lines of the site view step (R4b,
// the Agent's site_view_step.go): one line kind, site_view, one line per group
// of reason codes, each worded by the screen in English and Turkish (the
// catalogue part siteView) with its own actor and action. A unit restarted
// with the view that is not running is critical and stays named until it runs
// (D-024: never down silently); a unit that waits for an operation, a move or
// the panel's update needs nobody; a verified failure is the administrator's;
// a unit the server's owner changed (or without CelikPanel's header) is the
// owner's; a unit of an earlier generation is named for what it is; a root
// that is not a mount point of its own in a group of its own, or below which
// binds stay hidden (R4c), is the administrator's. A unit whose own account
// files the Agent could not bind again for longer than ten minutes (R7 second
// fix round, L7) is the administrator's. The Agent's net finding a mount on
// the server's own account files (B2.3) is critical: put right, the
// administrator's (the repair is off until the Agent starts again); not put
// right, the server owner's (a restart of the server). A code
// this Panel does not know is one plain line, never dropped.
func siteViewProblems(view *transport.SideDoorsSiteView, checkedAt string) []monitoringProblem {
	if view == nil {
		return nil
	}
	if view.CheckedAt != "" {
		checkedAt = view.CheckedAt
	}
	action := monitoringProblemAction{Kind: "open", To: "/monitoring"}
	byGroup := map[string][]string{}
	order := []string{}
	add := func(group, unit string) {
		if _, seen := byGroup[group]; !seen {
			order = append(order, group)
			byGroup[group] = []string{}
		}
		if unit != "" {
			byGroup[group] = append(byGroup[group], unit)
		}
	}
	if view.Run != "" {
		add(siteViewGroup(view.Run), "")
	}
	for _, u := range view.Units {
		add(siteViewGroup(u.Reason), u.Unit)
	}
	if view.ReloadFailed != "" {
		add("failed", "systemctl daemon-reload")
	}
	// R4c: a root below which sites' folders are bound that could not be made
	// a mount point of its own in a group of its own, or below which binds
	// stay hidden (the administrator's; sites run as before, and the next
	// check tries again).
	for _, root := range view.MountTable {
		add("mount_table", root)
	}
	var out []monitoringProblem
	// R7 second fix round, B2.3: first, one critical line of its own.
	if files := view.ServerAccountFiles; files != nil {
		group, actor := "server_files_put_right", "administrator"
		if !files.PutRight {
			group, actor = "server_files_covered", "server_owner"
		}
		out = append(out, monitoringProblem{
			Key: "site_view:" + group, Kind: "site_view", Severity: "critical", Actor: actor,
			Reason: group, Name: group, Subject: strings.Join(files.Files, ", "), Value: float64(max(len(files.Files), 1)),
			Since: files.At, ObservedAt: checkedAt, Action: action,
		})
	}
	for _, group := range order {
		units := byGroup[group]
		severity, actor := "warning", "administrator"
		switch group {
		case "start_failed":
			severity = "critical"
		case "owner":
			actor = "server_owner"
		}
		out = append(out, monitoringProblem{
			Key: "site_view:" + group, Kind: "site_view", Severity: severity, Actor: actor,
			Reason: group, Subject: strings.Join(units, ", "), Value: float64(max(len(units), 1)),
			ObservedAt: checkedAt, Action: action,
		})
	}
	return out
}

// siteViewGroup is the screen's group of a reason code.
func siteViewGroup(reason string) string {
	switch reason {
	case transport.SiteViewStartFailed:
		return "start_failed"
	case transport.AddressBlockBusy, transport.AddressBlockInMove, transport.AddressBlockMoveRunning,
		transport.AddressBlockUpdateRunning, transport.AddressBlockUpdateUnknown:
		return "waits"
	case transport.AddressBlockWriteFailed, transport.AddressBlockReadFailed, transport.AddressBlockUnexpectedForm,
		transport.AddressBlockFolderUnreadable, transport.AddressBlockJournalUnreadable, transport.SiteViewAccountViewFailed:
		return "failed"
	case transport.SiteViewOwnerChanged, transport.AddressBlockNoHeader:
		return "owner"
	case transport.AddressBlockOlder:
		return "older"
	case transport.SiteViewAccountViewRepairFailed:
		return "repair_failed"
	}
	return "unknown"
}
