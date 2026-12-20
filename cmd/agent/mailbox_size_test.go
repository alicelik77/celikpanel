package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 20 Dec 2026: a mailbox may have no size limit (transport.MailboxNoLimit, 0).
// What is written to Dovecot for 0, and how every reader on the Agent takes it.
func TestDovecotQuotaFieldsForNoLimit(t *testing.T) {
	if got := dovecotQuotaFields(transport.MailboxNoLimit); got != "userdb_quota_rule=*:storage=0 userdb_quota_storage_size=unlimited" {
		t.Fatalf("no limit: %q", got)
	}
	if got := dovecotQuotaFields(1024); got != "userdb_quota_rule=*:storage=1024M userdb_quota_storage_size=1024M" {
		t.Fatalf("1 GB: %q", got)
	}
	if validateAgentQuota(transport.MailboxNoLimit) != nil {
		t.Fatal("no limit was refused")
	}
	for _, bad := range []int{-1, transport.MaxMailboxQuotaMB + 1} {
		if validateAgentQuota(bad) == nil {
			t.Fatalf("%d MB was accepted", bad)
		}
	}
	// A 2.3 line with a limit of 0 (2.3's own "no limit") keeps no limit in 2.4.
	out, changed := normalizeDovecotUsersQuota([]byte("a@example.test:{PLAIN}x::::::userdb_quota_rule=*:storage=0\n" +
		"b@example.test:{PLAIN}x::::::userdb_quota_rule=*:storage=0 userdb_x=1\n"))
	if !changed || string(out) != "a@example.test:{PLAIN}x::::::"+dovecotQuotaFields(0)+"\n"+
		"b@example.test:{PLAIN}x::::::userdb_quota_rule=*:storage=0 userdb_quota_storage_size=unlimited userdb_x=1\n" {
		t.Fatalf("normalized: %v %q", changed, out)
	}
	// Our own no-limit line is already whole: left as it is.
	if _, changed := normalizeDovecotUsersQuota([]byte("a@example.test:{PLAIN}x::::::" + dovecotQuotaFields(0) + "\n")); changed {
		t.Fatal("a whole no-limit line was rewritten")
	}
}

// Adoption reads a no-limit line as a size that was found (0), and a line
// without any limit field as no size found (Dovecot's default then applies).
func TestMailboxOnServerReadsANoLimitLine(t *testing.T) {
	users := []byte("free@example.test:{SHA512-CRYPT}$6$abc::::::" + dovecotQuotaFields(0) + "\n" +
		"bare@example.test:{SHA512-CRYPT}$6$abc::::::\n" +
		"sized@example.test:{SHA512-CRYPT}$6$abc::::::" + dovecotQuotaFields(512) + "\n")
	vboxes := []byte("free@example.test example.test/free/\nbare@example.test example.test/bare/\nsized@example.test example.test/sized/\n")
	for email, want := range map[string]struct {
		quota int
		found bool
	}{
		"free@example.test":  {0, true},
		"bare@example.test":  {0, false},
		"sized@example.test": {512, true},
	} {
		email, local, domain, err := canonicalAgentMailbox(email)
		if err != nil {
			t.Fatal(err)
		}
		got := mailboxOnServer(users, vboxes, email, local, domain)
		if !got.OwnFolder || got.QuotaMB != want.quota || got.QuotaFound != want.found {
			t.Errorf("%s: %+v, want %+v", email, got, want)
		}
	}
}

