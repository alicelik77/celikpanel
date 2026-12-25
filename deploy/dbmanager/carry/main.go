// Command carry takes the database tool's pinned release into a CelikPanel
// release build (docs/DBMANAGER-JOIN-DESIGN.md §E, slice S2a). It trusts
// nothing because of where it came from: every file it places comes from an
// internal/dbmanagerrelease Verify that passed against the committed pin and
// public key. It runs only at build time; nothing is fetched at install or
// update time.
//
//	carry fetch       download the pinned files into the cache, or verify
//	                  those already there (make dbmanager-fetch, and
//	                  make dbmanager-fetch-gh after gh downloaded them)
//	carry place       verify, then place the program, the licence texts, the
//	                  screens and the pin's values for the carrying build
//	carry check-built prove the built panel and Agent carry what was placed
//	carry clean       remove what place generated in the source tree
//
// Veritabanı aracının sabitlenmiş sürümünü CelikPanel sürüm derlemesine alır;
// yerleştirdiği her dosya başarılı bir doğrulamadan gelir.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/dbmanagerrelease"
)

// The CelikPanel-controlled copy of the tool's release files: the assets of
// the release tag carried-celikdbmanager-<version> of CelikPanel's own
// repository. The address is a default; the files are trusted only through
// Verify.
const (
	defaultFetchBase = "https://github.com/alicelik77/celikpanel/releases/download"
	carriedTagPrefix = "carried-celikdbmanager-"
	fetchTimeout     = 5 * time.Minute
)

type options struct {
	pin, key, files, cache, base string
	bin, thirdParty, screens     string
	values, panel, agent         string
}

func main() {
	if len(os.Args) < 2 {
		fail(errors.New("usage: carry fetch|place|check-built|clean [flags]"))
	}
	command := os.Args[1]
	var o options
	flags := flag.NewFlagSet("carry "+command, flag.ExitOnError)
	flags.StringVar(&o.pin, "pin", "deploy/dbmanager/PIN", "the pin")
	flags.StringVar(&o.key, "key", "deploy/dbmanager/signing-key.pem", "the tool's public key")
	flags.StringVar(&o.files, "files", "", "a folder holding the three release files (DBM_FILES)")
	flags.StringVar(&o.cache, "cache", "", "the cache folder (DBM_CACHE)")
	flags.StringVar(&o.base, "base", defaultFetchBase, "the address of the CelikPanel-controlled copy")
	flags.StringVar(&o.bin, "bin", "bin", "where the program is placed")
	flags.StringVar(&o.thirdParty, "third-party", "bin/dbmanager-third-party", "where the licence texts are placed")
	flags.StringVar(&o.screens, "screens", "cmd/panel/dbmanagerscreens", "where the screens are placed for the panel's embedding")
	flags.StringVar(&o.values, "values", "internal/dbmanagerpin/carried_values.go", "the generated values file")
	flags.StringVar(&o.panel, "panel", "bin/panel", "the built panel")
	flags.StringVar(&o.agent, "agent", "bin/agent", "the built Agent")
	if err := flags.Parse(os.Args[2:]); err != nil || flags.NArg() != 0 {
		fail(errors.New("unexpected arguments"))
	}
	var err error
	switch command {
	case "fetch":
		err = fetch(o)
	case "place":
		err = place(o)
	case "check-built":
		err = checkBuilt(o)
	case "clean":
		err = clean(o)
	default:
		err = fmt.Errorf("unknown command %q", command)
	}
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "carry: "+err.Error())
	os.Exit(1)
}

func readPinAndKey(o options) (dbmanagerrelease.Pin, []byte, error) {
	raw, err := os.ReadFile(o.pin)
	if err != nil {
		return dbmanagerrelease.Pin{}, nil, err
	}
	pin, err := dbmanagerrelease.ParsePin(raw)
	if err != nil {
		return dbmanagerrelease.Pin{}, nil, err
	}
	key, err := os.ReadFile(o.key)
	if err != nil {
		return dbmanagerrelease.Pin{}, nil, err
	}
	return pin, key, nil
}

// verified reads the three files from dir and verifies them.
func verified(pin dbmanagerrelease.Pin, key []byte, dir string) (*dbmanagerrelease.Release, error) {
	files, err := dbmanagerrelease.ReadFiles(pin, dir)
	if err != nil {
		return nil, err
	}
	return dbmanagerrelease.Verify(pin, key, files.Manifest, files.Signature, files.Archive)
}

