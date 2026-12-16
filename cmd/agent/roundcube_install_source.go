package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"
)

// Which Roundcube a fresh install takes (bag 1, 16 December 2026). On 15
// December a new server installed the pinned 1.6.20 and offered "Update to
// 1.6.22" the same minute; Roundcube's point releases are mostly security
// fixes, so a new server started with known holes. A fresh install now takes
// the newest stable release on the pin's line, chosen by the update's own rule
// (roundcubeReleaseChoice: no draft, no pre-release, no other line) and
// verified by the update's own verifier (verifyRoundcubeRelease, the pinned
// signing key). The pin stays the floor and the only fallback: when the list,
// the newer archive or its signature cannot be fetched, or the signature does
// not verify, the pinned archive is installed with its pinned checksum, and the
// reason goes to the Agent's log. The update notice then says that a newer
// release exists.
//
// Yeni bir Roundcube kurulumu hangi sürümü alır: sabitlenmiş sürümün
// hattındaki en yeni kararlı yayın, güncellemenin kuralıyla seçilir (taslak,
// ön sürüm ve başka hat yok) ve güncellemenin doğrulayıcısıyla (sabitlenmiş
// imza anahtarı) doğrulanır. Sabitlenmiş sürüm alt sınır ve tek yedek yoldur:
// liste, yeni arşiv ya da imzası alınamazsa veya imza doğrulanmazsa
// sabitlenmiş arşiv sabitlenmiş özetiyle kurulur; neden Agent günlüğüne
// yazılır. Güncelleme bildirimi sonra daha yeni bir yayın olduğunu söyler.

// roundcubeInstallCandidateBound bounds the newer archive and its signature
// together, so that the pinned fallback keeps its own time.
const roundcubeInstallCandidateBound = 3 * time.Minute

type roundcubeInstallOps struct {
	releases func(ctx context.Context) ([]byte, error)
	download func(ctx context.Context, url string, limit int64, w io.Writer) error
	verify   func(archive io.Reader, signature []byte) error
	logf     func(format string, args ...any)
}

func hostRoundcubeInstallOps() roundcubeInstallOps {
	return roundcubeInstallOps{
		releases: func(ctx context.Context) ([]byte, error) {
			// Read again, not from the six-hour copy: the update check that
			// follows the install then reads the same list.
			body, _, err := roundcubeFetchReleases(ctx, true)
			return body, err
		},
		download: roundcubeDownload,
		verify:   verifyRoundcubeRelease,
		logf:     log.Printf,
	}
}

// roundcubeInstallSource gives a fresh install its sources; the
// disposable-VM evidence replaces it to install an older pinned release first.
var roundcubeInstallSource = hostRoundcubeInstallOps

// roundcubeInstallCandidate is the newest stable release on the pin's line
// when it is above the pin; otherwise "" and, when the list could not be
// read, the reason.
func roundcubeInstallCandidate(ctx context.Context, ops roundcubeInstallOps, pin string) (string, string) {
	body, err := ops.releases(ctx)
	if err != nil {
		return "", fmt.Sprintf("Roundcube's release list could not be read (%v)", err)
	}
	onLine, _, err := roundcubeReleaseChoice(body, pin)
	if err != nil {
		return "", err.Error()
	}
	if onLine == "" || !roundcubeVersionLess(pin, onLine) {
		return "", ""
	}
	return onLine, ""
}

func rewindRoundcubeArchive(archive *os.File) error {
	if err := archive.Truncate(0); err != nil {
		return err
	}
	_, err := archive.Seek(0, io.SeekStart)
	return err
}