// The room rule: the smaller of the mailbox's room and the disk's room; the
// reason names the disk whenever the disk cannot take what is needed.
func TestMailCopyRoomsAndTheirReason(t *testing.T) {
	limit := int64(1 << 30)
	margin := mailCopyMargin(limit)
	for name, c := range map[string]struct {
		rooms  mailCopyRooms
		needed int64
		room   int64
		reason string
	}{
		"fits both":                     {mailCopyRooms{mailbox: 5000, disk: 9000}, 5000, 5000, ""},
		"mailbox too small":             {mailCopyRooms{mailbox: 5000, disk: 9000}, 6000, 5000, transport.MailCopyRoomMailbox},
		"disk too small":                {mailCopyRooms{mailbox: 9000, disk: 5000}, 6000, 5000, transport.MailCopyRoomDisk},
		"both too small names the disk": {mailCopyRooms{mailbox: 4000, disk: 5000}, 6000, 4000, transport.MailCopyRoomDisk},
		"no limit, disk enough":         {mailCopyRooms{mailbox: -1, disk: 5000}, 5000, 5000, ""},
		"no limit, disk too small":      {mailCopyRooms{mailbox: -1, disk: 5000}, 5001, 5000, transport.MailCopyRoomDisk},
	} {
		if got := c.rooms.room(); got != c.room {
			t.Errorf("%s: room %d, want %d", name, got, c.room)
		}
		if got := c.rooms.reason(c.needed); got != c.reason {
			t.Errorf("%s: reason %q, want %q", name, got, c.reason)
		}
	}
	if got := mailCopyMailboxRoom(1000, limit); got != limit-margin-1000 {
		t.Fatalf("mailbox room %d", got)
	}
	if mailCopyMailboxRoom(1000, 0) != -1 || mailCopyMailboxRoom(limit, limit) != 0 {
		t.Fatal("mailbox room without a limit, or of a full mailbox")
	}
	if room, err := mailCopyDiskRoom(mailCopyDiskFloor+7, nil); err != nil || room != 7 {
		t.Fatalf("disk room %d %v", room, err)
	}
	if room, _ := mailCopyDiskRoom(mailCopyDiskFloor-7, nil); room != 0 {
		t.Fatalf("disk room below the floor %d", room)
	}
	if _, err := mailCopyDiskRoom(0, errors.New("statfs")); mailCopyFailureOf(err).code != transport.MailCopyCodeSizeUnreadable {
		t.Fatalf("unreadable disk: %v", err)
	}
	if mailCopyRoomFailure(transport.MailCopyRoomDisk).code != transport.MailCopyCodeDiskLow ||
		mailCopyRoomFailure(transport.MailCopyRoomMailbox).code != transport.MailCopyCodeTooSmall {
		t.Fatal("room failures")
	}
}

// A mailbox with a size limit is checked against the disk too: the disk's
// reason when the disk is the smaller room.
func TestMailCopyCheckOfASizedMailboxOnASmallDisk(t *testing.T) {
	// 4 messages of 1000 bytes at the old server, none here: 4000 needed.
	resp := checkAgainst(t, func(*fakeIMAP) {}, &fakeCopier{uid: 5000, limit: 1 << 30, free: mailCopyDiskFloor + 3000})
	if !resp.SignedIn || resp.Fits || resp.RoomReason != transport.MailCopyRoomDisk || resp.HereRoomBytes != 3000 || resp.HereDiskRoomBytes != 3000 {
		t.Fatalf("small disk: %+v", resp)
	}
	resp = checkAgainst(t, func(*fakeIMAP) {}, &fakeCopier{uid: 5000, limit: mailCopyMarginMin + 3000, free: mailCopyDiskFloor + 1<<30})
	if resp.Fits || resp.RoomReason != transport.MailCopyRoomMailbox || resp.HereRoomBytes != 3000 || resp.HereDiskRoomBytes != 1<<30 {
		t.Fatalf("small mailbox: %+v", resp)
	}
	resp = checkAgainst(t, func(*fakeIMAP) {}, &fakeCopier{uid: 5000, limit: 1 << 30})
	if !resp.Fits || resp.RoomReason != "" {
		t.Fatalf("room in both: %+v", resp)
	}
}

