package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Node.js runtime management — roadmap 3A. Official tarballs are installed
// side by side under runtimesBaseDir so every project picks its own version
// (no nvm, no external tooling — single-binary constitution). Downloads are
// verified against the official SHASUMS256.txt before extraction, and that
// list is used only when its publisher's signature verifies against a Node.js
// releaser key pinned in this program (D-054); an unverifiable download is
// discarded, never installed.
//
// Node.js runtime yönetimi — yol haritası 3A. Resmi tarball'lar
// runtimesBaseDir altında yan yana kurulur; her proje kendi sürümünü seçer
// (nvm yok, dış araç yok — tek-binary anayasası). İndirmeler açılmadan önce
// resmi SHASUMS256.txt ile doğrulanır; o liste de yalnız yayımcısının imzası
// programa sabitlenmiş bir Node.js yayımcı anahtarıyla doğrulanınca kullanılır
// (D-054); doğrulanamayan indirme kurulmaz, atılır.

var runtimesBaseDir = func() string {
	if d := os.Getenv("CELIKPANEL_RUNTIMES_DIR"); d != "" {
		return d
	}
	return "/opt/celikpanel/runtimes"
}()

var nodeVersionRe = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

type NodeVersionsResponse = transport.NodeVersionsResponse

// ListNodeVersions reports what is actually on disk — never a wish list.
// ListNodeVersions, gerçekten diskte olanı bildirir — asla bir dilek listesi değil.
func (a *Agent) ListNodeVersions(_ *transport.Empty, resp *NodeVersionsResponse) error {
	resp.Installed = installedNodeVersions()
	// Numeric, newest first. sort.Strings was a real bug here: lexically
	// "24.18.0" < "9.9.9", so the version pickers listed a two-digit major
	// below a single-digit one.
	// Sayısal, en yeni önce. sort.Strings burada gerçek bir hataydı: sözlükte
	// "24.18.0" < "9.9.9" olduğundan sürüm seçiciler iki basamaklı major'ı
	// tek basamaklının altında listeliyordu.
	sort.SliceStable(resp.Installed, func(i, j int) bool {
		return versionLess(resp.Installed[j], resp.Installed[i])
	})

	if out, err := exec.Command("node", "--version").Output(); err == nil {
		resp.SystemVersion = strings.TrimPrefix(strings.TrimSpace(string(out)), "v")
	}
	return nil
}

// installedNodeVersions lists the versions whose binary is really on disk.
func installedNodeVersions() []string {
	installed := []string{}
	entries, err := os.ReadDir(filepath.Join(runtimesBaseDir, "node"))
	if err == nil {
		for _, e := range entries {
			if e.IsDir() && nodeVersionRe.MatchString(e.Name()) {
				// Only count versions whose binary is really there.
				// Yalnızca ikili dosyası gerçekten var olan sürümleri say.
				if _, err := os.Stat(nodeBinPath(e.Name())); err == nil {
					installed = append(installed, e.Name())
				}
			}
		}
	}
	return installed
}

type NodeInstallRequest = transport.NodeInstallRequest

type NodeInstallResponse = transport.NodeInstallResponse

// InstallNodeVersion downloads, verifies and unpacks an official Node build.
// Idempotent: an already-installed version returns success immediately.
// InstallNodeVersion, resmi bir Node derlemesini indirir, doğrular ve açar.
// Bağımsızdır: zaten kurulu bir sürüm hemen başarı döndürür.
func (a *Agent) InstallNodeVersion(req *NodeInstallRequest, resp *NodeInstallResponse) error {
	*resp = NodeInstallResponse{}
	if req == nil {
		resp.Error = "missing request"
		return nil
	}
	version := req.Version
	if !nodeVersionRe.MatchString(version) {
		resp.Error = "invalid version (expected e.g. 24.18.0)"
		return nil
	}
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepInstallNodeVersion, "node", version, "install"),
	)
	if err != nil {
		*resp = NodeInstallResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	if _, err := os.Stat(nodeBinPath(version)); err == nil {
		resp.Installed, resp.Version = true, version
		return nil
	}

	arch := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	if arch == "" {
		resp.Error = "unsupported architecture: " + runtime.GOARCH
		return nil
	}
	*resp = installNodeVerified(ctx, version, arch)
	return nil
}

