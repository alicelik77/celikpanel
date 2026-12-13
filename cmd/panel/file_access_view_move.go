package main

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The file access view after an update (13 December 2026;
// docs/FILE-ACCESS-VIEW.md, cmd/agent/file_access_view.go). An account that
// had file access before this release sees its site under the domain's name
// once the server's owner installed the update: the Panel asks the Agent for
// the move some minutes after its start, the side doors' pattern:
//
//   - only an Agent that offers the move (file_access_view_v1) gets it; an
//     earlier Agent changes nothing until the paired update is finished;
//   - never while an update is being admitted or installed (the Panel's own
//     check here, the Agent's own check of the update's records there);
//   - it waits for a quiet server and takes the background mutation lease;
//     the move is its own job (file_access_view);
//   - the record is the sshd drop-in's own line (view=1): a moved account is
//     not moved again, so the move is repeated at every start and does
//     nothing where nothing is left. Attempts end when the Agent answers that
//     nothing is pending (an account that failed and was put back, or an old
//     command-line jail a running session still uses, is tried again at the
//     next start).
//
// Each account's outcome is in the audit trail; the site's Access tab says
// why an account keeps the numbered folder and what the administrator can do.
//
// Dosya erişimi görünümü güncellemeden sonra: Panel, başlangıçtan birkaç
// dakika sonra, sunucu sakinken ve güncelleme yokken Agent'tan taşımayı ister;
// taşınan hesap yeniden taşınmaz.

const (
	fileAccessViewJobKind   = "file_access_view"
	fileAccessViewJobTarget = "file-access"
)

var (
	fileAccessViewMoveFirstWait = 8 * time.Minute
	fileAccessViewMoveRetry     = 5 * time.Minute
	fileAccessViewMoveAttempts  = 12
	fileAccessViewMoveSleep     = time.Sleep

	// fileAccessViewMoveBegin takes the background mutation lease or answers
	// false.
	fileAccessViewMoveBegin = func(p *Panel, ctx context.Context) (func(), bool) { return p.tryBackgroundServiceMutation(ctx) }

	// fileAccessViewMoveUpdating: an update of the panel is being admitted
	// or installed.
	fileAccessViewMoveUpdating = func(p *Panel, ctx context.Context) bool { return p.admittedPanelUpdateInProgress(ctx) }

	// fileAccessViewMoveOffered: the Agent offers the move.
	fileAccessViewMoveOffered = func(p *Panel, ctx context.Context) (bool, error) {
		var agent transport.AgentVersionResponse
		if p == nil || p.agentClient == nil {
			return false, errors.New("the agent is not connected")
		}
		if err := p.callAgentContext(ctx, "Agent.Version", &transport.Empty{}, &agent); err != nil {
			return false, err
		}
		for _, capability := range agent.Capabilities {
			if capability == transport.AgentCapabilityFileAccessViewV1 {
				return true, nil
			}
		}
		return false, nil
	}

	// fileAccessViewMoveThroughAgent runs the move in its own job.
	fileAccessViewMoveThroughAgent = func(p *Panel, ctx context.Context, sites []transport.FileAccessSite) (transport.MoveFileAccessViewsResponse, error) {
		var response transport.MoveFileAccessViewsResponse
		err := p.withStandaloneAgentMutation(ctx, fileAccessViewJobKind, fileAccessViewJobTarget, "", func(callCtx context.Context, binding agentMutationBinding) error {
			request := transport.MoveFileAccessViewsRequest{ServiceMutationBinding: binding, Sites: sites}
			return p.callAgentContext(callCtx, "Agent.MoveFileAccessViewsV1", &request, &response)
		})
		return response, err
	}
)

// startFileAccessViewMove runs the move's attempts once after the start, in
// the background.
func (p *Panel) startFileAccessViewMove() {
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("file access view: the move stopped (%v); it runs again at the next start", recovered)
			}
		}()
		fileAccessViewMoveSleep(fileAccessViewMoveFirstWait)
		p.runFileAccessViewMoveAttempts()
	}()
}

