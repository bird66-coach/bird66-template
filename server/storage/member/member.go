// Package member is the identity role's typed store over the member row, its passkeys, its host
// links, what the front door records of it, and the keys that sign the sign-in token and the ID
// token. The operator's own records are another package's (storage/operator), on the same pool, so that neither door holds the other's statements.
//
// It holds the two statements that find a member without a MemberID (AD-9): ByLogin, which
// takes a LoginIdentifier, and ByHostIdentity, which takes a HostIdentity. The seam check admits
// them here and nowhere else.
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

// HostIdentity is who a person is to a host platform or a federated provider: the issuer, and
// the identifier the issuer gave them. It is a type of its own for the same reason.
type HostIdentity struct{ Issuer, Subject string }

// KeyPurpose is what a sealed key signs.
type KeyPurpose string

// The purposes this store reads and writes.
const (
	SignInToken KeyPurpose = "sign_in_token"
	IDToken     KeyPurpose = "id_token"
)

// The store's errors. A driver error is wrapped with its SQLSTATE and never its message,
// which quotes the failing row, address included.
var (
	ErrNoMember        = errors.New("member: no such member")
	ErrNoPasskey       = errors.New("member: no such passkey for that member")
	ErrPasskeyTaken    = errors.New("member: the passkey's identifier is taken")
	ErrLinkTaken       = errors.New("member: the host identity has a member already")
	ErrNoKey           = errors.New("member: the purpose has no key")
	ErrRotationInHand  = errors.New("member: the key before this one is still live")
	ErrNothingToRetire = errors.New("member: no retired key is still live")
	ErrStore           = errors.New("member: the store failed")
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

// SigningKey is one key that signs, for one purpose.
type SigningKey struct {
	ID string
	// Private is what the purpose's package makes of a key: a 32-byte Ed25519 seed for the
	// sign-in token, PKCS #8 for the ID token.
	Private   []byte
	CreatedAt time.Time
	RetiredAt time.Time // the end of the key's overlap; zero for the one that signs
}

// signingKeyAAD names the column a sealed key belongs to, so that a value moved to another
// column does not open.
const signingKeyAAD = "sealed_key.private_key_sealed"

// Store is the identity role's store over the member row, its passkeys and links, and the
// signing keys.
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

// ByHostIdentity returns the member a host platform or a federated provider names, or
// ErrNoMember.
func (s *Store) ByHostIdentity(ctx context.Context, who HostIdentity) (MemberID, error) {
	var id MemberID
	err := s.db.QueryRowContext(ctx, `SELECT member_id FROM host_link WHERE host_issuer = $1 AND host_member_id = $2`,
		who.Issuer, who.Subject).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoMember
	}
	if err != nil {
		return "", storeErr(err)
	}
	return id, nil
}

// CreateLinked writes a member who has no login identifier and the link to the identity they
// came with, in one statement, so that neither stands without the other. It returns
// ErrLinkTaken, and writes nothing, when the identity has a member already.
func (s *Store) CreateLinked(ctx context.Context, id MemberID, who HostIdentity, pseudonym Pseudonym, at time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`WITH made AS (INSERT INTO member (member_id, pseudonym, created_at) VALUES ($1, $2, $3) RETURNING member_id)
		INSERT INTO host_link (host_issuer, host_member_id, member_id) SELECT $4, $5, member_id FROM made`,
		string(id), string(pseudonym), at, who.Issuer, who.Subject)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.TableName == "host_link" {
		return ErrLinkTaken
	}
	if err != nil {
		return storeErr(err)
	}
	return nil
}

