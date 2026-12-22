package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/ncruces/go-sqlite3"
)

// Smoke is one time you smoked a cigar. CigarName and CigarSize come from a
// join, so the history list doesn't need a second request.
type Smoke struct {
	ID            int64  `json:"id"`
	CigarID       int64  `json:"cigarId"`
	CigarName     string `json:"cigarName"`
	CigarSize     string `json:"cigarSize"`
	SmokedOn      string `json:"smokedOn"` // YYYY-MM-DD
	Rating        int    `json:"rating"`   // 1 to 5
	Notes         string `json:"notes"`
	WouldBuyAgain bool   `json:"wouldBuyAgain"`
}

// selectSmokes picks the columns that scanSmoke reads, in the same order.
const selectSmokes = `
	SELECT s.id, s.cigar_id, c.name, c.size, s.smoked_on, s.rating, s.notes, s.would_buy_again
	FROM smokes s
	JOIN cigars c ON c.id = s.cigar_id`

// newestFirst breaks ties on date by putting the smoke added last first.
const newestFirst = ` ORDER BY s.smoked_on DESC, s.id DESC`

// CreateSmoke adds a smoke and returns it with its ID and the cigar's name and
// size filled in. It returns ErrNotFound if there's no such cigar.
func (s *Store) CreateSmoke(ctx context.Context, in Smoke) (Smoke, error) {
	res, err := s.DB.ExecContext(ctx, `
		INSERT INTO smokes (cigar_id, smoked_on, rating, notes, would_buy_again)
		VALUES (?, ?, ?, ?, ?)`,
		in.CigarID, in.SmokedOn, in.Rating, in.Notes, in.WouldBuyAgain,
	)
	if errors.Is(err, sqlite3.CONSTRAINT_FOREIGNKEY) {
		return Smoke{}, ErrNotFound
	}
	if err != nil {
		return Smoke{}, fmt.Errorf("create smoke: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Smoke{}, fmt.Errorf("create smoke: %w", err)
	}

	smoke, err := scanSmoke(s.DB.QueryRowContext(ctx, selectSmokes+` WHERE s.id = ?`, id))
	if err != nil {
		return Smoke{}, fmt.Errorf("read new smoke: %w", err)
	}
	return smoke, nil
}

// ListSmokes returns every smoke, newest first. It returns an empty slice, not
// nil, if there are none.
func (s *Store) ListSmokes(ctx context.Context) ([]Smoke, error) {
	smokes, err := s.querySmokes(ctx, selectSmokes+newestFirst)
	if err != nil {
		return nil, fmt.Errorf("list smokes: %w", err)
	}
	return smokes, nil
}

// DeleteSmoke deletes one smoke. It returns ErrNotFound if there's no such
// smoke.
func (s *Store) DeleteSmoke(ctx context.Context, id int64) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM smokes WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete smoke: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete smoke: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// querySmokes runs a query built on selectSmokes and collects the rows.
func (s *Store) querySmokes(ctx context.Context, query string, args ...any) ([]Smoke, error) {
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	smokes := []Smoke{}
	for rows.Next() {
		smoke, err := scanSmoke(rows)
		if err != nil {
			return nil, err
		}
		smokes = append(smokes, smoke)
	}
	return smokes, rows.Err()
}

// scanSmoke reads one row of selectSmokes from a *sql.Row or *sql.Rows.
func scanSmoke(row interface{ Scan(...any) error }) (Smoke, error) {
	var sm Smoke
	err := row.Scan(&sm.ID, &sm.CigarID, &sm.CigarName, &sm.CigarSize,
		&sm.SmokedOn, &sm.Rating, &sm.Notes, &sm.WouldBuyAgain)
	return sm, err
}
