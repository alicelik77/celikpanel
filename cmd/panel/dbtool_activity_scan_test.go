package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
)

// Slice C1, fix round 1 after the first review, point 1: the place of the
// door's tag is found on the document's own bytes, as the HTML standard's
// tokenizer reads them, and no input makes the door panic. Test values only.

// injectDoc passes doc through the door's rewrite of a tool's document and
// returns what the browser receives. The tool's body arrives in one piece,
// then again one byte at a time (the door reads its first part in as many
// reads as it takes): both must give the same answer.
func injectDoc(t *testing.T, doc []byte) []byte {
	t.Helper()
	var answers [2][]byte
	for i, body := range []io.Reader{bytes.NewReader(doc), iotest.OneByteReader(bytes.NewReader(doc))} {
		request := httptest.NewRequest(http.MethodGet, "https://"+doorHost+":1924/dbtool/phpmyadmin/index.php", nil)
		request.Header.Set("Sec-Fetch-Dest", "document")
		resp := &http.Response{StatusCode: http.StatusOK, Request: request, Header: http.Header{"Content-Type": {"text/html; charset=utf-8"}},
			ContentLength: int64(len(doc)), Body: io.NopCloser(body)}
		if err := dbToolsInjectActivityTag(resp, make(chan struct{}, 1)); err != nil {
			t.Fatalf("rewrite: %v", err)
		}
		out, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		if want := int64(len(out)); resp.ContentLength != want {
			t.Fatalf("Content-Length %d for %d bytes", resp.ContentLength, want)
		}
		answers[i] = out
	}
	if !bytes.Equal(answers[0], answers[1]) {
		t.Fatalf("read in one piece and byte by byte, the answers differ (%d and %d bytes)", len(answers[0]), len(answers[1]))
	}
	return answers[0]
}

// checkTagPlace: out is doc unchanged, or doc with the one tag at the start
// of a "</head" of doc; at is that place (-1: none).
func checkTagPlace(t *testing.T, name string, doc, out []byte) int {
	t.Helper()
	if bytes.Equal(out, doc) {
		return -1
	}
	at := bytes.Index(out, []byte(dbToolsActivityTag))
	if at < 0 || len(out) != len(doc)+len(dbToolsActivityTag) {
		t.Fatalf("%s: the answer changed but carries no single tag (%d bytes, document %d)", name, len(out), len(doc))
	}
	if !bytes.Equal(out[:at], doc[:at]) || !bytes.Equal(out[at+len(dbToolsActivityTag):], doc[at:]) {
		t.Fatalf("%s: the bytes around the tag (at %d) are not the document's own", name, at)
	}
	if !dbToolsFoldedPrefix(doc[at:], "</head") {
		t.Fatalf("%s: the tag is not before a </head (at %d)", name, at)
	}
	return at
}

// Names in a tool's page that change length under Unicode lower-casing, or
// are not UTF-8 at all, before </head>: the tag lands exactly before the
// document's own </head>, every byte around it the document's.
func TestDBToolsTagLandsOnTheDocumentsOwnBytes(t *testing.T) {
	for name, text := range map[string]string{
		"dotted capital I (SİPARİŞ)": "SİPARİŞ",
		"Kelvin sign":                "KKKK",
		"A with stroke":              "ȺȺȺȺȺȺ",
		"Latin-1 bytes":              "\xc7al\xfd\xfe\xf0 s\xfdpari\xfe",
		"invalid UTF-8":              "\xff\xfe\x80\xc0\xc1\xf5\xf8\xfc",
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Fatalf("%s: panic (%v)", name, recovered)
				}
			}()
			long := strings.Repeat(text, 40)
			doc := []byte("<!doctype html><html><head><meta charset=\"utf-8\"><title>localhost / s3_shop / " + long + " | phpMyAdmin 5.2.2</title>" +
				"<script>CommonParams.setAll({table:\"" + long + "\",db:\"s3_shop\"});</script>" +
				"<noscript><style>html{display:block}</style></noscript>\n</head><body><h2>" + long + "</h2></body></html>")
			want := bytes.Index(doc, []byte("</head>"))
			if at := dbToolsHeadEnd(doc); at != want {
				t.Fatalf("%s: the head ends at %d, the scanner says %d", name, want, at)
			}
			if at := checkTagPlace(t, name, doc, injectDoc(t, doc)); at != want {
				t.Fatalf("%s: tag at %d, want %d", name, at, want)
			}
		})
	}
}

