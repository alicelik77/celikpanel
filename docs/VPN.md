# The VPN (WireGuard)

[Türkçe](VPN.tr.md)

The administrator sets the VPN up on the server (UDP 51820, interface `wg0`, tunnel
`10.8.0.0/24`, the server at `10.8.0.1`); customers and resellers with the VPN right add
devices. Every device configuration is a full tunnel (`AllowedIPs = 0.0.0.0/0`, DNS
`1.1.1.1`). How to use it: the user guide's VPN chapter (`docs/guide/en/30-vpn.md`).

## How a change of the VPN's users is applied (25 December 2026) {#apply}

A change writes the new configuration beside `wg0.conf`, brings the running interface to it
with `wg-quick strip` and `wg syncconf wg0`, and then puts it in place as `wg0.conf`. The two
tools read their input from one folder of CelikPanel's own, `/etc/wireguard/.celikpanel-wg-apply`
(mode 0700, files 0600), because AppArmor on Ubuntu 26.04 lets them read a configuration only
below `/etc/wireguard`; CelikPanel does not change the system's AppArmor files. The folder
exists only while a change is applied. What a crash left is removed by the next change, by the
Agent's start or by removing WireGuard; a file somebody else put into it is kept.

**When it fails.** `wg syncconf` is the first call that can change the running interface. A
failure before it ends cleanly with its reason and the server stays free. Once it began, a
failure that cannot be put back makes the Agent hold every change to the server until its next
start, because it cannot prove what the interface has.

**A held server.** The server's owner runs `sudo systemctl restart celikpanel-agent`: only the
Agent restarts, finishes the check at its start and accepts changes again. If it is held again,
the VPN is turned off first, then the Agent restarted:

```
sudo systemctl disable --now wg-quick@wg0
sudo systemctl restart celikpanel-agent
```

**Start** on the WireGuard component starts the VPN and also sets it to start with the server
again.

## What a VPN client reaches (the VPN's filter, 8 December 2026; fix rounds 10 December 2026) {#forward-filter}

**What was wrong.** Since the VPN's first release (v0.1.0-alpha.1) the VPN's nftables table
`inet celikpanel_vpn` held a masquerade rule only. The VPN setup turns IPv4 forwarding on for
the whole server (`net.ipv4.ip_forward=1`), not only for the tunnel. Nothing filtered the
VPN's traffic, so a device could reach, with the server's address as its source, the
provider's private network, cloud-metadata addresses and other accounts' VPN devices; and a
program on the server (any account's site) could open a connection to any device.

**The rule.** In the same table, besides the masquerade chain `postrouting`, three chains
(filter hook, priority 0, policy accept) drop and count. Every rule names `wg0` on the way
in or out, so traffic that neither enters nor leaves the VPN is never matched; forwarding
between the server's other interfaces stays as the server's own firewall decides.

1. **`forward`**, packets the server routes:
   - a device's packet to `wg0` (one device to another);
   - any IPv6 packet from a device (the tunnel is IPv4 only; WireGuard already drops IPv6
     from peers that allow only their `/32`);
   - a device's packet to an address that is not a public address of another machine: the
     one rule's IPv4 prefixes, `netguard.InternalIPv4Prefixes()` (`internal/netguard`; the
     proxy site's check and accounts' remote backup destinations judge by the same rule, and
     a test holds the set equal to `netguard.IsInternal`): loopback, private, shared,
     link-local with 169.254.169.254, one provider's platform address `168.63.129.16`,
     documentation, multicast and reserved ranges;
   - a device's packet out of any interface other than the masquerade one;
   - a device's TCP to port 25: mail leaves a device through its own provider's submission
     ports, never directly from this server's address;
   - a new flow towards `wg0` from any other interface (only replies reach a device);
   - any packet towards `wg0` in the direction of the flow's opener (second fix round): a
     flow towards a device that was already open when the filter was added is cut, not only
     new ones. A device's own flows are untouched: their packets towards `wg0` are replies.
