#!/usr/bin/env python3
"""A1b measurement 2 (root, inside the disposable lab VM): how Apache's old
and new generation can be told apart across `systemctl reload apache2`
under load. A tight poller records the pid file's identity (inode, mtime ns)
and every child of the master with its /proc start time (clock ticks since
boot), against CLOCK_REALTIME and CLOCK_BOOTTIME. Per reload it reports the
pid file's change, the children whose start lies between the reload request
and the pid file's write (forked by the old generation in that window), the
gap between the last child started before the write and the write, and the
first child started after it.

Usage: m2.py <reloads> <label> [bad]  (bad: the reload is expected to fail)
"""
import os, subprocess, sys, time, json

PIDFILE = "/run/apache2/apache2.pid"
HZ = os.sysconf("SC_CLK_TCK")

def now():
    return time.clock_gettime_ns(time.CLOCK_REALTIME), time.clock_gettime_ns(time.CLOCK_BOOTTIME)

def pidstat():
    try:
        st = os.stat(PIDFILE)
        with open(PIDFILE) as f:
            pid = int(f.read().strip() or 0)
        return (st.st_ino, st.st_mtime_ns, pid)
    except (OSError, ValueError):
        return None

def children(master):
    out = {}
    for name in os.listdir("/proc"):
        if not name.isdigit():
            continue
        try:
            with open(f"/proc/{name}/stat") as f:
                data = f.read()
        except OSError:
            continue
        end = data.rfind(")")
        fields = data[end + 2:].split()
        if len(fields) < 20:
            continue
        if int(fields[1]) == master:
            out[int(name)] = int(fields[19])  # starttime, field 22
    return out

def one(label, idx, bad):
    s0 = pidstat()
    master = s0[2] if s0 else 0
    seen = {}  # pid -> (ticks, first seen realtime)
    wall0, boot0 = now()
    offset = wall0 - boot0  # realtime - boottime (ns)
    events = []
    t_end = time.time() + 6
    proc = None
    req_wall = None
    done_wall = None
    pid_change = None
    while time.time() < t_end:
        w, b = now()
        if proc is None and time.time() > t_end - 5:
            req_wall = w
            proc = subprocess.Popen(["systemctl", "reload", "apache2"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        if proc is not None and done_wall is None and proc.poll() is not None:
            done_wall = w
        s = pidstat()
        if pid_change is None and s != s0:
            pid_change = (w, s)
        for pid, ticks in children(master).items():
            if pid not in seen:
                seen[pid] = (ticks, w)
        time.sleep(0.001)
    if proc is not None and proc.poll() is None:
        proc.wait()
        done_wall = done_wall or now()[0]
    rc = proc.returncode if proc else None
    tick_ns = 10**9 // HZ
    res = {"label": label, "n": idx, "reload_exit": rc, "master": master,
           "request_ms": 0.0, "returned_ms": round((done_wall - req_wall) / 1e6, 1) if done_wall else None}
    s1 = pidstat()
    alive = os.path.exists(f"/proc/{master}") if master else False
    res["master_alive_after"] = alive
    res["pidfile_before"] = s0[:2] if s0 else None
    res["pidfile_after"] = s1[:2] if s1 else None
    if pid_change and s1 and s0 and s1[:2] != s0[:2]:
        t_pid = s1[1]  # mtime ns, realtime
        res["pidfile_inode_changed"] = s1[0] != s0[0]
        res["pidfile_write_ms_after_request"] = round((t_pid - req_wall) / 1e6, 1)
        res["pidfile_seen_ms_after_write"] = round((pid_change[0] - t_pid) / 1e6, 1)
        before, after, window = [], [], []
        for pid, (ticks, first) in seen.items():
            lo = offset + ticks * tick_ns
            hi = lo + tick_ns
            if hi <= t_pid:
                before.append((t_pid - hi, pid))
                if lo >= req_wall:
                    window.append(pid)
            elif lo >= t_pid:
                after.append((lo - t_pid, pid))
            else:
                window.append(pid)  # same tick as the write: ambiguous
        before.sort(); after.sort()
        res["children_started_between_request_and_write_or_same_tick"] = len(window)
        res["last_child_before_write_gap_ms"] = round(before[0][0] / 1e6, 1) if before else None
        res["first_child_after_write_ms"] = round(after[0][0] / 1e6, 1) if after else None
        # the rule: a worker counts as the new generation when its start tick
        # is not before the tick of the pid file's write
        write_tick = (t_pid - offset) // tick_ns
        res["rule_accepts_old"] = sum(1 for pid, (ticks, first) in seen.items()
                                     if ticks >= write_tick and offset + (ticks + 1) * tick_ns <= t_pid)
        res["rule_accepts_new"] = sum(1 for pid, (ticks, first) in seen.items() if ticks >= write_tick)
    else:
        res["pidfile_changed"] = False
    res["children_seen"] = len(seen)
    print(json.dumps(res), flush=True)
    return res

if __name__ == "__main__":
    n = int(sys.argv[1]); label = sys.argv[2]; bad = len(sys.argv) > 3
    for i in range(n):
        one(label, i, bad)
        time.sleep(1)
