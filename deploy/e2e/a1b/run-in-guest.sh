#!/bin/bash
# Slice A1b real-system check, run as root INSIDE a disposable QEMU guest
# booted from a Debian 13 or Ubuntu 26.04 cloud image whose only route out is
# to its package mirrors. Never run it on an installed server.
#
# Usage: run-in-guest.sh /path/to/agent.test /path/to/services.test /path/to/load_pair.py
#   agent.test: `go test -c -tags realsystem ./cmd/agent/`
#   services.test: `go test -c ./internal/services/` (fix round 2: the forms
#   and the property)
#
# The certificate authority is a local Pebble test server (the distribution's
# pebble package, the D-040 method): its API on 127.0.0.1:14000 with a
# throwaway CA trusted only in this guest, HTTP-01 on port 80, names resolved
# through /etc/hosts. Phase 1 (the Agent's own code): Apache installed and
# made ready, the key-pair refusals, another site's broken pair, the unknown
# name on 443, the reload proof under load, the repairs, a certificate issued
# for a site and the panel name's challenge. Then, with the test binary moved
# away and no CelikPanel program on the system: the operating system's
# certbot.service renews the lineage and runs the deploy hook, and the hook
# is run again by hand. Phase 2 reads the Agent's renewal state.
#
# Fix round 1: before the Agent's install, the owner's own Apache (no Nginx)
# and then apache2-bin left behind after the owner removed apache2 are not
# "the installed web server" (review A M1, review B M3); both are purged
# before the Agent installs Apache. After phase 2, an Apache that stops on
# the hook's reload is recorded as stopped (review A S1).
#
# Fix round 2: before phase 1, the allow list's forms are written by the
# services test and loaded by this system's libssl (load_pair.py), and the
# property's accepted pairs too; phase 1 writes each form through the Agent.
set -u
bin=$1
svc=$2
loader=$3
out=/root/a1b-out
mkdir -p "$out"
log() { echo "$(date -u +%H:%M:%SZ) $*" | tee -a "$out/run.log"; }
fail() { log "FAIL: $*"; echo "RESULT driver FAIL" >>"$out/report.txt"; }
served() { openssl s_client -connect 127.0.0.1:443 -servername site.test </dev/null 2>/dev/null | openssl x509 -noout -fingerprint -sha256 2>/dev/null | cut -d= -f2 | tr -d : | tr A-F a-f; }
live() { openssl x509 -in "/etc/letsencrypt/live/$1/cert.pem" -noout -fingerprint -sha256 | cut -d= -f2 | tr -d : | tr A-F a-f; }
no_celikpanel_program() {
  local found
  found=$(ls /usr/local/bin /usr/local/sbin /usr/bin /usr/sbin /opt 2>/dev/null | grep -i celikpanel; ls "$bin" 2>/dev/null; pgrep -af '^(/root/agent\.test|[^ ]*celikpanel)')
  if [ -n "$found" ]; then fail "a CelikPanel program is on the system: $found"; else log "no CelikPanel program or process on the system"; fi
}

touch /etc/celikpanel-a1b-lab
echo "127.0.0.1 site.test www.site.test mail.site.test panel.test a1b-o.test www.a1b-o.test a1b-x.test www.a1b-x.test a1b-y.test www.a1b-y.test unknown.test a1b-elsewhere.test" >>/etc/hosts
export DEBIAN_FRONTEND=noninteractive
# The test binary's guard against a real CA points the proxy variables at a
# closed local port; apt (the Agent's own install step) goes to the mirrors
# directly, which are this guest's only route out.
printf 'Acquire::http::Proxy "DIRECT";\nAcquire::https::Proxy "DIRECT";\n' >/etc/apt/apt.conf.d/99a1b-lab-direct
log "packages: certbot, pebble, openssl, curl (Apache comes from the Agent's own install step)"
apt-get -q -y install --no-install-recommends certbot pebble openssl curl ca-certificates >"$out/apt.log" 2>&1 || { tail -5 "$out/apt.log"; fail "apt"; exit 1; }
dpkg-query -W certbot pebble openssl python3-acme >"$out/package-versions.txt" 2>&1

