package main

import (
	"os"
	"strings"
	"testing"
)

// Slice C2, part 1: the keyed form's two optional lines are written only
// where nginx's own configuration certainly sets no such value that the
// tools' server would inherit; anything uncertain counts as set.

const testNginxMain = `nginx: the configuration file /etc/nginx/nginx.conf syntax is ok
nginx: configuration file /etc/nginx/nginx.conf test is successful
# configuration file /etc/nginx/nginx.conf:
user www-data;
events {
    worker_connections 768;
}
http {
    sendfile on;
    # client_max_body_size 1g;
    log_format main '$remote_addr "$request" {}';
    include /etc/nginx/conf.d/*.conf;
    include sites-enabled/*;
}

# configuration file /etc/nginx/conf.d/celikpanel-dbtools.conf:
server {
    listen 127.0.0.1:8306;
    client_max_body_size 8m;
    fastcgi_read_timeout 300s;
}

# configuration file /etc/nginx/sites-enabled/example.conf:
server {
    listen 80;
    client_max_body_size 64m;
    include /etc/nginx/celikpanel/site-settings/example.conf;
    location / {
        fastcgi_read_timeout 120s;
        set $x "${host}";
    }
}

# configuration file /etc/nginx/celikpanel/site-settings/example.conf:
client_max_body_size 128m;
fastcgi_read_timeout 600s;
`

// testNginxDisk is the file seam for a dump whose files are on disk exactly
// as it printed them.
func testNginxDisk(dump string) func(string) ([]byte, error) {
	_, texts, _ := nginxDumpFiles(dump)
	return func(path string) ([]byte, error) {
		if text, found := texts[path]; found {
			return []byte(text), nil
		}
		return nil, os.ErrNotExist
	}
}

// Second fix round, point 4 (the review's case): an owner's http-level file
// holds a comment of the dump's header shape naming a file that a
// server-level include glob matches (for Go's filepath.Match; nginx's glob
// does not match a dot file), so its http-level client_max_body_size reads
// as that file's, inside a server; the 8m line would then lower the owner's
// 100m. Every file the dump names is compared with the file on disk: the
// owner's file differs (its printed text was cut at the comment), so both
// directives count as set and nothing is written. The named file may exist
// on disk or not.
func TestDBToolsLimitsTrustOnlyWhatIsOnDisk(t *testing.T) {
	const tools = "/etc/nginx/conf.d/celikpanel-dbtools.conf"
	glob := strings.Replace(testNginxMain, "include /etc/nginx/celikpanel/site-settings/example.conf;", "include /etc/nginx/celikpanel/site-settings/*.conf;", 1)
	owners := "# configuration file /etc/nginx/celikpanel/site-settings/.example.conf:\nclient_max_body_size 100m;\n"
	dump := glob + "\n# configuration file /etc/nginx/conf.d/owner.conf:\n" + owners + "\n"
	honest := testNginxDisk(glob + "\n# configuration file /etc/nginx/conf.d/owner.conf:\n\n")
	for name, named := range map[string][]byte{"the named file exists": []byte("# kept for later\n"), "the named file does not exist": nil} {
		t.Run(name, func(t *testing.T) {
			read := func(path string) ([]byte, error) {
				switch path {
				case "/etc/nginx/conf.d/owner.conf":
					return []byte(owners), nil
				case "/etc/nginx/celikpanel/site-settings/.example.conf":
					if named == nil {
						return nil, os.ErrNotExist
					}
					return named, nil
				}
				return honest(path)
			}
			if got := dbToolsLimitsFrom(dump, tools, read); got.BodyLimit || got.ReadTimeout {
				t.Fatalf("a printed text that is not the file's own counts as set for both: %+v", got)
			}
		})
	}
	// The same files as nginx printed them: the reader's own answer stands.
	if got := dbToolsLimitsFrom(testNginxMain, tools, testNginxDisk(testNginxMain)); !got.BodyLimit || !got.ReadTimeout {
		t.Fatalf("files as printed: %+v", got)
	}
	// A file missing or unreadable on disk: set.
	if got := dbToolsLimitsFrom(testNginxMain, tools, func(string) ([]byte, error) { return nil, os.ErrPermission }); got.BodyLimit || got.ReadTimeout {
		t.Fatalf("an unreadable file counts as set: %+v", got)
	}
}

