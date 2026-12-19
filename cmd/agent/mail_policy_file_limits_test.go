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
// Fix round 1: the limits are compared as Postfix expands them (postconf
// -xh); measured on Debian 13 and Ubuntu 26.04 for each value below.

const mib = mailPolicyMebibyte

// postfixWith is the stock Postfix with the given values written in main.cf.
func postfixWith(values map[string]string) map[string]string {
	stock := stockPostfix()
	for name, value := range values {
		stock[name] = value
	}
	return stock
}

func fileLimitsOf(t *testing.T, values map[string]string) []mailboxFileLimit {
	t.Helper()
	installFakePostfix(t, postfixWith(values))
	native, err := readMailPolicyNative()
	if err != nil {
		t.Fatal(err)
	}
	return native.fileLimits
}

func TestPlanMailboxFileLimitsRaisesOnlyALimitThatWouldStopDelivery(t *testing.T) {
	size := 60 * mib
	for _, tc := range []struct {
		name   string
		values map[string]string
		size   int
		want   []string
		from   []string // Raised.From, in order
	}{
		{name: "both 0: no limit, nothing to raise", values: map[string]string{"virtual_mailbox_limit": "0"}, size: size},
		{name: "smaller: Postfix's default under 60 MB", size: size,
			want: []string{"virtual_mailbox_limit=62914560"}, from: []string{"51200000"}},
		{name: "both smaller", values: map[string]string{"mailbox_size_limit": "51200000"}, size: size,
			want: []string{"virtual_mailbox_limit=62914560", "mailbox_size_limit=62914560"}, from: []string{"51200000", "51200000"}},
		{name: "equal: delivery runs", values: map[string]string{"virtual_mailbox_limit": strconv.Itoa(size)}, size: size},
		{name: "larger: the owner's value stays", values: map[string]string{"virtual_mailbox_limit": "1073741824", "mailbox_size_limit": "209715200"}, size: size},
		{name: "never lowered: a smaller size leaves a larger limit", values: map[string]string{"virtual_mailbox_limit": "104857600"}, size: 25 * mib},
		// Measured: Postfix delivers with a negative limit (no limit).
		{name: "negative: Postfix delivers", values: map[string]string{"virtual_mailbox_limit": "-1"}, size: size},
		// Postfix's rule: a non-zero file limit also stops the agent when the
		// message size is 0 (no limit); the raise is then "no limit" too.
		{name: "message size 0: a non-zero limit goes to 0", size: 0,
			want: []string{"virtual_mailbox_limit=0"}, from: []string{"51200000"}},
		// Review trigger A: the other limit follows virtual_mailbox_limit's raise by itself.
		{name: "A: mailbox_size_limit = $virtual_mailbox_limit", values: map[string]string{"mailbox_size_limit": "$virtual_mailbox_limit"}, size: size,
			want: []string{"virtual_mailbox_limit=62914560"}, from: []string{"51200000"}},
		{name: "A, the reference written first", values: map[string]string{"virtual_mailbox_limit": "${mailbox_size_limit}", "mailbox_size_limit": "51200000"}, size: size,
			want: []string{"mailbox_size_limit=62914560"}, from: []string{"51200000"}},
		// Review trigger B: it follows the size by itself.
		{name: "B: virtual_mailbox_limit = $message_size_limit", values: map[string]string{"virtual_mailbox_limit": "$message_size_limit"}, size: size},
		{name: "B, braces, size 0", values: map[string]string{"virtual_mailbox_limit": "${message_size_limit}"}, size: 0},
		// Another expression keeps what it expands to; written over, and said.
		{name: "an expression of the owner's that is too small", values: map[string]string{"my_limit": "40000000", "virtual_mailbox_limit": "$my_limit"}, size: size,
			want: []string{"virtual_mailbox_limit=62914560"}, from: []string{"$my_limit"}},
		{name: "an expression of the owner's that is large enough", values: map[string]string{"my_limit": "104857600", "virtual_mailbox_limit": "$my_limit"}, size: size},
		// Values Postfix refuses: left; they do not stop the other limit's raise.
		{name: "a unit suffix is left, the other is raised", values: map[string]string{"virtual_mailbox_limit": "50M", "mailbox_size_limit": "51200000"}, size: size,
			want: []string{"mailbox_size_limit=62914560"}, from: []string{"51200000"}},
		{name: "garbage is left", values: map[string]string{"virtual_mailbox_limit": "abc"}, size: size},
		{name: "an undefined reference is left", values: map[string]string{"virtual_mailbox_limit": "$no_such_parameter"}, size: size},
		{name: "a reference to a refused value is left", values: map[string]string{"virtual_mailbox_limit": "60k", "mailbox_size_limit": "$virtual_mailbox_limit"}, size: size},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, raised := planMailboxFileLimits(fileLimitsOf(t, tc.values), tc.size)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("plan = %q, want %q", got, tc.want)
			}
			var from []string
			for i, r := range raised {
				from = append(from, r.From)
				if r.To != tc.size || got[i] != r.Name+"="+strconv.Itoa(r.To) {
					t.Fatalf("raise %+v does not match %q", r, got[i])
				}
			}
			if !reflect.DeepEqual(from, tc.from) {
				t.Fatalf("raised from %q, want %q", from, tc.from)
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
		raised           []transport.MailPolicyRaise
	}{
		{name: "raised above Postfix's default", current: "10240000", virtual: "51200000", mailbox: "0", sizeMB: 200,
			want:   [][]string{{"message_size_limit=209715200", "virtual_mailbox_limit=209715200"}},
			raised: []transport.MailPolicyRaise{{Name: "virtual_mailbox_limit", From: "51200000", FromBytes: 51200000, To: 209715200}}},
		{name: "raised, both limits set by hand below it", current: "10240000", virtual: "51200000", mailbox: "51200000", sizeMB: 60,
			want: [][]string{{"message_size_limit=62914560", "virtual_mailbox_limit=62914560", "mailbox_size_limit=62914560"}},
			raised: []transport.MailPolicyRaise{{Name: "virtual_mailbox_limit", From: "51200000", FromBytes: 51200000, To: 62914560},
				{Name: "mailbox_size_limit", From: "51200000", FromBytes: 51200000, To: 62914560}}},
		{name: "raised, below the limits", current: "10240000", virtual: "51200000", mailbox: "0", sizeMB: 40,
			want: [][]string{{"message_size_limit=41943040"}}},
		{name: "raised, limits 0", current: "10240000", virtual: "0", mailbox: "0", sizeMB: 200,
			want: [][]string{{"message_size_limit=209715200"}}},
		{name: "lowered from a broken state, still above the limit", current: "209715200", virtual: "51200000", mailbox: "0", sizeMB: 60,
			want:   [][]string{{"message_size_limit=62914560", "virtual_mailbox_limit=62914560"}},
			raised: []transport.MailPolicyRaise{{Name: "virtual_mailbox_limit", From: "51200000", FromBytes: 51200000, To: 62914560}}},
		{name: "lowered, a larger limit is never lowered", current: "209715200", virtual: "209715200", mailbox: "0", sizeMB: 25,
			want: [][]string{{"message_size_limit=26214400"}}},
		{name: "unchanged, broken, plain save: nothing written", current: "62914560", virtual: "51200000", mailbox: "0", sizeMB: 60},
		{name: "unchanged, broken, repair: the raise alone", current: "62914560", virtual: "51200000", mailbox: "51200000", sizeMB: 60, repair: true,
			want: [][]string{{"virtual_mailbox_limit=62914560", "mailbox_size_limit=62914560"}},
			raised: []transport.MailPolicyRaise{{Name: "virtual_mailbox_limit", From: "51200000", FromBytes: 51200000, To: 62914560},
				{Name: "mailbox_size_limit", From: "51200000", FromBytes: 51200000, To: 62914560}}},
		{name: "unchanged, healthy, repair: nothing written", current: "62914560", virtual: "62914560", mailbox: "0", sizeMB: 60, repair: true},
		// Review trigger A: the repair raises virtual_mailbox_limit and the
		// other follows it; nothing is refused.
		{name: "A: repair with mailbox_size_limit = $virtual_mailbox_limit", current: "62914560", virtual: "51200000", mailbox: "$virtual_mailbox_limit", sizeMB: 60, repair: true,
			want:   [][]string{{"virtual_mailbox_limit=62914560"}},
			raised: []transport.MailPolicyRaise{{Name: "virtual_mailbox_limit", From: "51200000", FromBytes: 51200000, To: 62914560}}},
		// Review trigger B: a size change saves as before this PR and writes
		// nothing over the owner's expression.
		{name: "B: size change with virtual_mailbox_limit = $message_size_limit", current: "62914560", virtual: "$message_size_limit", mailbox: "0", sizeMB: 30,
			want: [][]string{{"message_size_limit=31457280"}}},
		{name: "B: raised to 200 MB", current: "10240000", virtual: "$message_size_limit", mailbox: "0", sizeMB: 200,
			want: [][]string{{"message_size_limit=209715200"}}},
		// A value Postfix refuses never refuses the save; the other limit is still raised.
		{name: "a unit suffix and a raise", current: "10240000", virtual: "50M", mailbox: "51200000", sizeMB: 60,
			want:   [][]string{{"message_size_limit=62914560", "mailbox_size_limit=62914560"}},
			raised: []transport.MailPolicyRaise{{Name: "mailbox_size_limit", From: "51200000", FromBytes: 51200000, To: 62914560}}},
		{name: "garbage and a size change", current: "10240000", virtual: "abc", mailbox: "0", sizeMB: 30,
			want: [][]string{{"message_size_limit=31457280"}}},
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
			if !reflect.DeepEqual(resp.Raised, tc.raised) {
				t.Fatalf("raised = %+v, want %+v", resp.Raised, tc.raised)
			}
			want := ""
			switch tc.virtual {
			case "50M", "abc":
				want = transport.MailPolicyBlockedFileLimitInvalid
			}
			if tc.name == "unchanged, broken, plain save: nothing written" {
				want = transport.MailPolicyBlockedFileLimit
			}
			if resp.Policy.DeliveryBlocked != want {
				t.Fatalf("answer = %+v, delivery blocked %q expected", resp.Policy, want)
			}
		})
	}
}