// SigningKeys returns every key of a purpose that is live at a moment: not retired, or
// retired from a moment still to come. The one that is not retired comes first.
func (s *Store) SigningKeys(ctx context.Context, purpose KeyPurpose, at time.Time) ([]SigningKey, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT key_id, private_key_sealed, created_at, retired_at FROM sealed_key
		WHERE purpose = $1 AND (retired_at IS NULL OR retired_at > $2)
		ORDER BY retired_at DESC NULLS FIRST, created_at DESC, key_id`, string(purpose), at)
	if err != nil {
		return nil, storeErr(err)
	}
	defer rows.Close()
	var out []SigningKey
	for rows.Next() {
		var k SigningKey
		var sealed []byte
		var retired sql.NullTime
		if err := rows.Scan(&k.ID, &sealed, &k.CreatedAt, &retired); err != nil {
			return nil, storeErr(err)
		}
		k.RetiredAt = retired.Time
		if k.Private, err = secret.Open(s.secrets, signingKeyAAD, sealed); err != nil {
			return nil, fmt.Errorf("%w: a signing key does not open", ErrStore)
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		return nil, storeErr(err)
	}
	return out, nil
}

// AddSigningKey seals a purpose's first key and writes it.
func (s *Store) AddSigningKey(ctx context.Context, purpose KeyPurpose, k SigningKey) error {
	sealed, err := secret.Seal(s.secrets, signingKeyAAD, k.Private)
	if err != nil {
		return fmt.Errorf("%w: a signing key was not sealed", ErrStore)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO sealed_key (key_id, purpose, private_key_sealed, created_at) VALUES ($1, $2, $3, $4)`,
		k.ID, string(purpose), sealed, k.CreatedAt); err != nil {
		return storeErr(err)
	}
	return nil
}

// RotateSigningKey writes a purpose's new key and retires the one before it from a moment to
// come, in one transaction. It returns ErrNoKey when the purpose has no key, and
// ErrRotationInHand when a key retired earlier is still live at now.
//
// The number comes first, in a statement of its own: its lock puts two rotations in a row, and
// each later statement reads what the one before it left.
func (s *Store) RotateSigningKey(ctx context.Context, purpose KeyPurpose, k SigningKey, now, until time.Time) error {
	sealed, err := secret.Seal(s.secrets, signingKeyAAD, k.Private)
	if err != nil {
		return fmt.Errorf("%w: a signing key was not sealed", ErrStore)
	}
	return s.numbered(ctx, purpose, ErrNoKey, func(tx *sql.Tx, seq int64) error {
		var inHand bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM sealed_key WHERE purpose = $1 AND retired_at > $2)`,
			string(purpose), now).Scan(&inHand); err != nil {
			return storeErr(err)
		}
		if inHand {
			return ErrRotationInHand
		}
		if _, err := tx.ExecContext(ctx, `UPDATE sealed_key SET retired_at = $2, retirement_seq = $3 WHERE purpose = $1 AND retired_at IS NULL`,
			string(purpose), until, seq); err != nil {
			return storeErr(err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO sealed_key (key_id, purpose, private_key_sealed, created_at) VALUES ($1, $2, $3, $4)`,
			k.ID, string(purpose), sealed, k.CreatedAt); err != nil {
			return storeErr(err)
		}
		return nil
	})
}

// RetireSigningKey brings forward to now the end of the key that a rotation retired, under a
// new number. It returns ErrNothingToRetire when no such key is live: the key that signs is
// never taken.
func (s *Store) RetireSigningKey(ctx context.Context, purpose KeyPurpose, now time.Time) error {
	return s.numbered(ctx, purpose, ErrNothingToRetire, func(tx *sql.Tx, seq int64) error {
		res, err := tx.ExecContext(ctx, `UPDATE sealed_key SET retired_at = $2, retirement_seq = $3 WHERE purpose = $1 AND retired_at > $2`,
			string(purpose), now, seq)
		if err != nil {
			return storeErr(err)
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return ErrNothingToRetire
		}
		return nil
	})
}

// numbered runs do in a transaction that holds the next revocation number, or returns none
// when the purpose has no key.
func (s *Store) numbered(ctx context.Context, purpose KeyPurpose, none error, do func(tx *sql.Tx, seq int64) error) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return storeErr(err)
	}
	defer func() { _ = tx.Rollback() }()
	var seq int64
	err = tx.QueryRowContext(ctx, `SELECT next_revocation_seq() FROM sealed_key WHERE purpose = $1 LIMIT 1`, string(purpose)).Scan(&seq)
	if errors.Is(err, sql.ErrNoRows) {
		return none
	}
	if err != nil {
		return storeErr(err)
	}
	if err := do(tx, seq); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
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