// nodeDistBase is where Node.js publishes its releases; tests point it at a
// local server.
var nodeDistBase = "https://nodejs.org/dist"

// installNodeVerified installs one release. When the release's signature is
// refused (a wrong signature or a key this panel does not know), it installs
// the next older release of the same line instead, at most two steps down and
// never below what is installed, and says which (D-054). A release that could
// not be fetched, or whose archive does not match its signed list, is never
// replaced by another.
// Bir sürümü kurar; imzası reddedilirse aynı hattın bir önceki sürümüne, en çok
// iki adım ve kurulu olanın altına inmeden geçer ve bunu söyler.
func installNodeVerified(ctx context.Context, version, arch string) NodeInstallResponse {
	err := nodeInstallOnce(ctx, version, arch)
	if err == nil {
		return NodeInstallResponse{Installed: true, Version: version}
	}
	code := nodeReleaseCode(err)
	if code == nodeReleaseRefused {
		if older := nodeStepDown(ctx, version, arch); older != "" {
			return NodeInstallResponse{Installed: true, Version: older, Refused: version}
		}
	}
	return NodeInstallResponse{Error: err.Error(), ErrorCode: code}
}

// nodeInstallOnce installs one release, unless its signature was refused less
// than a day ago: then it is not downloaded again.
func nodeInstallOnce(ctx context.Context, version, arch string) error {
	if nodeRefusedRecently(version) {
		return nodeReleaseFailure(nodeReleaseRefused, "the signature of Node.js %s was refused less than a day ago, so it was not downloaded again", version)
	}
	err := installNodeRelease(ctx, version, arch)
	if nodeReleaseCode(err) == nodeReleaseRefused {
		noteNodeRefused(version)
	}
	return err
}

// nodeStepDown installs the newest older release of the refused release's line
// that verifies, and returns it; "" when none does within two steps.
func nodeStepDown(ctx context.Context, refused, arch string) string {
	index, _, err := fetchNodeIndex(ctx)
	if err != nil {
		return ""
	}
	candidates, stays := nodeStepDownCandidates(index, refused, installedNodeVersions())
	for _, candidate := range candidates {
		err := nodeInstallOnce(ctx, candidate, arch)
		if err == nil {
			return candidate
		}
		if nodeReleaseCode(err) != nodeReleaseRefused {
			return ""
		}
	}
	return stays
}

// nodeStepDownCandidates lists, newest first, the releases of the refused
// release's line that may be installed in its place: the next two older ones,
// stopping at what is installed. When an installed release is reached within
// those two steps it is returned as stays: it already serves the line.
func nodeStepDownCandidates(index []byte, refused string, installed []string) (candidates []string, stays string) {
	var releases []struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(index, &releases) != nil {
		return nil, ""
	}
	line := nodeLine(refused)
	newestInstalled := ""
	for _, version := range installed {
		if nodeLine(version) == line && (newestInstalled == "" || nodeVersionLess(newestInstalled, version)) {
			newestInstalled = version
		}
	}
	var older []string
	for _, release := range releases {
		version := strings.TrimPrefix(release.Version, "v")
		if nodeVersionRe.MatchString(version) && nodeLine(version) == line && nodeVersionLess(version, refused) && !slices.Contains(older, version) {
			older = append(older, version)
		}
	}
	sort.SliceStable(older, func(i, j int) bool { return nodeVersionLess(older[j], older[i]) })
	for step, version := range older {
		if step == 2 {
			break
		}
		if slices.Contains(installed, version) {
			return candidates, version
		}
		if newestInstalled != "" && nodeVersionLess(version, newestInstalled) {
			break
		}
		candidates = append(candidates, version)
	}
	return candidates, ""
}

