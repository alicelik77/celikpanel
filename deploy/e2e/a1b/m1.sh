#!/bin/bash
# A1b measurement 1 (root, inside the disposable lab VM, stock apache2 with
# mod_ssl): which certificate/key pairs stop Apache at a reload and at a
# start. Every key and certificate is generated here, in this VM; no key is
# ever printed.
# Committed in fix round 1 (review B, S3): the driver that measured the
# "stops Apache" column of slice A1b, run as root in a disposable VM with the
# distribution's apache2, apache2-utils, openssl and python3 (m2). The output
# of its runs on 19 December 2026 (Debian 13 and Ubuntu 26.04) was deleted
# with the scratch folder and is not reconstructed here; fix round 1 measures
# every refused kind again on each system in TestA1BApacheRealSystem (the
# "unguarded on this system" part of check 1, run by run-in-guest.sh).
set -u
W=/root/m1
rm -rf $W; mkdir -p $W; cd $W
ts() { date -u +%Y-%m-%dT%H:%M:%S.%3NZ; }
echo "== system: $(. /etc/os-release; echo $PRETTY_NAME) | $(apache2 -v | head -1) | $(openssl version)"
echo "== openssl security level default: $(openssl version -d)"
grep -n -i "seclevel\|CipherString\|MinProtocol" /etc/ssl/openssl.cnf /usr/lib/ssl/openssl.cnf 2>/dev/null | head
a2enmod -q ssl >/dev/null
systemctl restart apache2

mkkey() { # name type
  case $2 in
    rsa1024) openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:1024 -out $1.key 2>/dev/null ;;
    rsa2048) openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out $1.key 2>/dev/null ;;
    rsa4096) openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:4096 -out $1.key 2>/dev/null ;;
    p192) openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:prime192v1 -out $1.key 2>/dev/null ;;
    p224) openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:secp224r1 -out $1.key 2>/dev/null ;;
    p256) openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out $1.key 2>/dev/null ;;
    ed25519) openssl genpkey -algorithm ED25519 -out $1.key 2>/dev/null ;;
  esac
  [ -s $1.key ] || echo "  (key $1 $2 could not be generated)"
  chmod 600 $1.key
}
selfsigned() { # name keyname md days [ca]
  local ca=""
  [ "${5:-}" = ca ] && ca="-addext basicConstraints=critical,CA:TRUE -addext keyUsage=critical,keyCertSign,cRLSign"
  openssl req -x509 -new -key $2.key -$3 -days $4 -subj "/CN=$1" -addext "subjectAltName=DNS:$1" $ca -out $1.crt 2>$1.err || echo "  (self-signed $1: $(head -1 $1.err))"
}
signed() { # name keyname caname md days [ca] [notafter-past]
  openssl req -new -key $2.key -subj "/CN=$1" -out $1.csr 2>/dev/null
  if [ "${6:-}" = ca ]; then
    printf 'basicConstraints=critical,CA:TRUE\nkeyUsage=critical,keyCertSign,cRLSign\n' > $1.ext
  else
    printf 'subjectAltName=DNS:%s\nbasicConstraints=CA:FALSE\nextendedKeyUsage=serverAuth\n' "$1" > $1.ext
  fi
  if [ "${7:-}" = past ]; then
    # an expired certificate: valid from 3 days ago to 1 day ago
    openssl x509 -req -in $1.csr -CA $3.crt -CAkey $3.key -CAcreateserial -$4 -not_before $(date -u -d '-3 days' +%Y%m%d%H%M%SZ) -not_after $(date -u -d '-1 day' +%Y%m%d%H%M%SZ) -extfile $1.ext -out $1.crt 2>$1.err \
      || echo "  (signed $1: $(head -1 $1.err))"
  else
    openssl x509 -req -in $1.csr -CA $3.crt -CAkey $3.key -CAcreateserial -$4 -days $5 -extfile $1.ext -out $1.crt 2>$1.err || echo "  (signed $1: $(head -1 $1.err))"
  fi
}
# Authorities: a good root (RSA 2048, SHA-256), a weak-key root (RSA 1024),
# intermediates signed SHA-256, SHA-1, MD5, and one with a 1024-bit key.
mkkey root rsa2048; selfsigned root root sha256 30 ca
mkkey ia rsa2048; signed ia ia root sha256 30 ca
mkkey isha1 rsa2048; signed isha1 isha1 root sha1 30 ca
mkkey imd5 rsa2048; signed imd5 imd5 root md5 30 ca
mkkey iweak rsa1024; signed iweak iweak root sha256 30 ca
# Leaves. name|key type|issuer|md|chain-file extra
cases="
good-rsa2048|rsa2048|ia|sha256|ia
good-rsa4096|rsa4096|ia|sha256|ia
good-p256|p256|ia|sha256|ia
good-ed25519|ed25519|ia|sha256|ia
good-leafonly|p256|ia|sha256|
leaf-rsa1024|rsa1024|ia|sha256|ia
leaf-p192|p192|ia|sha256|ia
leaf-p224|p224|ia|sha256|ia
leaf-sha1|p256|ia|sha1|ia
leaf-md5|p256|ia|md5|ia
chain-sha1|p256|isha1|sha256|isha1
chain-md5|p256|imd5|sha256|imd5
chain-weakkey|p256|iweak|sha256|iweak
chain-root-sha1-selfsigned|p256|ia|sha256|ia+rootsha1
leaf-selfsigned-sha1|p256|-|sha1|
leaf-selfsigned-rsa1024|rsa1024|-|sha256|
chain-garbage|p256|ia|sha256|ia+garbage
chain-otherblock|p256|ia|sha256|ia+otherblock
leaf-expired|p256|ia|sha256|ia+past
chain-unrelated|p256|ia|sha256|isha1
"
# a self-signed root signed with SHA-1, for the chain-root case
mkkey rootsha1 rsa2048; selfsigned rootsha1 rootsha1 sha1 30 ca
masterpid() { cat /run/apache2/apache2.pid 2>/dev/null; }
port=8443
echo "Listen 127.0.0.1:$port" > /etc/apache2/conf-available/m1-listen.conf
a2enconf -q m1-listen >/dev/null
systemctl restart apache2
echo "== baseline: apache2 $(systemctl is-active apache2), master $(masterpid)"
for c in $cases; do
  IFS='|' read -r name ktype issuer md extra <<<"$c"
  mkkey $name $ktype
  past=""
  case $extra in *past*) past=past ;; esac
  if [ "$issuer" = "-" ]; then selfsigned $name $name $md 30; else signed $name $name $issuer $md 30 "" $past; fi
  cp $name.crt $name.full
  case $extra in
    ia|ia+*) cat ia.crt >> $name.full ;;
    isha1) cat isha1.crt >> $name.full ;;
    imd5) cat imd5.crt >> $name.full ;;
    iweak) cat iweak.crt >> $name.full ;;
  esac
  case $extra in
    *rootsha1*) cat rootsha1.crt >> $name.full ;;
    *garbage*) printf -- '-----BEGIN CERTIFICATE-----\nTm90IGEgY2VydGlmaWNhdGU=\n-----END CERTIFICATE-----\n' >> $name.full ;;
    *otherblock*) printf -- '-----BEGIN X509 CRL-----\nTm90IGEgQ1JM\n-----END X509 CRL-----\n' >> $name.full ;;
  esac
  [ "$name" = chain-unrelated ] && { cp $name.crt $name.full; cat isha1.crt >> $name.full; }
  cat > /etc/apache2/sites-available/m1-$name.conf <<EOF
