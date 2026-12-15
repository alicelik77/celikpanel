package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// File Manager API Handlers

// siteDocroot resolves the browsing root for a domain from the site's real
// document_root. The stored path is accepted only when it is the web folder
// of the site's home, which is named after the domain read from the Panel's
// own row (<sites>/<domain>/public_html, D-053). Missing or inconsistent site
// rows fail closed; the privileged file manager must never guess a
// filesystem root.
//
// siteDocroot, bir domain'in gezinme kökünü sitenin gerçek document_root'undan
// çözer; kayıtlı yol yalnız Panel'in kendi satırındaki alan adıyla adlandırılan
// sitenin web klasörüyse kabul edilir. Eksik ya da tutarsız satır reddedilir.
type domainFileScope struct {
	SubscriptionID int
	DomainID       int
	// Domain is the canonical name from the Panel's row; every file request
	// carries it so the Agent derives the same folder.
	Domain string
	Root   string
}

func (p *Panel) siteFileScope(ctx context.Context, domainID int) (domainFileScope, error) {
	var subscriptionID int
	var domain, docroot string
	if err := p.db.GetDB().QueryRowContext(ctx,
		`SELECT d.subscription_id, d.name, s.document_root
		 FROM sites AS s
		 JOIN domains AS d ON d.id = s.domain_id
		 WHERE s.domain_id = ?
		 LIMIT 1`,
		domainID,
	).Scan(&subscriptionID, &domain, &docroot); err != nil {
		return domainFileScope{}, err
	}
	if err := hostingpath.ValidateDocumentRoot(docroot, domain); err != nil {
		return domainFileScope{}, err
	}
	return domainFileScope{
		SubscriptionID: subscriptionID,
		DomainID:       domainID,
		Domain:         domain,
		Root:           docroot,
	}, nil
}

func (p *Panel) siteDocroot(ctx context.Context, domainID int) (string, error) {
	scope, err := p.siteFileScope(ctx, domainID)
	return scope.Root, err
}

// withinRoot guards against path traversal: the resolved path must be the
// root itself or live under it (plain prefix matching would let
// /var/www/foo leak into /var/www/foobar).
// withinRoot, yol kaçışına karşı korur: çözülen yol kökün kendisi olmalı ya
// da altında yaşamalıdır (düz önek eşleşmesi /var/www/foo'nun
// /var/www/foobar'a sızmasına izin verirdi).
func withinRoot(fullPath, root string) bool {
	return fullPath == root || strings.HasPrefix(fullPath, root+string(filepath.Separator))
}