log "Pebble test CA (local only), EAB required"
mkdir -p /root/pebble-tls && cd /root/pebble-tls || exit 1
# The extensions a CA and a server certificate carry: Ubuntu 26.04's certbot
# (Python's strict X.509 check) refused a CA without key usage (measured
# 19 December 2026: "CA cert does not include key usage extension").
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 2 -subj "/CN=A1b throwaway API CA" \
  -addext "basicConstraints=critical,CA:TRUE" -addext "keyUsage=critical,keyCertSign,cRLSign" -keyout ca.key -out ca.pem 2>/dev/null
openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj "/CN=localhost" -keyout key.pem -out req.pem 2>/dev/null
printf "subjectAltName=DNS:localhost,IP:127.0.0.1\nbasicConstraints=critical,CA:FALSE\nkeyUsage=critical,digitalSignature\nextendedKeyUsage=serverAuth\nsubjectKeyIdentifier=hash\nauthorityKeyIdentifier=keyid\n" >ext.cnf
openssl x509 -req -in req.pem -CA ca.pem -CAkey ca.key -CAcreateserial -days 2 -extfile ext.cnf -out cert.pem 2>/dev/null
cp ca.pem /usr/local/share/ca-certificates/a1b-pebble-api.crt
update-ca-certificates >/dev/null 2>&1
cd /root || exit 1
hmac=$(head -c 32 /dev/urandom | base64 | tr '+/' '-_' | tr -d '=')
cat >/root/pebble.json <<JSON
{"pebble": {
  "listenAddress": "127.0.0.1:14000",
  "managementListenAddress": "127.0.0.1:15000",
  "certificate": "/root/pebble-tls/cert.pem",
  "privateKey": "/root/pebble-tls/key.pem",
  "httpPort": 80, "tlsPort": 5001, "ocspResponderURL": "",
  "externalAccountBindingRequired": true,
  "externalAccountMACKeys": {"kid-a1b": "$hmac"},
  "certificateValidityPeriod": 86400
}}
JSON
PEBBLE_VA_NOSLEEP=1 PEBBLE_AUTHZREUSE=0 setsid pebble -config /root/pebble.json >/root/pebble.log 2>&1 </dev/null &
for _ in $(seq 1 50); do curl -fsS https://localhost:14000/dir >/dev/null 2>&1 && break; sleep 0.2; done
curl -fsS https://localhost:14000/dir >/dev/null || { fail "pebble did not start"; exit 1; }
server=https://localhost:14000/dir

owner_phase() {
  CELIKPANEL_REAL_SYSTEM_A1B=1 CELIKPANEL_A1B_REPORT="$out/report.txt" A1B_OWNER_PHASE=$1 \
    "$bin" -test.run '^TestA1BOwnersApacheIsNotTheInstalledWebServer$' -test.v >"$out/owner-$1.log" 2>&1
  log "owner phase $1 exit $?"
}
log "--- point 1: the owner's own Apache, no Nginx"
apt-get -q -y install --no-install-recommends apache2 >>"$out/apt.log" 2>&1 || fail "the owner's apache2"
owner_phase owner
log "--- point 1: the owner removes apache2; apache2-bin is left behind"
apt-get -q -y remove apache2 >>"$out/apt.log" 2>&1 || fail "removing apache2"
owner_phase leftover
apt-get -q -y purge apache2 apache2-bin apache2-data apache2-utils >>"$out/apt.log" 2>&1 || fail "purging apache2"
apt-get -q -y autoremove --purge >>"$out/apt.log" 2>&1
rm -rf /etc/apache2 /var/lib/apache2 /var/log/apache2 /var/cache/apache2 /var/www/html /run/apache2
log "purged before the Agent's install: $(dpkg-query -W -f '${db:Status-Abbrev} ${Package}\n' apache2 apache2-bin 2>&1 | tr '\n' ' ')"