// fetch downloads the three files into <cache>/<archive_sha256>/ over HTTPS
// and keeps them only when they verify. Files already there that verify are
// used as they are; files there that do not verify are left for a person.
func fetch(o options) error {
	pin, key, err := readPinAndKey(o)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(o.base, "https://") {
		return fmt.Errorf("the fetch address must be https: %s", o.base)
	}
	dir := dbmanagerrelease.FilesDir(pin, "", o.cache)
	if _, err := os.Lstat(dir); err == nil {
		if _, err := verified(pin, key, dir); err != nil {
			return fmt.Errorf("the cached files in %s do not verify (%v); remove that folder and run make dbmanager-fetch again", dir, err)
		}
		fmt.Printf("carry: the pinned database tool release %s is already in %s and verifies\n", pin.Version, dir)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(dir), ".fetch-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	client := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 5 {
			return errors.New("a redirect that is not https, or too many")
		}
		return nil
	}}
	ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
	defer cancel()
	for _, file := range []struct {
		name  string
		limit int64
	}{{pin.Archive, dbmanagerrelease.MaxArchive}, {pin.ManifestName(), dbmanagerrelease.MaxManifest}, {pin.SignatureName(), 64}} {
		address := strings.TrimSuffix(o.base, "/") + "/" + carriedTagPrefix + pin.Version + "/" + file.name
		if err := download(ctx, client, address, filepath.Join(work, file.name), file.limit); err != nil {
			return notDownloaded(address, err)
		}
	}
	if _, err := verified(pin, key, work); err != nil {
		return fmt.Errorf("the downloaded files do not verify; nothing was kept: %w", err)
	}
	other, err := keepFetched(work, dir, func(d string) error {
		_, err := verified(pin, key, d)
		return err
	})
	if err != nil {
		return err
	}
	if other {
		fmt.Printf("carry: another fetch kept the pinned database tool release %s in %s first; it verifies and is used\n", pin.Version, dir)
		return nil
	}
	fmt.Printf("carry: the pinned database tool release %s verified and is kept in %s\n", pin.Version, dir)
	return nil
}

// keepFetched moves the verified download in work to dir with one rename, so
// dir is never seen half-written. When the rename fails because dir appeared
// meanwhile (another fetch at the same time kept its own verified copy
// first), dir is verified in full and used, and work is left for the caller
// to remove; a folder there that does not verify stops the fetch with a
// sentence. A folder already in dir is never replaced. other is true when
// dir was kept by someone else.
func keepFetched(work, dir string, check func(string) error) (other bool, err error) {
	renameErr := os.Rename(work, dir)
	if renameErr == nil {
		return false, nil
	}
	if _, err := os.Lstat(dir); err != nil {
		return false, fmt.Errorf("the verified download could not be kept in %s: %v", dir, renameErr)
	}
	if err := check(dir); err != nil {
		return false, fmt.Errorf("%s appeared while this fetch ran and does not verify (%v); nothing was kept: remove that folder and run make dbmanager-fetch again", dir, err)
	}
	return true, nil
}

func download(ctx context.Context, client *http.Client, address, path string, limit int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("the server answered %s", resp.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return err
	}
	if int64(len(raw)) > limit {
		return fmt.Errorf("larger than its bound of %d bytes", limit)
	}
	return os.WriteFile(path, raw, 0o644)
}

// notDownloaded says what to do when the plain address gives no file. A
// private repository answers it "404 Not Found", as if nothing were there.
func notDownloaded(address string, err error) error {
	return fmt.Errorf("downloading %s: %w; this address needs no sign-in and answers only while the repository is public: run make dbmanager-fetch-gh, which uses your own gh sign-in (gh auth login), or set DBM_FILES to a folder that holds the release files", address, err)
}

// noFiles is the one sentence make dist prints when the release files are not
// there.
func noFiles(pin dbmanagerrelease.Pin, dir string) error {
	return fmt.Errorf("a release build carries the database tool %s and its files are not in %s: run make dbmanager-fetch-gh (with your gh sign-in) or make dbmanager-fetch to download and verify them, or set DBM_FILES to a folder that holds %s, %s and %s",
		pin.Version, dir, pin.Archive, pin.ManifestName(), pin.SignatureName())
}

