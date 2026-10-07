// Package operator is the identity role's typed store over the operator's records: the
// operator user and the operator's passkey credentials. Nothing else of sign-in is stored:
// codes, challenges and sessions live in the instance's memory.
package operator

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// The store's errors. A driver error is wrapped with its SQLSTATE and never its message,
// which can quote a value.
var (
	ErrNoOperator      = errors.New("operator: no operator is enrolled")
	ErrTwoOperators    = errors.New("operator: more than one operator row exists")
	ErrNoCredential    = errors.New("operator: no such credential")
	ErrCredentialTaken = errors.New("operator: the credential is already registered")
	ErrStore           = errors.New("operator: the store failed")
)

// Operator is the operator user.
type Operator struct {
	ID              string
	LoginIdentifier string
	Role            string
}

// Credential is one passkey credential.
type Credential struct {
	ID             []byte
	OperatorID     string
	PublicKey      []byte
	BackupEligible bool
}

// Store is the identity role's store over the operator's records.
type Store struct{ db *sql.DB }

// New returns a store over db, the identity role's pool.
func New(db *sql.DB) *Store { return &Store{db: db} }

// Operator returns the one operator, ErrNoOperator when none is enrolled, or ErrTwoOperators
// when the table holds more than one row, which nothing in the instance writes.
func (s *Store) Operator(ctx context.Context) (Operator, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT operator_id, login_identifier, role FROM operator_user LIMIT 2`)
	if err != nil {
		return Operator{}, storeErr(err)
	}
	defer rows.Close()
	var out []Operator
	for rows.Next() {
		var o Operator
		if err := rows.Scan(&o.ID, &o.LoginIdentifier, &o.Role); err != nil {
			return Operator{}, storeErr(err)
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return Operator{}, storeErr(err)
	}
	switch len(out) {
	case 0:
		return Operator{}, ErrNoOperator
	case 1:
		return out[0], nil
	}
	return Operator{}, ErrTwoOperators
}

// CreateOperator writes the operator row unless one with the same login identifier exists,
// and returns the row that is there afterwards.
func (s *Store) CreateOperator(ctx context.Context, o Operator) (Operator, error) {
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO operator_user (operator_id, login_identifier, role) VALUES ($1, $2, $3) ON CONFLICT (login_identifier) DO NOTHING`,
		o.ID, o.LoginIdentifier, o.Role); err != nil {
		return Operator{}, storeErr(err)
	}
	return s.Operator(ctx)
}

// Credentials returns the operator's credentials.
func (s *Store) Credentials(ctx context.Context, operatorID string) ([]Credential, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT credential_id, operator_id, public_key, backup_eligible FROM operator_credential WHERE operator_id = $1 ORDER BY credential_id`,
		operatorID)
	if err != nil {
		return nil, storeErr(err)
	}
	defer rows.Close()
	var out []Credential
	for rows.Next() {
		var c Credential
		if err := rows.Scan(&c.ID, &c.OperatorID, &c.PublicKey, &c.BackupEligible); err != nil {
			return nil, storeErr(err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, storeErr(err)
	}
	return out, nil
}

// Credential returns one credential by its identifier, or ErrNoCredential.
func (s *Store) Credential(ctx context.Context, id []byte) (Credential, error) {
	var c Credential
	err := s.db.QueryRowContext(ctx,
		`SELECT credential_id, operator_id, public_key, backup_eligible FROM operator_credential WHERE credential_id = $1`,
		id).Scan(&c.ID, &c.OperatorID, &c.PublicKey, &c.BackupEligible)
	if errors.Is(err, sql.ErrNoRows) {
		return Credential{}, ErrNoCredential
	}
	if err != nil {
		return Credential{}, storeErr(err)
	}
	return c, nil
}

// AddCredential writes one credential, or returns ErrCredentialTaken when its identifier is
// already registered.
func (s *Store) AddCredential(ctx context.Context, c Credential) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO operator_credential (credential_id, operator_id, public_key, backup_eligible) VALUES ($1, $2, $3, $4)`,
		c.ID, c.OperatorID, c.PublicKey, c.BackupEligible)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return ErrCredentialTaken
	}
	if err != nil {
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
