// Package roles names the database roles, and logs the instance in as them.
//
// One NOLOGIN role owns every table, function and trigger; five login roles serve. Each
// role's name is a prefix and a kind: production uses Prefix, and every test takes its
// own, because roles belong to the whole cluster rather than to one database.
//
// The instance's database URL carries no credentials. Open sets each role's name and its
// password, derived from the instance secret, itself. During a rotation it holds the
// previous secret as well, and a pool tries it only when the database says the current
// one's password is wrong.
//
// This package runs no SQL.
package roles

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sync/atomic"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"

	"mentor.example/server/storage/secret"
)

// Prefix is the production prefix of every role name.
const Prefix = "instance_"

// Kind is what a role is for.
type Kind string

const (
	Owner        Kind = "owner"
	Conversation Kind = "conversation"
	Identity     Kind = "identity"
	Console      Kind = "console"
	Export       Kind = "export"
	Deletion     Kind = "deletion"
)

// Serving is the five serving roles, in this order.
func Serving() []Kind {
	return []Kind{Conversation, Identity, Console, Export, Deletion}
}

// Name is a role's name under a prefix.
func Name(prefix string, k Kind) string {
	return prefix + string(k)
}

// maxPrefix leaves room for the longest kind under Postgres's 63-byte name limit.
const maxPrefix = 48

// minSecret is the shortest instance secret a pool derives a password from; config
// refuses shorter ones first, and this is the second line.
const minSecret = 32

var prefixShape = regexp.MustCompile(`^[a-z][a-z0-9_]*_$`)

// ValidPrefix reports whether a prefix may name roles: Open and the migrator both check it.
func ValidPrefix(prefix string) bool {
	return len(prefix) <= maxPrefix && prefixShape.MatchString(prefix)
}

// ErrLoginRefused is a login the database refused: a wrong password, or no such role.
var ErrLoginRefused = errors.New("roles: the database refused the login")

// Pools is one pool per serving role.
type Pools struct {
	dbs   map[Kind]*sql.DB
	flags map[Kind]*atomic.Bool // whether each pool's last successful login used Previous
}

// Open prepares one pool per serving role. It does not connect.
func Open(baseURL, prefix string, s secret.Secrets) (*Pools, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, errors.New("roles: the database URL does not parse")
	}
	if u.User != nil {
		return nil, errors.New("roles: the database URL carries credentials")
	}
	if !ValidPrefix(prefix) {
		return nil, errors.New("roles: the role prefix is not a plain lower-case name ending in _")
	}
	if len(s.Current) < minSecret {
		return nil, errors.New("roles: the instance secret is shorter than 32 bytes")
	}
	p := &Pools{dbs: map[Kind]*sql.DB{}, flags: map[Kind]*atomic.Bool{}}
	for _, k := range Serving() {
		name := Name(prefix, k)
		current, err := connector(*u, name, s.Current)
		if err != nil {
			return nil, err
		}
		l := &login{current: current, usedPrevious: &atomic.Bool{}}
		if s.Previous != nil {
			if l.previous, err = connector(*u, name, s.Previous); err != nil {
				return nil, err
			}
		}
		p.dbs[k] = sql.OpenDB(l)
		p.flags[k] = l.usedPrevious
	}
	return p, nil
}

func connector(u url.URL, role string, sec []byte) (driver.Connector, error) {
	u.User = url.UserPassword(role, secret.Password(sec, role))
	cfg, err := pgx.ParseConfig(u.String())
	if err != nil {
		// The error would carry the URL; say only that it did not parse.
		return nil, errors.New("roles: the database URL is not a valid connection string")
	}
	return stdlib.GetConnector(*cfg), nil
}

// DB is a serving role's pool, or nil for Owner.
func (p *Pools) DB(k Kind) *sql.DB { return p.dbs[k] }

// UsingPrevious reports whether some pool's last successful login used the previous secret.
func (p *Pools) UsingPrevious() bool {
	for _, f := range p.flags {
		if f.Load() {
			return true
		}
	}
	return false
}

// Close closes every pool.
func (p *Pools) Close() error {
	var errs []error
	for _, k := range Serving() {
		if err := p.dbs[k].Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// login tries the current secret, and the previous one only on a wrong password.
type login struct {
	current, previous driver.Connector
	usedPrevious      *atomic.Bool
}

const invalidPassword = "28P01"
const invalidAuthorization = "28000"

func (l *login) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := l.current.Connect(ctx)
	if err == nil {
		l.usedPrevious.Store(false)
		return conn, nil
	}
	if code(err) == invalidPassword && l.previous != nil {
		conn, err = l.previous.Connect(ctx)
		if err == nil {
			l.usedPrevious.Store(true)
			return conn, nil
		}
	}
	if LoginRefused(err) {
		return nil, fmt.Errorf("%w: %w", ErrLoginRefused, err)
	}
	return nil, err
}

// LoginRefused reports whether err is the database refusing a login: a wrong password, or
// no such role. The migrator reads its first connection's failure with it too, so the two
// cannot tell a refused login apart differently.
func LoginRefused(err error) bool {
	c := code(err)
	return c == invalidPassword || c == invalidAuthorization
}

func (l *login) Driver() driver.Driver { return l.current.Driver() }

func code(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code
	}
	return ""
}
