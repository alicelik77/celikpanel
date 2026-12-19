package services

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Every pair Apache's enabled configuration names (slice A1b, review 3B RB3,
// review 3A row blocker a). A graceful restart of Apache loads every
// certificate and key of every virtual host again, and one pair that does
// not load stops the master (AH00020) and with it every site, CelikPanel's
// and the owner's. So before any Apache reload CelikPanel's own reloads
// (a batch of site files, its put-back, a site's removal and its put-back,
// the panel certificate's challenge site, a repair that only turns links
// on) load every pair the configuration names, not only the batch's.
//
// The configuration is read as Apache reads it: from apache2.conf, through
// every Include and IncludeOptional (globs and folders, relative to the
// server root), collecting SSLCertificateFile and SSLCertificateKeyFile per
// virtual host (and at server level). Conditional sections (<IfModule>,
// <IfDefine>, <IfFile>, <If>) are read as if they applied: a pair in one is
// checked even when Apache would not load it, so the check refuses a
// superset of what stops Apache, never less.
//
// Etkin Apache yapılandırmasının andığı her sertifika ve anahtar, her yeniden
// yüklemeden önce yüklenir; tek bir bozuk çift bütün siteleri durdururdu.

// apacheConfiguredPair is one certificate and key the configuration names.
type apacheConfiguredPair struct {
	// Site is the virtual host's ServerName ("" at server level or without
	// one); File the file that holds the <VirtualHost> (or the directive),
	// as Apache included it; Resolved that file with its links followed.
	Site, File, Resolved string
	// Cert and Key are the directives' values; Key "" when the certificate
	// file holds the key (fewer SSLCertificateKeyFile than certificates).
	Cert, Key string
}

const (
	apacheConfigMaxFiles = 4096
	apacheConfigMaxDepth = 32
)

type apachePairScope struct {
	site, file  string
	server      bool
	certs, keys []string
	// certFiles is the file of each certificate directive (at server level
	// a pair is named by the file that holds its directive).
	certFiles []string
}

type apachePairReader struct {
	root  string
	files int
	pairs []apacheConfiguredPair
}

// apacheConfiguredPairs reads every pair of the configuration under root.
// Without apache2.conf (a test tree) the enabled folders are read.
func apacheConfiguredPairs(root string) ([]apacheConfiguredPair, error) {
	reader := &apachePairReader{root: root}
	main := filepath.Join(root, "apache2.conf")
	server := &apachePairScope{file: main, server: true}
	if _, err := os.Stat(main); err == nil {
		if err := reader.read(main, server, 0); err != nil {
			return nil, err
		}
	} else if errors.Is(err, os.ErrNotExist) {
		for _, pattern := range []string{"conf-enabled/*.conf", "sites-enabled/*.conf"} {
			if err := reader.include(pattern, true, server, 0); err != nil {
				return nil, err
			}
		}
	} else {
		return nil, fmt.Errorf("read %s: %w", main, err)
	}
	reader.finish(server)
	return reader.pairs, nil
}

// finish turns a scope's directives into pairs, by index as mod_ssl pairs
// them.
func (r *apachePairReader) finish(scope *apachePairScope) {
	for index, cert := range scope.certs {
		key := ""
		if index < len(scope.keys) {
			key = scope.keys[index]
		}
		file := scope.file
		if scope.server && index < len(scope.certFiles) {
			file = scope.certFiles[index]
		}
		resolved, err := filepath.EvalSymlinks(file)
		if err != nil {
			resolved = file
		}
		r.pairs = append(r.pairs, apacheConfiguredPair{Site: scope.site, File: file, Resolved: resolved, Cert: cert, Key: key})
	}
}

// path is a directive's file relative to the server root.
func (r *apachePairReader) path(value string) string {
	if value == "" || filepath.IsAbs(value) || strings.HasPrefix(value, "${") {
		return value
	}
	return filepath.Join(r.root, value)
}

// include reads what an Include names: a glob, a folder (every file in it),
// or a file.
func (r *apachePairReader) include(pattern string, optional bool, scope *apachePairScope, depth int) error {
	pattern = r.path(pattern)
	if strings.Contains(pattern, "${") {
		return nil // a variable CelikPanel does not read; its pairs cannot be named
	}
	var files []string
	if strings.ContainsAny(pattern, "*?[") {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return fmt.Errorf("Include %s: %w", pattern, err)
		}
		files = matches
	} else {
		files = []string{pattern}
	}
	sort.Strings(files)
	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue // Apache refuses a missing Include itself (apache2ctl -t)
			}
			return fmt.Errorf("read %s: %w", file, err)
		}
		if info.IsDir() {
			entries, err := os.ReadDir(file)
			if err != nil {
				return fmt.Errorf("read %s: %w", file, err)
			}
			for _, entry := range entries {
				if err := r.include(filepath.Join(file, entry.Name()), optional, scope, depth+1); err != nil {
					return err
				}
			}
			continue
		}
		if err := r.read(file, scope, depth+1); err != nil {
			return err
		}
	}
	return nil
}

