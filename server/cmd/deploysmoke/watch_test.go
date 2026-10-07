package main

import (
	"context"
	"encoding/binary"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

type lockedBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// waitForLog polls out until every want is in it, or fails naming the log.
func waitForLog(t *testing.T, out *lockedBuffer, wants ...string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		log := out.String()
		missing := ""
		for _, w := range wants {
			if !strings.Contains(log, w) {
				missing = w
				break
			}
		}
		if missing == "" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the log does not hold %q:\n%s", missing, log)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestTheRecorderAnswersAndLogs(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var out lockedBuffer
	done := make(chan struct{})
	go func() {
		record(ctx, pc, []net.Listener{ln}, net.ParseIP("127.0.0.1"), &out)
		close(done)
	}()
	defer func() { cancel(); <-done }()

	resolver := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "udp", pc.LocalAddr().String())
	}}
	lookup, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	addrs, err := resolver.LookupIPAddr(lookup, "Probe.Example.TEST")
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if len(addrs) != 1 || !addrs[0].IP.Equal(net.ParseIP("127.0.0.1")) {
		t.Errorf("lookup = %v, want only 127.0.0.1", addrs)
	}

	// An AAAA query alone: an answer with no record and no error.
	conn, err := net.Dial("udp", pc.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	query := []byte{0x12, 0x34, 0x01, 0x00, 0, 1, 0, 0, 0, 0, 0, 0}
	query = append(query, 4, 's', 'i', 'x', 'x', 7, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 0, 0, 28, 0, 1)
	if _, err := conn.Write(query); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	reply := make([]byte, 512)
	n, err := conn.Read(reply)
	if err != nil {
		t.Fatalf("the AAAA query got no reply: %v", err)
	}
	reply = reply[:n]
	if reply[0] != 0x12 || reply[1] != 0x34 || reply[2]&0x80 == 0 || reply[3]&0x0f != 0 ||
		binary.BigEndian.Uint16(reply[6:8]) != 0 {
		t.Errorf("the AAAA reply = % x, want a matching ID, QR, rcode 0 and no answer", reply)
	}

	// A query the parser refuses is logged as malformed, from its sender, and not answered.
	if _, err := conn.Write([]byte{0, 1, 1, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1}); err != nil {
		t.Fatal(err)
	}

	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Close()

	_, port, _ := net.SplitHostPort(ln.Addr().String())
	waitForLog(t, &out,
		"dns 127.0.0.1 probe.example.test\n",
		"dns 127.0.0.1 sixx.example\n",
		"dns 127.0.0.1 "+malformed+"\n",
		"tcp 127.0.0.1 "+port+"\n")
	_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	if n, err := conn.Read(reply); err == nil {
		t.Errorf("the malformed query was answered with % x", reply[:n])
	}
}

// A listener that fails while the recorder is still meant to be recording leaves an error
// line, so a log that is silent from then on is not read as clean.
func TestAListenerThatStopsIsLogged(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var out lockedBuffer
	done := make(chan struct{})
	go func() {
		record(ctx, pc, []net.Listener{ln}, net.ParseIP("127.0.0.1"), &out)
		close(done)
	}()
	defer func() { cancel(); <-done }()

	_ = pc.Close()
	_ = ln.Close()
	waitForLog(t, &out, "error dns ", "error tcp ")
	if o := reduce(out.String()); len(o.errors) != 2 {
		t.Errorf("reduce reads %d error lines, want 2:\n%s", len(o.errors), out.String())
	}
}

func TestAMalformedQueryIsNotAnswered(t *testing.T) {
	for _, q := range [][]byte{
		nil,
		{0, 1, 0x81, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1}, // a reply, not a query
		{0, 1, 1, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1},    // two questions
		{0, 1, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0, 9, 'a'},           // a label past the end
	} {
		if _, _, err := answerQuery(q, net.ParseIP("127.0.0.1")); err == nil {
			t.Errorf("answerQuery(% x) answered", q)
		}
	}
}
