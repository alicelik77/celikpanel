package siteruntime

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// alpha.159: a program's app/ folder lies next to public_html, and the file
// manager's top level is public_html, so it cannot reach app/. The entry
// check's details reach the Programs tab as "The server said: …"; they say
// SFTP (or SSH), never the file manager.
// Giriş denetiminin ayrıntıları dosya yöneticisine değil SFTP'ye yönlendirir.

func TestEntryCheckWordsSaySFTPNotTheFileManager(t *testing.T) {
	cases := map[string]FileFacts{
		EntryNotOwned:      {Regular: true, UID: 2000, FolderUID: 1000, Mode: 0o755},
		EntryNotExecutable: {Regular: true, UID: 1000, FolderUID: 1000, Mode: 0o644},
	}
	for want, facts := range cases {
		code, detail := CheckEntry(facts, 1000, "/var/www/site/app")
		if code != want {
			t.Fatalf("code = %s, want %s", code, want)
		}
		if strings.Contains(strings.ToLower(detail), "file manager") || !strings.Contains(detail, "SFTP") {
			t.Fatalf("%s: %q must say SFTP and not the file manager", code, detail)
		}
	}
}

// The Agent's own details for a missing program or app/src and a foreign
// app/src are in cmd/agent: no string there that a program's entry check
// returns names the file manager.
func TestAgentEntryCheckFilesDoNotSendPeopleToTheFileManager(t *testing.T) {
	for _, name := range []string{"runtime_apps.go", "runtime_python.go"} {
		path := filepath.Join("..", "..", "cmd", "agent", name)
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			text, _ := strconv.Unquote(literal.Value)
			if strings.Contains(strings.ToLower(text), "file manager") {
				t.Errorf("%s: %q sends people to the file manager, which cannot reach app/", name, text)
			}
			return true
		})
	}
}
