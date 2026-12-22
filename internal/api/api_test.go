package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/dead-alchemy/cigar-log/internal/store"
)

// testApp is the real handler on a new, empty database.
type testApp struct {
	t       *testing.T
	store   *store.Store
	handler http.Handler
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	frontEnd := fstest.MapFS{"index.html": {Data: []byte("front end")}}
	return &testApp{t: t, store: st, handler: New(st, frontEnd)}
}

// do sends a request and fails the test if the status isn't the one expected.
func (a *testApp) do(method, path, body string, wantStatus int) *httptest.ResponseRecorder {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		a.t.Fatalf("%s %s: got status %d, want %d; body: %s", method, path, rec.Code, wantStatus, rec.Body)
	}
	return rec
}

// exec runs SQL directly, so a test can set up rows without other endpoints.
func (a *testApp) exec(query string, args ...any) {
	a.t.Helper()
	if _, err := a.store.DB.ExecContext(a.t.Context(), query, args...); err != nil {
		a.t.Fatal(err)
	}
}

// seed adds three cigars and three smokes. Cigar 2 has no smokes.
func (a *testApp) seed() {
	a.t.Helper()
	a.exec(`INSERT INTO cigars (id, name, size) VALUES
		(1, 'Test Maduro', 'Toro'),
		(2, 'Test Habano', 'Robusto'),
		(3, 'Test Maduro', 'Corona')`)
	a.exec(`INSERT INTO smokes (id, cigar_id, smoked_on, rating, notes, would_buy_again) VALUES
		(1, 1, '2026-03-02', 5, 'Cocoa', 1),
		(2, 1, '2026-01-10', 2, '', 0),
		(3, 3, '2026-03-02', 4, '', 1)`)
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %s: %v", rec.Body, err)
	}
	return v
}

func TestRouting(t *testing.T) {
	app := newTestApp(t)
	app.do("GET", "/healthz", "", http.StatusNoContent)
	app.do("GET", "/api/nope", "", http.StatusNotFound)
	if got := app.do("GET", "/", "", http.StatusOK).Body.String(); got != "front end" {
		t.Errorf("GET / returned %q, want the front end", got)
	}
}

func TestCrossOriginWriteIsRejected(t *testing.T) {
	app := newTestApp(t)
	req := httptest.NewRequest("POST", "/api/cigars", strings.NewReader(`{"name":"Test"}`))
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	app.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusForbidden)
	}
}