// A mailbox to create: no limit means only the disk (where new mailboxes are
// kept) bounds it; a size bounds it too.
func TestMailCopyCheckOfANewMailbox(t *testing.T) {
	check := func(quotaMB int, copier *fakeCopier) transport.MailCopyCheckResponse {
		t.Helper()
		ca := newTestCA(t)
		server := newFakeIMAP(t, ca.leaf(t, []string{"imap.old.test"}, time.Now().Add(time.Hour)))
		setupCopyWorld(t, server, ca, publicAddrs("203.0.114.71"), copier)
		var resp transport.MailCopyCheckResponse
		if err := (&Agent{}).CheckMailCopyV1(&transport.MailCopyCheckRequest{Host: "imap.old.test", Target: transport.MailCopyTarget{
			Address: "new@example.test", QuotaMB: quotaMB, Password: transport.MailCopySecret(mailCopyMarker)}}, &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	resp := check(transport.MailboxNoLimit, &fakeCopier{storeFree: mailCopyDiskFloor + 1<<20})
	if !resp.SignedIn || !resp.Fits || resp.HereLimitBytes != 0 || resp.HereRoomBytes != 1<<20 || resp.HereDiskRoomBytes != 1<<20 {
		t.Fatalf("no limit, room on the disk: %+v", resp)
	}
	resp = check(transport.MailboxNoLimit, &fakeCopier{storeFree: mailCopyDiskFloor + 3000})
	if resp.Fits || resp.RoomReason != transport.MailCopyRoomDisk || resp.HereRoomBytes != 3000 {
		t.Fatalf("no limit, small disk: %+v", resp)
	}
	resp = check(1024, &fakeCopier{storeFree: mailCopyDiskFloor + 1<<40})
	if !resp.Fits || resp.HereLimitBytes != 1<<30 || resp.HereRoomBytes != 1<<30-mailCopyMargin(1<<30) {
		t.Fatalf("1 GB: %+v", resp)
	}
	// 1 MB is all margin: nothing fits, and the size (not the disk) is why.
	resp = check(1, &fakeCopier{storeFree: mailCopyDiskFloor + 1<<30})
	if resp.Fits || resp.RoomReason != transport.MailCopyRoomMailbox || resp.HereRoomBytes != 0 {
		t.Fatalf("1 MB: %+v", resp)
	}
	resp = check(transport.MailboxNoLimit, &fakeCopier{freeErr: errors.New("statfs")})
	if resp.SignedIn || resp.Code != transport.MailCopyCodeSizeUnreadable {
		t.Fatalf("unreadable disk: %+v", resp)
	}
}

// The watchdog looks at the disk for every mailbox, and at the size for a
// mailbox that has one.
func TestMailCopyWatchOnce(t *testing.T) {
	ctx := context.Background()
	limit := int64(1 << 30)
	for name, c := range map[string]struct {
		copier *fakeCopier
		limit  int64
		code   string
		err    bool
	}{
		"sized, room in both":      {&fakeCopier{used: 1000, limit: limit, free: mailCopyDiskFloor + 1}, limit, "", false},
		"sized, disk at its floor": {&fakeCopier{used: 1000, limit: limit, free: mailCopyDiskFloor}, limit, transport.MailCopyCodeDiskLow, false},
		"sized, near its limit":    {&fakeCopier{used: limit - mailCopyMargin(limit), limit: limit}, limit, transport.MailCopyCodeTooSmall, false},
		"no limit, disk at floor":  {&fakeCopier{free: mailCopyDiskFloor - 1}, 0, transport.MailCopyCodeDiskLow, false},
		"no limit, room on disk":   {&fakeCopier{used: 1 << 40}, 0, "", false},
		"free space not readable":  {&fakeCopier{freeErr: errors.New("statfs"), limit: limit}, limit, "", true},
	} {
		stop, err := mailCopyWatchOnce(ctx, c.copier, "u@example.test", c.limit)
		if (err != nil) != c.err {
			t.Errorf("%s: err %v", name, err)
		}
		code := ""
		if stop != nil {
			code = stop.code
		}
		if code != c.code {
			t.Errorf("%s: %q, want %q", name, code, c.code)
		}
		if stop != nil && strings.Contains(stop.detail, "without a size limit") {
			t.Errorf("%s: %q", name, stop.detail)
		}
	}
}

// The guard counts what it reads from the old server; the run's status
// carries it while copying and keeps it after.
func TestMailCopyCountsTheBytesRead(t *testing.T) {
	s := newMailCopyGuardSession("imap.old.test", nil, nil, "u", transport.MailCopySecret("p"), "tok", 0)
	guardLocal, toolSide := net.Pipe()
	guardUp, oldServer := net.Pipe()
	defer oldServer.Close()
	answer := "* BYE\r\na OK done\r\n"
	go func() {
		r := bufio.NewReader(oldServer)
		if line, err := r.ReadString('\n'); err != nil || line != "a LOGOUT\r\n" {
			return
		}
		_, _ = io.WriteString(oldServer, answer)
	}()
	go func() {
		_, _ = io.WriteString(toolSide, "a LOGOUT\r\n")
		r := bufio.NewReader(toolSide)
		_, _ = r.ReadString('\n')
		_, _ = r.ReadString('\n')
		_ = toolSide.Close()
	}()
	s.relay(guardLocal, bufio.NewReader(guardLocal), newIMAPClient(guardUp))
	if got := s.readBytes(); got != int64(len(answer)) {
		t.Fatalf("read %d bytes, want %d", got, len(answer))
	}

	run := &mailCopyRun{id: "mc-bytes-run-000000", state: transport.MailCopyCopying, guard: s}
	if got := run.status().BytesRead; got != int64(len(answer)) {
		t.Fatalf("while copying: %d", got)
	}
	run.guard, run.bytesRead, run.state = nil, 85<<20, transport.MailCopyDone
	if got := run.status().BytesRead; got != 85<<20 {
		t.Fatalf("after the copy: %d", got)
	}
}