// An ordinary save that touches neither the size nor the repair saves as
// before with every value of the two limits, and writes only its own change.
func TestSetMailPolicyThatTouchesNeitherSizeNorRepairIgnoresTheFileLimits(t *testing.T) {
	for _, value := range []string{"51200000", "0", "-1", "$virtual_mailbox_limit", "$message_size_limit", "$my_limit", "50M", "60k", "abc", "", "$no_such_parameter"} {
		t.Run("["+value+"]", func(t *testing.T) {
			fake := installFakePostfix(t, postfixWith(map[string]string{
				"message_size_limit": "62914560", "my_limit": "40000000",
				"virtual_mailbox_limit": value, "mailbox_size_limit": value,
			}))
			if value == "$virtual_mailbox_limit" {
				fake.values["virtual_mailbox_limit"] = "51200000"
			}
			loaded := readMailPolicyForTest(t)
			loaded.OutboundRateLimit = 30
			resp := setMailPolicyForTest(t, loaded)
			if resp.Code != "" || resp.Error != "" || len(resp.Raised) != 0 {
				t.Fatalf("answer = %+v", resp)
			}
			if !reflect.DeepEqual(fake.writes, [][]string{{"smtpd_client_message_rate_limit=30"}}) || fake.reloads != 1 {
				t.Fatalf("writes = %q reloads = %d", fake.writes, fake.reloads)
			}
		})
	}
}

