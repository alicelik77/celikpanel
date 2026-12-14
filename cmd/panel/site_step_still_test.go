package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/alicelik/celikpanel/internal/netguard"
	"github.com/alicelik/celikpanel/internal/remotebackup"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The Panel's read of a site's row right before an Agent call that names
// it (domain_still.go), and its words for the Agent's refusal of a site it
// could not prove (site_not_proved.go). D-053, last fix round of 14
// December 2026.

// swapStore is a destination whose first download hands the site's name to
// another customer: the site is deleted and the name added again.
type swapStore struct {
	*memStore
	once sync.Once
	swap func()
}

func (s *swapStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	s.once.Do(s.swap)
	return s.memStore.Get(ctx, key)
}

// A restore whose site is deleted and whose name is added again by another
// customer while the copy is downloaded: nothing is imported, inspected or
// restored, the staging is dropped and the operation ends as a verified
// failure with its own reason.
func TestRemoteRestoreStopsWhenTheSiteChangedDuringDownload(t *testing.T) {
	f := newRemoteFixture(t)
	ctx := context.Background()
	id, _, _ := f.panel.queueRemoteOperation(ctx, remoteOperationRequest{Kind: "upload", DestinationID: f.serverDest,
		Site: f.site(t), BackupName: f.agent.name, RequestedBy: int64(f.adminID)})
	f.panel.runRemoteBackupQueue(ctx)
	upload, _ := f.panel.loadRemoteOperation(ctx, id)
	if upload.State != remoteOpSucceeded {
		t.Fatalf("upload: %+v", upload)
	}
	restoreID, _, err := f.panel.queueRemoteOperation(ctx, remoteOperationRequest{Kind: "restore", DestinationID: f.serverDest,
		Site: f.site(t), BackupName: f.agent.name, ObjectKey: upload.ObjectKey, RequestedBy: int64(f.adminID)})
	if err != nil {
		t.Fatal(err)
	}
	db := f.panel.db.GetDB()
	store := &swapStore{memStore: f.store, swap: func() {
		if _, err := db.Exec(`DELETE FROM domains WHERE id = ?`, f.domainID); err != nil {
			t.Errorf("delete: %v", err)
		}
		other, err := db.Exec(`INSERT INTO users (username,password_hash,email,role) VALUES ('rb-other','x','o@example.test','customer')`)
		if err != nil {
			t.Errorf("user: %v", err)
			return
		}
		otherID, _ := other.LastInsertId()
		sub, err := db.Exec(`INSERT INTO subscriptions (owner_id,name) VALUES (?, 'rb-other-sub')`, otherID)
		if err != nil {
			t.Errorf("subscription: %v", err)
			return
		}
		subID, _ := sub.LastInsertId()
		if _, err := db.Exec(`INSERT INTO domains (subscription_id,name) VALUES (?, 'shop.example')`, subID); err != nil {
			t.Errorf("domain: %v", err)
		}
	}}
	oldOpen := openRemoteBackupStore
	openRemoteBackupStore = func(context.Context, string, remoteDestinationConfig, remoteDestinationSecret, string, *netguard.Guard) (remotebackup.Store, error) {
		return store, nil
	}
	t.Cleanup(func() { openRemoteBackupStore = oldOpen })
	inspectsBefore := f.agent.inspects
	f.panel.runRemoteBackupQueue(ctx)
	op, _ := f.panel.loadRemoteOperation(ctx, restoreID)
	if op.State != remoteOpFailed || op.FailureClass != remoteFailureVerified || op.FailureCode != "SITE_CHANGED" {
		t.Fatalf("restore after the site changed: %+v", op)
	}
	if len(f.agent.restores) != 0 || f.agent.inspects != inspectsBefore || len(f.agent.imported) != 0 || f.agent.finalSum != "" {
		t.Fatalf("the Agent was given a step for the other site: restores %v inspects %d imported %d",
			f.agent.restores, f.agent.inspects-inspectsBefore, len(f.agent.imported))
	}
	if f.agent.aborts == 0 {
		t.Fatal("the staged import was not dropped")
	}
	g := remoteOperationGuidance(op, true)
	if g.Result == "retrying" {
		t.Fatalf("a changed site is retried: %+v", g)
	}
}

