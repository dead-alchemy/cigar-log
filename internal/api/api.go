// Package api is the HTTP layer: routing, reading requests, and writing JSON.
// The SQL lives in package store.
package api

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/dead-alchemy/cigar-log/internal/store"
)

const maxBodyBytes = 64 << 10

type server struct {
	store *store.Store
}

// New returns a handler for the API, with the front end at every other path.
func New(st *store.Store, frontEnd fs.FS) http.Handler {
	s := &server{store: st}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/cigars", s.createCigar)
	mux.HandleFunc("GET /api/cigars", s.listCigars)
	mux.HandleFunc("GET /api/cigars/{id}", s.getCigar)
	mux.HandleFunc("POST /api/smokes", s.createSmoke)
	mux.HandleFunc("GET /api/smokes", s.listSmokes)
	mux.HandleFunc("DELETE /api/smokes/{id}", s.deleteSmoke)

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "no such endpoint")
	})
	mux.HandleFunc("GET /healthz", s.health)
	mux.Handle("/", http.FileServerFS(frontEnd))

	// There's no login, so this stops other websites open in your browser from
	// sending writes to the app.
	return http.NewCrossOriginProtection().Handler(mux)
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DB.PingContext(r.Context()); err != nil {
		serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// readJSON decodes the request body into dst. If it can't, it writes a 400 and
// returns false, and the handler should just return.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON: expected a single object")
		return false
	}
	return true
}

// pathID reads the {id} in the URL. If it isn't a number, it writes a 400 and
// returns false, and the handler should just return.
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be a number")
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// serverError logs the real error and sends the client a generic one.
func serverError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "something went wrong")
}
