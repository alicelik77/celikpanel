package dbmanagerrelease

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Files are the three release files a build reads.
type Files struct {
	Archive, Manifest, Signature []byte
}

// DefaultCacheName is the cache folder under the builder's home
// (Makefile DBM_CACHE): one sub-folder per archive checksum.
const DefaultCacheName = ".cache/celikpanel-dbmanager"

// FilesDir is where a build reads the release files: the folder given
// (DBM_FILES), or the cache's sub-folder named by the pinned archive checksum.
func FilesDir(pin Pin, explicit, cache string) string {
	if explicit != "" {
		return explicit
	}
	if cache == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "/nonexistent"
		}
		cache = filepath.Join(home, DefaultCacheName)
	}
	return filepath.Join(cache, pin.ArchiveSHA256)
}

// ReadFiles reads the archive, the manifest and the signature from dir, each
// a regular file within its bound. FilesAbsent when any of them is not there;
// FilesUnreadable for anything else. Reading is not trusting: only Verify
// decides.
func ReadFiles(pin Pin, dir string) (Files, error) {
	var f Files
	for _, file := range []struct {
		name  string
		limit int64
		into  *[]byte
	}{
		{pin.Archive, MaxArchive, &f.Archive},
		{pin.ManifestName(), MaxManifest, &f.Manifest},
		{pin.SignatureName(), 64, &f.Signature},
	} {
		raw, err := readBounded(filepath.Join(dir, file.name), file.limit)
		if errors.Is(err, fs.ErrNotExist) {
			return Files{}, refuse(FilesAbsent, "%s is not in %s", file.name, dir)
		}
		if err != nil {
			return Files{}, refuse(FilesUnreadable, "%s in %s: %v", file.name, dir, err)
		}
		*file.into = raw
	}
	return f, nil
}

func readBounded(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	if info.Size() > limit {
		return nil, errors.New("larger than its bound")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limit {
		return nil, errors.New("larger than its bound")
	}
	return raw, nil
}