// read reads one configuration file into scope (the server's, or the
// virtual host's that includes it).
func (r *apachePairReader) read(file string, scope *apachePairScope, depth int) error {
	if depth > apacheConfigMaxDepth {
		return fmt.Errorf("the configuration's includes nest deeper than %d at %s", apacheConfigMaxDepth, file)
	}
	r.files++
	if r.files > apacheConfigMaxFiles {
		return fmt.Errorf("the configuration includes more than %d files", apacheConfigMaxFiles)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	current := scope
	var vhost *apachePairScope
	var pending string
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.HasSuffix(line, "\\") {
			pending += strings.TrimSuffix(line, "\\") + " "
			continue
		}
		line = strings.TrimSpace(pending + line)
		pending = ""
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, args := apacheDirective(line)
		switch strings.ToLower(name) {
		case "<virtualhost":
			vhost = &apachePairScope{file: file}
			current = vhost
		case "</virtualhost>":
			if vhost != nil {
				r.finish(vhost)
				vhost = nil
				current = scope
			}
		case "servername":
			if vhost != nil && len(args) > 0 {
				vhost.site = strings.ToLower(args[0])
			}
		case "sslcertificatefile":
			if len(args) > 0 {
				current.certs = append(current.certs, r.path(args[0]))
				current.certFiles = append(current.certFiles, file)
			}
		case "sslcertificatekeyfile":
			if len(args) > 0 {
				current.keys = append(current.keys, r.path(args[0]))
			}
		case "include", "includeoptional":
			if len(args) > 0 {
				if err := r.include(args[0], strings.EqualFold(name, "includeoptional"), current, depth); err != nil {
					return err
				}
			}
		}
	}
	if vhost != nil {
		r.finish(vhost)
	}
	return nil
}

// apacheDirective splits a line into its directive and its arguments
// (double-quoted arguments kept whole). A section's name keeps its "<", and
// "<VirtualHost *:443>" gives "<VirtualHost".
func apacheDirective(line string) (string, []string) {
	var fields []string
	var current strings.Builder
	quoted, have := false, false
	for _, r := range line {
		switch {
		case r == '"':
			quoted = !quoted
			have = true
		case !quoted && (r == ' ' || r == '\t'):
			if have {
				fields = append(fields, current.String())
				current.Reset()
				have = false
			}
		default:
			current.WriteRune(r)
			have = true
		}
	}
	if have {
		fields = append(fields, current.String())
	}
	if len(fields) == 0 {
		return "", nil
	}
	name := fields[0]
	if strings.HasPrefix(name, "<") && !strings.HasPrefix(name, "</") {
		name = strings.TrimSuffix(name, ">")
	}
	return name, fields[1:]
}

// apacheKeyPairCheck is the check before an Apache reload: every pair of the
// configuration under root loads and passes the TLS library's rules. own
// says whether a pair is the batch's own (named by a file the batch wrote):
// its refusal names the batch's site; any other is refused as named
// elsewhere. skip leaves a pair out (the check before any file of a batch
// changes leaves out the batch's own files: they are about to be written).
func apacheKeyPairCheck(root string, own, skip func(apacheConfiguredPair) bool) error {
	pairs, err := apacheConfiguredPairs(root)
	if err != nil {
		return &SiteKeyPairRefusedError{Elsewhere: true, File: filepath.Join(root, "apache2.conf"), Cert: "(not read)",
			Kind: siteKeyPairOther, Cause: fmt.Errorf("Apache's configuration could not be read for its certificates: %w", err)}
	}
	for _, pair := range pairs {
		if skip != nil && skip(pair) {
			continue
		}
		kind, path, cause := checkApacheKeyPair(pair.Cert, pair.Key)
		if cause == nil {
			continue
		}
		refusal := &SiteKeyPairRefusedError{Domain: pair.Site, Cert: pair.Cert, Key: pair.Key, Cause: cause, Kind: kind, Path: path, File: pair.File}
		if own == nil || !own(pair) {
			refusal.Elsewhere = true
		}
		if refusal.Key == "" && !refusal.Elsewhere {
			refusal.Key = pair.Cert
		}
		return refusal
	}
	return nil
}

// apacheSiteFilePairs: a pair named by one of these site files (their
// sites-available path, or the sites-enabled link to it).
func apacheSiteFilePairs(domains []string) func(apacheConfiguredPair) bool {
	files := map[string]bool{}
	for _, domain := range domains {
		available, enabled := apacheVhostPaths(domain)
		files[filepath.Clean(available)] = true
		files[filepath.Clean(enabled)] = true
		if resolved, err := filepath.EvalSymlinks(available); err == nil {
			files[resolved] = true
		}
	}
	return func(pair apacheConfiguredPair) bool {
		return files[filepath.Clean(pair.File)] || files[filepath.Clean(pair.Resolved)]
	}
}

// apacheBatchKeyPairCheck is Apache's siteFileServer.checkPairs: before any
// file changes, every pair except those of the files the batch writes;
// after, every pair, the batch's own named as such.
func apacheBatchKeyPairCheck(domains []string, before bool) error {
	if before {
		return apacheKeyPairCheck(apacheBase(), nil, apacheSiteFilePairs(domains))
	}
	return apacheKeyPairCheck(apacheBase(), apacheSiteFilePairs(domains), nil)
}

// ApacheCheckConfiguredKeyPairs is the check before an Apache reload that is
// not a site batch's (the Agent's readiness when it only turns links on, the
// panel certificate's challenge site): every pair the configuration names.
func ApacheCheckConfiguredKeyPairs() error {
	return apacheKeyPairCheck(apacheBase(), nil, nil)
}

// ApacheCheckConfiguredKeyPairsAt is ApacheCheckConfiguredKeyPairs for the
// configuration under root (readiness's own folder).
func ApacheCheckConfiguredKeyPairsAt(root string) error {
	err := apacheKeyPairCheck(root, nil, nil)
	var refused *SiteKeyPairRefusedError
	if errors.As(err, &refused) {
		// Readiness answers the server's administrator (Components).
		refused.ForAdministrator = true
	}
	return err
}
