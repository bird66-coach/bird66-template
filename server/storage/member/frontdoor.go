package member

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"mentor.example/server/core"
)

// Of the four functions below, the first three never read the member's pseudonym into Go: each
// statement takes it from the member's own row, so there is nothing here to log.

// FrontDoorEvents returns the newest recorded version of each front-door event a member has,
// by the event's type, or ErrNoMember. The log itself is not this role's to read: the schema's
// own function answers for one pseudonym.
func (s *Store) FrontDoorEvents(ctx context.Context, id MemberID) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT e.event_type, e.version FROM member m LEFT JOIN LATERAL front_door_events(m.pseudonym) e ON true WHERE m.member_id = $1`,
		string(id))
	if err != nil {
		return nil, storeErr(err)
	}
	defer rows.Close()
	out, there := map[string]string{}, false
	for rows.Next() {
		there = true
		var event, version sql.NullString
		if err := rows.Scan(&event, &version); err != nil {
			return nil, storeErr(err)
		}
		if event.Valid {
			out[event.String] = version.String
		}
	}
	if err := rows.Err(); err != nil {
		return nil, storeErr(err)
	}
	if !there {
		return nil, ErrNoMember
	}
	return out, nil
}

// appendForMember appends one event under a member's own pseudonym. A member who is gone gives
// it no row, so it appends nothing.
const appendForMember = `SELECT append_event_log(m.pseudonym, NULL, $2, $3, $4, NULL, NULL) FROM member m WHERE m.member_id = $1`

// AppendFrontDoorEvent records one front-door event with its version, and its modality when it
// has one. It returns ErrNoMember, and writes nothing, when the member's row is not there.
func (s *Store) AppendFrontDoorEvent(ctx context.Context, id MemberID, event, modality, version string) error {
	res, err := s.db.ExecContext(ctx, appendForMember, string(id), event, sql.NullString{String: modality, Valid: modality != ""}, version)
	return oneMember(res, err)
}

// AcceptTerms records that a member accepted the member terms at a version: the key that a
// consent record is found by, kept until a date, the terms event, and the consent record under
// the new consent pseudonym. All three are written or none is.
//
// The key names the member as their own row does, by their address or, when they have none, by
// their host link. The order is one for every writer of two logs, since each append holds its
// log's lock to the end of the transaction, and the appends refuse any other isolation level.
func (s *Store) AcceptTerms(ctx context.Context, id MemberID, consent Pseudonym, version string, until time.Time) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return storeErr(err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx,
		`INSERT INTO consent_key (consent_pseudonym, login_identifier, host_issuer, host_member_id, retention_date)
		SELECT $2, m.login_identifier, h.host_issuer, h.host_member_id, $3
		FROM member m LEFT JOIN LATERAL (
			SELECT l.host_issuer, l.host_member_id FROM host_link l
			WHERE l.member_id = m.member_id AND m.login_identifier IS NULL
			ORDER BY l.host_issuer, l.host_member_id LIMIT 1) h ON true
		WHERE m.member_id = $1`,
		string(id), string(consent), until.UTC())
	if err := oneMember(res, err); err != nil {
		return err
	}
	res, err = tx.ExecContext(ctx, appendForMember, string(id), core.EventTerms, sql.NullString{}, version)
	if err := oneMember(res, err); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `SELECT append_consent_record($1, $2, $3)`, string(consent), core.ConsentMemberTerms, version); err != nil {
		return storeErr(err)
	}
	if err := tx.Commit(); err != nil {
		return storeErr(err)
	}
	return nil
}

// oneMember is what a statement that writes for one member came to: ErrNoMember when it
// touched no row.
func oneMember(res sql.Result, err error) error {
	if err != nil {
		return storeErr(err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return storeErr(err)
	} else if n == 0 {
		return ErrNoMember
	}
	return nil
}

// PseudonymOf returns what a member's log rows carry, or ErrNoMember. The front door does not
// ask it: it is for a session's start.
func (s *Store) PseudonymOf(ctx context.Context, id MemberID) (Pseudonym, error) {
	var p Pseudonym
	err := s.db.QueryRowContext(ctx, `SELECT pseudonym FROM member WHERE member_id = $1`, string(id)).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoMember
	}
	if err != nil {
		return "", storeErr(err)
	}
	return p, nil
}