2. **`output`**, packets the server itself sends, by any account other than root: a new flow
   towards `wg0`, and (second fix round) any packet towards `wg0` in the direction of the
   flow's opener, so a connection opened before the filter was added is cut too. A hosted
   site's or program's code cannot open a connection to a VPN device. Root is excepted, so
   the server's owner can still test a device from the server. A packet without a socket
   (the kernel's own resets and ICMP errors) is not matched: the rule's account match does
   not match a packet without a socket, and such packets answer a device's own traffic, so
   they are replies (established or related) anyway.
3. **`input`**, packets to the server itself: from `wg0`, any IPv6 packet, and IPv4 to an
   address of that same not-public set other than the tunnel's own server address
   `10.8.0.1`. A device cannot reach a service that listens only on the server's
   private-network address.

What the server offers on its public addresses and on `10.8.0.1` stays as its firewall
decides, the same as from anywhere else.

**The masquerade interface** is the default route's interface at setup, written by name
into both the masquerade line and the filter line. If the default route later moves to
another interface (a renamed network card, a bridge, a second uplink), the devices' traffic
is dropped until the VPN is set up again: the filter fails closed, never open.

**Not covered.** Whatever the server offers on its public addresses and on its tunnel
address, as its firewall decides; a provider's services on public addresses other than the
one named in the rule; a server whose access from the internet is filtered outside it (a
provider's network firewall): a device then reaches what the server's own firewall allows,
which can be more than the internet reaches; and a container port the owner published by
address translation: a device does not reach it.

**Where it lives.** The filter is one `PreUp` line right after the masquerade line, which
stays byte for byte as earlier releases write it (second fix round; the first fix round's
`PostUp` form was never published). wg-quick runs `PreUp` lines before it creates the
interface, gives it its peers, addresses and routes, and runs the `PostUp` lines, so the
interface never forwards without the filter. The line is one nft transaction: it adds the
table (with the comment the masquerade line gives it, so both lines name the same table),
and for each chain adds it, flushes it and fills it, so it is safe at every start, also in
a configuration without CelikPanel's `PostDown`. Every rule carries the marker comment
`celikpanel-vpn-filter-v1`: the filter's version. Version 1 is not published yet, so this
round changes its line and rules without a migration. `PostDown` deletes the whole table,
so the VPN works the same with CelikPanel stopped or removed (D-022).

If wg-quick stops after the `PreUp` line (the interface cannot be created, for example on a
server whose running kernel cannot load the WireGuard module), the table holds the filter's
chains only and the server forwards nothing through the VPN. CelikPanel's setup knows that
table as its own and removes it while the interface is down, as it removes a stale full
table. An earlier release does not know it: after going back to one, its VPN setup refuses
such a leftover table until the administrator deletes it with
`sudo nft delete table inet celikpanel_vpn` (it holds nothing else).

**A new setup** writes the Agent's record of the line first, then the configuration with
both lines. If the record cannot be written, no configuration is written: the setup fails,
its changes are taken back, and the answer says that the server's administrator frees disk
space or makes the Agent's private state folder writable, then sets the VPN up again. A
setup or WireGuard install from the panel runs the step below and starts the hourly read at
once, without waiting for the panel's next start.

**A server that already runs the VPN** gets the filter from one step after the panel's
start. A read-only status comes first: where CelikPanel set up no VPN, or the WireGuard
configuration carries no marker of CelikPanel at all, nothing runs and nothing is shown.
Otherwise the step runs in its own job (`vpn_forward_filter`) when the server is quiet,
under the background mutation lease (the side doors' pattern), up to twelve attempts five
minutes apart:

- Configuration and running table as CelikPanel wrote them (without the filter, or with an
  earlier version's line exactly as that version wrote it): the running table gets the
  chains in one transaction that has no "add table" (if the VPN is restarting and the table
  is gone, the transaction fails whole and the step tries again); the interface stays up,
  connected devices keep their connection. The table is read back, then the Agent's record
  is written, then the configuration gets the line (the write re-reads the file and refuses
  if it changed meanwhile), then the table is read once more. With the interface down, only
  the record and the configuration are written. A second run changes nothing.
- An earlier version's line or chains are recognised only by that version's exact
  rendering (second fix round): a line or chain that carries an earlier marker but differs
  from what that version wrote was changed by the owner, and is left alone.
- The Agent keeps a small record in its private state of having written the line. If the
  record says so and the configuration is back in the form without it, the server's owner
  removed it: nothing is written, and Problems now says so and what devices can reach again.
  A record that cannot be read means the step cannot tell, so it writes nothing and Problems
  now names the record's file for the administrator.
- A configuration of the owner's own (changed from CelikPanel's form) that holds the current
  line exactly, whatever else it holds: that is the line in place, and nothing is written
  (second fix round). With the running table holding the filter, or the interface down, it
  counts as filtered; with the interface up and no filter loaded it is "not loaded"; with the
  filter's chains changed it is the owner's live change (below). Otherwise configuration,
  table or the configuration's permissions
  changed by the owner: nothing is changed; Problems now names it with the exact line to add.
- A step that fails: the VPN keeps running as it was. The interface is never taken down, the
  masquerade rule is never touched, chains the running table took stay (they only limit).

**A removed line is never put back** where the Agent's record says CelikPanel wrote it. The
record is erased only where CelikPanel removes the VPN it had just set up (a setup's own
rollback). Cases that remain: if the record file is deleted by hand from the Agent's private
state (or that state is restored from before the line was written), a configuration in the
earlier form without the line looks like one never given the line, and the step adds it at
the next panel start. If a configuration write fails and the record cannot be set back
either (both on a failing disk), the next run may say "removed" for a line never written;
that errs on the side of writing nothing, and the Agent's log names it.

**Problems now** (administrator only) keeps two facts apart: the running VPN holds the chains,
and the configuration holds the line. A line leaves only when a read (the VPN page, or the
hourly read) sees both. The VPN's state is read every hour, read only, for as long as a read
says CelikPanel's VPN is configured here, whatever the kept answer says (second fix round); the
read ends where there is no CelikPanel VPN, and takes no lease and writes no line there. When
the configuration holds the line while the running rules are gone (a restart or reload of the
server's firewall service that cleared every table), a line says so, also when no answer was
kept before. Its words follow the state of CelikPanel's guard (alpha.165, below) that the
latest read found: only while the guard is running (in place and its timer running) do they say
that it puts the rules back by itself within about half a minute and nothing needs to be done,
and that the administrator restarts the VPN (`sudo systemctl restart wg-quick@wg0`) if the line
is still there after a few minutes; every other state of the guard says which it is and what
the administrator runs; without a known state the words make no claim about a guard. From
whichever read wrote that line, the next read comes within two minutes and every two minutes
while it stands, so it leaves soon after the rules are back. When the filter's running chains
were changed on the server while the configuration holds the line, that is the owner's live
change: its own line says that the server's owner decides, that restarting the VPN (`sudo
systemctl restart wg-quick@wg0`, by the administrator) puts CelikPanel's rules back and
discards the change, and that CelikPanel restarts and rewrites nothing. When every attempt
after a start found the server busy and a read says the VPN runs without the filter, a line
says it could not be checked yet, with the line to add now.

**The customer's VPN page** says what a device reaches only while the filter is in place
(running and in the configuration); otherwise it says nothing about reach.

**Never done:** no interface restart, no rewrite of a configuration that is not CelikPanel's,
no change to the masquerade line, no removal of a running chain, no line put back that the
Agent's record says the owner removed, no button.

### The rules come back by themselves (alpha.165) {#rules-guard}

**What happens.** The VPN's table `inet celikpanel_vpn` (the masquerade chain and the
filter's three chains) is made only by the configuration's lines, which wg-quick runs when the
interface starts. `nft flush ruleset`, and a start, stop, restart or reload of the
distribution's `nftables.service` (its rule file `/etc/nftables.conf` begins with
`flush ruleset`; Debian's package restarts the service when it is upgraded), take the whole
table away while the interface stays up with its peers and forwarding stays on. Until
alpha.165 nothing put it back.

**While the rules were gone** (read from the code and the rules; not measured on a server):
devices connected to the VPN could reach one another. Services of the server that listen on
its private or VPN address, and anything behind the server whose answers return through it
(for example containers, or a private network that uses the server as its gateway), could be
reached. Where the whole rule set was cleared, the panel firewall's own rules were gone too
until its guard put them back. Connections already open through the VPN kept working; new
ones to the internet did not. IPv6 stays closed: every device is allowed one IPv4 address
only.

**The guard.** Three files the Agent writes, sealed with a digest line like the other guards,
owned by root with their exact modes, work without the panel and its Agent:

- `/usr/local/libexec/celikpanel-vpn-guard` (a small shell script),
- `/etc/systemd/system/celikpanel-vpn-guard.service` (oneshot, runs the script),
- `/etc/systemd/system/celikpanel-vpn-guard.timer` (20 s after boot, then every 30 s).

The guard exists for a clearing of everything: a flush, or a restart or reload of the firewall
service. Each run, while the interface `wg0` is up and its `wg-quick@wg0` unit is not starting
or stopping, it reads the VPN's table once. The limit (its three chains) is put back only when
all of them are gone, by running again the `PreUp` filter line of `/etc/wireguard/wg0.conf`;
one or two of them gone is a change on the server and is left as it is. The masquerade rule,
which lets the devices out, is put back only right after the guard put the limit back, or at a
later run while the masquerade line is still owed from such a restore, and in both cases only
while the limit's three chains are loaded; a masquerade chain that is gone or holds no
CelikPanel rule while the limit is whole and nothing is owed is left as it is. Where the file
does not hold the limit's line exactly (an earlier release's file with the masquerade line
only, or a limit line the owner removed, commented out or changed), nothing is put back,
whatever else the file holds: the devices are not let out to the internet without the limit,
the journal says so once, and restarting the VPN runs the file as it is. It runs a line only
while the configuration's `[Interface]` section holds it byte for byte as CelikPanel renders it
for this server's masquerade interface (the script carries its own copy and compares the whole
line); what it runs is that copy, never text read from the file, and the file is never written.
A gap is looked at again after two seconds before anything runs, so wg-quick between its own
lines is not taken for a flush. The script reads nft in the C locale and writes a journal line
each time it puts the rules back, and one line when it starts leaving something as it is, or
cannot do something (not taken by nft, not readable), and why; a run that finds everything
loaded or the VPN not up writes none. It ends with an error when nft refused a line or it could
not read the table or the configuration, so the journal and `systemctl status
celikpanel-vpn-guard` show the failure; it ends with success when the rules are loaded or put
back, when the VPN is not up, and when it left them as they are. Its last finding is kept in
`/run/celikpanel-vpn-guard.state`, which only root can write; the Agent reads only the
finding's fixed name from it.

**What it leaves alone, and says so in the journal:** a line the owner changed or removed
(the journal names the masquerade interface the guard's copy was written for), every other
`PreUp` or `PostUp` line, a configuration of the owner's own, part of the VPN's rules,
a table nft cannot read. Restarting the VPN (`sudo systemctl restart wg-quick@wg0`) runs the
whole file as it is.

**The window.** Between the moment the rules go and the guard's next run there are up to
about 30 seconds (plus a few seconds). In that window the reach above holds. Closing that
window in the kernel (for example turning off forwarding for the VPN interface alone) was
looked at and not built: every write of the server's general forwarding switch (by
`sysctl --system`, a VPN setup or a container runtime) sets every interface's switch back, and
a restart of wg-quick makes the interface anew, so it could only be held by the same guard at
the same moment it puts the table back.

**How a server gets it.** The Agent puts it in place in the filter's step (after every panel
start, usually within about ten minutes of it: the step waits its turn behind the panel's other
work at its start and tries again every five minutes; and after a VPN setup from the panel),
only where the configuration holds one of CelikPanel's lines, and at the end of a VPN setup on
this release, once the VPN is up (a failure there does not fail the setup; the step tries
again). It first writes a record that it is placing the guard, then the files; systemd reads
them again, and the timer is enabled and started once; then the record says that it was
enabled. A placing that did not finish (for example the enable failed) is finished at the next
step, and the Problems now line says so meanwhile, with `sudo systemctl enable --now
celikpanel-vpn-guard.timer`. Where the record is missing while some of the guard's files are on
the server, nothing is written or turned on. Nothing else is restarted: not the VPN, not its
devices, not the firewall. A server without the VPN gets nothing. The parent folders of the
guard's files are not checked. The guard's state is read only by a read that finds the VPN's
rules not loaded, for the administrator's line.

**Turning it off, and the owner's changes.** `sudo systemctl disable --now
celikpanel-vpn-guard.timer` turns it off; CelikPanel does not turn it on again (the Agent keeps
a record that it enabled the timer once). A guard file the owner changed is kept and named in
the Agent's journal (`journalctl -u celikpanel-agent`); a guard file the owner removed after
CelikPanel put the guard in place is not made again. A byte-equal file with another owner or
mode is written again as root's with its mode, and the Agent's log says so. The guard counts as
on only while its timer runs: with its timer disabled, stopped (`systemctl stop`) or masked, or
a guard file removed or changed, the Problems now line for rules that are not loaded says
which, and CelikPanel starts and enables nothing because of it.

**Removing it by hand** (a server that no longer has the panel): turn the timer off
(`sudo systemctl disable --now celikpanel-vpn-guard.timer`), remove the three files above, then
run `sudo systemctl daemon-reload`.

**Removal.** Removing the WireGuard component from the panel takes the guard along: its timer
and unit are stopped and disabled, its unchanged files, its state file in `/run` and the
Agent's record are removed; a file the owner changed is kept and named in the Agent's journal
(`journalctl -u celikpanel-agent`).

**Going back to an earlier release.** The earlier release recognises the new form as its
own: its configuration check (header, marker, `PostDown`) and its table check (marker,
postrouting chain, tunnel network, masquerade) both hold, so it keeps managing the VPN; its
peer sync keeps the interface section as it is, so the filter line stays. It never deletes a
running table (only a stale one while the interface is down, as before). The three chains
therefore stay after going back, and the Agent's record stays unread in its private state.
The one exception is the filter-only table a failed start leaves, named above.