// place verifies the release, then writes, each from the verified bytes only:
// the program (0755), the licence, release, source and notice texts, the
// screens folder for the panel's embedding, and the pin's values for the
// Agent's carrying build.
func place(o options) error {
	pin, key, err := readPinAndKey(o)
	if err != nil {
		return err
	}
	dir := dbmanagerrelease.FilesDir(pin, o.files, o.cache)
	r, err := verified(pin, key, dir)
	if dbmanagerrelease.Word(err) == dbmanagerrelease.FilesAbsent {
		return noFiles(pin, dir)
	}
	if err != nil {
		return err
	}
	if err := clean(o); err != nil {
		return err
	}
	if err := os.MkdirAll(o.bin, 0o755); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(o.bin, "celikdbmanager"), r.Program, 0o755); err != nil {
		return err
	}
	source := fmt.Sprintf("CelikDBManager %s, carried unmodified by this CelikPanel release.\n\nversion=%s\ncommit=%s\nsource=%s\narchive=%s\narchive_sha256=%s\nprogram_sha256=%s\n",
		pin.Version, pin.Version, pin.Commit, pin.Source, pin.Archive, pin.ArchiveSHA256, pin.ProgramSHA256)
	for name, raw := range map[string][]byte{"LICENSE": r.License, "RELEASE": r.Release, "THIRD-PARTY-NOTICES": r.Notices, "SOURCE": []byte(source)} {
		if err := writeFile(filepath.Join(o.thirdParty, name), raw, 0o644); err != nil {
			return err
		}
	}
	for _, s := range r.Screens {
		if err := writeFile(filepath.Join(o.screens, filepath.FromSlash(s.Path)), s.Data, 0o644); err != nil {
			return err
		}
	}
	values := fmt.Sprintf(`// Code generated by deploy/dbmanager/carry from deploy/dbmanager/PIN after the release verified; DO NOT EDIT.

//go:build celikpanel_dbmanager_carried

package dbmanagerpin

const (
	carriedVersion = %q
	carriedProgramSHA256 = %q
	carriedMemoryMaxMiB = %d
	carriedLargeAnswers = %d
)
`, pin.Version, pin.ProgramSHA256, pin.MemoryMaxMiB, pin.LargeAnswers)
	formatted, err := format.Source([]byte(values))
	if err != nil {
		return err
	}
	if err := writeFile(o.values, formatted, 0o644); err != nil {
		return err
	}
	fmt.Printf("carry: the database tool %s verified; program, licence texts, %d screens and the pin's values placed\n", pin.Version, len(r.Screens))
	return nil
}

// writeFile creates path and its folders, with mode set exactly whatever the
// umask (the double build runs under 022 and 077).
func writeFile(path string, raw []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, raw, mode); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}

// removeGenerated removes one generated path; a symbolic link there is
// refused, not followed.
func removeGenerated(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s is a symbolic link; remove it yourself", path)
	}
	return os.RemoveAll(path)
}

// clean removes what place generated: the program, the licence texts, the
// screens folder and the values file.
func clean(o options) error {
	for _, path := range []string{filepath.Join(o.bin, "celikdbmanager"), o.thirdParty, o.screens, o.values} {
		if err := removeGenerated(path); err != nil {
			return err
		}
	}
	return nil
}

// checkBuilt proves the carrying build took what place wrote: the placed
// program has the pin's checksum, the Agent holds the pin's program checksum
// (its carried values) and the panel holds every screen's bytes.
func checkBuilt(o options) error {
	pin, _, err := readPinAndKey(o)
	if err != nil {
		return err
	}
	program, err := os.ReadFile(filepath.Join(o.bin, "celikdbmanager"))
	if err != nil {
		return err
	}
	info, err := os.Stat(filepath.Join(o.bin, "celikdbmanager"))
	if err != nil || info.Mode().Perm() != 0o755 || sha256Hex(program) != pin.ProgramSHA256 {
		return fmt.Errorf("the placed program is not the pinned one, or not 0755")
	}
	agent, err := os.ReadFile(o.agent)
	if err != nil {
		return err
	}
	if !bytes.Contains(agent, []byte(pin.ProgramSHA256)) {
		return fmt.Errorf("%s does not carry the pin's values; it was not built with the carrying tag", o.agent)
	}
	panel, err := os.ReadFile(o.panel)
	if err != nil {
		return err
	}
	count := 0
	err = filepath.WalkDir(o.screens, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Contains(panel, raw) {
			return fmt.Errorf("%s does not embed the screen %s; it was not built with the carrying tag", o.panel, path)
		}
		count++
		return nil
	})
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("no screens were placed in %s", o.screens)
	}
	fmt.Printf("carry: %s carries the database tool %s and %s embeds its %d screens\n", o.agent, pin.Version, o.panel, count)
	return nil
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