// fetchRoundcubeInstallArchive leaves in archive the release a fresh install
// unpacks and returns its version: the newest signed release on the pin's
// line, or the pinned release with its pinned checksum.
func fetchRoundcubeInstallArchive(ctx context.Context, ops roundcubeInstallOps, archive *os.File) (string, error) {
	pin := roundcubeVersion
	candidate, why := roundcubeInstallCandidate(ctx, ops, pin)
	if candidate != "" {
		err := fetchSignedRoundcubeArchive(ctx, ops, candidate, archive)
		if err == nil {
			ops.logf("roundcube install: Roundcube %s, the newest release on the %s line, verified with Roundcube's signing key", candidate, roundcubeLine(pin))
			return candidate, nil
		}
		why = err.Error()
	}
	if why != "" {
		ops.logf("roundcube install: %s; installing the pinned Roundcube %s instead", why, pin)
	}
	if err := rewindRoundcubeArchive(archive); err != nil {
		return "", err
	}
	if err := fetchPinnedRoundcubeArchive(ctx, ops, pin, archive); err != nil {
		return "", err
	}
	return pin, nil
}

// fetchSignedRoundcubeArchive downloads a newer release and its signature
// and accepts it only when the signature verifies and the archive says it is
// that release.
func fetchSignedRoundcubeArchive(ctx context.Context, ops roundcubeInstallOps, version string, archive *os.File) error {
	ctx, cancel := context.WithTimeout(ctx, roundcubeInstallCandidateBound)
	defer cancel()
	if err := rewindRoundcubeArchive(archive); err != nil {
		return err
	}
	if err := ops.download(ctx, roundcubeReleaseURL(version, ""), roundcubeMaxSize, archive); err != nil {
		return fmt.Errorf("Roundcube %s could not be downloaded (%v)", version, err)
	}
	var signature bytes.Buffer
	if err := ops.download(ctx, roundcubeReleaseURL(version, ".asc"), roundcubeSignatureMax, &signature); err != nil {
		return fmt.Errorf("the signature of Roundcube %s could not be downloaded (%v)", version, err)
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err := ops.verify(archive, signature.Bytes()); err != nil {
		return fmt.Errorf("REFUSED Roundcube %s: its signature did not verify (%v), so it was not installed", version, err)
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return err
	}
	got, err := roundcubeArchiveVersion(archive)
	if err != nil {
		return fmt.Errorf("REFUSED Roundcube %s: its version could not be read from the signed archive (%v), so it was not installed", version, err)
	}
	if got != version {
		return fmt.Errorf("REFUSED Roundcube %s: the signed archive says it is %q, so it was not installed", version, got)
	}
	return nil
}

// fetchPinnedRoundcubeArchive is the install as it was before: the pinned
// release, accepted only with the pinned SHA-256.
func fetchPinnedRoundcubeArchive(ctx context.Context, ops roundcubeInstallOps, pin string, archive *os.File) error {
	h := sha256.New()
	if err := ops.download(ctx, roundcubeReleaseURL(pin, ""), roundcubeMaxSize, io.MultiWriter(archive, h)); err != nil {
		return fmt.Errorf("download failed: %v", err)
	}
	if hex.EncodeToString(h.Sum(nil)) != roundcubeSHA256 {
		return errors.New("checksum mismatch — download discarded")
	}
	return nil
}

// roundcubeArchiveVersion reads the version a release archive says it is,
// from its one program/include/iniset.php, without unpacking anything.
func roundcubeArchiveVersion(r io.Reader) (string, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return "", err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	version, copies := "", 0
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		_, rest, ok := strings.Cut(strings.TrimPrefix(header.Name, "./"), "/")
		if !ok || rest != "program/include/iniset.php" {
			continue
		}
		copies++
		if !header.FileInfo().Mode().IsRegular() {
			return "", errors.New("program/include/iniset.php is not a regular file")
		}
		data, err := io.ReadAll(io.LimitReader(tr, 1<<20+1))
		if err != nil {
			return "", err
		}
		if len(data) > 1<<20 {
			return "", errors.New("program/include/iniset.php is too large")
		}
		match := roundcubeVersionDefine.FindSubmatch(data)
		if match == nil {
			return "", errors.New("program/include/iniset.php does not say the version")
		}
		version = string(match[1])
	}
	if copies != 1 {
		return "", fmt.Errorf("the archive holds %d copies of program/include/iniset.php", copies)
	}
	return version, nil
}
