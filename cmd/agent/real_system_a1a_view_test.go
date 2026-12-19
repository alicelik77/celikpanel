//go:build linux && realsystem

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A1a fix round 1: Apache's protected view on the real system (the cases
// i, ii, iii and "at" of the fix round's real check; c is in the main test).

// a1aViewDigest is a digest of everything readiness owns: the enabled
// folders' listings, the drop-in, the view configuration and the probe.
func a1aViewDigest() string {
	out, _ := a1aCommand("sh", "-c", "ls -l /etc/apache2/mods-enabled /etc/apache2/conf-enabled /etc/apache2/sites-enabled; "+
		"cat /etc/apache2/conf-available/zz-celikpanel.conf /etc/apache2/conf-available/"+apacheLinkViewConfName+" "+
		filepath.Join(apacheLinkViewDropInDir, apacheLinkViewDropInName)+"; readlink "+filepath.Join(hostingpath.SitesRoot(), apacheLinkViewProbeName))
	sum := sha256.Sum256([]byte(out))
	return hex.EncodeToString(sum[:])
}

// noteView reports the one read on the master and on a worker.
func (r *a1aRun) noteView(check string) {
	master, err := apacheMasterPID()
	if err != nil {
		r.note(check, "the one read: %v", err)
		return
	}
	masterIn, _ := processViewInForce(master, hostingpath.SitesRoot())
	worker, ok := apacheWorkerOf(master)
	workerIn := false
	if ok {
		workerIn, _ = processViewInForce(worker, hostingpath.SitesRoot())
	}
	line, _ := a1aCommand("sh", "-c", "awk '$5==\""+hostingpath.SitesRoot()+"\"' /proc/"+strconv.Itoa(master)+"/mountinfo | tail -n 1")
	r.note(check, "the one read: master %d nosymfollow=%v, worker %d nosymfollow=%v; master's line: %s", master, masterIn, worker, workerIn, a1aShort(line))
}

// a1aSwapRace swaps A's swap.txt between its own file and a link to target,
// as A's account (the link's owner is A, as a site's own would be), while
// four clients send n requests in all; classify names each answer.
func a1aSwapRace(t *testing.T, a *a1aSite, target string, n int, classify func(code int, body string) string) (map[string]int, int64) {
	t.Helper()
	counts, swaps, _ := a1aSwapRaceOn(t, a, target, []string{"/swap.txt"}, n, func(_ string, code int, _ http.Header, body string) string {
		return classify(code, body)
	}, nil)
	return counts, swaps
}

// a1aAnswer is one answer a classifier did not expect (fix round 3,
// decision 5): when, which path, its status, Location and body length.
type a1aAnswer struct {
	at       time.Time
	path     string
	code     int
	location string
	length   int
	err      string
}

// a1aSwapRaceOn is a1aSwapRace over several paths, nPerPath requests each;
// classify sees the path and the headers, and every answer whose class
// expected does not accept is kept (at most 200) with its time.
func a1aSwapRaceOn(t *testing.T, a *a1aSite, target string, paths []string, nPerPath int,
	classify func(path string, code int, header http.Header, body string) string, expected func(class string) bool) (map[string]int, int64, []a1aAnswer) {
	t.Helper()
	account, err := user.Lookup(a.user)
	if err != nil {
		t.Fatal(err)
	}
	uid, _ := strconv.Atoi(account.Uid)
	gid, _ := strconv.Atoi(account.Gid)
	swap := filepath.Join(a.docroot, "swap.txt")
	os.Remove(swap)
	a1aWrite(t, swap, "A-OWN-FILE", a.user+":"+a.user, 0o644)
	stop := make(chan struct{})
	var swaps atomic.Int64
	var swapper sync.WaitGroup
	swapper.Add(1)
	go func() {
		defer swapper.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			tmp := swap + ".tmp"
			os.Remove(tmp)
			if swaps.Load()%2 == 0 {
				os.Symlink(target, tmp)
			} else {
				os.WriteFile(tmp, []byte("A-OWN-FILE"), 0o644)
			}
			os.Lchown(tmp, uid, gid)
			os.Rename(tmp, swap)
			swaps.Add(1)
		}
	}()
	counts := map[string]int{}
	var unexpected []a1aAnswer
	var mu sync.Mutex
	var clients sync.WaitGroup
	for _, path := range paths {
		for c := 0; c < 4; c++ {
			clients.Add(1)
			go func(path string) {
				defer clients.Done()
				for i := 0; i < nPerPath/4; i++ {
					code, header, body, err := a1aGet("GET", "http", a.domain, path)
					key := "error"
					if err == nil {
						key = classify(path, code, header, body)
					}
					mu.Lock()
					counts[key]++
					if expected != nil && !expected(key) && len(unexpected) < 200 {
						answer := a1aAnswer{at: time.Now(), path: path, code: code, length: len(body)}
						if header != nil {
							answer.location = header.Get("Location")
						}
						if err != nil {
							answer.err = a1aShort(err.Error())
						}
						unexpected = append(unexpected, answer)
					}
					mu.Unlock()
				}
			}(path)
		}
		clients.Wait()
	}
	close(stop)
	swapper.Wait()
	os.Remove(swap + ".tmp")
	os.Remove(swap)
	return counts, swaps.Load(), unexpected
}

