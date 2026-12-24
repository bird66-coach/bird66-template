package github

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Every failure is one of three classes.
var (
	// ErrUnreachable is no answer, or one that says to come back later.
	ErrUnreachable = errors.New("GitHub did not answer")
	// ErrRefused is an answer that says no, or one that is not in its documented shape.
	ErrRefused = errors.New("GitHub refused")
	// ErrMoved is a branch that is no longer where the caller read it.
	ErrMoved = errors.New("the branch has moved")
)

// Error is a failed call: its class, the call's fixed name, and the status GitHub answered
// with, 0 for no answer. It holds no address, no header and nothing of a body, so it can be
// logged as it is.
type Error struct {
	Class  error
	Call   string
	Status int
}

func (e *Error) Error() string {
	if e.Status == 0 {
		return "github: " + e.Call + ": " + e.Class.Error()
	}
	return fmt.Sprintf("github: %s: %s (HTTP %d)", e.Call, e.Class, e.Status)
}

func (e *Error) Unwrap() error { return e.Class }

const (
	apiVersion = "2026-03-10"
	userAgent  = "mentor-instance" // names no operator

	acceptJSON = "application/vnd.github+json"
	acceptRaw  = "application/vnd.github.raw+json"

	callTimeout = 10 * time.Second
	maxAnswer   = 10 << 20

	// What the App's own token says of its time: a minute back, for a clock that runs ahead
	// of GitHub's, and less than the ten minutes GitHub allows.
	assertionBack = time.Minute
	assertionLife = 9 * time.Minute
	// tokenSpare is how long before its end an installation token is replaced.
	tokenSpare = 5 * time.Minute
)

// permissions is all a token is ever asked for, whatever the App was given (AD-13).
var permissions = map[string]string{"contents": "write", "statuses": "read"}

// Settings is what a Client is made from.
type Settings struct {
	Base       string // the API's address, with no slash at the end
	Repository string // owner/name
	AppID      string
	Key        *rsa.PrivateKey
	Now        func() time.Time
}

// Client acts as the App on one repository. It is safe for concurrent use.
type Client struct {
	s    Settings
	name string // the repository's name without its owner
	repo string // the path every call on the repository begins with
	http *http.Client

	mu      sync.Mutex
	token   string
	expires time.Time
}

