package main

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The limits on one mailbox file follow the message size (19 Dec 2026).
// Measured on Debian 13 (Postfix 3.10.13): message_size_limit=62914560 with
// Postfix's default virtual_mailbox_limit (51200000) stops the virtual
// delivery agent ("fatal: configuration error: virtual_mailbox_limit is
// smaller than message_size_limit"), master throttles it, and every message
// for a hosted mailbox stays in the queue; `postfix check` accepts it.

const mib = mailPolicyMebibyte

func fileLimits(virtual, mailbox string) map[string]string {
	return map[string]string{"virtual_mailbox_limit": virtual, "mailbox_size_limit": mailbox}
}

func TestPlanMailboxFileLimitsRaisesOnlyALimitThatWouldStopDelivery(t *testing.T) {
	size := 60 * mib
	for _, tc := range []struct {
		name             string
		virtual, mailbox string
		size             int
		want             []string
		unknown          string
	}{
		{name: "both 0: no limit, nothing to raise", virtual: "0", mailbox: "0", size: size},
		{name: "smaller: Postfix's default under 60 MB", virtual: "51200000", mailbox: "0", size: size,
			want: []string{"virtual_mailbox_limit=62914560"}},
		{name: "both smaller", virtual: "51200000", mailbox: "51200000", size: size,
			want: []string{"virtual_mailbox_limit=62914560", "mailbox_size_limit=62914560"}},
		{name: "equal: delivery runs", virtual: strconv.Itoa(size), mailbox: "0", size: size},
		{name: "larger: the owner's value stays", virtual: "1073741824", mailbox: "209715200", size: size},
		{name: "never lowered: a smaller size leaves a larger limit", virtual: "104857600", mailbox: "0", size: 25 * mib},
		{name: "virtual not a number", virtual: "$owner_limit", mailbox: "0", size: size, unknown: "virtual_mailbox_limit"},
		{name: "mailbox empty", virtual: "0", mailbox: "", size: size, unknown: "mailbox_size_limit"},
		{name: "negative", virtual: "-1", mailbox: "0", size: size, unknown: "virtual_mailbox_limit"},
		// Postfix's rule: a non-zero file limit also stops the agent when the
		// message size is 0 (no limit); the raise is then "no limit" too.
		{name: "message size 0: a non-zero limit goes to 0", virtual: "51200000", mailbox: "0", size: 0,
			want: []string{"virtual_mailbox_limit=0"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, unknown := planMailboxFileLimits(fileLimits(tc.virtual, tc.mailbox), tc.size)
			if !reflect.DeepEqual(got, tc.want) || unknown != tc.unknown {
				t.Fatalf("plan = %q unknown = %q, want %q and %q", got, unknown, tc.want, tc.unknown)
			}
			if unknown != "" && got != nil {
				t.Fatal("an unknown limit still planned assignments")
			}
		})
	}
}

