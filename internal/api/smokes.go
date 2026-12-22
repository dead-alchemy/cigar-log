package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/dead-alchemy/cigar-log/internal/store"
)

// createSmoke handles POST /api/smokes.
func (s *server) createSmoke(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CigarID       int64  `json:"cigarId"`
		SmokedOn      string `json:"smokedOn"`
		Rating        int    `json:"rating"`
		Notes         string `json:"notes"`
		WouldBuyAgain bool   `json:"wouldBuyAgain"`
	}
	if !readJSON(w, r, &in) {
		return
	}

	in.Notes = strings.TrimSpace(in.Notes)
	if _, err := time.Parse(time.DateOnly, in.SmokedOn); err != nil {
		writeError(w, http.StatusBadRequest, "smokedOn must be a real date, as YYYY-MM-DD")
		return
	}
	if in.Rating < 1 || in.Rating > 5 {
		writeError(w, http.StatusBadRequest, "rating must be from 1 to 5")
		return
	}

	smoke, err := s.store.CreateSmoke(r.Context(), store.Smoke{
		CigarID:       in.CigarID,
		SmokedOn:      in.SmokedOn,
		Rating:        in.Rating,
		Notes:         in.Notes,
		WouldBuyAgain: in.WouldBuyAgain,
	})
	if errors.Is(err, store.ErrNotFound) {
		// 400, not 404: the bad id is in the body, not the URL.
		writeError(w, http.StatusBadRequest, "no such cigar")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, smoke)
}

// listSmokes handles GET /api/smokes. It responds with every smoke, newest
// first.
func (s *server) listSmokes(w http.ResponseWriter, r *http.Request) {
	smokes, err := s.store.ListSmokes(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, smokes)
}

// deleteSmoke handles DELETE /api/smokes/{id}. The cigar stays.
func (s *server) deleteSmoke(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := s.store.DeleteSmoke(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "no such smoke")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