<VirtualHost 127.0.0.1:$port>
    ServerName $name.test
    SSLEngine on
    SSLCertificateFile $W/$name.full
    SSLCertificateKeyFile $W/$name.key
</VirtualHost>
EOF
  a2ensite -q m1-$name >/dev/null
  before=$(masterpid)
  t=$(apache2ctl -t 2>&1 | tr '\n' ' ' | cut -c1-160); tcode=$?
  : > /var/log/apache2/error.log
  rl=$(systemctl reload apache2 2>&1; echo "exit $?")
  sleep 3
  state=$(systemctl is-active apache2)
  after=$(masterpid)
  errs=$(grep -o -E "AH[0-9]+:[^\[]{0,140}|SSL Library Error[^\[]{0,200}|error:[0-9A-F]+:[^ ]+[^\[]{0,80}" /var/log/apache2/error.log | sort -u | tr '\n' ' ' | cut -c1-600)
  served=""
  if [ "$state" = active ]; then
    served=$(echo | timeout 5 openssl s_client -connect 127.0.0.1:$port -servername $name.test 2>/dev/null | openssl x509 -noout -subject 2>/dev/null)
  fi
  echo "-- $name ($ktype, issuer $issuer, md $md, chain $extra): -t: $t | reload: $(echo $rl | tr '\n' ' ') | after 3 s: $state, master $before -> $after | served: ${served:-none} | log: ${errs:-none}"
  if [ "$state" != active ]; then
    : > /var/log/apache2/error.log
    systemctl restart apache2 >/dev/null 2>&1
    echo "   start with it: $(systemctl is-active apache2) | log: $(grep -o -E "AH[0-9]+:[^\[]{0,140}" /var/log/apache2/error.log | sort -u | tr '\n' ' ' | cut -c1-300)"
  fi
  a2dissite -q m1-$name >/dev/null
  rm -f /etc/apache2/sites-available/m1-$name.conf
  systemctl restart apache2 >/dev/null 2>&1 || systemctl restart apache2
  [ "$(systemctl is-active apache2)" = active ] || { echo "!! apache does not come back; stop"; exit 1; }
done
# logrotate's own reload with a pair that no longer loads (an owner's or a
# renewal's change outside any panel batch)
name=leaf-rsa1024
cat > /etc/apache2/sites-available/m1-lr.conf <<EOF
<VirtualHost 127.0.0.1:$port>
    ServerName lr.test
    SSLEngine on
    SSLCertificateFile $W/$name.full
    SSLCertificateKeyFile $W/$name.key
</VirtualHost>
EOF
a2ensite -q m1-lr >/dev/null
echo "== logrotate: the enabled site m1-lr names a 1024-bit pair; apache2 $(systemctl is-active apache2) master $(masterpid) (not reloaded since)"
grep -A3 postrotate /etc/logrotate.d/apache2 | tr '\n' ' '; echo
logrotate -f /etc/logrotate.d/apache2; echo "logrotate exit $?"
sleep 3
echo "   after logrotate: apache2 $(systemctl is-active apache2), master $(masterpid)"
a2dissite -q m1-lr >/dev/null; rm -f /etc/apache2/sites-available/m1-lr.conf
systemctl restart apache2; echo "   restarted: $(systemctl is-active apache2)"
a2disconf -q m1-listen >/dev/null; rm -f /etc/apache2/conf-available/m1-listen.conf
systemctl restart apache2
echo "== end $(ts): apache2 $(systemctl is-active apache2)"