// installNodeRelease downloads one release, checks it against the checksum
// list its publisher signed and unpacks it into place. Tests replace it.
var installNodeRelease = func(ctx context.Context, version, arch string) error {
	base := nodeDistBase + "/v" + version
	tarName := fmt.Sprintf("node-v%s-linux-%s.tar.xz", version, arch)

	client := &http.Client{Timeout: 5 * time.Minute}

	// 1. The checksum list, used only when its publisher's signature verifies:
	// it decides whether anything is trusted.
	// 1. Sağlama listesi, yalnız yayımcısının imzası doğrulanırsa kullanılır.
	wantSum, _, err := nodeVerifiedSum(ctx, client, base, tarName)
	if err != nil {
		return err
	}

	// 2. Download the tarball to a temp file, hashing as we go.
	// 2. Tarball'ı geçici dosyaya indir, indirirken özetle.
	if err := os.MkdirAll(runtimesBaseDir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(runtimesBaseDir, "node-dl-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	dlRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+tarName, nil)
	if err != nil {
		return fmt.Errorf("download request failed: %v", err)
	}
	dl, err := client.Do(dlRequest)
	if err != nil {
		return nodeReleaseFailure(nodeReleaseUnreachable, "download failed: %v", err)
	}
	defer dl.Body.Close()
	if dl.StatusCode != http.StatusOK {
		return nodeReleaseFailure(nodeReleaseUnreachable, "download failed: HTTP %d", dl.StatusCode)
	}

	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), dl.Body); err != nil {
		return nodeReleaseFailure(nodeReleaseUnreachable, "download failed: %v", err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != wantSum {
		return nodeReleaseFailure(nodeReleaseUnverified, "%s does not match the checksum Node.js signed; the download was discarded", tarName)
	}

	// 3. Extract into a staging dir, then move into place atomically-ish so a
	// half-extracted tree never looks installed.
	// 3. Hazırlık dizinine aç, sonra yerine taşı; yarım açılmış bir ağaç asla
	// kurulu görünmesin.
	stage, err := os.MkdirTemp(runtimesBaseDir, "node-stage-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)

	if out, err := runServiceMutationCombinedOutput(ctx, "tar", "-xJf", tmp.Name(), "-C", stage, "--strip-components=1"); err != nil {
		return fmt.Errorf("extract failed: %v: %s", err, string(out))
	}

	dest := filepath.Join(runtimesBaseDir, "node", version)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	// Site applications run node as their site user, so the product-owned
	// runtime tree must be 0755. MkdirAll is filtered by the unit's
	// UMask=0027 and MkdirTemp creates 0700, so both are set explicitly
	// (the same umask cause as native finding P3).
	// Site uygulamaları node'u kendi site kullanıcılarıyla çalıştırır; ürüne
	// ait çalışma ortamı ağacı 0755 olmalıdır. MkdirAll birimin UMask=0027'si
	// ile süzülür, MkdirTemp 0700 oluşturur; ikisi de açıkça ayarlanır.
	for _, dir := range []string{filepath.Dir(dest), stage} {
		if err := os.Chmod(dir, 0o755); err != nil {
			return err
		}
	}
	return os.Rename(stage, dest)
}

func nodeBinPath(version string) string {
	return filepath.Join(runtimesBaseDir, "node", version, "bin", "node")
}

// --- B3d: per-version removal + upstream LTS list ---
// --- B3d: sürüm başına kaldırma + kaynak LTS listesi ---

type NodeRemoveRequest = transport.NodeRemoveRequest

type NodeRemoveResponse = transport.NodeRemoveResponse

// RemoveNodeVersion deletes ONE managed runtime tree. The semver gate plus
// the fixed base directory mean the path cannot name anything but a tree we
// installed; usage checks (who runs on it) are the panel's job — the agent
// stays tenant-blind. Idempotent: removing an absent version reports removed.
// RemoveNodeVersion, yönetilen TEK runtime ağacını siler. Semver kapısı +
// sabit taban dizini, yolun bizim kurduğumuz bir ağaçtan başkasını
// adlandıramamasını sağlar; kullanım denetimi (üstünde kim koşuyor) panelin
// işidir — agent kiracı-kördür. Idempotent: olmayan sürümü kaldırmak
// kaldırıldı bildirir.
func (a *Agent) RemoveNodeVersion(req *NodeRemoveRequest, resp *NodeRemoveResponse) error {
	*resp = NodeRemoveResponse{}
	if req == nil {
		resp.Error = "missing request"
		return nil
	}
	version := req.Version
	if !nodeVersionRe.MatchString(version) {
		resp.Error = "not a valid node version"
		return nil
	}
	_, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepRemoveNodeVersion, "node", version, "remove"),
	)
	if err != nil {
		*resp = NodeRemoveResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	authorizedReq := *req
	authorizedReq.Version = version
	return a.removeNodeVersion(&authorizedReq, resp)
}

// removeNodeVersion performs the already-authorized filesystem mutation.
// removeNodeVersion, önceden yetkilendirilmiş dosya sistemi değişikliğini yapar.
func (a *Agent) removeNodeVersion(req *NodeRemoveRequest, resp *NodeRemoveResponse) error {
	if req == nil {
		resp.Error = "missing request"
		return nil
	}
	if !nodeVersionRe.MatchString(req.Version) {
		resp.Error = "not a valid node version"
		return nil
	}
	dir := filepath.Join(runtimesBaseDir, "node", req.Version)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		resp.Removed = true
		return nil
	}
	// alpha.123 (D-045): never while a service unit still runs on it.
	if nodeVersionUnitsRefusal(req.Version, resp) {
		return nil
	}
	if err := os.RemoveAll(dir); err != nil {
		resp.Error = fmt.Sprintf("could not remove %s: %v", req.Version, err)
		return nil
	}
	// alpha.130 (no leftovers): the last version takes its empty parent
	// folder with it; an install makes it again.
	removeEmptyDir(filepath.Join(runtimesBaseDir, "node"))
	resp.Removed = true
	return nil
}

// removeEmptyDir removes dir when it is a real, empty directory (never a
// link, never one with anything in it).
func removeEmptyDir(dir string) bool {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		return false
	}
	return os.Remove(dir) == nil
}