func cleanDomainFilePath(raw string) (string, error) {
	if strings.ContainsRune(raw, '\x00') {
		return "", fmt.Errorf("path contains NUL")
	}
	normalized := strings.ReplaceAll(raw, `\`, "/")
	for _, component := range strings.Split(normalized, "/") {
		if component == ".." {
			return "", fmt.Errorf("path traversal is not allowed")
		}
	}
	normalized = strings.TrimLeft(normalized, "/")
	cleaned := path.Clean(normalized)
	if cleaned == "." {
		return "", nil
	}
	if path.IsAbs(cleaned) || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("path leaves site root")
	}
	return cleaned, nil
}

func displayDomainFilePath(relative string) string {
	if relative == "" {
		return "/"
	}
	return "/" + relative
}

// Guidance for the file manager's known client conditions (D-024): what is
// wrong, who acts, and how the work goes on.
// Dosya yöneticisinin bilinen istemci durumları için yönlendirme (D-024).
const (
	siteFilePathMissingMessage = "This path does not exist in the site's web folder; it may have been renamed, moved or deleted. " +
		"The file manager's top level (/) is the site's web folder: go back to it or to the parent folder and open the entry from the list again."
	siteFileRootMissingMessage = "The site's web folder does not exist on the server, so there is nothing to show or change. " +
		"The server owner restores the folder (for example from a backup) or recreates it; the file manager works again as soon as it exists."
	siteFilePathExistsMessage = "An entry with this name already exists in this folder. " +
		"Choose another name, or rename or delete the existing entry first, then try again."
	// A request the file manager cannot use is a client error with a next
	// step, never a 500 (alpha.119; lab round 6 answered 500 INTERNAL for a
	// folder create).
	// Dosya yöneticisinin kullanamayacağı istek 500 değil, sonraki adımı olan
	// istemci hatasıdır.
	siteFileRequestInvalidMessage = "The file manager could not use this request: the name is empty, longer than 255 bytes or has control characters, " +
		"or the request itself was unreadable. Nothing was changed. Check the name and try again; if it keeps failing, reload the page."
	// alpha.159: until then a file between the Agent's 10 MiB and the body cap
	// ended in the generic internal error, a larger one in the name error.
	// alpha.159: o zamana kadar büyük dosya genel hatayla ya da ad hatasıyla bitiyordu.
	siteFileTooLargeMessage = "This file is larger than the Upload button takes (10 MB), so nothing was uploaded. " +
		"Upload it over SFTP instead: the user name and server are in Connection details at the top of Files → FTP, SFTP and SSH."
)

// siteFileUploadMaxBytes is the Agent's limit on one uploaded file once
// decoded (maxSiteFileBytes in cmd/agent/site_files_secure_linux.go); the
// Panel says it before the Agent is asked. The body cap of 16 MiB stays above
// it, so a file a little larger still reaches this check.
// Agent'ın tek yüklenen dosya sınırı; Panel Agent'a sormadan önce söyler.
const siteFileUploadMaxBytes = 10 << 20

func writeSiteFileTooLarge(w http.ResponseWriter) {
	writeCodedError(w, http.StatusRequestEntityTooLarge, errCodeFileTooLarge, siteFileTooLargeMessage, "")
}

// siteFileTargetValid reports whether a cleaned path inside the site names
// something the file system can hold: not the web folder itself, and every
// part non-empty, at most 255 bytes and free of control characters. The Agent
// would otherwise answer such a path with a raw error that reached the
// browser as 500 INTERNAL.
// siteFileTargetValid, temizlenmiş yolun dosya sisteminin tutabileceği bir
// şeyi adlandırıp adlandırmadığını bildirir.
func siteFileTargetValid(relative string) bool {
	if relative == "" {
		return false
	}
	for _, part := range strings.Split(relative, "/") {
		if part == "" || len(part) > 255 {
			return false
		}
		for _, r := range part {
			if r < 0x20 || r == 0x7f {
				return false
			}
		}
	}
	return true
}

func writeSiteFileRequestInvalid(w http.ResponseWriter) {
	writeCodedError(w, http.StatusBadRequest, errCodeFileRequestInvalid, siteFileRequestInvalidMessage, "")
}

// writeSiteFileError answers an Agent file-manager error: the known
// conditions as coded client errors with guidance, anything else through
// writeServerError. Until 30 Oct 2026 a path that did not exist answered a
// bare 500 INTERNAL ("no such file or directory").
// writeSiteFileError, Agent dosya yöneticisi hatasını yanıtlar: bilinen
// durumlar yönlendirmeli kodlu istemci hatası, gerisi writeServerError.
func writeSiteFileError(w http.ResponseWriter, err error) {
	switch {
	case agentAnsweredExactly(err, transport.SiteFilePathMissing):
		writeCodedError(w, http.StatusNotFound, errCodeFileNotFound, siteFilePathMissingMessage, "")
	case agentAnsweredExactly(err, transport.SiteFileRootMissing):
		writeCodedError(w, http.StatusNotFound, errCodeFileRootMissing, siteFileRootMissingMessage, "")
	case agentAnsweredExactly(err, transport.SiteFilePathExists):
		writeCodedError(w, http.StatusConflict, errCodeFileExists, siteFilePathExistsMessage, "")
	default:
		writeServerError(w, err)
	}
}

func (p *Panel) handleDomainFiles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Extract domain ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	domainID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		http.Error(w, "Invalid domain ID", http.StatusBadRequest)
		return
	}

	scope, err := p.siteFileScope(r.Context(), domainID)
	if err != nil {
		http.Error(w, "Domain not found", http.StatusNotFound)
		return
	}

	// Get requested path from query
	reqPath := r.URL.Query().Get("path")
	relativePath, err := cleanDomainFilePath(reqPath)
	if err != nil {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	switch r.Method {
	case "GET":
		p.handleListFiles(w, r, relativePath, scope)
	case "POST":
		p.handleFileAction(w, r, relativePath, scope)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (p *Panel) handleListFiles(w http.ResponseWriter, r *http.Request, relativePath string, scope domainFileScope) {
	// ModTime must be time.Time to match the agent's FileInfo over gob; a
	// string field poisons the RPC stream (same class as BackupInfo.CreatedAt).
	// ModTime, gob üzerinden agent'ın FileInfo'suyla eşleşmek için time.Time
	// olmalıdır; string alan RPC akışını zehirler (BackupInfo.CreatedAt ile
	// aynı sınıf).
	type FileInfo struct {
		Name        string    `json:"name"`
		Path        string    `json:"path"`
		IsDir       bool      `json:"is_dir"`
		Size        int64     `json:"size"`
		Permissions string    `json:"permissions"`
		ModTime     time.Time `json:"mod_time"`
	}

	type ListResponse struct {
		CurrentPath string     `json:"current_path"`
		ParentPath  string     `json:"parent_path"`
		Files       []FileInfo `json:"files"`
	}

	// Call agent to list files
	var resp transport.ListFilesResponse

	err := p.callAgentContext(r.Context(), "Agent.ListFiles", &transport.ListFilesRequest{
		SubscriptionID: scope.SubscriptionID,
		DomainID:       scope.DomainID,
		Domain:         scope.Domain,
		Path:           relativePath,
	}, &resp)
	if err != nil {
		writeSiteFileError(w, err)
		return
	}

	// Convert to relative paths
	result := ListResponse{
		CurrentPath: displayDomainFilePath(relativePath),
		ParentPath:  "",
		Files:       make([]FileInfo, 0, len(resp.Files)),
	}

	// Calculate parent path
	if result.CurrentPath != "/" {
		result.ParentPath = path.Dir(result.CurrentPath)
	}

	for _, f := range resp.Files {
		relPath, cleanErr := cleanDomainFilePath(f.Path)
		if cleanErr != nil {
			continue
		}
		result.Files = append(result.Files, FileInfo{
			Name:        f.Name,
			Path:        displayDomainFilePath(relPath),
			IsDir:       f.IsDir,
			Size:        f.Size,
			Permissions: f.Permissions,
			ModTime:     f.ModTime,
		})
	}

	json.NewEncoder(w).Encode(result)
}

func (p *Panel) handleFileAction(w http.ResponseWriter, r *http.Request, relativePath string, scope domainFileScope) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
	var req struct {
		Action      string `json:"action"`
		Content     string `json:"content,omitempty"`
		NewPath     string `json:"new_path,omitempty"`
		Permissions string `json:"permissions,omitempty"`
		IsDir       bool   `json:"is_dir,omitempty"`
		FileName    string `json:"file_name,omitempty"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		// A body over the cap is an upload too large, not a bad name.
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeSiteFileTooLarge(w)
			return
		}
		writeSiteFileRequestInvalid(w)
		return
	}
	// Every action but an upload (whose path is the folder, the web folder
	// included) acts on a named entry, and rename also on its new name.
	// Yükleme dışındaki her eylem adı belli bir öğeye işler.
	if req.Action != "upload" && req.Action != "" && !siteFileTargetValid(relativePath) {
		writeSiteFileRequestInvalid(w)
		return
	}

	switch req.Action {
	case "read":
		var resp transport.ReadFileResponse
		err := p.callAgentContext(r.Context(), "Agent.ReadFile", &transport.ReadFileRequest{
			SubscriptionID: scope.SubscriptionID,
			DomainID:       scope.DomainID,
			Domain:         scope.Domain,
			Path:           relativePath,
		}, &resp)
		if err != nil {
			writeSiteFileError(w, err)
			return
		}
		json.NewEncoder(w).Encode(resp)

	case "write":
		var success bool
		err := p.callAgentContext(r.Context(), "Agent.WriteFile", &transport.WriteFileRequest{
			SubscriptionID: scope.SubscriptionID,
			DomainID:       scope.DomainID,
			Domain:         scope.Domain,
			Path:           relativePath,
			Content:        req.Content,
		}, &success)
		if err != nil {
			writeSiteFileError(w, err)
			return
		}
		if !success {
			writeAgentError(w, nil, "file write was not completed")
			return
		}
		json.NewEncoder(w).Encode(map[string]bool{"success": true})

	case "create":
		var success bool
		err := p.callAgentContext(r.Context(), "Agent.CreateFileOrDir", &transport.CreateFileRequest{
			SubscriptionID: scope.SubscriptionID,
			DomainID:       scope.DomainID,
			Domain:         scope.Domain,
			Path:           relativePath,
			IsDir:          req.IsDir,
		}, &success)
		if err != nil {
			writeSiteFileError(w, err)
			return
		}
		if !success {
			writeAgentError(w, nil, "file creation was not completed")
			return
		}
		json.NewEncoder(w).Encode(map[string]bool{"success": true})

	case "delete":
		var success bool
		err := p.callAgentContext(r.Context(), "Agent.DeleteFileOrDir", &transport.DeleteFileRequest{
			SubscriptionID: scope.SubscriptionID,
			DomainID:       scope.DomainID,
			Domain:         scope.Domain,
			Path:           relativePath,
		}, &success)
		if err != nil {
			writeSiteFileError(w, err)
			return
		}
		if !success {
			writeAgentError(w, nil, "file deletion was not completed")
			return
		}
		json.NewEncoder(w).Encode(map[string]bool{"success": true})

	case "rename":
		newRelativePath, cleanErr := cleanDomainFilePath(req.NewPath)
		if cleanErr != nil || newRelativePath == "" {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		if !siteFileTargetValid(newRelativePath) {
			writeSiteFileRequestInvalid(w)
			return
		}
		var success bool
		err := p.callAgentContext(r.Context(), "Agent.RenameFile", &transport.RenameFileRequest{
			SubscriptionID: scope.SubscriptionID,
			DomainID:       scope.DomainID,
			Domain:         scope.Domain,
			OldPath:        relativePath,
			NewPath:        newRelativePath,
		}, &success)
		if err != nil {
			writeSiteFileError(w, err)
			return
		}
		if !success {
			writeAgentError(w, nil, "file rename was not completed")
			return
		}
		json.NewEncoder(w).Encode(map[string]bool{"success": true})

	case "chmod":
		var success bool
		err := p.callAgentContext(r.Context(), "Agent.ChmodFile", &transport.ChmodFileRequest{
			SubscriptionID: scope.SubscriptionID,
			DomainID:       scope.DomainID,
			Domain:         scope.Domain,
			Path:           relativePath,
			Permissions:    req.Permissions,
		}, &success)
		if err != nil {
			writeSiteFileError(w, err)
			return
		}
		if !success {
			writeAgentError(w, nil, "file permission change was not completed")
			return
		}
		json.NewEncoder(w).Encode(map[string]bool{"success": true})

	case "upload":
		if req.FileName == "" || filepath.Base(req.FileName) != req.FileName || req.FileName == "." || req.FileName == ".." {
			http.Error(w, "Invalid file name", http.StatusBadRequest)
			return
		}
		// The Agent's own size rule, said here with its way on (alpha.159).
		if base64.StdEncoding.DecodedLen(len(req.Content)) > siteFileUploadMaxBytes {
			writeSiteFileTooLarge(w)
			return
		}
		// alpha.118 (D-044): at or over the disk limit no upload is taken;
		// the site keeps running and editing an existing file still works.
		if blocked, err := subscriptionUploadsBlocked(r.Context(), p.db.GetDB(), scope.SubscriptionID); err != nil {
			writeServerError(w, err)
			return
		} else if blocked {
			writeCodedError(w, http.StatusConflict, errCodeQuotaDisk,
				"the disk space of this subscription is full, so nothing was uploaded. Delete files, mail or databases you no longer need, or ask your provider for a larger plan (see My plan); uploads work again after the next measurement shows free space.", myPlanPagePath)
			return
		}
		var success bool
		err := p.callAgentContext(r.Context(), "Agent.UploadFile", &transport.UploadFileRequest{
			SubscriptionID: scope.SubscriptionID,
			DomainID:       scope.DomainID,
			Domain:         scope.Domain,
			Path:           relativePath,
			Name:           req.FileName,
			Content:        req.Content,
		}, &success)
		if err != nil {
			writeSiteFileError(w, err)
			return
		}
		if !success {
			writeAgentError(w, nil, "file upload was not completed")
			return
		}
		json.NewEncoder(w).Encode(map[string]bool{"success": true})

	default:
		writeSiteFileRequestInvalid(w)
	}
}

