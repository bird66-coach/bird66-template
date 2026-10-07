package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

func probeCLI(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("probe", flag.ContinueOnError)
	flags.SetOutput(stderr)
	addr := flags.String("addr", "", "the instance's address, HOST:PORT")
	host := flags.String("host", "", "the console's host, sent as the Host header")
	recorder := flags.String("recorder", "", "the recorder's address, which the canary lookup must answer and the canary connection reach")
	wait := flags.Duration("wait", 120*time.Second, "how long readiness may take")
	if err := flags.Parse(args); err != nil || *addr == "" || *host == "" || *recorder == "" {
		fmt.Fprintln(stderr, "probe: -addr, -host and -recorder are required")
		return 2
	}
	if err := probe(ctx, "http://"+*addr, *host, *recorder, *wait, stdout); err != nil {
		fmt.Fprintf(stdout, "probe failed: %v\n", err)
		return 1
	}
	return 0
}

// probe waits for /readyz to answer 200, then asks the console's host for its page and its
// state: the page is HTML, and no operator is enrolled on a fresh instance. Last it looks
// up the canary name and connects to the recorder's port, so the run's log shows the
// recorder was answering and accepting; a silent log then means the instance was silent.
func probe(ctx context.Context, base, host, recorder string, wait time.Duration, out io.Writer) error {
	client := &http.Client{Timeout: 10 * time.Second}
	get := func(path string) (*http.Response, []byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
		if err != nil {
			return nil, nil, err
		}
		req.Host = host
		resp, err := client.Do(req)
		if err != nil {
			return nil, nil, err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return resp, body, err
	}

	deadline := time.Now().Add(wait)
	last := "no answer"
	for {
		resp, _, err := get("/readyz")
		if err == nil && resp.StatusCode == http.StatusOK {
			break
		}
		if err != nil {
			last = err.Error()
		} else {
			last = resp.Status
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("not ready within %s (last: %s)", wait, last)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	fmt.Fprintln(out, "ready")

	resp, body, err := get("/")
	if err != nil {
		return fmt.Errorf("the console's page: %w", err)
	}
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") ||
		!strings.Contains(strings.ToLower(string(body)), "<html") {
		return fmt.Errorf("the console's page answered %s, %q", resp.Status, resp.Header.Get("Content-Type"))
	}
	fmt.Fprintln(out, "console served")

	resp, body, err = get("/v1/console/state")
	if err != nil {
		return fmt.Errorf("the console's state: %w", err)
	}
	var state struct {
		Enrolled *bool `json:"enrolled"`
	}
	if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &state) != nil || state.Enrolled == nil || *state.Enrolled {
		return fmt.Errorf("the console's state answered %s, %q, want enrolled false", resp.Status, body)
	}
	fmt.Fprintln(out, "no operator enrolled")

	bounded, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupHost(bounded, canaryName)
	if err != nil || len(addrs) != 1 || addrs[0] != recorder {
		return fmt.Errorf("the canary lookup answered %v, %v, want the recorder %s", addrs, err, recorder)
	}
	var d net.Dialer
	conn, err := d.DialContext(bounded, "tcp", net.JoinHostPort(recorder, recorderPort))
	if err != nil {
		return fmt.Errorf("the canary connection to the recorder: %w", err)
	}
	_ = conn.Close()
	fmt.Fprintln(out, "canary recorded")
	return nil
}