// callSiteAgent sends nothing for a site whose row no longer has the name
// and the subscription of the request.
func TestCallSiteAgentSendsNothingForAChangedSite(t *testing.T) {
	f := newRemoteFixture(t)
	ctx := context.Background()
	req := &transport.MalwareScanSiteRequest{SubscriptionID: f.subID, DomainID: f.domainID, Domain: "shop.example"}
	if err := f.panel.requestSitesStill(ctx, req); err != nil {
		t.Fatalf("the unchanged site: %v", err)
	}
	db := f.panel.db.GetDB()
	other, err := db.Exec(`INSERT INTO subscriptions (owner_id,name) VALUES (?, 'rb-sub-2')`, f.customerID)
	if err != nil {
		t.Fatal(err)
	}
	otherSub, _ := other.LastInsertId()
	for _, c := range []struct {
		name   string
		change string
		args   []any
	}{
		{"renamed", `UPDATE domains SET name = 'other.example' WHERE id = ?`, []any{f.domainID}},
		{"other subscription", `UPDATE domains SET subscription_id = ? WHERE id = ?`, []any{otherSub, f.domainID}},
		{"deleted", `DELETE FROM domains WHERE id = ?`, []any{f.domainID}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := db.Exec(c.change, c.args...); err != nil {
				t.Fatal(err)
			}
			var answer transport.MalwareScanSiteResponse
			err := f.panel.callSiteAgent(ctx, "Agent.MalwareScanSiteV1", req, &answer)
			if !errors.Is(err, errSiteChanged) {
				t.Fatalf("err = %v, want errSiteChanged", err)
			}
		})
		// Put the row back for the next case.
		db.Exec(`DELETE FROM domains WHERE id = ?`, f.domainID)
		if _, err := db.Exec(`INSERT INTO domains (id, subscription_id, name) VALUES (?, ?, 'shop.example')`, f.domainID, f.subID); err != nil {
			t.Fatal(err)
		}
	}
}

// Review minor 2 (14 December 2026): a request that gives the site's id
// without its subscription (a certificate row with subscription 0) is not
// sent unchecked: the row is read by the id alone, and a deleted or renamed
// site is not sent.
func TestCallSiteAgentReadsAPartlyNamedSiteByItsID(t *testing.T) {
	f := newRemoteFixture(t)
	ctx := context.Background()
	req := &transport.RenewCertRequest{DomainID: f.domainID, Domain: "shop.example"}
	if got := sitesOfRequest(req); len(got) != 1 || !got[0].partial {
		t.Fatalf("sites %+v", got)
	}
	if err := f.panel.requestSitesStill(ctx, req); err != nil {
		t.Fatalf("the unchanged site: %v", err)
	}
	db := f.panel.db.GetDB()
	for _, c := range []struct {
		name   string
		change string
	}{
		{"renamed", `UPDATE domains SET name = 'other.example' WHERE id = ?`},
		{"deleted", `DELETE FROM domains WHERE id = ?`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := db.Exec(c.change, f.domainID); err != nil {
				t.Fatal(err)
			}
			if err := f.panel.requestSitesStill(ctx, req); !errors.Is(err, errSiteChanged) {
				t.Fatalf("err = %v, want errSiteChanged", err)
			}
		})
		db.Exec(`DELETE FROM domains WHERE id = ?`, f.domainID)
		if _, err := db.Exec(`INSERT INTO domains (id, subscription_id, name) VALUES (?, ?, 'shop.example')`, f.domainID, f.subID); err != nil {
			t.Fatal(err)
		}
	}
}

// Every request sent through callSiteAgent or requestSitesStill names its
// site by id, name and subscription where sitesOfRequest finds them: a
// request type that lost one of them would be sent unchecked.
func TestSitesOfRequestFindsTheSiteOfEveryCheckedRequest(t *testing.T) {
	one := []requestSite{{7, "shop.example", 3, false}}
	site := transport.WordPressSite{SubscriptionID: 3, DomainID: 7, Domain: "shop.example"}
	appSite := transport.AppSiteIdentity{SubscriptionID: 3, DomainID: 7, Domain: "shop.example"}
	cases := map[string]struct {
		req  any
		want []requestSite
	}{
		"InstallCatalogAppV1":         {&transport.InstallCatalogAppRequest{Site: appSite}, one},
		"SetupCatalogAppV1":           {&transport.SetupCatalogAppRequest{Site: appSite}, one},
		"RemoveCatalogAppV1":          {&transport.RemoveCatalogAppRequest{Site: appSite}, one},
		"InstallWordPress":            {&transport.InstallWordPressRequest{SubscriptionID: 3, DomainID: 7, Domain: "shop.example"}, one},
		"RenewLetsEncryptCertificate": {&transport.RenewCertRequest{SubscriptionID: 3, DomainID: 7, Domain: "shop.example"}, one},
		"ExtractCpmoveFiles":          {&transport.CpmoveExtractRequest{SubscriptionID: 3, DomainID: 7, Domain: "shop.example"}, one},
		"MalwareScanSiteV1":           {&transport.MalwareScanSiteRequest{SubscriptionID: 3, DomainID: 7, Domain: "shop.example"}, one},
		"MoveSiteSliceV1": {&transport.MoveSiteSliceRequest{Site: transport.SiteSlice{SiteID: 5, Domain: "shop.example"},
			SubscriptionID: 3, DomainID: 7, Domain: "shop.example"}, one},
		"RuntimeAppStatusV1": {&transport.RuntimeAppStatusRequest{Target: transport.RuntimeAppTarget{
			SubscriptionID: 3, DomainID: 7, Domain: "shop.example"}}, one},
		"ServiceAppStatusV1": {&transport.ServiceAppStatusRequest{Target: transport.ServiceAppTarget{
			SubscriptionID: 3, DomainID: 7, Domain: "shop.example"}}, one},
		"WordPressUpdateV1": {&transport.WordPressUpdateRequest{Site: site}, one},
		"SiteCopyV1": {&transport.SiteCopyRequest{Source: site,
			Target: transport.WordPressSite{SubscriptionID: 4, DomainID: 8, Domain: "copy.example"}},
			[]requestSite{{7, "shop.example", 3, false}, {8, "copy.example", 4, false}}},
		"WordPressCloneV1": {&transport.WordPressCloneRequest{Source: site,
			Target: transport.WordPressSite{SubscriptionID: 4, DomainID: 8, Domain: "copy.example"}},
			[]requestSite{{7, "shop.example", 3, false}, {8, "copy.example", 4, false}}},
	}
	for name, c := range cases {
		if got := sitesOfRequest(c.req); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: sites %+v, want %+v", name, got, c.want)
		}
	}
}

