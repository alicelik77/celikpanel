#!/bin/bash
# A1b measurement 2 wrapper (root, lab VM): the generation across a reload,
# under load (ab, 32 clients; children replaced every 300 connections).
# Committed in fix round 1 (review B, S3): the driver that measured the
# generation timing behind slice A1b's reload proof (with m2.py; children
# replaced every 300 connections under ab's load), run as root in a disposable
# VM with the distribution's apache2, apache2-utils and python3. The output of
# its runs on 19 December 2026 was deleted with the scratch folder and is not
# reconstructed here. Check g of TestA1BApacheRealSystem now has a control:
# the proof must refuse a pid file written again with no new generation.
set -u
cd /root
echo "== $(date -u +%H:%M:%SZ) $(. /etc/os-release; echo $PRETTY_NAME) | $(apache2 -v | head -1) | HZ $(getconf CLK_TCK)"
systemctl cat apache2 | grep -E "^(Type|ExecStart|ExecReload|PIDFile)=" | tr '\n' ' '; echo
printf '<IfModule mpm_event_module>\n    MaxConnectionsPerChild 300\n</IfModule>\n' > /etc/apache2/conf-available/m2-churn.conf
a2enconf -q m2-churn >/dev/null
echo "m2" > /var/www/html/m2.txt
systemctl restart apache2
sleep 1
ab -q -k -c 32 -t 400 -n 100000000 http://127.0.0.1/m2.txt > /root/ab.out 2>&1 &
ABPID=$!
sleep 3
echo "== good reloads under load"
python3 /root/m2.py 15 good
echo "== a reload that fails in post_config (an enabled pair with a 1024-bit key), under load"
mkdir -p /root/m2bad; cd /root/m2bad
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:1024 -out bad.key 2>/dev/null; chmod 600 bad.key
openssl req -x509 -new -key bad.key -sha256 -days 3 -subj /CN=bad.test -out bad.crt 2>/dev/null
cat > /etc/apache2/sites-available/m2-bad.conf <<EOF
<IfModule ssl_module>
<VirtualHost 127.0.0.1:8444>
    ServerName bad.test
    SSLEngine on
    SSLCertificateFile /root/m2bad/bad.crt
    SSLCertificateKeyFile /root/m2bad/bad.key
</VirtualHost>
</IfModule>
EOF
echo "Listen 127.0.0.1:8444" > /etc/apache2/conf-available/m2-listen.conf
a2enmod -q ssl >/dev/null
for i in 1 2 3; do
  a2dissite -q m2-bad >/dev/null 2>&1; a2disconf -q m2-listen >/dev/null 2>&1
  systemctl restart apache2; sleep 2
  a2ensite -q m2-bad >/dev/null; a2enconf -q m2-listen >/dev/null
  python3 /root/m2.py 1 bad bad
  sleep 2
  echo "   after: apache2 $(systemctl is-active apache2); pid file: $(stat -c '%i %y' /run/apache2/apache2.pid 2>&1) names $(cat /run/apache2/apache2.pid 2>/dev/null)"
done
a2dissite -q m2-bad >/dev/null; a2disconf -q m2-listen >/dev/null; rm -f /etc/apache2/sites-available/m2-bad.conf /etc/apache2/conf-available/m2-listen.conf
systemctl restart apache2
kill $ABPID 2>/dev/null; wait $ABPID 2>/dev/null
tail -12 /root/ab.out | grep -E "Complete|Failed|Non-2xx|Requests per" 
a2disconf -q m2-churn >/dev/null; rm -f /etc/apache2/conf-available/m2-churn.conf
systemctl restart apache2
echo "== end $(date -u +%H:%M:%SZ) apache2 $(systemctl is-active apache2)"
