# The VPN (WireGuard)

[Türkçe](VPN.tr.md)

The administrator sets the VPN up on the server (UDP 51820, interface `wg0`, tunnel
`10.8.0.0/24`, the server at `10.8.0.1`); customers and resellers with the VPN right add
devices. Every device configuration is a full tunnel (`AllowedIPs = 0.0.0.0/0`, DNS
`1.1.1.1`). How to use it: the user guide's VPN chapter (`docs/guide/en/30-vpn.md`).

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

**Problems now** (administrator only) keeps two facts apart: the running VPN holds the
chains, and the configuration holds the line. A line leaves only when a read (the VPN page,
or the hourly read) sees both. The VPN's state is read every hour, read only, for as long as
a read says CelikPanel's VPN is configured here, whatever the kept answer says (second fix
round); the read ends where there is no CelikPanel VPN, and takes no lease and writes no line
there. When the configuration holds the line while the running rules are gone (a firewall
service restart that cleared every table), a line says that restarting the VPN loads them
again, also when no answer was kept before. When the filter's running chains were changed on
the server while the configuration holds the line, that is the owner's live change: its own
line says that the server's owner decides, that restarting the VPN
(`sudo systemctl restart wg-quick@wg0`, by the administrator) puts CelikPanel's rules back and
discards the change, and that CelikPanel restarts and rewrites nothing. When every attempt
after a start found the server busy and a read says the VPN runs without the filter, a line
says it could not be checked yet, with the line to add now.

**The customer's VPN page** says what a device reaches only while the filter is in place
(running and in the configuration); otherwise it says nothing about reach.

**Never done:** no interface restart, no rewrite of a configuration that is not CelikPanel's,
no change to the masquerade line, no removal of a running chain, no line put back that the
Agent's record says the owner removed, no button.

**Going back to an earlier release.** The earlier release recognises the new form as its
own: its configuration check (header, marker, `PostDown`) and its table check (marker,
postrouting chain, tunnel network, masquerade) both hold, so it keeps managing the VPN; its
peer sync keeps the interface section as it is, so the filter line stays. It never deletes a
running table (only a stale one while the interface is down, as before). The three chains
therefore stay after going back, and the Agent's record stays unread in its private state.
The one exception is the filter-only table a failed start leaves, named above.
