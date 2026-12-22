package store

import (
	"context"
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