// The size as a save writes it: raised, lowered or unchanged, with the limits
// as the server holds them. Size and raise are one postconf, so the save is
// whole or absent.
func TestSetMailPolicyRaisesTheFileLimitsWithTheSizeInOneWrite(t *testing.T) {
	for _, tc := range []struct {
		name             string
		current          string // message_size_limit on the server
		virtual, mailbox string
		sizeMB           int
		repair           bool
		want             [][]string
	}{
		{name: "raised above Postfix's default", current: "10240000", virtual: "51200000", mailbox: "0", sizeMB: 200,
			want: [][]string{{"message_size_limit=209715200", "virtual_mailbox_limit=209715200"}}},
		{name: "raised, both limits set by hand below it", current: "10240000", virtual: "51200000", mailbox: "51200000", sizeMB: 60,
			want: [][]string{{"message_size_limit=62914560", "virtual_mailbox_limit=62914560", "mailbox_size_limit=62914560"}}},
		{name: "raised, below the limits", current: "10240000", virtual: "51200000", mailbox: "0", sizeMB: 40,
			want: [][]string{{"message_size_limit=41943040"}}},
		{name: "raised, limits 0", current: "10240000", virtual: "0", mailbox: "0", sizeMB: 200,
			want: [][]string{{"message_size_limit=209715200"}}},
		{name: "lowered from a broken state, still above the limit", current: "209715200", virtual: "51200000", mailbox: "0", sizeMB: 60,
			want: [][]string{{"message_size_limit=62914560", "virtual_mailbox_limit=62914560"}}},
		{name: "lowered, a larger limit is never lowered", current: "209715200", virtual: "209715200", mailbox: "0", sizeMB: 25,
			want: [][]string{{"message_size_limit=26214400"}}},
		{name: "unchanged, broken, plain save: nothing written", current: "62914560", virtual: "51200000", mailbox: "0", sizeMB: 60},
		{name: "unchanged, broken, repair: the raise alone", current: "62914560", virtual: "51200000", mailbox: "51200000", sizeMB: 60, repair: true,
			want: [][]string{{"virtual_mailbox_limit=62914560", "mailbox_size_limit=62914560"}}},
		{name: "unchanged, healthy, repair: nothing written", current: "62914560", virtual: "62914560", mailbox: "0", sizeMB: 60, repair: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := installFakePostfix(t, stockPostfix())
			fake.values["message_size_limit"] = tc.current
			fake.values["virtual_mailbox_limit"], fake.values["mailbox_size_limit"] = tc.virtual, tc.mailbox
			loaded := readMailPolicyForTest(t)
			loaded.MessageSizeMB, loaded.RepairDelivery = tc.sizeMB, tc.repair
			resp := setMailPolicyForTest(t, loaded)
			if resp.Code != "" || resp.Error != "" {
				t.Fatalf("refused: %+v", resp)
			}
			if !reflect.DeepEqual(fake.writes, tc.want) || fake.reloads != 1 {
				t.Fatalf("writes = %q reloads = %d, want %q and one reload", fake.writes, fake.reloads, tc.want)
			}
			stillBroken := tc.name == "unchanged, broken, plain save: nothing written"
			if (resp.Policy.DeliveryBlocked != "") != stillBroken {
				t.Fatalf("answer = %+v, delivery blocked expected %v", resp.Policy, stillBroken)
			}
		})
	}
}

// A limit that is not a number cannot be compared with a size: the save that
// needs the comparison writes nothing and reloads nothing; a save that does
// not touch the size is unaffected.
func TestSetMailPolicyWritesNothingWhenAFileLimitIsNotANumber(t *testing.T) {
	fake := installFakePostfix(t, stockPostfix())
	fake.values["smtpd_recipient_restrictions"] = ownerExtended
	fake.values["virtual_mailbox_limit"] = "$owner_limit"
	loaded := readMailPolicyForTest(t)
	if loaded.DeliveryBlocked != "" {
		t.Fatalf("an unknown limit was reported as blocking: %+v", loaded)
	}
	sized := loaded
	sized.MessageSizeMB = 60
	if resp := setMailPolicyForTest(t, sized); resp.Code != transport.MailPolicyUnreadable || len(fake.writes) != 0 || fake.reloads != 0 {
		t.Fatalf("code = %q writes = %v reloads = %d", resp.Code, fake.writes, fake.reloads)
	}
	repair := loaded
	repair.RepairDelivery = true
	if resp := setMailPolicyForTest(t, repair); resp.Code != transport.MailPolicyUnreadable || len(fake.writes) != 0 {
		t.Fatalf("repair: code = %q writes = %v", resp.Code, fake.writes)
	}
	rate := loaded
	rate.OutboundRateLimit = 30
	if resp := setMailPolicyForTest(t, rate); resp.Code != "" || len(fake.writes) != 1 {
		t.Fatalf("a rate change was refused: %+v writes = %v", resp, fake.writes)
	}
	if fake.values["virtual_mailbox_limit"] != "$owner_limit" {
		t.Fatal("the owner's value was changed")
	}
}

