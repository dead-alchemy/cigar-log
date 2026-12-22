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
// It responds with every cigar, including those with no smokes, sorted by name
// then size.
func (s *server) listCigars(w http.ResponseWriter, r *http.Request) {
	cigars, err := s.store.ListCigars(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, cigars)
}

// getCigar handles GET /api/cigars/{id}.
//
// It responds with the cigar and all of its smokes, newest first.
func (s *server) getCigar(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	cigar, err := s.store.GetCigar(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "no such cigar")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, cigar)
}
