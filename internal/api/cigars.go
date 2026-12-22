package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/dead-alchemy/cigar-log/internal/store"
)

// createCigar handles POST /api/cigars.
//
// This is the finished example. The other handlers follow the same steps: read
// the input, validate it, call the store, then turn the result into a response.
func (s *server) createCigar(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
		Size string `json:"size"`
	}
	if !readJSON(w, r, &in) {
		return
	}

	in.Name = strings.TrimSpace(in.Name)
	in.Size = strings.TrimSpace(in.Size)
	if in.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	cigar, err := s.store.CreateCigar(r.Context(), in.Name, in.Size)
	if errors.Is(err, store.ErrDuplicate) {
		writeError(w, http.StatusConflict, "that cigar and size are already in your list")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, cigar)
}

// listCigars handles GET /api/cigars.
//
// TODO(1): respond 200 with a []store.CigarSummary, sorted by name then size.
// Include cigars with no smokes. An empty list must be [] in JSON, not null.
func (s *server) listCigars(w http.ResponseWriter, r *http.Request) {
	notImplemented(w, r)
}

// getCigar handles GET /api/cigars/{id}.
//
// TODO(2): respond 200 with a store.CigarDetail, its smokes newest first.
// 400 if the id isn't a number, 404 if there's no such cigar.
func (s *server) getCigar(w http.ResponseWriter, r *http.Request) {
	notImplemented(w, r)
}