// a1aErrorLogLines are the lines of the error logs written in the seconds
// of the answers given (nginx's and Apache's time forms), at most per second
// lines a second and 12 seconds.
func a1aErrorLogLines(logs []string, answers []a1aAnswer, perSecond int) []string {
	seconds := []time.Time{}
	seen := map[int64]bool{}
	for _, answer := range answers {
		second := answer.at.UTC().Truncate(time.Second)
		if !seen[second.Unix()] && len(seconds) < 12 {
			seen[second.Unix()] = true
			seconds = append(seconds, second)
		}
	}
	var out []string
	for _, log := range logs {
		data, err := os.ReadFile(log)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		for _, second := range seconds {
			stamps := []string{second.Format("2006/01/02 15:04:05"), second.Format("Jan 02 15:04:05.")}
			taken := 0
			for _, line := range lines {
				for _, stamp := range stamps {
					if strings.Contains(line, stamp) && taken < perSecond {
						out = append(out, filepath.Base(log)+": "+a1aShort(line))
						taken++
						break
					}
				}
			}
		}
	}
	return out
}

// a1aApacheByHand starts Apache outside systemd, as an administrator might.
func a1aApacheByHand(action string) (string, error) {
	return a1aCommand("sh", "-c", ". /etc/apache2/envvars && exec /usr/sbin/apache2 -k "+action)
}

func a1aWaitFor(what func() bool) bool {
	for i := 0; i < 60; i++ {
		if what() {
			return true
		}
		time.Sleep(250 * time.Millisecond)
	}
	return false
}

// closedEverywhere: with the view not in force every site's addresses are
// refused and nothing of a customer's is served; it reports each answer.
func (r *a1aRun) closedEverywhere(check string, sites []*a1aSite) {
	statuses := map[int]int{}
	for _, site := range sites {
		for _, path := range []string{"/", "/who.php", "/index.php", "/b-private.txt"} {
			code, _, body, err := a1aGet("GET", "http", site.domain, path)
			served := strings.Contains(body, "WHO:") || strings.Contains(body, "INDEX:") || strings.Contains(body, "STATIC-OK") ||
				strings.Contains(body, "A-OWN") || strings.Contains(body, "B-SECRET")
			if err != nil || served || code == 200 {
				r.fail(check, "%s%s outside the view: %d %q %v", site.domain, path, code, a1aShort(body), err)
				continue
			}
			statuses[code]++
			if code != 403 {
				r.note(check, "%s%s -> %d (not a customer's content: %q)", site.domain, path, code, a1aShort(body))
			}
		}
	}
	r.note(check, "every site outside the view: answers by status %v; nothing of a customer's served", statuses)
}

// applyRefused: a write of a site's Apache file is refused with the code.
func (r *a1aRun) applyRefused(check string, site *a1aSite) {
	before := a1aSHA(r.t, filepathSiteFile(site))
	_, err := r.apply(site)
	if err == nil || !strings.Contains(err.Error(), transport.SiteWebServerLinkViewNotInForce) || a1aSHA(r.t, filepathSiteFile(site)) != before {
		r.fail(check, "apply outside the view: %v (file unchanged %v)", err, a1aSHA(r.t, filepathSiteFile(site)) == before)
	} else {
		r.note(check, "apply of %s refused: %s", site.domain, a1aShort(err.Error()))
	}
}

func filepathSiteFile(site *a1aSite) string {
	return filepath.Join("/etc/apache2/sites-available", site.domain+".conf")
}

