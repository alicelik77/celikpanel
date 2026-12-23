package main

import (
	"strings"
	"testing"
)

func TestMailBackReadsWhoSentWhatWithoutTrustingIt(t *testing.T) {
	header := []byte("Received: from x\r\n\tby y\r\nSubject: =?iso-8859-9?Q?G=FCncelleme?=\r\n =?utf-8?B?IMSwxZ9sZW0=?=\r\nFROM : =?UTF-8?Q?Ay=C5=9Fe?= <ayse@example.test>\r\nsubject: second\r\nMessage-Id: <a@b>\r\n")
	for field, want := range map[string]string{"subject": "Güncelleme İşlem", "from": "Ayşe <ayse@example.test>", "message-id": "<a@b>", "date": ""} {
		if got := mailBackText(mailBackField(header, field)); got != want {
			t.Errorf("%s = %q, want %q", field, got, want)
		}
	}
	// Control and direction characters go, a broken encoding stays readable,
	// a long line is cut.
	if got := mailBackText("a\x00b\x1b[31m \u202egpj.exe\u2066 \xff"); got != "ab[31m gpj.exe \ufffd" {
		t.Errorf("cleaned = %q", got)
	}
	if got := mailBackText("=?no-such-charset?Q?x?="); got != "=?no-such-charset?Q?x?=" {
		t.Errorf("unknown charset = %q", got)
	}
	if got := []rune(mailBackText(strings.Repeat("ş", 5000))); len(got) != mailBackTextRunes+1 {
		t.Errorf("length = %d", len(got))
	}
}

func TestMailBackHeaderStopsAtTheEmptyLineAndAtItsLimit(t *testing.T) {
	for text, want := range map[string]string{
		"A: 1\nB: 2\n\nMessage-ID: <in-the-text>\n": "A: 1\nB: 2\n",
		"A: 1\r\n\r\nbody":                          "A: 1\r\n",
		"\nMessage-ID: <in-the-text>\n\n":           "",
		"A: 1":                                      "A: 1",
	} {
		got, err := readMailBackHeader(strings.NewReader(text))
		if err != nil || string(got) != want {
			t.Errorf("%q: %q %v, want %q", text, got, err, want)
		}
	}
	got, err := readMailBackHeader(strings.NewReader(strings.Repeat("X: y\n", 1<<20)))
	if err != nil || len(got) < mailBackHeaderLimit || len(got) > 2*mailBackHeaderLimit {
		t.Errorf("an endless header: %d bytes, %v", len(got), err)
	}
}

func TestFolderTitlesAreReadable(t *testing.T) {
	for folder, want := range map[string]string{"": "", ".Sent": "Sent", ".Ar&AV8-iv.2025": "Arşiv/2025", ".A&-B": "A&B", ".broken&AV8": "broken&AV8", ".&!!-": "&!!-",
		".a&IC4-gpj.exe&AAoAGw-": "agpj/exe", ".&IC4-": ".&IC4-", ".=?utf-8?Q?x?=": "=?utf-8?Q?x?="} {
		if got := (dovecot24Returner{}).folderTitle(folder); got != want {
			t.Errorf("%q = %q, want %q", folder, got, want)
		}
	}
}
