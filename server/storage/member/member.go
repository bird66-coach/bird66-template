// Package member is the identity role's typed store over the member row, its passkeys and the
// keys that sign the sign-in token. The operator's own records are another package's
// (storage/operator), on the same pool, so that neither door holds the other's statements.
//
// It holds the one statement that finds a member without a MemberID (AD-9): ByLogin, which
// takes a LoginIdentifier. The seam check admits it here and nowhere else.
package member

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/core"
	"mentor.example/server/storage/secret"
)

// MemberID identifies a member. It is core's type: a package above the store that may not
// import core names it here.
type MemberID = core.MemberID

// Pseudonym is what a member's log rows carry.
type Pseudonym = core.Pseudonym

// LoginIdentifier is the email address a member signs in with, trimmed and in lower case.
// It is a type of its own because it is what the seam check looks for.
type LoginIdentifier string

// The store's errors. A driver error is wrapped with its SQLSTATE and never its message,
// which quotes the failing row, address included.
var (
	ErrNoMember     = errors.New("member: no such member")
	ErrNoPasskey    = errors.New("member: no such passkey for that member")
	ErrPasskeyTaken = errors.New("member: the passkey's identifier is taken")
	ErrStore        = errors.New("member: the store failed")
)

// The least a passkey's identifier may be and the most its key may be, in bytes, as the
// table's CHECKs have them. The library that reads a passkey holds the identifier to the
// most it may be.
const (
	MinPasskeyID  = 16
	MaxPasskeyKey = 1024
)

// Passkey is one passkey as it is stored: there is no sign count, name or date.
type Passkey struct {
	ID             []byte
	PublicKey      []byte
	BackupEligible bool
}

// SigningKey is one live key that signs the sign-in token.
type SigningKey struct {
	ID        string
	Seed      []byte // the 32-byte Ed25519 seed
	CreatedAt time.Time
}

// signingKeyAAD names the column a sealed key belongs to, so that a value moved to another
// column does not open.
const signingKeyAAD = "sealed_key.private_key_sealed"

// Store is the identity role's store over the member row, its passkeys and the sign-in keys.
type Store struct {
	db      *sql.DB
	secrets secret.Secrets
}

// New returns a store over db, the identity role's pool. A key is sealed and opened with
// secrets here, so that no caller holds a sealed value or writes an unsealed one.
func New(db *sql.DB, secrets secret.Secrets) *Store { return &Store{db: db, secrets: secrets} }

// ByLogin returns the member an address belongs to, or ErrNoMember.
func (s *Store) ByLogin(ctx context.Context, login LoginIdentifier) (MemberID, error) {
	var id MemberID
	err := s.db.QueryRowContext(ctx, `SELECT member_id FROM member WHERE login_identifier = $1`, string(login)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoMember
	}
	if err != nil {
		return "", storeErr(err)
	}
	return id, nil
}

// Create writes a member row, unless the address already has one: then it writes nothing and
// reports no error. The caller asks ByLogin which row is there.
func (s *Store) Create(ctx context.Context, id MemberID, login LoginIdentifier, pseudonym Pseudonym, at time.Time) error {
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO member (member_id, login_identifier, pseudonym, created_at) VALUES ($1, $2, $3, $4) ON CONFLICT (login_identifier) DO NOTHING`,
		string(id), string(login), string(pseudonym), at); err != nil {
		return storeErr(err)
	}
	return nil
}

// Exists reports whether a member's row is there.
func (s *Store) Exists(ctx context.Context, id MemberID) (bool, error) {
	var there bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM member WHERE member_id = $1)`, string(id)).Scan(&there); err != nil {
		return false, storeErr(err)
	}
	return there, nil
}

