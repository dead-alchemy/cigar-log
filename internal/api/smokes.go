package api

import "net/http"

// createSmoke handles POST /api/smokes.
//
// TODO(3): the body has cigarId, smokedOn, rating, notes, and wouldBuyAgain.
// Respond 201 with the new store.Smoke, including the cigar's name and size.
// 400 if smokedOn isn't a real YYYY-MM-DD date, rating isn't 1 to 5, or the
// cigar doesn't exist.
func (s *server) createSmoke(w http.ResponseWriter, r *http.Request) {
	notImplemented(w, r)
}

// listSmokes handles GET /api/smokes.
//
// TODO(4): respond 200 with a []store.Smoke, newest first. When two share a
// date, the one added last comes first. An empty list must be [], not null.
func (s *server) listSmokes(w http.ResponseWriter, r *http.Request) {
	notImplemented(w, r)
}

// deleteSmoke handles DELETE /api/smokes/{id}.
//
// TODO(5): respond 204 with no body. 400 if the id isn't a number, 404 if
// there's no such smoke. The cigar stays.
func (s *server) deleteSmoke(w http.ResponseWriter, r *http.Request) {
	notImplemented(w, r)
}
