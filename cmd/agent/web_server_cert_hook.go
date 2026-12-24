package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/alicelik/celikpanel/internal/services"
)

// The web server's part of a website certificate's renewal (D-040, D-056;
// slice A1b, review 3B RB4). certbot runs one deploy hook after every
// renewal; which text that hook has is decided here, in the web server's one
// place, from the web server installed on this server (installedWebServer):
//
//   - nginx: nativeSiteDeployHook, byte for byte the text every Nginx server
//     has had since D-040 (its SHA-256 is pinned in the tests);
//   - Apache: nativeSiteDeployHookApache below.
//
// Both are plain POSIX sh with no CelikPanel program, so renewal keeps
// working with the Panel and the Agent removed (D-022). Their mail and
// Dovecot parts are the same lines (a test keeps them in step); each writes
// the same record file, the Apache one with the lines web_server=apache and
// web=<outcome> in place of nginx=<outcome>.
//
// Transition (a changed published text): the hook is written only when the
// file is absent, or when it is CelikPanel's own text for the other web
// server (state "outdated", read as a missing hook: renewals would not reload
// this web server). The Agent rewrites it at the next certificate issuance on
// this server, under certbot's lock; a status read never writes it. A file
// that is neither of CelikPanel's texts is the owner's ("changed") and is
// left as it is.
//
// Web sunucusunun sertifika yenileme parçası: kanca metni kurulu web
// sunucusuna göre burada seçilir; Nginx'inki bayt bayt aynıdır.

// nativeSiteHookVersionLineApache is the Apache hook's first line.
const nativeSiteHookVersionLineApache = "# celikpanel-site-deploy-hook apache v1"