// A failed write leaves size and limits as they were: one postconf.
func TestSetMailPolicyFailedWriteLeavesSizeAndLimits(t *testing.T) {
	fake := installFakePostfix(t, stockPostfix())
	loaded := readMailPolicyForTest(t)
	fake.failWrite = true
	loaded.MessageSizeMB = 200
	if resp := setMailPolicyForTest(t, loaded); resp.Code != transport.MailPolicyWriteFailed || fake.reloads != 0 {
		t.Fatalf("code = %q reloads = %d", resp.Code, fake.reloads)
	}
	if fake.values["message_size_limit"] != "10240000" || fake.values["virtual_mailbox_limit"] != "51200000" {
		t.Fatalf("values = %v", fake.values)
	}
}

// The read's code: set when a non-zero limit is below the message size,
// naming the limits; not for 0, equal, larger or a value that is not a number.
func TestGetMailPolicySaysWhenAFileLimitStopsDelivery(t *testing.T) {
	for _, tc := range []struct {
		name             string
		size             string
		virtual, mailbox string
		blockedBy        []string
	}{
		{name: "stock", size: "10240000", virtual: "51200000", mailbox: "0"},
		{name: "60 MB over the default", size: "62914560", virtual: "51200000", mailbox: "0", blockedBy: []string{"virtual_mailbox_limit"}},
		{name: "both by hand", size: "62914560", virtual: "51200000", mailbox: "1000", blockedBy: []string{"virtual_mailbox_limit", "mailbox_size_limit"}},
		{name: "equal", size: "62914560", virtual: "62914560", mailbox: "0"},
		{name: "larger", size: "62914560", virtual: "209715200", mailbox: "209715200"},
		{name: "both 0", size: "209715200", virtual: "0", mailbox: "0"},
		{name: "not a number", size: "209715200", virtual: "$x", mailbox: "0"},
		{name: "message size 0 with a limit", size: "0", virtual: "51200000", mailbox: "0", blockedBy: []string{"virtual_mailbox_limit"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := installFakePostfix(t, stockPostfix())
			fake.values["message_size_limit"] = tc.size
			fake.values["virtual_mailbox_limit"], fake.values["mailbox_size_limit"] = tc.virtual, tc.mailbox
			policy := readMailPolicyForTest(t)
			want := ""
			if tc.blockedBy != nil {
				want = transport.MailPolicyBlockedFileLimit
			}
			if policy.DeliveryBlocked != want || !reflect.DeepEqual(policy.BlockedBy, tc.blockedBy) {
				t.Fatalf("blocked = %q by %q, want %q by %q", policy.DeliveryBlocked, policy.BlockedBy, want, tc.blockedBy)
			}
		})
	}
}

// The two limits are read with the policy, so a failed read of one is an
// unreadable policy; they are not part of its version (a save computes their
// raise from its own pre-image), so an owner's change of one leaves it.
func TestMailPolicyFileLimitsAreReadButNotVersioned(t *testing.T) {
	for _, name := range mailboxFileLimitParameters {
		t.Run(name, func(t *testing.T) {
			fake := installFakePostfix(t, stockPostfix())
			first := readMailPolicyForTest(t)
			fake.values[name] = "104857600"
			if again := readMailPolicyForTest(t); again.Version != first.Version {
				t.Fatalf("a change of %s changed the version", name)
			}
			fake.failRead[name] = true
			var resp MailPolicyResponse
			_ = (&Agent{}).GetMailPolicy(&transport.Empty{}, &resp)
			if resp.Code != transport.MailPolicyUnreadable || !reflect.DeepEqual(resp.Policy, MailPolicy{}) {
				t.Fatalf("a failed read of %s answered %+v", name, resp)
			}
		})
	}
}
