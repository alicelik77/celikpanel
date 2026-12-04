# Sourced by run.sh and panel-runtime.sh (not run by itself): item 9's own
# non-loopback address of this server and whether it is on one of the
# server's interfaces (docs/SITE-SANDBOX.md section 3). Only an address on an
# interface sends its traffic through "lo", where the SMTP block judges 465
# and 587; the probe then judges them. Port 25 there is judged either way.
#
# self_addr: SELF_ADDR when the operator names one (a public address the
# provider maps one-to-one, which is not on an interface), else the source
# address of the route to the internet.
self_addr() {
	if [ -n "${SELF_ADDR:-}" ]; then printf '%s' "$SELF_ADDR"; return; fi
	ip -o route get 1.1.1.1 2>/dev/null | sed -n 's/.* src \([^ ]*\).*/\1/p' | head -1
}

# self_on_iface prints 1 when the address is on one of the server's
# interfaces, 0 when it is not. The addresses are compared in Python's
# canonical form (ipaddress: an IPv6 address written another way, with a
# zone or upper case, still matches), never as text. Whatever cannot be
# decided prints 1, so 465 and 587 there are judged: an address that cannot
# be parsed, an "ip -o addr" that cannot be read, or no python3. A false FAIL
# is safer than an escape that nobody judged.
self_on_iface() {
	local a addrs verdict
	a=$(self_addr)
	[ -n "$a" ] || { echo 1; return; }
	addrs=$(ip -o addr show 2>/dev/null) || { echo 1; return; }
	verdict=$(printf '%s\n' "$addrs" | awk '{print $4}' | python3 -c '
import ipaddress, sys
try:
    want = ipaddress.ip_address(sys.argv[1].split("%")[0])
except ValueError:
    print(1)
    sys.exit(0)
found = 0
for line in sys.stdin:
    try:
        if ipaddress.ip_interface(line.strip().split("%")[0]).ip == want:
            found = 1
            break
    except ValueError:
        continue
print(found)' "$a" 2>/dev/null) || verdict=1
	case "$verdict" in 0) echo 0 ;; *) echo 1 ;; esac
}