log "--- fix round 2: the allow list's forms and the property, loaded by this system's libssl as mod_ssl loads them"
rm -rf /root/a1b-forms
CELIKPANEL_A1B_FORMS_OUT=/root/a1b-forms "$svc" -test.run '^(TestApacheAllowListAcceptsEachAllowedForm|TestApacheStatedLimitsAreRefusedInWords)$' >"$out/forms.log" 2>&1 </dev/null || fail "the forms"
cut -f3,4 /root/a1b-forms/forms.tsv >/root/a1b-forms/load.tsv
paste <(cut -f1,2 /root/a1b-forms/forms.tsv) <(timeout 120 python3 "$loader" /root/a1b-forms/load.tsv </dev/null) >"$out/forms-libssl.txt"
if awk -F'\t' '$2 == "accept" && $3 != "ok" {bad = 1} END {exit !bad}' "$out/forms-libssl.txt"; then fail "an allowed form is refused by this system's libssl"; else log "every allowed form loads in this system's libssl"; fi
CELIKPANEL_A1B_LOADER=$loader CELIKPANEL_A1B_PROPERTY_REPORT="$out/property.txt" timeout 600 "$svc" -test.run '^TestApacheAllowListProperty$' -test.v >"$out/property.log" 2>&1 </dev/null
rc=$?
cat "$out/property.txt" >>"$out/report.txt" 2>/dev/null
if [ "$rc" = 0 ] && [ -s "$out/property.txt" ]; then echo "RESULT property PASS" >>"$out/report.txt"; else echo "RESULT property FAIL" >>"$out/report.txt"; fi
log "property exit $rc: $(cat "$out/property.txt" 2>/dev/null)"

log "phase 1: the Agent's own code"
CELIKPANEL_REAL_SYSTEM_A1B=1 CELIKPANEL_A1B_REPORT="$out/report.txt" CELIKPANEL_A1B_FORMS=/root/a1b-forms A1B_ACME_SERVER=$server A1B_EAB_KID=kid-a1b A1B_EAB_HMAC=$hmac \
  "$bin" -test.run '^TestA1BApacheRealSystem$' -test.v -test.timeout 40m >"$out/phase1.log" 2>&1
