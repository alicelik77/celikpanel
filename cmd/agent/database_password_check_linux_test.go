//go:build linux

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// The client of a check is started as the account it is given, with no
// supplementary groups, in "/", in its own process group that dies with the
// Agent, the password only in its environment; and the runner refuses root
// and every uid of a hosting account or "nobody" before starting anything.
func TestPasswordCheckClientStartsAsThePanelsAccountOnly(t *testing.T) {
	account := passwordCheckAccount{Name: "celikpanel", UID: 998, GID: 988, Home: "/var/lib/celikpanel"}
	argv := mariadbPasswordCheckArgv("/usr/bin/mariadb", true, "shop_user")
	cmd := passwordCheckClientCommand(context.Background(), account, argv, []string{"MYSQL_PWD=" + checkTestPassword}, strings.NewReader(""), &bytes.Buffer{})
	credential := cmd.SysProcAttr.Credential
	if credential == nil || credential.Uid != 998 || credential.Gid != 988 || len(credential.Groups) != 0 || credential.NoSetGroups {
		t.Fatalf("credential %+v", credential)
	}
	if !cmd.SysProcAttr.Setpgid || cmd.SysProcAttr.Pdeathsig == 0 || cmd.Dir != "/" || cmd.Cancel == nil {
		t.Fatalf("process attributes %+v dir %q", cmd.SysProcAttr, cmd.Dir)
	}
	if strings.Contains(strings.Join(cmd.Args, " "), checkTestPassword) {
		t.Fatal("the password is in an argument")
	}
	found := 0
	for _, entry := range cmd.Env {
		if strings.Contains(entry, checkTestPassword) {
			found++
			if entry != "MYSQL_PWD="+checkTestPassword {
				t.Fatal("the password is in another variable")
			}
		}
		if strings.HasPrefix(entry, "USER=") && entry != "USER=celikpanel" {
			t.Fatalf("environment %q", entry)
		}
	}
	if found != 1 || len(cmd.Env) != 7 {
		t.Fatalf("environment of %d entries, password %d times", len(cmd.Env), found)
	}
	for _, bad := range []passwordCheckAccount{
		{Name: "root", UID: 0, GID: 0},
		{Name: "site_shop", UID: 5001, GID: 5001},
		{Name: "first_user", UID: 1000, GID: 1000},
		{Name: "nobody", UID: 65534, GID: 65534},
		{Name: "celikpanel", UID: 998, GID: 0},
	} {
		if _, err := runPasswordCheckClient(context.Background(), bad, []string{"/bin/true"}, nil, strings.NewReader("")); err == nil {
			t.Fatalf("ran as %+v", bad)
		}
	}
}
