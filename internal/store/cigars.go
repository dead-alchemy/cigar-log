package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ncruces/go-sqlite3"
)

// Cigar is one cigar in one size.
type Cigar struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Size string `json:"size"`
}

// CigarSummary is a cigar plus figures from its smokes. The pointers are nil
// (null in JSON) for a cigar that hasn't been smoked yet.
type CigarSummary struct {
	Cigar
	SmokeCount   int      `json:"smokeCount"`
	AvgRating    *float64 `json:"avgRating"`
	LastSmokedOn *string  `json:"lastSmokedOn"`
}

// CigarDetail is a cigar's summary plus every smoke of it, newest first.
type CigarDetail struct {
	CigarSummary
	Smokes []Smoke `json:"smokes"`
}

// CreateCigar adds a cigar. It returns ErrDuplicate if that name and size are
// already there, ignoring case.
func (s *Store) CreateCigar(ctx context.Context, name, size string) (Cigar, error) {
	c := Cigar{Name: name, Size: size}
	err := s.DB.QueryRowContext(ctx,
		`INSERT INTO cigars (name, size) VALUES (?, ?) RETURNING id`,
		name, size,
	).Scan(&c.ID)
	if errors.Is(err, sqlite3.CONSTRAINT_UNIQUE) {
		return Cigar{}, ErrDuplicate
	}
	if err != nil {
		return Cigar{}, fmt.Errorf("create cigar: %w", err)
	}
	return c, nil
}

// ListCigars returns every cigar with figures from its smokes, sorted by name
// then size. It returns an empty slice, not nil, if there are none.
func (s *Store) ListCigars(ctx context.Context) ([]CigarSummary, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT c.id, c.name, c.size, COUNT(s.id), AVG(s.rating), MAX(s.smoked_on)
		FROM cigars c
		LEFT JOIN smokes s ON s.cigar_id = c.id
		GROUP BY c.id
		ORDER BY c.name, c.size`)
	if err != nil {
		return nil, fmt.Errorf("list cigars: %w", err)
	}
	defer rows.Close()

	cigars := []CigarSummary{}
	for rows.Next() {
		var c CigarSummary
		if err := rows.Scan(&c.ID, &c.Name, &c.Size, &c.SmokeCount, &c.AvgRating, &c.LastSmokedOn); err != nil {
			return nil, fmt.Errorf("list cigars: %w", err)
		}
		cigars = append(cigars, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list cigars: %w", err)
	}
	return cigars, nil
}

// GetCigar returns one cigar with its smokes, newest first. It returns
// ErrNotFound if there's no such cigar.
func (s *Store) GetCigar(ctx context.Context, id int64) (CigarDetail, error) {
	var c CigarDetail
	err := s.DB.QueryRowContext(ctx, `
		SELECT c.id, c.name, c.size, COUNT(s.id), AVG(s.rating), MAX(s.smoked_on)
		FROM cigars c
		LEFT JOIN smokes s ON s.cigar_id = c.id
		WHERE c.id = ?
		GROUP BY c.id`, id,
	).Scan(&c.ID, &c.Name, &c.Size, &c.SmokeCount, &c.AvgRating, &c.LastSmokedOn)
	if errors.Is(err, sql.ErrNoRows) {
		return CigarDetail{}, ErrNotFound
	}
	if err != nil {
		return CigarDetail{}, fmt.Errorf("get cigar: %w", err)
	}

	c.Smokes, err = s.querySmokes(ctx, selectSmokes+` WHERE s.cigar_id = ?`+newestFirst, id)
	if err != nil {
		return CigarDetail{}, fmt.Errorf("get cigar: %w", err)
	}
	return c, nil
}
