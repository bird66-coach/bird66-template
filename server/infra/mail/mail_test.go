package mail

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"math/big"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// relay is an in-process SMTP server that records what it was sent. It offers STARTTLS
// only when startTLS is set, and speaks TLS from the first byte when implicit is set. It
// advertises AUTH PLAIN before TLS too, so a client that authenticates in the clear can.
type relay struct {
	t        *testing.T
	ln       net.Listener
	cert     tls.Certificate
	pool     *x509.CertPool
	startTLS bool
	implicit bool

	mu    sync.Mutex
	lines []string
	data  string
}

func newRelay(t *testing.T, startTLS bool) *relay { return newRelayWith(t, startTLS, false) }

func newRelayWith(t *testing.T, startTLS, implicit bool) *relay {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "relay.test"},
		DNSNames:     []string{"localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	r := &relay{t: t, ln: ln, cert: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, pool: pool, startTLS: startTLS, implicit: implicit}
	go r.serve()
	t.Cleanup(func() { ln.Close() })
	return r
}

func (r *relay) port() int { return r.ln.Addr().(*net.TCPAddr).Port }

func (r *relay) record(line string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, line)
}

func (r *relay) transcript() ([]string, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.lines...), r.data
}

func (r *relay) serve() {
	for {
		conn, err := r.ln.Accept()
		if err != nil {
			return
		}
		go r.session(conn)
	}
}

// tlsConfig is the relay's own certificate.
func (r *relay) tlsConfig() *tls.Config { return &tls.Config{Certificates: []tls.Certificate{r.cert}} }

func (r *relay) session(conn net.Conn) {
	defer conn.Close()
	secure := false
	if r.implicit {
		tc := tls.Server(conn, r.tlsConfig())
		if tc.Handshake() != nil {
			return
		}
		conn, secure = tc, true
	}
	rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	say := func(s string) { rw.WriteString(s + "\r\n"); rw.Flush() }
	say("220 relay.test ESMTP")
	for {
		line, err := rw.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		r.record(line)
		verb := strings.ToUpper(strings.SplitN(line, " ", 2)[0])
		switch {
		case verb == "EHLO" || verb == "HELO":
			if r.startTLS && !secure {
				say("250-relay.test\r\n250-STARTTLS\r\n250 AUTH PLAIN")
			} else {
				say("250-relay.test\r\n250 AUTH PLAIN")
			}
		case verb == "STARTTLS" && r.startTLS && !secure:
			say("220 go ahead")
			tc := tls.Server(conn, r.tlsConfig())
			if tc.Handshake() != nil {
				return
			}
			conn = tc
			rw = bufio.NewReadWriter(bufio.NewReader(tc), bufio.NewWriter(tc))
			secure = true
		case verb == "AUTH":
			say("235 ok")
		case verb == "MAIL" || verb == "RCPT" || verb == "NOOP" || verb == "RSET":
			say("250 ok")
		case verb == "DATA":
			say("354 go")
			var b strings.Builder
			for {
				l, err := rw.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				b.WriteString(l)
			}
			r.mu.Lock()
			r.data = b.String()
			r.mu.Unlock()
			say("250 queued")
		case verb == "QUIT":
			say("221 bye")
			return
		default:
			say("502 no")
		}
	}
}

func settings(r *relay) Settings {
	return Settings{
		Host: "localhost", Port: r.port(), TLS: "starttls",
		Username: "relay-user", Password: "relay-pass-0001",
		From: "console@example.test", HELO: "console.example.test",
		Timeout: 5 * time.Second, RootCAs: r.pool,
	}
}