// New returns a client. It calls nobody.
func New(s Settings) *Client {
	owner, name, _ := strings.Cut(s.Repository, "/")
	return &Client{s: s, name: name, repo: "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name), http: httpClient()}
}

// httpClient follows no redirect and no proxy: the allow-list names one host, and a token
// goes to that host alone.
func httpClient() *http.Client {
	return &http.Client{
		Timeout:       callTimeout,
		Transport:     &http.Transport{ForceAttemptHTTP2: true, TLSHandshakeTimeout: callTimeout, IdleConnTimeout: time.Minute},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// request is one call. call is its fixed name, for the error.
type request struct {
	call, method, address string
	bearer                string
	accept                string // acceptJSON when empty
	body                  any
}

// send makes one call and returns the body of a 2xx answer. For any other it returns an
// *Error, and the message GitHub gave, which the caller may compare and never pass on.
func send(ctx context.Context, client *http.Client, r request) (answer []byte, message string, err error) {
	fault := func(class error, status int) error { return &Error{Class: class, Call: r.call, Status: status} }
	var body io.Reader
	if r.body != nil {
		b, err := json.Marshal(r.body)
		if err != nil {
			return nil, "", fault(ErrRefused, 0)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, r.method, r.address, body)
	if err != nil {
		return nil, "", fault(ErrRefused, 0)
	}
	if r.accept == "" {
		r.accept = acceptJSON
	}
	req.Header.Set("Accept", r.accept)
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	req.Header.Set("User-Agent", userAgent)
	if r.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if r.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+r.bearer)
	}
	// The transport's error holds the address, so it is dropped and not wrapped.
	res, err := client.Do(req)
	if err != nil {
		return nil, "", fault(ErrUnreachable, 0)
	}
	defer res.Body.Close()
	answer, err = io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
	if err != nil {
		return nil, "", fault(ErrUnreachable, res.StatusCode)
	}
	if res.StatusCode/100 == 2 {
		if len(answer) > maxAnswer {
			return nil, "", fault(ErrRefused, res.StatusCode)
		}
		return answer, "", nil
	}
	var said struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(answer, &said)
	class := ErrRefused
	switch {
	case res.StatusCode >= 500, res.StatusCode == http.StatusTooManyRequests:
		class = ErrUnreachable
	case res.StatusCode == http.StatusForbidden && (res.Header.Get("Retry-After") != "" ||
		res.Header.Get("X-RateLimit-Remaining") == "0" || strings.Contains(strings.ToLower(said.Message), "rate limit")):
		class = ErrUnreachable
	}
	return nil, said.Message, fault(class, res.StatusCode)
}

// decode reads an answer in its documented shape. ok reports whether what must be there is.
func decode(call string, answer []byte, into any, ok func() bool) error {
	if err := json.Unmarshal(answer, into); err != nil || !ok() {
		return &Error{Class: ErrRefused, Call: call, Status: http.StatusOK}
	}
	return nil
}

// status is the HTTP status of a failed call, 0 for any other error.
func status(err error) int {
	var e *Error
	if errors.As(err, &e) {
		return e.Status
	}
	return 0
}

// do makes one call on the repository with the App's token. path begins after the
// repository's own.
func (c *Client) do(ctx context.Context, r request) ([]byte, string, error) {
	token, err := c.bearer(ctx)
	if err != nil {
		return nil, "", err
	}
	r.address, r.bearer = c.s.Base+c.repo+r.address, token
	answer, message, err := send(ctx, c.http, r)
	if status(err) == http.StatusUnauthorized {
		// The App was removed or its installation changed: the next call asks for a new one.
		c.forget(token)
	}
	return answer, message, err
}

// get reads one JSON answer of the repository's.
func (c *Client) get(ctx context.Context, call, path string, into any, ok func() bool) error {
	return c.ask(ctx, request{call: call, method: http.MethodGet, address: path}, into, ok)
}

func (c *Client) post(ctx context.Context, call, path string, body, into any, ok func() bool) error {
	return c.ask(ctx, request{call: call, method: http.MethodPost, address: path, body: body}, into, ok)
}

func (c *Client) ask(ctx context.Context, r request, into any, ok func() bool) error {
	answer, _, err := c.do(ctx, r)
	if err != nil {
		return err
	}
	return decode(r.call, answer, into, ok)
}

func (c *Client) forget(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token == token {
		c.token = ""
	}
}

// bearer returns the installation token, asking for a new one when there is none or it is
// about to end. It is narrowed to the one repository and the two permissions, so it is no
// wider than AD-13 even where the operator installed the App on more or gave it more.
func (c *Client) bearer(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.s.Now()
	if c.token != "" && now.Before(c.expires.Add(-tokenSpare)) {
		return c.token, nil
	}
	assertion, err := c.assertion(now)
	if err != nil {
		return "", &Error{Class: ErrRefused, Call: "sign"}
	}

	const find = "installation"
	answer, _, err := send(ctx, c.http, request{call: find, method: http.MethodGet, address: c.s.Base + c.repo + "/installation", bearer: assertion})
	if err != nil {
		return "", err
	}
	var installation struct {
		ID int64 `json:"id"`
	}
	if err := decode(find, answer, &installation, func() bool { return installation.ID > 0 }); err != nil {
		return "", err
	}

	const ask = "token"
	answer, _, err = send(ctx, c.http, request{
		call: ask, method: http.MethodPost, bearer: assertion,
		address: fmt.Sprintf("%s/app/installations/%d/access_tokens", c.s.Base, installation.ID),
		body:    map[string]any{"repositories": []string{c.name}, "permissions": permissions},
	})
	if err != nil {
		return "", err
	}
	var token struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := decode(ask, answer, &token, func() bool { return token.Token != "" && !token.ExpiresAt.IsZero() }); err != nil {
		return "", err
	}
	c.token, c.expires = token.Token, token.ExpiresAt
	return c.token, nil
}

// assertion is the App's own token: a JWT signed with its key, by which GitHub knows the App
// and nothing of any repository.
func (c *Client) assertion(now time.Time) (string, error) {
	claims, err := json.Marshal(map[string]any{
		"iss": c.s.AppID, "iat": now.Add(-assertionBack).Unix(), "exp": now.Add(assertionLife).Unix(),
	})
	if err != nil {
		return "", err
	}
	b64 := base64.RawURLEncoding
	signed := b64.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + b64.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signed))
	sig, err := rsa.SignPKCS1v15(rand.Reader, c.s.Key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return signed + "." + b64.EncodeToString(sig), nil
}
