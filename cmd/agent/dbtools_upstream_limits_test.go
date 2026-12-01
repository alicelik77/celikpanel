package main

import (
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
		{"a header line inside an open block", testNginxMain + "\n# configuration file /etc/nginx/conf.d/owner.conf:\nserver {\n# configuration file /etc/nginx/conf.d/other.conf:\n    listen 81;\n}\n", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := dbToolsLimitsFrom(tc.dump, tools)
			if got.BodyLimit != tc.body || got.ReadTimeout != tc.timer {
				t.Fatalf("limits %+v, want body=%v timeout=%v", got, tc.body, tc.timer)
			}
		})
	}
}