// runFileAccessViewMoveAttempts tries until one attempt is final.
func (p *Panel) runFileAccessViewMoveAttempts() {
	for attempt := 0; attempt < fileAccessViewMoveAttempts; attempt++ {
		if attempt > 0 {
			fileAccessViewMoveSleep(fileAccessViewMoveRetry)
		}
		ctx, cancel := context.WithTimeout(context.Background(), agentRPCDeploymentTimeout+2*time.Minute)
		done := p.fileAccessViewMoveOnce(ctx)
		cancel()
		if done {
			return
		}
	}
	log.Printf("file access view: the move is not finished (the server stayed busy, an update ran, or something is left for later); it runs again at the next start")
}

// fileAccessViewMoveOnce is one attempt: true when nothing is left for this
// start.
func (p *Panel) fileAccessViewMoveOnce(ctx context.Context) bool {
	offered, err := fileAccessViewMoveOffered(p, ctx)
	if err != nil {
		return false
	}
	if !offered {
		// An Agent older than this Panel: nothing to do until it is updated.
		return true
	}
	if fileAccessViewMoveUpdating(p, ctx) {
		return false
	}
	sites, err := p.fileAccessViewSites(ctx)
	if err != nil {
		log.Printf("file access view: read the sites: %v", err)
		return false
	}
	if len(sites) == 0 {
		return true
	}
	release, ok := fileAccessViewMoveBegin(p, ctx)
	if !ok {
		return false
	}
	defer release()
	answer, err := fileAccessViewMoveThroughAgent(p, ctx, sites)
	if err != nil {
		if strings.Contains(err.Error(), "can't find method") {
			log.Printf("file access view: the Agent does not have the move yet: %v", err)
			return true
		}
		log.Printf("file access view: %v", err)
		return false
	}
	p.recordFileAccessViewMoves(answer)
	if answer.Error != "" {
		log.Printf("file access view: %s", answer.Error)
		return false
	}
	return !answer.Pending
}

// fileAccessViewSites are the hosting sites with files, each with its
// domain name and its account.
func (p *Panel) fileAccessViewSites(ctx context.Context) ([]transport.FileAccessSite, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT d.id, d.name, d.subscription_id
		FROM domains d
		JOIN sites si ON si.domain_id = d.id
		WHERE d.subscription_id IS NOT NULL AND COALESCE(si.project_type, 'php') <> 'dnsonly'
		ORDER BY d.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []transport.FileAccessSite
	seen := map[int]bool{}
	for rows.Next() {
		var id, subscription int
		var name string
		if err := rows.Scan(&id, &name, &subscription); err != nil {
			return nil, err
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, transport.FileAccessSite{SubscriptionID: subscription, DomainID: id, Username: services.SiteUsername(name), Domain: name})
	}
	return out, rows.Err()
}

// recordFileAccessViewMoves writes each account's moved, kept or failed
// outcome to the audit trail (an account already moved writes nothing).
func (p *Panel) recordFileAccessViewMoves(answer transport.MoveFileAccessViewsResponse) {
	for _, move := range answer.Moves {
		details := map[string]any{"automatic": true, "account": move.Username}
		switch move.Outcome {
		case transport.FileAccessViewMoved:
			p.recordAudit(auditRecord{Action: "file_access.view_moved", ResourceType: "file_access", Details: auditDetailsText(details)})
		case transport.FileAccessViewKept:
			details["reason"] = move.Kept
			p.recordAudit(auditRecord{Action: "file_access.view_kept", ResourceType: "file_access", Details: auditDetailsText(details)})
		case transport.FileAccessViewFailed:
			details["detail"] = move.Detail
			p.recordAudit(auditRecord{Action: "file_access.view_failed", ResourceType: "file_access", Details: auditDetailsText(details)})
		default:
			continue
		}
		log.Printf("file access view: %s %s %s", move.Username, move.Outcome, strings.TrimSpace(move.Kept+" "+move.Detail))
	}
}