// nativeSiteDeployHookApache is the deploy hook on an Apache server. For a
// celikpanel-site-* lineage it checks, before any reload, that the renewed
// certificate and key belong together and that both files and every
// certificate of the full chain are within the Agent's allow list (fix round
// 2, internal/services/site_key_pair.go: CERTIFICATE blocks, one key block
// of three kinds, no header lines; RSA of at least 2048 bits, ECDSA on P-256,
// P-384 or P-521, Ed25519; signed with SHA-256, SHA-384 or SHA-512 with RSA,
// RSA-PSS or ECDSA, or Ed25519; where the hook and the Agent still differ is
// listed in the pull request under A-R3), then `apache2ctl -t`, then a reload,
// and shows the reload taken: Apache's pid file written again (every new
// generation writes it after its whole configuration loaded) with the unit
// still active, within 15 seconds. The outcome goes to the record file:
// reloaded, not_running, not_installed, check_unavailable (no openssl),
// key_pair_refused (nothing reloaded), config_test_failed (nothing
// reloaded), reload_failed, stopped (fix round 1, review A S1: after the
// reload and the wait Apache's unit is not active: it is down),
// not_shown_running (active, but the reload was not shown taken: unknown).
const nativeSiteDeployHookApache = nativeSiteHookVersionLineApache + `
# Managed by CelikPanel. certbot runs this after it renewed a certificate
# (certbot.timer or cron). For website certificates named celikpanel-site-*
# it checks that the renewed certificate and key belong together and that
# Apache's TLS library accepts them, checks Apache's configuration, reloads
# Apache and waits until Apache shows the reload taken, and, when the
# certificate also secures mail, rebuilds Postfix's SNI map and reloads
# Postfix and Dovecot, so the renewed certificate is served everywhere. It
# writes no configuration, needs no CelikPanel program and keeps working if
# CelikPanel is removed. If you change or remove this file, CelikPanel
# leaves it as it is and says so on the certificate's page.
# CelikPanel tarafından yönetilir: yenilenen web sitesi sertifikasını önce
# denetler, sonra Apache, Postfix ve Dovecot'a yükler. Yapılandırma yazmaz;
# Panel gerekmez.
set -u
lineage=${RENEWED_LINEAGE:-}
case "$lineage" in
  */live/celikpanel-site-*) ;;
  *) exit 0 ;;
esac
name=${lineage##*/}
case "$name" in
  ""|*[!a-z0-9-]*) exit 0 ;;
esac
live="/etc/letsencrypt/live/$name/"
reload_unit() {
  if systemctl is-active --quiet "$1" >/dev/null 2>&1; then
    if systemctl reload "$1" >/dev/null 2>&1; then echo reloaded; else echo reload_failed; fi
  else
    echo not_running
  fi
}
pair_check() {
  command -v openssl >/dev/null 2>&1 || { echo check_unavailable; return; }
  # Only the forms CelikPanel's own check accepts: CERTIFICATE blocks; one
  # PRIVATE KEY, RSA PRIVATE KEY or EC PRIVATE KEY block, after an optional
  # EC PARAMETERS block; no header lines.
  if grep -q -v -x -E -e '-----(BEGIN|END) CERTIFICATE-----' -e '[A-Za-z0-9+/=]{1,64}' -e '' "${live}fullchain.pem" 2>/dev/null ||
    grep -q -v -x -E -e '-----(BEGIN|END) ((RSA |EC )?PRIVATE KEY|EC PARAMETERS)-----' -e '[A-Za-z0-9+/=]{1,64}' -e '' "${live}privkey.pem" 2>/dev/null ||
    [ "$(grep -c -x -E -e '-----BEGIN ((RSA |EC )?PRIVATE KEY)-----' "${live}privkey.pem" 2>/dev/null)" != 1 ]; then
    echo key_pair_refused; return
  fi
  cert=$(openssl x509 -in "${live}fullchain.pem" -noout -pubkey 2>/dev/null) || { echo key_pair_refused; return; }
  key=$(openssl pkey -in "${live}privkey.pem" -pubout 2>/dev/null) || { echo key_pair_refused; return; }
  if [ -z "$cert" ] || [ "$cert" != "$key" ]; then echo key_pair_refused; return; fi
  text=$(openssl crl2pkcs7 -nocrl -certfile "${live}fullchain.pem" 2>/dev/null | openssl pkcs7 -print_certs -text -noout 2>/dev/null) || { echo key_pair_refused; return; }
  weak=$(printf '%s\n' "$text" | awk '
    /Public Key Algorithm:/ { if (ec && !curve) w = 1; alg = $NF; ec = alg == "id-ecPublicKey"; curve = 0
      if (alg != "rsaEncryption" && !ec && alg != "ED25519") w = 1 }
    /Public-Key: \(/ { n = $0; sub(/.*\(/, "", n); sub(/ bit.*/, "", n); if (alg == "rsaEncryption" && n + 0 < 2048) w = 1 }
    /NIST CURVE:/ { if ($NF ~ /^P-(256|384|521)$/) curve = 1 }
    /Signature Algorithm:/ { pss = $NF == "rsassaPss"
      if (!pss && $NF !~ /^(sha(256|384|512)WithRSAEncryption|ecdsa-with-SHA(256|384|512)|ED25519)$/) w = 1 }
    /(Hash|Mask) Algorithm:/ { if (pss && $NF !~ /^sha(256|384|512)$/) w = 1 }
    END { if (ec && !curve) w = 1; if (w) print "weak" }')
  if [ -n "$weak" ]; then echo key_pair_refused; return; fi
  echo ok
}
pidfile=/run/apache2/apache2.pid
result=not_installed
if command -v apache2ctl >/dev/null 2>&1; then
  pair=$(pair_check)
  if [ "$pair" != ok ]; then
    result=$pair
  elif ! apache2ctl -t >/dev/null 2>&1; then
    result=config_test_failed
  elif ! systemctl is-active --quiet apache2 >/dev/null 2>&1; then
    result=not_running
  else
    before=$(stat -c '%i %y' "$pidfile" 2>/dev/null)
    if systemctl reload apache2 >/dev/null 2>&1; then
      result=not_shown_running
      i=0
      while [ "$i" -lt 15 ]; do
        now=$(stat -c '%i %y' "$pidfile" 2>/dev/null)
        if [ -n "$now" ] && [ "$now" != "$before" ] && systemctl is-active --quiet apache2 >/dev/null 2>&1; then
          result=reloaded
          break
        fi
        sleep 1
        i=$((i + 1))
      done
      if [ "$result" = not_shown_running ] && ! systemctl is-active --quiet apache2 >/dev/null 2>&1; then
        result=stopped
      fi
    else
      result=reload_failed
    fi
  fi
fi
mail=not_used
sni=/etc/postfix/celikpanel_sni
if [ -f "$sni" ] && grep -qF " $live" "$sni" 2>/dev/null; then
  maps=$(postconf -h tls_server_sni_maps 2>/dev/null) || maps=
  case "$maps" in
    "hash:$sni"|"lmdb:$sni"|"btree:$sni")
      if postmap -F "$maps" >/dev/null 2>&1; then
        mail=$(reload_unit postfix)
      else
        mail=postmap_failed
      fi
      ;;
    *) mail=map_not_used ;;
  esac
fi
dovecot=not_used
conf=/etc/dovecot/conf.d/98-celikpanel-tls.conf
if [ -f "$conf" ] && grep -qF "$live" "$conf" 2>/dev/null; then
  dovecot=$(reload_unit dovecot)
fi
dir=/var/lib/celikpanel-site-certificates
umask 022
if mkdir -p "$dir" 2>/dev/null; then
  tmp="$dir/.$name.$$"
  if printf 'format=celikpanel-site-deploy-v1\nlineage=%s\ncompleted_at=%s\nweb_server=apache\nweb=%s\nmail=%s\ndovecot=%s\n' \
      "$name" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$result" "$mail" "$dovecot" >"$tmp" 2>/dev/null; then
    mv -f "$tmp" "$dir/$name" 2>/dev/null || rm -f "$tmp"
  fi
fi
failed=0
case "$result" in reloaded|not_running|not_installed) ;; *) failed=1 ;; esac
case "$mail" in postmap_failed|reload_failed) failed=1 ;; esac
case "$dovecot" in reload_failed) failed=1 ;; esac
if [ "$failed" = 1 ]; then
  echo "celikpanel-site-certificates: $name was renewed but not every service loaded it (apache=$result mail=$mail dovecot=$dovecot)" >&2
  exit 1
fi
exit 0
`

