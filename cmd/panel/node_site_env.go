package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A Node.js site's environment variables (alpha.128, PLESK-GAP G19).
//
//	GET  /api/v1/domains/{id}/app/env   the names; public values; secrets only by name
//	POST /api/v1/domains/{id}/app/env   replace them (a secret without a value keeps the server's)
//
// The values live in one root-owned EnvironmentFile on the server
// (cmd/agent/node_site_env.go); the Panel keeps the public values and the
// secret names only, so a secret is never stored here or shown back. A save
// runs the steps check → save (the file) → unit (the application unit names
// the file while it exists) → restart (a running application reads it).
//
// Node.js sitesinin ortam değişkenleri: değerler sunucudaki root dosyasında;
// Panel yalnız açık değerleri ve gizli adları saklar.

const maxNodeEnvRequestBytes = 512 << 10

var requestIdentityRouteNodeEnv = requestIdentityRoute{
	pattern: "/api/v1/domains/{id}/app/env", optional: true,
	timeout: 2*agentRPCMutationTimeout + time.Minute,
}

// Seams (tests replace them).
var (
	nodeSiteEnvCall = func(p *Panel, ctx context.Context, req *transport.NodeSiteEnvRequest) (transport.RuntimeAppStepResponse, error) {
		var resp transport.RuntimeAppStepResponse
		err := p.callAgentContext(ctx, "Agent.NodeSiteEnvV1", req, &resp)
		return resp, err
	}
	nodeSiteEnvRenderUnit = func(p *Panel, ctx context.Context, domainID int) error {
		request, _, err := p.appUnitRequest(ctx, domainID)
		if err != nil {
			return err
		}
		site, err := p.loadSiteFileSite(ctx, domainID)
		if err != nil {
			return err
		}
		// Written, never started or stopped here (the restart step decides).
		request.NoStart = true
		_, err = p.applyAppUnit(ctx, site, request)
		return err
	}
	nodeSiteEnvRestart = func(p *Panel, ctx context.Context, siteID int) (bool, error) {
		var status transport.AppStatusResponse
		if err := p.callAgentContext(ctx, "Agent.AppUnitStatus", &transport.AppControlRequest{SiteID: siteID}, &status); err != nil {
			return false, err
		}
		if status.Active != "active" {
			return false, nil
		}
		var resp transport.AppApplyResponse
		if err := p.callAgentContext(ctx, "Agent.ControlAppUnit", p.appControlRequest(ctx, siteID, "restart"), &resp); err != nil {
			return true, err
		}
		if resp.Error != "" {
			return true, nodeEnvRestartRefused(resp)
		}
		return true, nil
	}
)

// nodeEnvRestartRefused is the error of a restart the Agent refused (R4a fix
// round 7): refused because the program's port could not be given in the
// reach table, it is typed (the Agent refused before systemd restarted
// anything); any other is the plain error it always was.
func nodeEnvRestartRefused(resp transport.AppApplyResponse) error {
	if resp.Sandbox != nil && resp.Sandbox.Reason == "reach_entry" {
		return appUnitRejected(resp)
	}
	return errors.New(resp.Error)
}

type nodeEnvRow struct {
	Public     map[string]string
	SecretKeys []string
}

func loadNodeEnv(ctx context.Context, db *sql.DB, siteID int) (nodeEnvRow, error) {
	row := nodeEnvRow{Public: map[string]string{}}
	var public, secrets string
	err := db.QueryRowContext(ctx, `SELECT env_public, env_secret_keys FROM node_site_env WHERE site_id = ?`, siteID).Scan(&public, &secrets)
	if errors.Is(err, sql.ErrNoRows) {
		return row, nil
	}
	if err != nil {
		return row, err
	}
	_ = json.Unmarshal([]byte(public), &row.Public)
	_ = json.Unmarshal([]byte(secrets), &row.SecretKeys)
	if row.Public == nil {
		row.Public = map[string]string{}
	}
	return row, nil
}

type nodeEnvEntryView struct {
	Key    string `json:"key"`
	Value  string `json:"value,omitempty"`
	Secret bool   `json:"secret"`
}

