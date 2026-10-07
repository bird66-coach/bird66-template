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

	"mentor.example/server/storage/dbtest"
)

// TestMain runs the real main when ISOLATIONGATE_TEST_RUN_MAIN is 1, and the tests otherwise.
func TestMain(m *testing.M) {
	if os.Getenv("ISOLATIONGATE_TEST_RUN_MAIN") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

// runMain runs main in a subprocess with only the variables given, so the environment of
// the process running the tests cannot reach it.
func runMain(t *testing.T, env map[string]string) (code int, stdout, stderr string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = []string{"ISOLATIONGATE_TEST_RUN_MAIN=1"}
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("main did not exit within its bound:\n%s%s", out.String(), errOut.String())
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), out.String(), errOut.String()
	}
	if err != nil {
		t.Fatalf("run main: %v", err)
	}
	return 0, out.String(), errOut.String()
}

func TestMainRefusesAMissingURL(t *testing.T) {
	code, stdout, _ := runMain(t, nil)
	if code != 2 || strings.TrimSpace(stdout) != "isolationgate: DATABASE_URL is not set" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
}

func TestMainPassesOnTheChain(t *testing.T) {
	code, stdout, stderr := runMain(t, map[string]string{"DATABASE_URL": dbtest.Database(t)})
	if code != 0 || strings.TrimSpace(stdout) != "isolationgate: grants as expected; four logs append-only and chained; self-test passed" {
		t.Fatalf("exit %d\nstdout %s\nstderr %s", code, stdout, stderr)
	}
}

// TestMainNamesNoCredential: the driver's connect error names the user and the host, so
// the gate reports a fixed sentence instead.
func TestMainNamesNoCredential(t *testing.T) {
	const user, password = "PLANTEDUSER0001", "PLANTEDPASS0001"
	code, stdout, stderr := runMain(t, map[string]string{
		"DATABASE_URL": "postgres://" + user + ":" + password + "@127.0.0.1:1/x?connect_timeout=2",
	})
	if code != 2 || !strings.HasPrefix(stdout, "isolationgate: the database cannot be reached") {
		t.Errorf("exit %d, stdout %q", code, stdout)
	}
	for _, plant := range []string{user, password} {
		if strings.Contains(stdout+stderr, plant) {
			t.Errorf("the output carries %s:\n%s%s", plant, stdout, stderr)
		}
	}
}