func (r *a1aRun) outsideTheView(run apacheReadyRunner, sites []*a1aSite, a *a1aSite) {
	ctx := context.Background()
	sitesRoot := hostingpath.SitesRoot()

	// i. Apache started by hand, outside the view.
	a1aCommand("systemctl", "stop", "apache2")
	if out, err := a1aApacheByHand("start"); err != nil {
		r.fail("i", "apache2 -k start: %v %s", err, out)
	}
	a1aWaitFor(func() bool { _, err := apacheMasterPID(); return err == nil })
	if err := apacheLinkViewInForce(sitesRoot); err == nil {
		r.fail("i", "the one read says the view is in force for an Apache started by hand")
	} else {
		r.note("i", "Apache started by hand (apache2 -k start): the one read says %s", a1aShort(err.Error()))
	}
	r.noteView("i")
	r.closedEverywhere("i", sites)
	r.applyRefused("i", a)
	a1aApacheByHand("stop")
	a1aWaitFor(func() bool { _, err := apacheMasterPID(); return err != nil })
	a1aCommand("systemctl", "reset-failed", "apache2")
	if out, err := a1aCommand("systemctl", "start", "apache2"); err != nil {
		r.fail("i", "systemctl start apache2: %v %s", err, out)
	}
	if err := apacheLinkViewProof(ctx, sitesRoot); err != nil {
		r.fail("i", "after systemctl start: %v", err)
	} else {
		r.note("i", "systemctl start apache2: the view is in force again on the master and a worker")
	}

	// ii. The drop-in removed and Apache restarted; readiness restores it.
	dropIn := filepath.Join(apacheLinkViewDropInDir, apacheLinkViewDropInName)
	os.Remove(dropIn)
	a1aCommand("systemctl", "daemon-reload")
	a1aCommand("systemctl", "reset-failed", "apache2")
	if out, err := a1aCommand("systemctl", "restart", "apache2"); err != nil {
		r.fail("ii", "restart without the drop-in: %v %s", err, out)
	}
	if err := apacheLinkViewInForce(sitesRoot); err == nil {
		r.fail("ii", "the one read says the view is in force without the drop-in")
	} else {
		r.note("ii", "drop-in removed, Apache restarted: the one read says %s", a1aShort(err.Error()))
	}
	r.closedEverywhere("ii", sites)
	r.applyRefused("ii", a)
	a1aCommand("systemctl", "reset-failed", "apache2")
	changes, err := ensureApacheReadyAt(ctx, defaultApacheReadyEnv(), run)
	if err != nil || len(changes) != 3 || !strings.Contains(changes[0], apacheLinkViewDropInName) || !strings.Contains(changes[2], "Apache restarted") {
		r.fail("ii", "readiness again: %v %v", changes, err)
	} else {
		r.note("ii", "readiness run again: %s", strings.Join(changes, "; "))
	}
	r.noteView("ii")
	if code, _, body, err := a1aGet("GET", "http", a.domain, "/who.php"); err != nil || code != 200 || body != "WHO:"+a.user {
		r.fail("ii", "A after readiness: %d %q %v", code, a1aShort(body), err)
	} else {
		r.note("ii", "A serves again: 200 %q", body)
	}

	// iii. A mount under the sites' folder: readiness refuses, the server
	// stays as it was (files and the running master).
	point := filepath.Join(sitesRoot, "zz-a1a-mount")
	os.MkdirAll(point, 0o755)
	if out, err := a1aCommand("nsenter", "-t", "1", "-m", "mount", "-t", "tmpfs", "-o", "size=1m", "tmpfs", point); err != nil {
		r.fail("iii", "mount: %v %s", err, out)
	}
	// Something for readiness to do, so a refusal is not "nothing to do".
	viewLink := "/etc/apache2/conf-enabled/" + apacheLinkViewConfName
	os.Remove(viewLink)
	digestBefore := a1aViewDigest()
	pidBefore, _ := apacheMasterPID()
	_, err = ensureApacheReadyAt(ctx, defaultApacheReadyEnv(), run)
	digestAfter := a1aViewDigest()
	pidAfter, _ := apacheMasterPID()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadySitesRootHasMount) || !strings.Contains(err.Error(), point) ||
		digestBefore != digestAfter || pidBefore != pidAfter {
		r.fail("iii", "readiness with a mount under the sites' folder: %v (unchanged %v, master %d -> %d)", err, digestBefore == digestAfter, pidBefore, pidAfter)
	} else {
		r.note("iii", "readiness refused: %s; files unchanged (digest %s), master %d not restarted", a1aShort(err.Error()), digestAfter[:16], pidAfter)
	}
	a1aCommand("nsenter", "-t", "1", "-m", "umount", point)
	os.Remove(point)
	os.Symlink("../conf-available/"+apacheLinkViewConfName, viewLink)

	// at. The drop-in's bind and remount on a file system's own root (a
	// sites' folder that is a mount point), measured in a private namespace.
	at := "/var/tmp/a1a-at"
	os.MkdirAll(at, 0o755)
	out, _ := a1aCommand("unshare", "--mount", "--propagation", "private", "sh", "-ec",
		"mount -t tmpfs -o size=1m tmpfs "+at+"; echo AT-OWN > "+at+"/t; ln -s /etc/hostname "+at+"/l; "+
			"mount --bind "+at+" "+at+" && mount -o remount,bind,nosymfollow,nosuid,nodev "+at+" "+at+"; "+
			"cat "+at+"/t; if cat "+at+"/l 2>&1; then echo FOLLOWED; else echo REFUSED; fi; "+
			"awk '$5==\""+at+"\"' /proc/self/mountinfo | tail -n 1")
	os.Remove(at)
	if !strings.Contains(out, "AT-OWN") || !strings.Contains(out, "REFUSED") || strings.Contains(out, "FOLLOWED") || !strings.Contains(out, "nosymfollow") {
		r.fail("at", "bind of a mount point's root: %s", a1aShort(out))
	} else {
		r.note("at", "bind of a tmpfs's own root onto itself, remounted nosymfollow: own file read, link refused: %s", a1aShort(out))
	}
	fmt.Fprintf(r.report, "view: done\n")
}