func (row nodeEnvRow) view() []nodeEnvEntryView {
	out := []nodeEnvEntryView{}
	for key, value := range row.Public {
		out = append(out, nodeEnvEntryView{Key: key, Value: value})
	}
	for _, key := range row.SecretKeys {
		out = append(out, nodeEnvEntryView{Key: key, Secret: true})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func (row nodeEnvRow) keys() []string {
	keys := append([]string{}, row.SecretKeys...)
	for key := range row.Public {
		keys = append(keys, key)
	}
	return keys
}

// Every refusal of this route has a reason the screen words in the reader's
// language (err.NODE_ENV_REFUSED.<reason>, EN and TR: what is true of the
// values and the program, who acts, how it goes on); a reason without a
// sentence is said by the screen's one plain generic sentence. The server's
// own English (the Agent's sentence, a system's error text, the panel's
// check) is the administrator's only: R4a fix round 7 did so for the
// refusals after the save; fix round 9 (the lab's H1: a Turkish customer read
// "Nothing was changed: GREETING is given twice.") for every refusal of the
// route. nodeEnvRefusalReasons is the route's reasons, held equal to the
// screen's words by TestNodeEnvReasonsAreTheScreens.
var nodeEnvRefusalReasons = map[string]bool{
	"not_node": true, "no_site": true, "invalid_request": true,
	"env_too_many": true, "env_name": true, "env_reserved": true, "env_twice": true,
	"env_secret_new": true, "env_secret_short": true, "env_value": true, "env_values": true,
	"agent_unreachable": true, "build_mismatch": true, "env_file": true, "env_edited": true,
	"unit": true, "restart": true, "reach_entry": true,
}

// writeNodeEnvRefusal answers a refusal: its reason and vars for everyone,
// its English message for the administrator only.
func writeNodeEnvRefusal(w http.ResponseWriter, r *http.Request, status int, reason, message string, vars map[string]string) {
	if !callerIsAdministrator(r) {
		message = ""
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiErrorBody{Error: message, Code: "NODE_ENV_REFUSED", Reason: reason, Vars: vars})
}

// nodeEnvNameVar is the name the person gave, for the reason's sentence
// (none when empty: the screen then says its generic sentence).
func nodeEnvNameVar(key string, more ...string) map[string]string {
	if key == "" {
		return nil
	}
	vars := map[string]string{"name": key}
	for i := 0; i+1 < len(more); i += 2 {
		vars[more[i]] = more[i+1]
	}
	return vars
}

var nodeEnvKeyShape = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

// nodeEnvValuesRefusal names why siteruntime.ValidateEnv refused the values,
// in the order it checks them, with the name the person gave (fix round 9).
func nodeEnvValuesRefusal(entries []siteruntime.EnvEntry) (string, map[string]string) {
	if len(entries) > siteruntime.MaxEnv {
		return "env_too_many", map[string]string{"max": strconv.Itoa(siteruntime.MaxEnv)}
	}
	seen := map[string]bool{}
	for _, e := range entries {
		if siteruntime.EnvKeyRefusal(e.Key) != "" {
			if !nodeEnvKeyShape.MatchString(e.Key) {
				return "env_name", nodeEnvNameVar(e.Key)
			}
			return "env_reserved", nodeEnvNameVar(e.Key)
		}
		if seen[e.Key] {
			return "env_twice", nodeEnvNameVar(e.Key)
		}
		seen[e.Key] = true
		if e.Value == "" && e.Secret {
			continue
		}
		if e.Secret && len(e.Value) < siteruntime.MinSecretLength {
			return "env_secret_short", nodeEnvNameVar(e.Key, "min", strconv.Itoa(siteruntime.MinSecretLength))
		}
		if !siteruntime.ValidEnvValue(e.Value) {
			return "env_value", nodeEnvNameVar(e.Key)
		}
	}
	return "env_values", nil
}

func (p *Panel) handleDomainNodeEnv(w http.ResponseWriter, r *http.Request, domainID int) {
	ctx := r.Context()
	var siteID int
	var projectType string
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT id, COALESCE(project_type,'php') FROM sites WHERE domain_id = ?`, domainID).
		Scan(&siteID, &projectType); err != nil {
		writeNodeEnvRefusal(w, r, http.StatusNotFound, "no_site", "site not found", nil)
		return
	}
	if projectType != "node" {
		writeNodeEnvRefusal(w, r, http.StatusConflict, "not_node", "This domain is not a Node.js site, so it has no application environment. Nothing was changed.", nil)
		return
	}
	row, err := loadNodeEnv(ctx, p.db.GetDB(), siteID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"entries": row.view(), "min_secret": siteruntime.MinSecretLength})
		return
	}
	var req struct {
		Entries []transport.RuntimeAppEnvEntry `json:"entries"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxNodeEnvRequestBytes)).Decode(&req); err != nil {
		writeNodeEnvRefusal(w, r, http.StatusBadRequest, "invalid_request", "invalid request body", nil)
		return
	}
	reportOperationPlan(ctx, "check", "save", "unit", "restart")
	reportOperationStep(ctx, "check")
	known := map[string]bool{}
	for _, key := range row.SecretKeys {
		known[key] = true
	}
	entries := make([]siteruntime.EnvEntry, len(req.Entries))
	public, secretKeys := map[string]string{}, []string{}
	for i, e := range req.Entries {
		e.Key = strings.TrimSpace(e.Key)
		req.Entries[i].Key = e.Key
		entries[i] = siteruntime.EnvEntry{Key: e.Key, Value: e.Value, Secret: e.Secret}
		if e.Secret && e.Value == "" && !known[e.Key] {
			writeNodeEnvRefusal(w, r, http.StatusBadRequest, "env_secret_new", "Nothing was changed: the secret "+e.Key+" needs a value the first time.", nodeEnvNameVar(e.Key))
			return
		}
		if e.Secret {
			secretKeys = append(secretKeys, e.Key)
		} else {
			public[e.Key] = e.Value
		}
	}
	if err := siteruntime.ValidateEnv(entries); err != nil {
		reason, vars := nodeEnvValuesRefusal(entries)
		writeNodeEnvRefusal(w, r, http.StatusBadRequest, reason, "Nothing was changed: "+err.Error()+".", vars)
		return
	}
	opCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*agentRPCMutationTimeout)
	defer cancel()
	reportOperationStep(ctx, "save")
	resp, err := nodeSiteEnvCall(p, opCtx, &transport.NodeSiteEnvRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), SiteID: siteID, Entries: req.Entries, PreviousKeys: row.keys(),
	})
	if err != nil {
		writeNodeEnvRefusal(w, r, http.StatusBadGateway, "agent_unreachable",
			"The server did not answer, so it is not known whether the values were saved. The values are read again; enter them again only if they are missing.", nil)
		return
	}
	if !resp.Done {
		status := http.StatusConflict
		if resp.Class == transport.RuntimeAppVerifiedFailure {
			status = http.StatusBadRequest
		}
		writeNodeEnvRefusal(w, r, status, resp.Reason, "Nothing was changed: "+resp.Error+".", nil)
		return
	}
	sort.Strings(secretKeys)
	publicJSON, _ := json.Marshal(public)
	secretJSON, _ := json.Marshal(secretKeys)
	if _, err := p.db.GetDB().ExecContext(opCtx, `
		INSERT INTO node_site_env (site_id, env_public, env_secret_keys, updated_at) VALUES (?, ?, ?, datetime('now'))
		ON CONFLICT(site_id) DO UPDATE SET env_public = excluded.env_public, env_secret_keys = excluded.env_secret_keys, updated_at = excluded.updated_at`,
		siteID, string(publicJSON), string(secretJSON)); err != nil {
		writeServerError(w, err)
		return
	}
	keys := make([]string, 0, len(req.Entries))
	for _, e := range req.Entries {
		keys = append(keys, e.Key)
	}
	sort.Strings(keys)
	// The audit names the keys, never a value.
	p.auditDetailed(r, "domain.node.env", "domain", domainID, map[string]any{"keys": keys})
	reportOperationStep(ctx, "unit")
	if err := nodeSiteEnvRenderUnit(p, opCtx, domainID); err != nil {
		writeNodeEnvRefusal(w, r, http.StatusConflict, "unit",
			"The values are saved on the server, but the application's unit could not be written, so the application does not read them yet ("+
				firstLineOf(err.Error())+"). Hosting → Configuration shows the unit; save again after it is fixed.", nil)
		return
	}
	reportOperationStep(ctx, "restart")
	restarted, err := nodeSiteEnvRestart(p, opCtx, siteID)
	if err != nil {
		// R4a fix round 7: the Agent refused the restart before it ran,
		// because the program's port could not be given in the reach table;
		// the program still runs with the earlier values (it was active).
		var refused *appReachRefusedError
		if errors.As(err, &refused) {
			writeNodeEnvRefusal(w, r, http.StatusConflict, "reach_entry",
				"The values are saved, but CelikPanel could not give the application its port on this server, so it was not restarted and still runs with the earlier values. "+refused.message, nil)
			return
		}
		// Not known: the state read or the restart's answer failed, or
		// systemd's restart did (the program may then be stopped).
		writeNodeEnvRefusal(w, r, http.StatusConflict, "restart",
			"The values are saved, but the application could not be restarted ("+firstLineOf(err.Error())+"), so it is not known whether it runs with them. Check it with the application controls and restart it there.", nil)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"keys": keys, "restarted": restarted})
}