func (p *Panel) handleDomainFileDownload(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	domainID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		http.Error(w, "Invalid domain ID", http.StatusBadRequest)
		return
	}

	scope, err := p.siteFileScope(r.Context(), domainID)
	if err != nil {
		http.Error(w, "Domain not found", http.StatusNotFound)
		return
	}

	reqPath := r.URL.Query().Get("path")
	if reqPath == "" {
		http.Error(w, "Path required", http.StatusBadRequest)
		return
	}

	relativePath, err := cleanDomainFilePath(reqPath)
	if err != nil || relativePath == "" {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	var resp transport.ReadFileResponse

	err = p.callAgentContext(r.Context(), "Agent.ReadFile", &transport.ReadFileRequest{
		SubscriptionID: scope.SubscriptionID,
		DomainID:       scope.DomainID,
		Domain:         scope.Domain,
		Path:           relativePath,
	}, &resp)
	if err != nil {
		writeSiteFileError(w, err)
		return
	}

	filename := path.Base(relativePath)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Type", "application/octet-stream")

	if resp.IsBinary {
		decoded, err := base64.StdEncoding.DecodeString(resp.Content)
		if err != nil {
			writeServerError(w, err)
			return
		}
		w.Write(decoded)
	} else {
		w.Write([]byte(resp.Content))
	}
}
