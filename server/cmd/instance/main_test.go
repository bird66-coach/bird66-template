package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"mentor.example/server/config"
)

// TestMain runs the real main when INSTANCE_TEST_RUN_MAIN is 1, and the tests otherwise.
func TestMain(m *testing.M) {
	if os.Getenv("INSTANCE_TEST_RUN_MAIN") == "1" {
		// It has the instance's own prefix, so the configuration would refuse it as unknown.
		if err := os.Unsetenv("INSTANCE_TEST_RUN_MAIN"); err != nil {
			panic(err)
		}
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
	cmd.Env = []string{"INSTANCE_TEST_RUN_MAIN=1"}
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

func valid() map[string]string {
	return map[string]string{
		"INSTANCE_DATABASE_URL":   "postgres://127.0.0.1:1/app",
		"INSTANCE_SECRET":         "LOGSCAN-SECRET-0001-xxxxxxxxxxxxxxxxxxxx",
		"INSTANCE_VENDOR_API_KEY": "placeholder-credential",
		"INSTANCE_ADDR":           "127.0.0.1:0",
	}
}

func TestMainRefusesAMissingDatabaseURL(t *testing.T) {
	env := valid()
	delete(env, "INSTANCE_DATABASE_URL")
	refusal(t, "INSTANCE_DATABASE_URL unset", env, "INSTANCE_DATABASE_URL", "")
}

func TestMainRefusesACredentialURL(t *testing.T) {
	env := valid()
	env["DATABASE_URL"] = "postgres://app:LOGSCAN-PASSWORD-0001@127.0.0.1:1/app"
	// The trailing quote is the end of the error's text: INSTANCE_DATABASE_URL cannot
	// satisfy it.
	refusal(t, "DATABASE_URL with credentials", env, `credentials: DATABASE_URL"`, "LOGSCAN-PASSWORD-0001")
}

func TestMainRefusesAShortSecret(t *testing.T) {
	env := valid()
	env["INSTANCE_SECRET"] = "LOGSCAN-SECRET-0002-xxxxxxxxxxx" // 31 bytes
	refusal(t, "a short INSTANCE_SECRET", env, "INSTANCE_SECRET", env["INSTANCE_SECRET"])
}

func TestMainRefusesABadLogLevel(t *testing.T) {
	env := valid()
	env["INSTANCE_LOG_LEVEL"] = "LOGSCAN-LEVEL-0001"
	refusal(t, "INSTANCE_LOG_LEVEL", env, "INSTANCE_LOG_LEVEL", "LOGSCAN-LEVEL-0001")
}

func TestMainRefusesADependencyVariable(t *testing.T) {
	env := valid()
	env["PGOPTIONS"] = "LOGSCAN-PGOPTIONS-0001"
	refusal(t, "PGOPTIONS", env, "PGOPTIONS", "LOGSCAN-PGOPTIONS-0001")
}

func TestMainRefusesEachSupplierDomain(t *testing.T) {
	domains := config.SupplierDomains()
	for _, d := range domains {
		env := valid()
		env["INSTANCE_VENDOR_ENDPOINT"] = "https://api." + d
		refusal(t, d, env, "INSTANCE_VENDOR_ENDPOINT", "")
	}
	t.Logf("the supplier list holds %d domains; the loop ran %d times", len(domains), len(domains))
}