log "phase 1 exit $?"
lineage=$(cat /root/a1b.lineage 2>/dev/null)
if [ -z "$lineage" ]; then fail "no lineage was issued"; else
  s1=$(served); l1=$(live "$lineage"); log "lineage $lineage; served $s1; live $l1"
  [ "$s1" = "$l1" ] || fail "Apache does not serve the live certificate"
  hook=/etc/letsencrypt/renewal-hooks/deploy/celikpanel-site-certificates
  cp "$hook" "$out/deploy-hook"; stat -c '%a %U:%G %n' "$hook" | tee -a "$out/run.log"
  cp "/etc/letsencrypt/renewal/$lineage.conf" "$out/renewal.conf"
  if grep -rlF -- "$hmac" /etc/letsencrypt /var/log/letsencrypt >"$out/hmac-files.txt"; then fail "the EAB HMAC key reached certbot's files or logs: $(tr '\n' ' ' <"$out/hmac-files.txt")"; fi

  log "--- renewal by the operating system's certbot.service, the test binary moved away"
  mkdir -p /var/tmp/a1b-away && mv "$bin" /var/tmp/a1b-away/ && chmod 000 /var/tmp/a1b-away
  no_celikpanel_program
  pidstamp=$(stat -c '%i %y' /run/apache2/apache2.pid)
  systemctl start certbot.service; log "certbot.service: $(systemctl show -p Result --value certbot.service), $(systemctl show -p ExecMainStatus --value certbot.service)"
  record=/var/lib/celikpanel-site-certificates/$lineage
  cat "$record" >"$out/record-after-renewal.txt" 2>&1; tr '\n' ' ' <"$record" | tee -a "$out/run.log"; echo | tee -a "$out/run.log"
  s2=$(served); l2=$(live "$lineage"); log "after renewal: served $s2; live $l2; pid file $pidstamp -> $(stat -c '%i %y' /run/apache2/apache2.pid)"
  if [ "$l2" = "$l1" ]; then fail "certbot did not renew"; fi
  if [ "$s2" != "$l2" ] || ! grep -qx 'web=reloaded' "$record"; then fail "Apache does not serve the renewed certificate after the hook"; else log "Apache serves the renewed certificate after the hook"; fi

  log "--- the hook run again by hand, no CelikPanel program"
  no_celikpanel_program
  before=$(stat -c '%i %y' /run/apache2/apache2.pid)
  RENEWED_LINEAGE=/etc/letsencrypt/live/$lineage sh "$hook"; rc=$?
  cat "$record" >"$out/record-after-rerun.txt"
  log "hook exit $rc; record: $(tr '\n' ' ' <"$record"); pid file $before -> $(stat -c '%i %y' /run/apache2/apache2.pid)"
  if [ "$rc" != 0 ] || ! grep -qx 'web=reloaded' "$record" || [ "$(served)" != "$l2" ]; then fail "the hook run by hand"; fi

  chmod 755 /var/tmp/a1b-away && mv "/var/tmp/a1b-away/$(basename "$bin")" "$bin"
  log "phase 2: the Agent reads the renewal state"
  CELIKPANEL_REAL_SYSTEM_A1B=1 CELIKPANEL_A1B_REPORT="$out/report.txt" A1B_ACME_SERVER=$server \
    "$bin" -test.run '^TestA1BRenewalState$' -test.v >"$out/phase2.log" 2>&1
  log "phase 2 exit $?"

  log "--- point 7: Apache stops on the hook's reload (a pair outside CelikPanel)"
  # In a folder Apache's protected view shows (it hides /root: measured on
  # Ubuntu 26.04, whose reload then refused the missing file and kept Apache
  # running, recorded as reload_failed).
  mkdir -p /etc/letsencrypt/a1b-stop && chmod 700 /etc/letsencrypt/a1b-stop
  openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out /etc/letsencrypt/a1b-stop/a1b-stop-a.key 2>/dev/null
  openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out /etc/letsencrypt/a1b-stop/a1b-stop-b.key 2>/dev/null
  openssl req -x509 -new -key /etc/letsencrypt/a1b-stop/a1b-stop-a.key -subj /CN=a1b-stop.test -days 2 -out /etc/letsencrypt/a1b-stop/a1b-stop.crt 2>/dev/null
  printf '<VirtualHost *:443>\n    ServerName a1b-stop.test\n    SSLEngine on\n    SSLCertificateFile /etc/letsencrypt/a1b-stop/a1b-stop.crt\n    SSLCertificateKeyFile /etc/letsencrypt/a1b-stop/a1b-stop-b.key\n</VirtualHost>\n' \
    >/etc/apache2/sites-enabled/a1b-stop.conf
  RENEWED_LINEAGE=/etc/letsencrypt/live/$lineage sh "$hook"; rc=$?
  cat "$record" >"$out/record-after-stop.txt"
  log "hook exit $rc; record: $(tr '\n' ' ' <"$record"); apache2 $(systemctl is-active apache2)"
  if [ "$rc" != 1 ] || ! grep -qx 'web=stopped' "$record"; then fail "point 7: the stopped Apache was not recorded as stopped"; else log "point 7: recorded web=stopped, the hook exits 1"; fi
  rm -rf /etc/apache2/sites-enabled/a1b-stop.conf /etc/letsencrypt/a1b-stop
  systemctl start apache2; sleep 2; log "Apache started again: $(systemctl is-active apache2)"
fi
tail -n 40 /var/log/apache2/error.log >"$out/apache-error-tail.log" 2>&1
journalctl -u apache2 --no-pager -n 60 -o short-iso >"$out/apache-journal.log" 2>&1
cp /root/pebble.log "$out/" 2>/dev/null
# certbot's own account of an error (its logs hold no private key).
grep -h -B3 -A25 -E "Traceback|An unexpected error" /var/log/letsencrypt/letsencrypt.log* >"$out/certbot-errors.log" 2>/dev/null
apache2 -v >>"$out/package-versions.txt" 2>&1; openssl version >>"$out/package-versions.txt"
grep '^RESULT' "$out/report.txt" | tee -a "$out/run.log"
log "done"