// nativeSiteDeployHookFor is the deploy hook text for the web server id
// (installedWebServer): Apache's for "apache", otherwise nginx's (the text
// every server had before A1b, also where no web server is installed).
func nativeSiteDeployHookFor(id string) string {
	if id == webServerApache {
		return nativeSiteDeployHookApache
	}
	return nativeSiteDeployHook
}

// nativeSiteDeployHookTexts are CelikPanel's own hook texts, each with its
// web server: a file with one of them is CelikPanel's.
var nativeSiteDeployHookTexts = map[string]string{
	webServerNginx:  nativeSiteDeployHook,
	webServerApache: nativeSiteDeployHookApache,
}

// webServerUnitName is the web server's systemd unit, for sentences and
// commands that name it.
func webServerUnitName(id string) string {
	if id == webServerApache {
		return "apache2"
	}
	return "nginx"
}

// apachePanelChallengeSite is the panel name's port-80 challenge site on
// Apache: its file, its enabling link and the text CelikPanel writes there.
func apachePanelChallengeSite(domain, challengeRoot string) (available, enabled, config string) {
	available = services.ApacheSiteVhostPath(panelACMEVhostName(domain))
	enabled = strings.Replace(available, "/sites-available/", "/sites-enabled/", 1)
	return available, enabled, services.RenderApachePanelChallengeSite(domain, challengeRoot)
}

// panelCertificateApacheChallengeArgs (A1b) is the challenge on an Apache
// server: Apache holds port 80, so certbot's standalone server could not
// answer; the panel name gets its own port-80 virtual host serving the
// panel's challenge root, and certbot uses that root.
func (a *Agent) panelCertificateApacheChallengeArgs(ctx context.Context, domain string) ([]string, error) {
	output, err := panelCertRunMutationCommand(ctx, panelCertSystemdTimeout, "systemctl", "is-active", "--quiet", "apache2")
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail == "" {
			detail = "systemd does not say it is active"
		}
		return nil, fmt.Errorf("Apache is installed but not active (%s); start it with `systemctl start apache2` and retry: %w", detail, err)
	}
	challengeRoot, err := panelCertPrepareChallengeRoot()
	if err != nil {
		return nil, fmt.Errorf("prepare panel ACME challenge root: %w", err)
	}
	_, _, config := apachePanelChallengeSite(domain, challengeRoot)
	if err := panelCertApplyVhost(ctx, a, panelACMEVhostName(domain), config); err != nil {
		return nil, fmt.Errorf("publish panel ACME Apache site: %w", err)
	}
	return []string{"--webroot", "--webroot-path", challengeRoot}, nil
}

// webServerDisplayName is a web server's name in sentences.
func webServerDisplayName(id string) string {
	if id == webServerApache {
		return "Apache"
	}
	return "nginx"
}

// apacheDeployIncomplete is the renewal state's sentence for an outcome of
// Apache's hook that left the renewed certificate unserved ("" when it was
// loaded, or nothing needed loading).
func apacheDeployIncomplete(outcome string) string {
	switch outcome {
	case "config_test_failed":
		return "certbot renewed it, but Apache's configuration test (apache2ctl -t) failed, so Apache was not reloaded"
	case "reload_failed":
		return "certbot renewed it, but Apache could not be reloaded"
	case "key_pair_refused":
		return "certbot renewed it, but the renewed certificate and key did not pass the check Apache needs (they do not belong together, or a key or signature is too weak), " +
			"so Apache was not reloaded: it serves the previous certificate only until it is next reloaded or restarted (logrotate reloads it every day), " +
			"when it would load the renewed pair; before then, turn the site's HTTPS off and issue its certificate again"
	case "stopped":
		return "certbot renewed it and Apache was reloaded, but Apache is not running now: every site on it is down; run `journalctl -u apache2` to see why, " +
			"then `systemctl start apache2`"
	case "check_unavailable":
		return "certbot renewed it, but openssl is not installed, so the renewed certificate could not be checked and Apache was not reloaded"
	case "not_shown_running":
		return "certbot renewed it and Apache was reloaded, but Apache did not show the reload taken within 15 seconds; read `journalctl -u apache2`"
	}
	return ""
}