type NodeLTSRelease = transport.NodeLTSRelease

type NodeLTSResponse = transport.NodeLTSResponse

// ListNodeLTS fetches the official release index and returns the newest
// build of each LTS line, newest line first — the drawer's named install
// options. The free-text version box died with B3d: an operator should pick
// "Node 24 (LTS)" the way they pick "PHP 8.3", not transcribe semvers.
// ListNodeLTS, resmi sürüm dizinini çeker ve her LTS hattının en yeni
// yapımını, en yeni hat önce döndürür — çekmecenin adlandırılmış kurulum
// seçenekleri. Serbest sürüm kutusu B3d ile öldü: operatör "PHP 8.3" seçer
// gibi "Node 24 (LTS)" seçmeli, semver kopyalamamalı.
func (a *Agent) ListNodeLTS(_ *transport.Empty, resp *NodeLTSResponse) error {
	client := &http.Client{Timeout: 20 * time.Second}
	res, err := client.Get("https://nodejs.org/dist/index.json")
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		resp.Error = fmt.Sprintf("HTTP %d", res.StatusCode)
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	releases, err := parseNodeLTS(body)
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	resp.Releases = releases
	return nil
}

// parseNodeLTS: index entries carry lts as EITHER false OR a codename string
// — a deliberately mixed-type JSON field, hence json.RawMessage. The index
// is newest-first per line, so the first entry seen for a major is its
// newest build. Capped at 4 lines: the drawer offers choices, not an archive.
// parseNodeLTS: dizin kayıtlarında lts alanı YA false YA kod adı dizesidir —
// bilerek karışık tipli bir JSON alanı, bu yüzden json.RawMessage. Dizin hat
// başına en-yeni-önce sıralıdır; bir major için görülen ilk kayıt en yeni
// yapımıdır. 4 hatla sınırlı: çekmece arşiv değil seçenek sunar.
func parseNodeLTS(body []byte) ([]NodeLTSRelease, error) {
	var raw []struct {
		Version string          `json:"version"` // "v24.18.0"
		LTS     json.RawMessage `json:"lts"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("release index unreadable: %v", err)
	}
	seen := map[string]bool{}
	out := []NodeLTSRelease{}
	for _, r := range raw {
		var name string
		if json.Unmarshal(r.LTS, &name) != nil || name == "" {
			continue // lts:false ya da beklenmedik tip
		}
		v := strings.TrimPrefix(r.Version, "v")
		if !nodeVersionRe.MatchString(v) {
			continue
		}
		major := v[:strings.Index(v, ".")]
		if seen[major] {
			continue
		}
		seen[major] = true
		out = append(out, NodeLTSRelease{Version: v, Name: name})
		if len(out) == 4 {
			break
		}
	}
	return out, nil
}
