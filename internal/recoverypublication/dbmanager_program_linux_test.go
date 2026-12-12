//go:build linux

package recoverypublication

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The database tool's program slot (docs/DBMANAGER-JOIN-DESIGN.md E.1, E.6,
// D.8; slice S2a part F) and its P0.3 checkpoint drill
// (docs/RESILIENCE-CONTRACT.md P0.3): the program follows the candidate on an
// update and the snapshot on a return, across a SIGKILL at every checkpoint.

var publicationPoints = []string{"stage_file_written", "stage_ready", "intent_durable", "before_exchange",
	"exchange_done", "exchange_durable", "receipt_staged", "receipt_published", "receipt_durable"}

func addProgram(t *testing.T, root, raw string, mode os.FileMode) {
	t.Helper()
	write(t, filepath.Join(root, "bin", dbManagerProgram), []byte(raw), mode)
}

// programIs checks the installed program: absent when want is "", otherwise
// want's bytes in a 0755 root file with one link.
func programIs(t *testing.T, f fixture, want, when string) {
	t.Helper()
	path := filepath.Join(f.Root, "prefix/bin", dbManagerProgram)
	info, err := os.Lstat(path)
	if want == "" {
		if !os.IsNotExist(err) {
			t.Fatalf("%s: a program remains (%v)", when, err)
		}
		return
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o755 {
		t.Fatalf("%s: program missing or not a 0755 file: %v %v", when, info, err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != want {
		t.Fatalf("%s: program bytes %q, want %q", when, raw, want)
	}
}

func TestDBManagerProgramSlotNameIsTheSandboxProgram(t *testing.T) {
	if sitesandbox.DBManagerProgram != filepath.Join("/opt/celikpanel/bin", dbManagerProgram) {
		t.Fatalf("slot %q is not the program the units run, %q", dbManagerProgram, sitesandbox.DBManagerProgram)
	}
	if !managedAgentFile(dbManagerProgram) || !executableSlot(dbManagerProgram) {
		t.Fatal("the program is not a managed 0755 slot")
	}
}

// dbManagerPairs are the drill's snapshot and candidate programs ("" for
// none).
var dbManagerPairs = []struct{ name, snapshot, candidate string }{
	{"first-carrying-release", "", "new-program"},
	{"carrying-to-carrying", "old-program", "new-program"},
	{"carrying-to-release-without-it", "old-program", ""},
	{"same-program", "same-program", "same-program"},
}

// materialPoints are the checkpoints of the recovery material's preparation
// (material_linux.go), which a real update runs before its publications.
var materialPoints = []string{"material_file_written", "material_ready", "material_published", "material_durable"}

// TestDBManagerProgramFollowsCandidateAndSnapshotAtEveryCheckpoint is the
// drill on the older path (no recovery material, so the publications write
// the intent schema used without material): for each pair of snapshot and
// candidate programs, an update killed at each checkpoint and retried
// publishes exactly the candidate's program (0755, whatever its mode in the
// candidate) or none; a return killed at the same checkpoint and retried
// restores exactly the snapshot's bin, with or without the program. The
// owner's own extra file stays with the snapshot.
func TestDBManagerProgramFollowsCandidateAndSnapshotAtEveryCheckpoint(t *testing.T) {
	for _, c := range dbManagerPairs {
		for _, point := range append([]string{"complete"}, publicationPoints...) {
			t.Run(c.name+"/"+point, func(t *testing.T) {
				f := newFixture(t, "bin", "update")
				snap := filepath.Join(f.Root, "snapshots", f.Request.Snapshot)
				if c.snapshot != "" {
					addProgram(t, snap, c.snapshot, 0o755)
					addProgram(t, filepath.Join(f.Root, "prefix"), c.snapshot, 0o755)
				}
				if c.candidate != "" {
					addProgram(t, f.Request.CandidateRoot, c.candidate, 0o700)
				}
				f.Request.SnapshotManifest = checksumManifest(t, snap)
				f.Request.CandidateManifest = checksumManifest(t, f.Request.CandidateRoot)
				old := readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin"))
				if point != "complete" {
					crash(t, f, point)
				}
				if err := publish(f.Request, "update", f.config()); err != nil {
					t.Fatal(err)
				}
				programIs(t, f, c.candidate, "after the update")
				if i := readIntent(t, f); !readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin")).equal(i.After) {
					t.Fatal("update replay identity")
				}
				if raw, err := os.ReadFile(filepath.Join(f.Root, "prefix/bin/owner-helper")); err != nil || string(raw) != "owner-helper" {
					t.Fatal("owner extra was not kept")
				}
				f.marker(t, "rollback")
				f.Operation = "rollback"
				if point != "complete" {
					crash(t, f, point)
				}
				if err := publish(f.Request, "rollback", f.config()); err != nil {
					t.Fatal(err)
				}
				if got := readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin")); got.semantic() != old.semantic() {
					t.Fatal("the return did not restore the snapshot's exact bin")
				}
				programIs(t, f, c.snapshot, "after the return")
			})
		}
	}
}

// TestDBManagerProgramForwardCrashThenReturn: an update killed after its
// exchange, then returned without retrying the update, ends with the
// snapshot's bin (no program where the snapshot had none).
func TestDBManagerProgramForwardCrashThenReturn(t *testing.T) {
	for _, point := range []string{"intent_durable", "exchange_done", "receipt_durable"} {
		t.Run(point, func(t *testing.T) {
			f := newFixture(t, "bin", "update")
			addProgram(t, f.Request.CandidateRoot, "new-program", 0o755)
			f.Request.CandidateManifest = checksumManifest(t, f.Request.CandidateRoot)
			old := readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin"))
			crash(t, f, point)
			f.marker(t, "rollback")
			f.Operation = "rollback"
			if err := publish(f.Request, "rollback", f.config()); err != nil {
				t.Fatal(err)
			}
			if got := readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin")); got.semantic() != old.semantic() {
				t.Fatal("return after an interrupted update lost the snapshot's bin")
			}
			programIs(t, f, "", "after the return")
		})
	}
}