// pmaHeadFixture is the head phpMyAdmin 5.2.2 writes for a table's page
// (templates/header.twig and templates/scripts.twig at RELEASE_5_2_2, with
// the script files libraries/classes/Header.php adds, a table's page's own
// and the console's), with a table name that changes length under Unicode
// lower-casing. The token is a test value.
func pmaHeadFixture() string {
	files := []string{
		"vendor/jquery/jquery.min.js", "vendor/jquery/jquery-migrate.min.js", "vendor/sprintf.js", "ajax.js", "keyhandler.js",
		"vendor/jquery/jquery-ui.min.js", "name-conflict-fixes.js", "vendor/bootstrap/bootstrap.bundle.min.js", "vendor/js.cookie.js",
		"vendor/jquery/jquery.validate.min.js", "vendor/jquery/jquery-ui-timepicker-addon.js", "vendor/jquery/jquery.debounce-1.0.6.js",
		"menu_resizer.js", "cross_framing_protection.js", "messages.php", "config.js", "doclinks.js", "functions.js", "navigation.js",
		"indexes.js", "common.js", "page_settings.js", "vendor/codemirror/lib/codemirror.js", "vendor/codemirror/mode/sql/sql.js",
		"vendor/codemirror/addon/runmode/runmode.js", "vendor/codemirror/addon/hint/show-hint.js", "vendor/codemirror/addon/hint/sql-hint.js",
		"vendor/codemirror/addon/lint/lint.js", "codemirror/addon/lint/sql-lint.js", "vendor/tracekit.js", "error_report.js",
		"drag_drop_import.js", "shortcuts_handler.js", "console.js", "table/structure.js", "indexes.js", "gis_data_editor.js",
		"vendor/jquery/jquery.uitablefilter.js", "table/change.js", "vendor/jquery/jquery.tablesorter.js",
	}
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"tr\" dir=\"ltr\">\n<head>\n  <meta charset=\"utf-8\">\n" +
		"  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n  <meta name=\"referrer\" content=\"same-origin\">\n" +
		"  <meta name=\"robots\" content=\"noindex,nofollow,notranslate\">\n  <meta name=\"google\" content=\"notranslate\">\n" +
		"  <style id=\"cfs-style\">html{display: none;}</style>\n\n  <link rel=\"icon\" href=\"favicon.ico\" type=\"image/x-icon\">\n" +
		"  <link rel=\"shortcut icon\" href=\"favicon.ico\" type=\"image/x-icon\">\n" +
		"  <link rel=\"stylesheet\" type=\"text/css\" href=\"./themes/pmahomme/jquery/jquery-ui.css\">\n" +
		"  <link rel=\"stylesheet\" type=\"text/css\" href=\"js/vendor/codemirror/lib/codemirror.css?v=5.2.2\">\n" +
		"  <link rel=\"stylesheet\" type=\"text/css\" href=\"js/vendor/codemirror/addon/hint/show-hint.css?v=5.2.2\">\n" +
		"  <link rel=\"stylesheet\" type=\"text/css\" href=\"js/vendor/codemirror/addon/lint/lint.css?v=5.2.2\">\n" +
		"  <link rel=\"stylesheet\" type=\"text/css\" href=\"./themes/pmahomme/css/theme.css?v=5.2.2\">\n" +
		"  <title>localhost / localhost / s3_shop / SİPARİŞ | phpMyAdmin 5.2.2</title>\n")
	for _, file := range files {
		src := "js/dist/" + file + "?v=5.2.2"
		if strings.HasPrefix(file, "vendor/") {
			src = "js/" + file + "?v=5.2.2"
		} else if file == "messages.php" {
			src = "js/messages.php?l=tr&amp;v=5.2.2&amp;lang=tr"
		}
		b.WriteString("  <script data-cfasync=\"false\" type=\"text/javascript\" src=\"" + src + "\"></script>\n")
	}
	b.WriteString("\n<script data-cfasync=\"false\" type=\"text/javascript\">\n// <![CDATA[\n" +
		"CommonParams.setAll({common_query:\"\",opendb_url:\"index.php?route=/database/structure\",lang:\"tr\",server:\"1\"," +
		"table:\"SİPARİŞ\",db:\"s3_shop\",token:\"test-token-not-a-secret\",text_dir:\"ltr\",LimitChars:\"50\",pftext:\"\"," +
		"confirm:true,LoginCookieValidity:\"1440\",session_gc_maxlifetime:\"1440\",logged_in:true,is_https:true," +
		"rootPath:\"/dbtool/phpmyadmin/\",arg_separator:\"&\",version:\"5.2.2\",auth_type:\"cookie\",user:\"s3_shop_u\"});\n" +
		"var firstDayOfCalendar = '0';\nvar themeImagePath = '.\\/themes\\/pmahomme\\/img\\/';\n" +
		"var mysqlDocTemplate = '.\\/url.php?url=https%3A%2F%2Fdev.mysql.com%2Fdoc%2Frefman%2F8.0%2Fen%2F%25s.html';\n" +
		"var maxInputVars = 1000;\n\nif ($.datepicker) {\n  $.datepicker.regional[''].closeText = 'Bitti';\n}\n" +
		"ConsoleEnterExecutes=false\n\nAJAX.scriptHandler\n")
	for _, file := range files {
		b.WriteString("  .add('" + file + "', 1)\n")
	}
	b.WriteString(";\n$(function() {\n")
	for _, file := range files {
		b.WriteString("  AJAX.fireOnload('" + file + "');\n")
	}
	b.WriteString("});\n// ]]>\n</script>\n\n  <noscript><style>html{display:block}</style></noscript>\n</head>\n" +
		"<body>\n  <div id=\"pma_navigation\" data-config-navigation-width=\"240\"><!-- the tree --></div>\n" +
		"  <div id=\"page_content\"><h2>SİPARİŞ</h2><table><tr><td>&lt;/head&gt;</td></tr></table></div>\n</body>\n</html>\n")
	return b.String()
}