// LoginIdentifierOf returns a member's address, empty for a member who has none, or
// ErrNoMember.
func (s *Store) LoginIdentifierOf(ctx context.Context, id MemberID) (LoginIdentifier, error) {
	var login sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT login_identifier FROM member WHERE member_id = $1`, string(id)).Scan(&login)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoMember
	}
	if err != nil {
		return "", storeErr(err)
	}
	return LoginIdentifier(login.String), nil
}

// PasskeyIDs returns the identifiers of a member's passkeys.
func (s *Store) PasskeyIDs(ctx context.Context, id MemberID) ([][]byte, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT credential_id FROM member_credential WHERE member_id = $1 ORDER BY credential_id`, string(id))
	if err != nil {
		return nil, storeErr(err)
	}
	defer rows.Close()
	var out [][]byte
	for rows.Next() {
		var one []byte
		if err := rows.Scan(&one); err != nil {
			return nil, storeErr(err)
		}
		out = append(out, one)
	}
	if err := rows.Err(); err != nil {
		return nil, storeErr(err)
	}
	return out, nil
}

// Passkey returns one passkey of a member by its identifier, or ErrNoPasskey: another
// member's is not found.
func (s *Store) Passkey(ctx context.Context, id MemberID, credentialID []byte) (Passkey, error) {
	p := Passkey{ID: credentialID}
	err := s.db.QueryRowContext(ctx,
		`SELECT public_key, backup_eligible FROM member_credential WHERE member_id = $1 AND credential_id = $2`,
		string(id), credentialID).Scan(&p.PublicKey, &p.BackupEligible)
	if errors.Is(err, sql.ErrNoRows) {
		return Passkey{}, ErrNoPasskey
	}
	if err != nil {
		return Passkey{}, storeErr(err)
	}
	return p, nil
}

// AddPasskey writes a member's passkey. It returns ErrPasskeyTaken when any member has the
// identifier already, and ErrNoMember when the member's row is not there: an insert that
// meets the row's deletion waits for it.
func (s *Store) AddPasskey(ctx context.Context, id MemberID, p Passkey) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO member_credential (credential_id, member_id, public_key, backup_eligible) VALUES ($1, $2, $3, $4)`,
		p.ID, string(id), p.PublicKey, p.BackupEligible)
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return ErrPasskeyTaken
		case "23503":
			return ErrNoMember
		}
	}
	if err != nil {
		return storeErr(err)
	}
	return nil
}

// SigningKeys returns every sign-in key that is not retired, the newest first.
func (s *Store) SigningKeys(ctx context.Context) ([]SigningKey, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT key_id, private_key_sealed, created_at FROM sealed_key WHERE purpose = 'sign_in_token' AND retired_at IS NULL ORDER BY created_at DESC, key_id`)
	if err != nil {
		return nil, storeErr(err)
	}
	defer rows.Close()
	var out []SigningKey
	for rows.Next() {
		var k SigningKey
		var sealed []byte
		if err := rows.Scan(&k.ID, &sealed, &k.CreatedAt); err != nil {
			return nil, storeErr(err)
		}
		if k.Seed, err = secret.Open(s.secrets, signingKeyAAD, sealed); err != nil {
			return nil, fmt.Errorf("%w: a sign-in key does not open", ErrStore)
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		return nil, storeErr(err)
	}
	return out, nil
}

// AddSigningKey seals a key and writes it.
func (s *Store) AddSigningKey(ctx context.Context, k SigningKey) error {
	sealed, err := secret.Seal(s.secrets, signingKeyAAD, k.Seed)
	if err != nil {
		return fmt.Errorf("%w: a sign-in key was not sealed", ErrStore)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO sealed_key (key_id, purpose, private_key_sealed, created_at) VALUES ($1, 'sign_in_token', $2, $3)`,
		k.ID, sealed, k.CreatedAt); err != nil {
		return storeErr(err)
	}
	return nil
}

// storeErr keeps the SQLSTATE and drops the driver's message.
func storeErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return fmt.Errorf("%w (SQLSTATE %s)", ErrStore, pg.Code)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrStore, err)
	}
	return ErrStore
}