// TestDBManagerProgramOwnerEditBlocksReturn: a program changed after the
// update is the owner's evidence; the return refuses and keeps it.
func TestDBManagerProgramOwnerEditBlocksReturn(t *testing.T) {
	f := newFixture(t, "bin", "update")
	addProgram(t, f.Request.CandidateRoot, "new-program", 0o755)
	f.Request.CandidateManifest = checksumManifest(t, f.Request.CandidateRoot)
	if err := publish(f.Request, "update", f.config()); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(f.Root, "prefix/bin", dbManagerProgram)
	write(t, path, []byte("owner's program"), 0o755)
	f.marker(t, "rollback")
	f.Operation = "rollback"
	if err := publish(f.Request, "rollback", f.config()); err == nil {
		t.Fatal("owner's program overwritten")
	}
	if raw, err := os.ReadFile(path); err != nil || string(raw) != "owner's program" {
		t.Fatal("owner evidence lost")
	}
}

// TestDBManagerProgramMaterial: the material record (v3) binds the program
// in its target tree; its completion proof accepts the published bin and a
// return from material alone, the candidate gone, restores the snapshot's
// bin without the program, also after a SIGKILL.
func TestDBManagerProgramMaterial(t *testing.T) {
	f := newMaterialFixture(t)
	addProgram(t, f.Request.CandidateRoot, "new-program", 0o755)
	f.Request.CandidateManifest = checksumManifest(t, f.Request.CandidateRoot)
	prepareMaterial(t, f)
	raw, err := os.ReadFile(filepath.Join(materialPath(f), "material.json"))
	var record materialRecord
	if err != nil || decodeExact(raw, &record) != nil {
		t.Fatal(err)
	}
	if record.Resources[0].Target.entryMap()[dbManagerProgram].SHA != digest([]byte("new-program")) {
		t.Fatal("the material's target tree does not bind the program")
	}
	applyMaterial(t, f, "bin")
	applyMaterial(t, f, "web")
	programIs(t, f, "new-program", "after the material update")
	if err := os.Rename(f.Request.CandidateRoot, f.Request.CandidateRoot+".unavailable"); err != nil {
		t.Fatal(err)
	}
	f.marker(t, "rollback")
	f.Operation = "rollback"
	crash(t, f, "exchange_done")
	if err := publish(f.Request, "rollback", f.config()); err != nil {
		t.Fatal(err)
	}
	programIs(t, f, "", "after the material return")
	old := readTree(t, f.Root, filepath.Join(f.Root, "snapshots", f.Request.Snapshot, "bin"))
	if got := readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin")); got.semantic() != old.semantic() {
		t.Fatal("material return lost the snapshot's bin")
	}
}