// ppaFrameFixture is phpPgAdmin's tree frame (browser.php) as 7.14.7 writes
// it (classes/Misc.php printHeader and printBody): an XML declaration, the
// XHTML doctype, and a script whose text is wrapped in "<!-- ... -->".
func ppaFrameFixture() string {
	return "<?xml version=\"1.0\" encoding=\"utf-8\"?>\n" +
		"<!DOCTYPE html PUBLIC \"-//W3C//DTD XHTML 1.0 Transitional//EN\" \"http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd\">\n" +
		"<html xmlns=\"http://www.w3.org/1999/xhtml\" xml:lang=\"tr_TR\" lang=\"tr_TR\">\n<head>\n" +
		"<meta http-equiv=\"Content-Type\" content=\"text/html; charset=utf-8\" />\n" +
		"<link rel=\"stylesheet\" href=\"themes/default/global.css\" type=\"text/css\" id=\"csstheme\" />\n" +
		"<link rel=\"shortcut icon\" href=\"images/themes/default/Favicon.ico\" type=\"image/vnd.microsoft.icon\" />\n" +
		"<link rel=\"icon\" type=\"image/png\" href=\"images/themes/default/Introduction.png\" />\n" +
		"<script type=\"text/javascript\" src=\"libraries/js/jquery.js\"></script><script type=\"text/javascript\">// <!-- \n" +
		"$(function() { \n  if (window.parent.frames.length > 1)\n" +
		"    $('#csstheme', window.parent.frames[0].document).attr('href','themes/default/global.css');\n}); // --></script>\n" +
		"<title>phpPgAdmin</title>\n\n\t\t<script src=\"xloadtree/xtree2.js\" type=\"text/javascript\"></script>\n" +
		"\t\t<script src=\"xloadtree/xloadtree2.js\" type=\"text/javascript\"></script>\n\t\t<style type=\"text/css\">\n" +
		"\t\t\t.webfx-tree-children { background-image: url(\"images/themes/default/I.png\"); }\n\t\t</style>\n</head>\n" +
		"<body class=\"browser\">\n<div dir=\"ltr\">\n<script type=\"text/javascript\">\nwebFXTreeConfig.rootIcon = \"x\";\n</script>\n</div>\n</body>\n</html>\n"
}

// No input makes the door panic, and where the tag goes the bytes before
// and after it are the document's own: random bytes, and every truncation of
// phpMyAdmin's head and phpPgAdmin's frame. A place found in a part of a
// document is the whole document's place (reading only a first part, as the
// door does, never moves the tag).
func TestDBToolsHeadScanNeverPanicsAndKeepsTheBytes(t *testing.T) {
	run := func(name string, doc []byte) (at int) {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("%s: panic (%v) on a document of %d bytes", name, recovered, len(doc))
			}
		}()
		scanned := dbToolsHeadEnd(doc)
		at = checkTagPlace(t, name, doc, injectDoc(t, doc))
		if at != scanned {
			t.Fatalf("%s: tag at %d, scanner %d", name, at, scanned)
		}
		return at
	}
	for _, fixture := range []struct {
		name string
		doc  string
	}{{"phpMyAdmin head", pmaHeadFixture()}, {"phpPgAdmin frame", ppaFrameFixture()}} {
		doc := []byte(fixture.doc)
		whole := strings.Index(fixture.doc, "</head>")
		if at := run(fixture.name, doc); at != whole {
			t.Fatalf("%s: tag at %d, the head ends at %d", fixture.name, at, whole)
		}
		for cut := 0; cut <= len(doc); cut++ {
			if at := run(fmt.Sprintf("%s cut at %d", fixture.name, cut), doc[:cut]); at >= 0 && at != whole {
				t.Fatalf("%s cut at %d: tag at %d, the whole document's head ends at %d", fixture.name, cut, at, whole)
			}
		}
	}
	pieces := []string{"<", ">", "/", "!", "-", "--", "?", "=", "\"", "'", " ", "\n", "head", "HEAD", "</head>", "script", "SCRIPT",
		"<script>", "</script>", "<!--", "-->", "--!>", "<!-->", "title", "style", "textarea", "plaintext", "svg", "a", "x",
		"İ", "K", "Ⱥ", "\xff", "\xc0", "\x00", "<?", "</", "<!doctype html>", "<meta content=\"", "noscript", "iframe"}
	random := rand.New(rand.NewSource(20261201))
	for i := 0; i < 4000; i++ {
		var b bytes.Buffer
		for parts := random.Intn(40); parts > 0; parts-- {
			if random.Intn(5) == 0 {
				b.WriteByte(byte(random.Intn(256)))
				continue
			}
			b.WriteString(pieces[random.Intn(len(pieces))])
		}
		run(fmt.Sprintf("random document %d", i), b.Bytes())
	}
}