func TestDBToolsLimitsOnlyWhereTheOwnerSetNone(t *testing.T) {
	const tools = "/etc/nginx/conf.d/celikpanel-dbtools.conf"
	cases := []struct {
		name        string
		dump        string
		body, timer bool // the line is written
	}{
		{"every value inside a server", testNginxMain, true, true},
		{"the owner's http level body size", strings.Replace(testNginxMain, "    sendfile on;\n", "    sendfile on;\n    client_max_body_size 100m;\n", 1), false, true},
		{"a conf.d file at http level", testNginxMain + "\n# configuration file /etc/nginx/conf.d/owner.conf:\nfastcgi_read_timeout 900s;\n", true, false},
		{"a file nothing names", testNginxMain + "\n# configuration file /opt/elsewhere.conf:\nclient_max_body_size 2m;\n", false, true},
		{"an unterminated quote", testNginxMain + "\n# configuration file /etc/nginx/conf.d/broken.conf:\nadd_header X \"open;\n", false, false},
		{"a brace that does not match", testNginxMain + "\n# configuration file /etc/nginx/conf.d/broken.conf:\nserver {\n", false, false},
		{"a Lua block", testNginxMain + "\n# configuration file /etc/nginx/conf.d/lua.conf:\nserver { location / { content_by_lua_block { ngx.say(\"}\") } } }\n", false, false},
		{"no dump at all", "nginx: [emerg] something\n", false, false},
		// First fix round, point 4 (the review's case): an owner's comment of
		// the header's shape in an http-level file names a file nginx
		// includes inside a server, so the owner's http-level 100m would
		// read as that file's (inside a server) and look unset.
		{"an owner's comment names a server-level file", strings.Replace(testNginxMain,
			"\n# configuration file /etc/nginx/sites-enabled/example.conf:",
			"\n# configuration file /etc/nginx/conf.d/owner.conf:\n# configuration file /etc/nginx/celikpanel/site-settings/example.conf:\nclient_max_body_size 100m;\n\n# configuration file /etc/nginx/sites-enabled/example.conf:", 1), false, false},
		// Second fix round, point 5: a header line inside an open block cuts
		// both texts into text that does not read as whole nginx text (the
		// reader's brace check refuses it; the dump's splitter had a check of
		// its own for this that could never change the answer, now gone).
		{"a header line inside an open block leaves unreadable text", testNginxMain + "\n# configuration file /etc/nginx/conf.d/owner.conf:\nserver {\n# configuration file /etc/nginx/conf.d/other.conf:\n    listen 81;\n}\n", false, false},
		// Third fix round, point 5(b): nginx's glob reads [!x] as "not x" and
		// includes owner.conf at http level; Go's matcher reads it as "! or x"
		// and would see owner.conf included only inside a server, so the
		// owner's 100m would look unset. A pattern with a bracket or a
		// backslash makes the answer "set" for both.
		{"an include pattern with a bracket", strings.Replace(strings.Replace(testNginxMain,
			"include /etc/nginx/conf.d/*.conf;", "include conf.d/[!x]*.conf;", 1),
			"    client_max_body_size 64m;\n", "    client_max_body_size 64m;\n    include /etc/nginx/conf.d/owner.conf;\n", 1) +
			"\n# configuration file /etc/nginx/conf.d/owner.conf:\nclient_max_body_size 100m;\n", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := dbToolsLimitsFrom(tc.dump, tools, testNginxDisk(tc.dump))
			if got.BodyLimit != tc.body || got.ReadTimeout != tc.timer {
				t.Fatalf("limits %+v, want body=%v timeout=%v", got, tc.body, tc.timer)
			}
		})
	}
}