// materialBindsProgram checks the prepared material's bin target: the
// candidate's program as a 0755 root slot, or none when want is "".
func materialBindsProgram(t *testing.T, f fixture, want string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(materialPath(f), "material.json"))
	var record materialRecord
	if err != nil || decodeExact(raw, &record) != nil {
		t.Fatalf("the material record cannot be read: %v", err)
	}
	e, ok := record.Resources[0].Target.entryMap()[dbManagerProgram]
	if want == "" {
		if ok {
			t.Fatal("the material's target tree holds a program the candidate does not carry")
		}
		return
	}
	if !ok || e.SHA != digest([]byte(want)) || e.Identity.Mode&0o7777 != 0o755 || e.Identity.UID != 0 || e.Identity.GID != 0 {
		t.Fatalf("the material's target tree does not bind the candidate's program as a 0755 root slot: %+v", e)
	}
}

// materialStep runs one publication of the real update path for one
// resource: killed by SIGKILL at point first (unless point is "complete"),
// then run again to its end. Each must have written a material intent, so the
// step proves it ran on the material path, not the older one.
func materialStep(t *testing.T, f fixture, resource, op, point string) {
	t.Helper()
	g := f
	g.Request.Resource = resource
	g.Operation = op
	if point != "complete" {
		crash(t, g, point)
	}
	if err := publish(g.Request, op, g.config()); err != nil {
		t.Fatalf("%s of %s after a kill at %s: %v", op, resource, point, err)
	}
	if i := readIntent(t, g); i.Schema != MaterialIntentSchema || i.MaterialSHA == "" {
		t.Fatalf("%s of %s did not run on the material path: intent schema %q", op, resource, i.Schema)
	}
}

// TestDBManagerProgramOnTheRealUpdatePathAtEveryCheckpoint is the drill on
// the path a real update runs (update.sh writes recovery material v3 before
// it applies): for each pair, the material is prepared and binds the
// candidate's program; the bin and then the web publication are each killed
// at the checkpoint and run again; then, with the candidate release gone (the
// return reads the material alone), the bin and web returns are each killed
// at the same checkpoint and run again. After the update the program is
// exactly the candidate's (or none); after the return the bin and web trees
// are exactly the snapshot's, with or without the program.
func TestDBManagerProgramOnTheRealUpdatePathAtEveryCheckpoint(t *testing.T) {
	for _, c := range dbManagerPairs {
		for _, point := range append([]string{"complete"}, publicationPoints...) {
			t.Run(c.name+"/"+point, func(t *testing.T) {
				f := newMaterialFixture(t)
				snap := filepath.Join(f.Root, "snapshots", f.Request.Snapshot)
				if c.snapshot != "" {
					addProgram(t, snap, c.snapshot, 0o755)
					addProgram(t, filepath.Join(f.Root, "prefix"), c.snapshot, 0o755)
				}
				if c.candidate != "" {
					// The update's preparation stages the program 0755
					// (bootstrap-prebuilt-update.sh), as here.
					addProgram(t, f.Request.CandidateRoot, c.candidate, 0o755)
				}
				f.Request.SnapshotManifest = checksumManifest(t, snap)
				f.Request.CandidateManifest = checksumManifest(t, f.Request.CandidateRoot)
				oldBin := readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin"))
				oldWeb := readTree(t, f.Root, filepath.Join(f.Root, "prefix/web"))
				prepareMaterial(t, f)
				materialBindsProgram(t, f, c.candidate)

				materialStep(t, f, "bin", "update", point)
				materialStep(t, f, "web", "update", point)
				programIs(t, f, c.candidate, "after the update")
				bin := f
				bin.Request.Resource, bin.Operation = "bin", "update"
				if i := readIntent(t, bin); !readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin")).equal(i.After) {
					t.Fatal("the updated bin is not the intent's after tree")
				}
				if raw, err := os.ReadFile(filepath.Join(f.Root, "prefix/bin/owner-helper")); err != nil || string(raw) != "owner-helper" {
					t.Fatal("owner extra was not kept")
				}

				if err := os.Rename(f.Request.CandidateRoot, f.Request.CandidateRoot+".unavailable"); err != nil {
					t.Fatal(err)
				}
				f.marker(t, "rollback")
				materialStep(t, f, "bin", "rollback", point)
				materialStep(t, f, "web", "rollback", point)
				if got := readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin")); got.semantic() != oldBin.semantic() {
					t.Fatal("the return did not restore the snapshot's exact bin")
				}
				if got := readTree(t, f.Root, filepath.Join(f.Root, "prefix/web")); got.semantic() != oldWeb.semantic() {
					t.Fatal("the return did not restore the snapshot's exact web")
				}
				programIs(t, f, c.snapshot, "after the return")
			})
		}
	}
}