// The Agent's refusal of a site it could not prove: the administrator reads
// the reason, the folder and the next action; a reseller and a customer read
// that nothing was done and their provider acts, never a folder or a path.
func TestSiteNotProvedReadsPerRole(t *testing.T) {
	agentErr := errors.New(`SITE_NOT_PROVED(other_site): the folder named after "shop.example" is not proved to be the site of this request; nothing was read or written`)
	read := func(caller *Caller) apiErrorBody {
		t.Helper()
		rec := httptest.NewRecorder()
		writeServerErrorAs(rec, caller, agentErr)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status %d", rec.Code)
		}
		var body apiErrorBody
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body
	}
	admin := read(&Caller{ID: 1, Role: roleAdmin})
	if admin.Code != errCodeSiteNotProved || admin.Reason != "other_site_admin" ||
		admin.Vars["folder"] != "/var/www/celikpanel/sites/shop.example" || !strings.Contains(admin.Error, "/var/www/celikpanel/sites/shop.example") {
		t.Fatalf("administrator: %+v", admin)
	}
	// Review minor 7: a folder marked by a later site of the name is a live
	// site; the administrator is never told to move it aside.
	agentErr = errors.New(`SITE_NOT_PROVED(later_site): the folder named after "shop.example" is not proved to be the site of this request; nothing was read or written`)
	later := read(&Caller{ID: 1, Role: roleAdmin})
	if later.Reason != "later_site_admin" || strings.Contains(later.Error, "Move it aside") || !strings.Contains(later.Error, "Nothing on the server is to be moved") {
		t.Fatalf("administrator, later site: %+v", later)
	}
	agentErr = errors.New(`SITE_NOT_PROVED(other_site): the folder named after "shop.example" is not proved to be the site of this request; nothing was read or written`)
	for name, caller := range map[string]*Caller{
		"reseller": {ID: 2, Role: roleReseller},
		"customer": {ID: 3, Role: roleCustomer},
		"nobody":   nil,
	} {
		body := read(caller)
		raw, _ := json.Marshal(body)
		if body.Code != errCodeSiteNotProved || body.Reason != "" || body.Error != siteNotProvedMessage ||
			strings.Contains(string(raw), "/var/") || strings.Contains(string(raw), "SITE_NOT_PROVED(") {
			t.Fatalf("%s: %s", name, raw)
		}
	}
	// The Panel's own refusal (the row changed before the call).
	rec := httptest.NewRecorder()
	writeServerErrorAs(rec, &Caller{ID: 3, Role: roleCustomer}, errSiteChanged)
	var body apiErrorBody
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if rec.Code != http.StatusConflict || body.Code != errCodeSiteChanged || body.Error != siteChangedMessage {
		t.Fatalf("site changed: %d %+v", rec.Code, body)
	}
	// An answer's error text alone (writeAgentError) is classified too.
	rec = httptest.NewRecorder()
	writeAgentError(rec, nil, agentErr.Error())
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if rec.Code != http.StatusConflict || body.Code != errCodeSiteNotProved {
		t.Fatalf("answer text: %d %+v", rec.Code, body)
	}
}