// A failed write leaves size and limits as they were: one postconf.
func TestSetMailPolicyFailedWriteLeavesSizeAndLimits(t *testing.T) {
	fake := installFakePostfix(t, stockPostfix())
	loaded := readMailPolicyForTest(t)
	fake.failWrite = true
	loaded.MessageSizeMB = 200
	if resp := setMailPolicyForTest(t, loaded); resp.Code != transport.MailPolicyWriteFailed || fake.reloads != 0 || resp.Raised != nil {
		t.Fatalf("code = %q reloads = %d raised = %+v", resp.Code, fake.reloads, resp.Raised)
	}
	if fake.values["message_size_limit"] != "10240000" || fake.values["virtual_mailbox_limit"] != "51200000" {
		t.Fatalf("values = %v", fake.values)
	}
}

// The read's code: set when a non-zero limit is below the message size as
// Postfix expands it, naming the limits; another code for a value Postfix
// refuses as a number; nothing for 0, equal, larger or negative.
func TestGetMailPolicySaysWhenAFileLimitStopsDelivery(t *testing.T) {
	refused := transport.MailPolicyBlockedFileLimitInvalid
	for _, tc := range []struct {
		name             string
		size             string
		virtual, mailbox string
		code             string
		blockedBy        []string
	}{
		{name: "stock", size: "10240000", virtual: "51200000", mailbox: "0"},
		{name: "60 MB over the default", size: "62914560", virtual: "51200000", mailbox: "0", code: transport.MailPolicyBlockedFileLimit, blockedBy: []string{"virtual_mailbox_limit"}},
		{name: "both by hand", size: "62914560", virtual: "51200000", mailbox: "1000", code: transport.MailPolicyBlockedFileLimit, blockedBy: []string{"virtual_mailbox_limit", "mailbox_size_limit"}},
		{name: "equal", size: "62914560", virtual: "62914560", mailbox: "0"},
		{name: "larger", size: "62914560", virtual: "209715200", mailbox: "209715200"},
		{name: "both 0", size: "209715200", virtual: "0", mailbox: "0"},
		{name: "negative", size: "209715200", virtual: "-1", mailbox: "0"},
		{name: "message size 0 with a limit", size: "0", virtual: "51200000", mailbox: "0", code: transport.MailPolicyBlockedFileLimit, blockedBy: []string{"virtual_mailbox_limit"}},
		{name: "A: a reference that expands too small", size: "62914560", virtual: "51200000", mailbox: "$virtual_mailbox_limit", code: transport.MailPolicyBlockedFileLimit, blockedBy: []string{"virtual_mailbox_limit", "mailbox_size_limit"}},
		{name: "B: $message_size_limit", size: "62914560", virtual: "$message_size_limit", mailbox: "0"},
		{name: "a unit suffix", size: "10240000", virtual: "50M", mailbox: "0", code: refused, blockedBy: []string{"virtual_mailbox_limit"}},
		{name: "garbage", size: "10240000", virtual: "0", mailbox: "abc", code: refused, blockedBy: []string{"mailbox_size_limit"}},
		{name: "empty", size: "10240000", virtual: "", mailbox: "0", code: refused, blockedBy: []string{"virtual_mailbox_limit"}},
		{name: "undefined reference", size: "10240000", virtual: "$no_such_parameter", mailbox: "0", code: refused, blockedBy: []string{"virtual_mailbox_limit"}},
		// The one the repair raises is named first; the other after it.
		{name: "one below, one refused", size: "62914560", virtual: "51200000", mailbox: "60k", code: transport.MailPolicyBlockedFileLimit, blockedBy: []string{"virtual_mailbox_limit"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := installFakePostfix(t, stockPostfix())
			fake.values["message_size_limit"] = tc.size
			fake.values["virtual_mailbox_limit"], fake.values["mailbox_size_limit"] = tc.virtual, tc.mailbox
			policy := readMailPolicyForTest(t)
			if policy.DeliveryBlocked != tc.code || !reflect.DeepEqual(policy.BlockedBy, tc.blockedBy) {
				t.Fatalf("blocked = %q by %q, want %q by %q", policy.DeliveryBlocked, policy.BlockedBy, tc.code, tc.blockedBy)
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

func TestMailPolicyReferenceIsOnlyOneName(t *testing.T) {
	for written, want := range map[string]string{
		"$message_size_limit": "message_size_limit", "${virtual_mailbox_limit}": "virtual_mailbox_limit",
		"$(mailbox_size_limit)": "mailbox_size_limit", "51200000": "", "$a$b": "", "${a:1}": "", "${a": "", "$": "", "$A": "",
	} {
		got, ok := mailPolicyReference(written)
		if got != want || ok != (want != "") {
			t.Fatalf("%q: %q %v, want %q", written, got, ok, want)
		}
	}
}
