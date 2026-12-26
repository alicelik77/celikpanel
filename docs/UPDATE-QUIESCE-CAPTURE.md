# Update coordinator capture

[Turkish](UPDATE-QUIESCE-CAPTURE.tr.md)

## Incident and evidence

On September 13, 2026, two Frankfurt attempts to install alpha.76 stopped with
`state=unchanged` and `coordinator cgroup changed during quiesce capture:
celikpanel-agent.service`. Later systemd and raw `cgroup.procs` observations
showed only MainPID 856154. The worker journal did not record the failing process
list. These observations do not establish which process or read failure caused
the original rejection. No installed-server update or repair was performed by
the assistant.

The capture previously rejected the first nonmatching process list. The agent's
update-status path itself launches a `systemctl show` helper. A helper present at
capture is a plausible race, not a confirmed diagnosis of the Frankfurt event.

## Source change

Only initial active-coordinator capture, before publishing the quiesce marker,
now permits up to 20 observations with 100 ms between nonmatching observations.
Each observation must retain the original ActiveState, MainPID and process start
time, with the process neither frozen nor missing. Only an exact cgroup match
can succeed. Read failures abort immediately. The observation count and sleep
budget are bounded; this is not a wall-clock deadline for systemd responses.

No process is killed, no command name is exempted, and no update request is
restarted. Persistent extra processes still block the update, except as described at the end
(December 23, 2026). The later frozen
identity, mutation-ledger, lock, and recovery proofs retain their strict checks.
The failure detail now includes the expected PID and a bounded observed PID
list (or an unavailable indication), without command arguments or credentials.
This improves capture tolerance and diagnostics; it cannot guarantee that every
later quiesce check succeeds or that Frankfurt's original cause is resolved.

## Validation and operator path

`deploy/test-update-quiesce-capture.sh` exercises the actual capture functions
with isolated process/systemd fixtures: clean and transient-helper success;
persistent helpers, missing or unreadable lists, identity changes, frozen or
missing processes, and unchanged inactive-service behavior. It also checks that
the strict matcher still rejects extra processes. The existing bootstrap-update
contract runs this regression suite.

This source change requires a newly tested and signed release before it is
available to an installed panel. Do not patch a signed installed updater or
bypass the cgroup proof. The owner initiates any later update from the panel UI.
A repeated failure must retain its exact operation and diagnostics for review.

## A daemon a package left behind (December 23, 2026)

**What happened.** On a test server (Ubuntu 26.04) the update from beta.5 was
refused with `expected_pid=5236 observed_pids=5236,40777`. Process 40777 was
`gpg-agent`: SpamAssassin's package starts it while the panel installs it. The Agent
runs the package manager itself, so the daemon stays in
`celikpanel-agent.service`'s control group for as long as it runs, and every update
was refused. Any package can do this.

**What changed.** Only in the same capture, only for the Agent, and only when other
processes are still there after the 20 observations. Those that are provably left
behind are moved, still running, into a systemd scope of their own
(`left-behind-<pid>-<start time>.scope`, `StartTransientUnit` over `busctl`). Then
the exact one-process match is asked once more for the same Agent. All of this must
hold; otherwise nothing is moved and the update is refused as before:

- the Agent's group is its exact main process and processes whose parent is PID 1.
  One process with another parent (a child of the Agent, a grandchild, a child of the
  daemon itself) is enough to refuse;
- no mutation is under way: `update.sh` takes the common mutation lock, runs the
  Agent's own check of the ledger and the package manager under it, and keeps the
  lock until the move is over. Earlier proofs had released that lock, so they were
  not enough here;
- one reading before that proof and one under it show the same processes with the
  same start times;
- every reading succeeded, and after the move each process is seen in the scope with
  the same start time.

Still nothing is killed and no program name is exempted. The later frozen identity,
ledger and lock proofs are unchanged. The journal keeps systemd's own
line, which names the scope; the updater's line with the PIDs is not kept after a
successful update. The
scope belongs to no CelikPanel unit and nothing is written to disk for it: systemd
keeps its record under `/run` and removes it when the last process ends. Stopping or restarting the Agent no longer ends that daemon; it runs until it
ends by itself, is stopped by the owner, or the server restarts.

**When it is still refused**, the failure is typed (`update_preflight_refused`, step
`agent_processes`, `state=unchanged`) and the update page says that another program is
still running under the panel's Agent, that nothing was changed, and to wait and start
again or restart the server first. An older panel shows the same in the updater's own
English line.

**The Agent's own short task (December 26, 2026).** A child of the Agent is not left
behind; it is a short command that ends by itself. The update now gives it up to 30
seconds in all. When it is met while the services are being frozen, both are resumed,
since a frozen child cannot end; after the wait every proof under the lock is made again
from the first, at most five times. Nothing is killed and the lock is held throughout.
When it does not end, the refusal is step `agent_busy`, `state=unchanged`: the Agent was
busy, and starting again is safe. `deploy/test-update-quiesce-exit-contract.sh` runs a
helper that ends and one that does not.

**Elsewhere.** The other places that ask for an empty group (`update.sh` after the
stop, `rollback.sh`, `deploy/abort-pre-mutation-active-update.sh`,
`bootstrap-prebuilt-update.sh`) ask after systemd stopped the unit, which ends every
process in its group. They are unchanged. `rollback.sh` also has a one-process check on
a running Agent, for servers from before the mutation ledger only; it is unchanged, and
so is the capture of the panel's own service, which runs no package manager.

**Evidence.** `deploy/test-update-quiesce-capture.sh` covers the move and each refusal.
On December 23, 2026 the same functions ran once against real systemd, in a booted
Ubuntu 26.04 container (systemd 259) and a booted Debian 13 container (systemd 257),
with a stand-in main process in a unit made from `celikpanel-agent.service`, the real
SpamAssassin package installed under it, and the real Agent check. On both the package
left `gpg-agent` in the group; the published script refused; the corrected one refused
while the unit ran a program, while the lock was held and while the package manager was
busy, and otherwise moved the daemon and captured the one main process. The daemon kept
its PID and start time and still answered after the unit was stopped; the scope was
gone once the daemon ended.

**Not proven.** What the moved program does: a process whose parent is gone could
belong to work that neither the ledger nor the package manager check knows. It ran
before and runs on. The Agent still leaves such daemons in its group; only the update
moves them out. The whole update was checked once for
v0.1.0-beta.6, on Ubuntu 26.04 (December 23, 2026).
