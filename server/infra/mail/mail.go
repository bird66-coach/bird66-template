// Package mail is the SMTP infrastructure adapter: a concrete type, with no vendor-swap
// interface. It sends one plain-text message at a time through the operator's relay, over
// TLS or not at all.
package mail

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"time"

	gomail "github.com/wneessen/go-mail"
)

// ErrSend is returned for any message the relay did not accept. It carries no address and
// no part of the message.
var ErrSend = errors.New("mail: the relay did not accept the message")

// Settings are the relay's, as configuration gives them.
type Settings struct {
	Host     string
	Port     int
	TLS      string // "starttls" or "implicit"
	Username string // empty when the relay takes no authentication
	Password string
	From     string

	// HELO is the name the client gives the relay: the console's host, never the machine's.
	HELO string

	// Timeout bounds the connection and every command after it.
	Timeout time.Duration

	// RootCAs, when set, is the only trust store for the relay's certificate. Nil means the
	// system's.
	RootCAs *x509.CertPool
}

// Relay sends through the configured relay. It connects only inside Send.
type Relay struct {
	settings Settings
}

// New returns a relay for the settings. It makes no network call, and refuses a TLS setting
// that is neither of the two.
func New(s Settings) (*Relay, error) {
	if s.TLS != "starttls" && s.TLS != "implicit" {
		return nil, fmt.Errorf("mail: TLS must be starttls or implicit")
	}
	if s.Timeout <= 0 {
		s.Timeout = 15 * time.Second
	}
	return &Relay{settings: s}, nil
}

// Send sends one plain-text message to one address.
func (r *Relay) Send(ctx context.Context, to, subject, body string) error {
	s := r.settings
	opts := []gomail.Option{
		gomail.WithPort(s.Port),
		gomail.WithHELO(s.HELO),
		gomail.WithTimeout(s.Timeout),
		gomail.WithTLSConfig(&tls.Config{ServerName: s.Host, RootCAs: s.RootCAs, MinVersion: tls.VersionTLS12}),
	}
	if s.TLS == "implicit" {
		opts = append(opts, gomail.WithSSL())
	} else {
		opts = append(opts, gomail.WithTLSPolicy(gomail.TLSMandatory))
	}
	if s.Username != "" {
		opts = append(opts, gomail.WithSMTPAuth(gomail.SMTPAuthAutoDiscover),
			gomail.WithUsername(s.Username), gomail.WithPassword(s.Password))
	}
	client, err := gomail.NewClient(s.Host, opts...)
	if err != nil {
		return ErrSend
	}
	msg := gomail.NewMsg()
	if msg.From(s.From) != nil || msg.To(to) != nil {
		return ErrSend
	}
	msg.Subject(subject)
	msg.SetBodyString(gomail.TypeTextPlain, body)
	if err := client.DialAndSendWithContext(ctx, msg); err != nil {
		return ErrSend
	}
	return nil
}
