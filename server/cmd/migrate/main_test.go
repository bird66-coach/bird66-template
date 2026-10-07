package main

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"mentor.example/server/storage/dbtest"
)

// TestMain runs the real main when MIGRATE_TEST_RUN_MAIN is 1, and the tests otherwise.
func TestMain(m *testing.M) {
	if os.Getenv("MIGRATE_TEST_RUN_MAIN") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

// runMain runs main in a subprocess with only the variables given, so the environment of
// the process running the tests cannot reach it.
func runMain(t *testing.T, env map[string]string) (code int, stderr string, timedOut bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = []string{"MIGRATE_TEST_RUN_MAIN=1"}
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	var out bytes.Buffer
	cmd.Stderr = &out
	err := cmd.Run()
	if ctx.Err() != nil {
		return -1, out.String(), true
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), out.String(), false
	}
	if err != nil {
		t.Fatalf("run main: %v", err)
	}
	return 0, out.String(), false
}

func refusal(t *testing.T, label string, env map[string]string, name, planted string) {
	t.Helper()
	code, stderr, timedOut := runMain(t, env)
	if timedOut {
		t.Errorf("%s: main did not exit within ten seconds:\n%s", label, stderr)
	}
	if code != 1 {
		t.Errorf("%s: exit %d, want 1\n%s", label, code, stderr)
	}
	if !strings.Contains(stderr, name) {
		t.Errorf("%s: stderr does not name %s:\n%s", label, name, stderr)
	}
	if planted != "" && strings.Contains(stderr, planted) {
		t.Errorf("%s: stderr carries the planted value %q:\n%s", label, planted, stderr)
	}
}

// valid is a configuration main accepts. Its database names a closed loopback port, so a
// case a mutation lets through never reaches a real database with the production names.
func valid() map[string]string {
	return map[string]string{
		"DATABASE_URL":    "postgres://admin:pw@127.0.0.1:1/app?connect_timeout=2",
		"INSTANCE_SECRET": "LOGSCAN-SECRET-0001-xxxxxxxxxxxxxxxxxxxx",
	}
}

func TestMainRefusesAMissingDatabaseURL(t *testing.T) {
	env := valid()
	delete(env, "DATABASE_URL")
	refusal(t, "DATABASE_URL unset", env, "DATABASE_URL", "")
}

func TestMainRefusesADatabaseURLWithoutAUser(t *testing.T) {
	env := valid()
	env["DATABASE_URL"] = "postgres://127.0.0.1:1/MIGRATE-PLANT-0001?connect_timeout=2"
	refusal(t, "DATABASE_URL without a user", env, "DATABASE_URL", "MIGRATE-PLANT-0001")
}

func TestMainRefusesADependencyVariable(t *testing.T) {
	env := valid()
	env["PGOPTIONS"] = "MIGRATE-PLANT-0002"
	refusal(t, "PGOPTIONS", env, "PGOPTIONS", "MIGRATE-PLANT-0002")
}

func TestMainRefusesAShortSecret(t *testing.T) {
	env := valid()
	env["INSTANCE_SECRET"] = "MIGRATE-PLANT-0003-xxxxxxxxxxxx" // 31 bytes
	refusal(t, "a short INSTANCE_SECRET", env, "INSTANCE_SECRET", env["INSTANCE_SECRET"])
}

// TestARefusedLoginIsNamed runs main against the test database with a role that does not
// exist. The run stops at the first connection, before main's production role prefix
// could make a role, and its one line names the reason. CI's password authentication
// answers 28P01 and a local trust setup 28000, so only the reason word is asserted.
func TestARefusedLoginIsNamed(t *testing.T) {
	u, err := url.Parse(dbtest.BaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(dbtest.RolePrefix(t)+"nobody", "placeholder")
	q := u.Query()
	q.Set("connect_timeout", "5")
	u.RawQuery = q.Encode()
	env := valid()
	env["DATABASE_URL"] = u.String()
	code, stderr, timedOut := runMain(t, env)
	if timedOut {
		t.Fatalf("main did not exit within ten seconds:\n%s", stderr)
	}
	if code != 1 {
		t.Errorf("exit %d, want 1\n%s", code, stderr)
	}
	if !strings.Contains(stderr, `msg="migration failed" reason=login_refused`) {
		t.Errorf("the log does not name a refused login:\n%s", stderr)
	}
}
