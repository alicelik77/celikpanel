package main

import "testing"

// The milter chain decides whether outgoing mail is signed and incoming mail is
// filtered. Two live failures are pinned here so neither can come back:
//
//  1. DKIM used to write `smtpd_milters = <opendkim>` outright. A spam filter
//     wired afterwards replaced it, or was replaced by it — last writer wins,
//     no error, mail quietly unsigned or unfiltered.
//  2. Rspamd was installed and "Running" on Boston while `smtpd_milters` was
//     EMPTY (24 Jul): the daemon was up and not one message went through it.
//
// Milter zinciri, çıkan postanın imzalanıp gelen postanın süzülüp
// süzülmeyeceğine karar verir. İkisi de geri dönmesin diye iki canlı arıza
// buraya sabitlenmiştir:
//
//  1. DKIM doğrudan `smtpd_milters = <opendkim>` yazıyordu. Sonradan bağlanan
//     bir spam filtresi onu siliyor ya da onun tarafından siliniyordu — son
//     yazan kazanır, hata yok, posta sessizce imzasız ya da süzgeçsiz.
//  2. Boston'da Rspamd kurulu ve "Çalışıyor"ken `smtpd_milters` BOŞtu
//     (24 Tem): daemon ayaktaydı ve içinden tek bir ileti geçmiyordu.
func TestComposeMilterChain(t *testing.T) {
	cases := []struct {
		name         string
		dkim         bool
		spam         string
		wantIncoming string
		wantOutgoing string
	}{
		{
			// The regression: both present must COMPOSE, DKIM last (a spam
			// filter may still change the message, 23 Dec 2026).
			// Asıl gerileme: ikisi de varsa BİRLEŞMELİ, DKIM en son.
			name:         "dkim ve spam birlikte",
			dkim:         true,
			spam:         rspamdMilter,
			wantIncoming: rspamdMilter + ", " + opendkimMilter,
			wantOutgoing: rspamdMilter + ", " + opendkimMilter,
		},
		{
			// A spam filter alone must still reach incoming mail — installed
			// and unwired was the exact bug.
			// Tek başına spam filtresi de gelen postaya ulaşmalı — kurulu ama
			// bağlanmamış olması tam da o hataydı.
			name:         "yalniz spam filtresi",
			spam:         rspamdMilter,
			wantIncoming: rspamdMilter,
			wantOutgoing: rspamdMilter,
		},
		{
			// spamass-milter judges arriving mail only.
			// spamass-milter yalnız gelen postayı yargılar.
			name:         "dkim ve spamass",
			dkim:         true,
			spam:         "unix:/spamass/spamass.sock",
			wantIncoming: "unix:/spamass/spamass.sock, " + opendkimMilter,
			wantOutgoing: opendkimMilter,
		},
		{
			name:         "yalniz dkim",
			dkim:         true,
			wantIncoming: opendkimMilter,
			wantOutgoing: opendkimMilter,
		},
		{
			// Nothing installed: both lists empty, never a stale endpoint.
			// Hiçbiri kurulu değil: iki liste de boş, asla bayat bir uç değil.
			name: "hicbiri yok",
		},
		{
			// spamassMilterEndpoint returns "" when it cannot determine the
			// socket. A missing line is honest; a guessed one is a mail server
			// talking to nothing.
			// Soketi saptayamayınca spamassMilterEndpoint "" döner. Eksik satır
			// dürüsttür; tahmin edilmişi, hiçliğe konuşan bir posta sunucusudur.
			name:         "spam ucu bilinmiyor",
			dkim:         true,
			spam:         "",
			wantIncoming: opendkimMilter,
			wantOutgoing: opendkimMilter,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in, out := composeMilterChain(c.dkim, c.spam)
			if in != c.wantIncoming {
				t.Errorf("smtpd_milters = %q, want %q", in, c.wantIncoming)
			}
			if out != c.wantOutgoing {
				t.Errorf("non_smtpd_milters = %q, want %q", out, c.wantOutgoing)
			}
		})
	}
}

// Mail made on this server without SMTP (a site's PHP mail(), cron) is
// scanned by Rspamd like mail sent through 587/465, then DKIM signed (final
// alpha.113 acceptance run 3: PHP mail() passed OpenDKIM only). Bounces do
// not pass non_smtpd_milters (Postfix's internal_mail_filter_classes, which
// CelikPanel never sets), and milter_default_action=accept keeps a dead
// Rspamd from holding mail.
// Sunucuda SMTP'siz üretilen posta (PHP mail(), cron), 587/465 postası gibi
// Rspamd'den geçer, sonra imzalanır.
func TestLocallyMadeMailIsScannedByRspamdThenSigned(t *testing.T) {
	_, outgoing := composeMilterChain(true, rspamdMilter)
	if outgoing != rspamdMilter+", "+opendkimMilter {
		t.Errorf("non_smtpd_milters = %q, want Rspamd then DKIM", outgoing)
	}
	// The list stays CelikPanel's own, so the Panel-start repair keeps
	// composing it (and an owner's list is still kept and named).
	if !milterListPanelComposed(outgoing, rspamdMilter) {
		t.Errorf("the new non_smtpd_milters list is not recognised as CelikPanel's")
	}
	if milterListPanelComposed(outgoing+", inet:127.0.0.1:9999", rspamdMilter) {
		t.Errorf("an owner-extended list was taken as CelikPanel's")
	}
}

// A server set up before 23 Dec 2026 has OpenDKIM before the spam filter; its
// lists are CelikPanel's, so the next start puts them in the new order. A list
// with an entry of the owner's stays as it is.
func TestEarlierFilterOrderIsRewritten(t *testing.T) {
	memoryPort25Record(t)
	postfix := newSigningPostfix()
	postfix.main["smtpd_milters"] = opendkimMilter + ", " + packagedSpamassMilter
	postfix.main["non_smtpd_milters"] = opendkimMilter
	if _, _, _, err := composeAndWriteMilterChainWith(postfix.run, true, packagedSpamassMilter, mailVirusSMTPMilter, mailVirusLocalMilter); err != nil {
		t.Fatal(err)
	}
	if got := postfix.main["smtpd_milters"]; got != mailVirusSMTPMilter+", "+packagedSpamassMilter+", "+opendkimMilter {
		t.Errorf("smtpd_milters = %q", got)
	}
	if got := postfix.main["non_smtpd_milters"]; got != mailVirusLocalMilter+", "+opendkimMilter {
		t.Errorf("non_smtpd_milters = %q", got)
	}
	if got := postfix.params["smtp/inet/smtpd_milters"]; got != mailVirusSMTPMilter+","+packagedSpamassMilter {
		t.Errorf("port 25 = %q", got)
	}
	owner := opendkimMilter + ", " + packagedSpamassMilter + ", inet:127.0.0.1:10025"
	postfix.main["smtpd_milters"] = owner
	if _, _, _, err := composeAndWriteMilterChainWith(postfix.run, true, packagedSpamassMilter, mailVirusSMTPMilter, mailVirusLocalMilter); err != nil || postfix.main["smtpd_milters"] != owner {
		t.Errorf("the owner's list became %q (%v)", postfix.main["smtpd_milters"], err)
	}
}