// TestDBManagerProgramMaterialPreparationKilledAtEveryPoint: the first
// carrying release's update killed at each point of the material's
// preparation. Before the material is published the kill leaves no material
// (the reader answers absent, so nothing can be published from it); after,
// the published material reads whole. Preparing again, the material binds
// the candidate's program, the update publishes it, and the return from the
// material alone leaves no program.
func TestDBManagerProgramMaterialPreparationKilledAtEveryPoint(t *testing.T) {
	for _, point := range materialPoints {
		t.Run(point, func(t *testing.T) {
			f := newMaterialFixture(t)
			addProgram(t, f.Request.CandidateRoot, "new-program", 0o755)
			f.Request.CandidateManifest = checksumManifest(t, f.Request.CandidateRoot)
			oldBin := readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin"))
			g := f
			g.Operation = "material"
			crash(t, g, point)
			m, err := readMaterial(f.Request.Snapshot, f.config())
			if m != nil {
				m.close()
			}
			published := point == "material_published" || point == "material_durable"
			if published && err != nil || !published && !errors.Is(err, ErrMaterialAbsent) {
				t.Fatalf("after a kill at %s the material reads %v", point, err)
			}
			programIs(t, f, "", "after the killed preparation")
			prepareMaterial(t, f)
			materialBindsProgram(t, f, "new-program")
			materialStep(t, f, "bin", "update", "complete")
			materialStep(t, f, "web", "update", "complete")
			programIs(t, f, "new-program", "after the update")
			if err := os.Rename(f.Request.CandidateRoot, f.Request.CandidateRoot+".unavailable"); err != nil {
				t.Fatal(err)
			}
			f.marker(t, "rollback")
			materialStep(t, f, "bin", "rollback", "complete")
			materialStep(t, f, "web", "rollback", "complete")
			programIs(t, f, "", "after the return")
			if got := readTree(t, f.Root, filepath.Join(f.Root, "prefix/bin")); got.semantic() != oldBin.semantic() {
				t.Fatal("the return did not restore the snapshot's exact bin")
			}
		})
	}
}

// TestDBManagerProgramMaterialCompletion: the completion proof reads the
// installed program as part of the bound target and refuses one changed.
func TestDBManagerProgramMaterialCompletion(t *testing.T) {
	for _, edit := range []bool{false, true} {
		name := "unchanged"
		if edit {
			name = "changed"
		}
		t.Run(name, func(t *testing.T) {
			f := newMaterialFixture(t)
			addProgram(t, f.Request.CandidateRoot, "new-program", 0o755)
			f.Request.CandidateManifest = checksumManifest(t, f.Request.CandidateRoot)
			prepareMaterial(t, f)
			applyMaterial(t, f, "bin")
			applyMaterial(t, f, "web")
			materialCompletionPhase(t, f, "completion")
			if edit {
				write(t, filepath.Join(f.Root, "prefix/bin", dbManagerProgram), []byte("changed"), 0o755)
			}
			c := f.config()
			c.stopped = func() error { t.Fatal("readonly proof requested stopped services"); return nil }
			err := verifyInstalledCompletion(f.Request.Snapshot, c)
			if edit != (err != nil) {
				t.Fatalf("edit=%t: %v", edit, err)
			}
		})
	}
}