func TestTheRelaySendsOverSTARTTLS(t *testing.T) {
	r := newRelay(t, true)
	m, err := New(settings(r))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Send(context.Background(), "operator@example.test", "Your code", "Your code is 123456."); err != nil {
		t.Fatalf("Send: %v", err)
	}
	lines, data := r.transcript()
	at := func(prefix string) int {
		for i, l := range lines {
			if strings.HasPrefix(strings.ToUpper(l), prefix) {
				return i
			}
		}
		return -1
	}
	if lines[0] != "EHLO console.example.test" {
		t.Errorf("the greeting is %q, want the console's host", lines[0])
	}
	tlsAt, authAt, mailAt := at("STARTTLS"), at("AUTH PLAIN"), at("MAIL FROM")
	if tlsAt < 0 || authAt < tlsAt || mailAt < authAt {
		t.Fatalf("STARTTLS at %d, AUTH at %d, MAIL at %d: TLS must come first, then authentication, then the message\n%q", tlsAt, authAt, mailAt, lines)
	}
	cred, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(strings.TrimPrefix(lines[authAt], "AUTH PLAIN")))
	if string(cred) != "\x00relay-user\x00relay-pass-0001" {
		t.Errorf("the relay was authenticated with %q", cred)
	}
	if rcpt := lines[at("RCPT TO")]; !strings.Contains(rcpt, "<operator@example.test>") {
		t.Errorf("the recipient line is %q", rcpt)
	}
	if !strings.Contains(data, "Your code is 123456.") || !strings.Contains(data, "Subject: Your code") {
		t.Errorf("the message is %q", data)
	}
}

func TestTheRelaySendsOverImplicitTLS(t *testing.T) {
	r := newRelayWith(t, false, true)
	s := settings(r)
	s.TLS = "implicit"
	m, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Send(context.Background(), "operator@example.test", "Your code", "Your code is 654321."); err != nil {
		t.Fatalf("Send: %v", err)
	}
	lines, data := r.transcript()
	authAt, mailAt := -1, -1
	for i, l := range lines {
		switch v := strings.ToUpper(l); {
		case strings.HasPrefix(v, "STARTTLS"):
			t.Errorf("STARTTLS was sent on a session that was TLS from the start: %q", lines)
		case strings.HasPrefix(v, "AUTH PLAIN") && authAt < 0:
			authAt = i
		case strings.HasPrefix(v, "MAIL FROM") && mailAt < 0:
			mailAt = i
		}
	}
	if authAt < 0 || mailAt < authAt {
		t.Fatalf("AUTH at %d, MAIL at %d: authentication must come before the message\n%q", authAt, mailAt, lines)
	}
	if !strings.Contains(data, "Your code is 654321.") {
		t.Errorf("the message is %q", data)
	}
}

func TestTheRelayRefusesASessionWithoutTLS(t *testing.T) {
	r := newRelay(t, false)
	// No credentials: authentication would refuse a plaintext session on its own, so with
	// none the TLS policy is the only thing that can stop the message.
	s := settings(r)
	s.Username, s.Password = "", ""
	m, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Send(context.Background(), "operator@example.test", "Your code", "Your code is 123456."); err == nil {
		t.Fatal("Send succeeded over a session that never offered TLS")
	}
	lines, _ := r.transcript()
	for _, l := range lines {
		if v := strings.ToUpper(l); strings.HasPrefix(v, "MAIL") || strings.HasPrefix(v, "AUTH") {
			t.Fatalf("the client sent %q without TLS", l)
		}
	}
	if _, err := New(Settings{TLS: "none"}); err == nil {
		t.Fatal("New accepted a TLS setting that is neither starttls nor implicit")
	}
}

func TestTheRelayMakesNoCallUntilSend(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	accepted := make(chan struct{}, 1)
	go func() {
		if c, err := ln.Accept(); err == nil {
			c.Close()
			accepted <- struct{}{}
		}
	}()
	port, _ := strconv.Atoi(strings.TrimPrefix(ln.Addr().String(), "127.0.0.1:"))
	if _, err := New(Settings{Host: "127.0.0.1", Port: port, TLS: "starttls", From: "console@example.test"}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-accepted:
		t.Fatal("New connected to the relay")
	case <-time.After(200 * time.Millisecond):
	}
}
