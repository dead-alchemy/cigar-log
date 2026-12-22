package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/dead-alchemy/cigar-log/internal/store"
)

func TestCreateCigar(t *testing.T) {
	app := newTestApp(t)
	rec := app.do("POST", "/api/cigars", `{"name":"  Test Maduro ","size":"Toro"}`, http.StatusCreated)

	got := decode[store.Cigar](t, rec)
	want := store.Cigar{ID: 1, Name: "Test Maduro", Size: "Toro"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCreateCigarErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"missing name", `{"size":"Toro"}`, http.StatusBadRequest},
		{"blank name", `{"name":"   "}`, http.StatusBadRequest},
		{"malformed JSON", `{"name":`, http.StatusBadRequest},
		{"unknown field", `{"name":"Test","colour":"brown"}`, http.StatusBadRequest},
		{"two objects", `{"name":"A"}{"name":"B"}`, http.StatusBadRequest},
		{"duplicate, ignoring case", `{"name":"test maduro","size":"TORO"}`, http.StatusConflict},
		{"same name in another size", `{"name":"Test Maduro","size":"Churchill"}`, http.StatusCreated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp(t)
			app.seed()
			app.do("POST", "/api/cigars", tt.body, tt.wantStatus)
		})
	}
}

func TestListCigars(t *testing.T) {
	t.Skip("TODO(1): delete this line when you start on listCigars")

	app := newTestApp(t)
	if got := strings.TrimSpace(app.do("GET", "/api/cigars", "", http.StatusOK).Body.String()); got != "[]" {
		t.Errorf("empty list: got %s, want []", got)
	}

	app.seed()
	got := decode[[]store.CigarSummary](t, app.do("GET", "/api/cigars", "", http.StatusOK))
	if len(got) != 3 {
		t.Fatalf("got %d cigars, want 3", len(got))
	}
	if got[0].ID != 2 || got[1].ID != 3 || got[2].ID != 1 {
		t.Errorf("got ids %d, %d, %d, want 2, 3, 1 (by name, then size)", got[0].ID, got[1].ID, got[2].ID)
	}
	if c := got[0]; c.SmokeCount != 0 || c.AvgRating != nil || c.LastSmokedOn != nil {
		t.Errorf("unsmoked cigar: got %+v, want a zero count and nils", c)
	}
	checkMaduroToro(t, got[2])
}

func TestGetCigar(t *testing.T) {
	t.Skip("TODO(2): delete this line when you start on getCigar")

	app := newTestApp(t)
	app.seed()

	got := decode[store.CigarDetail](t, app.do("GET", "/api/cigars/1", "", http.StatusOK))
	checkMaduroToro(t, got.CigarSummary)
	if len(got.Smokes) != 2 {
		t.Fatalf("got %d smokes, want 2", len(got.Smokes))
	}
	want := store.Smoke{
		ID: 1, CigarID: 1, CigarName: "Test Maduro", CigarSize: "Toro",
		SmokedOn: "2026-03-02", Rating: 5, Notes: "Cocoa", WouldBuyAgain: true,
	}
	if got.Smokes[0] != want {
		t.Errorf("newest smoke: got %+v, want %+v", got.Smokes[0], want)
	}

	unsmoked := app.do("GET", "/api/cigars/2", "", http.StatusOK).Body.String()
	if !strings.Contains(unsmoked, `"smokes":[]`) {
		t.Errorf("unsmoked cigar: got %s, want smokes to be []", unsmoked)
	}

	app.do("GET", "/api/cigars/99", "", http.StatusNotFound)
	app.do("GET", "/api/cigars/abc", "", http.StatusBadRequest)
}

// checkMaduroToro checks the figures for cigar 1 from seed.
func checkMaduroToro(t *testing.T, c store.CigarSummary) {
	t.Helper()
	if c.ID != 1 || c.Name != "Test Maduro" || c.Size != "Toro" || c.SmokeCount != 2 {
		t.Errorf("got %+v, want Test Maduro Toro with 2 smokes", c)
	}
	if c.AvgRating == nil || *c.AvgRating != 3.5 {
		t.Errorf("got average %v, want 3.5", c.AvgRating)
	}
	if c.LastSmokedOn == nil || *c.LastSmokedOn != "2026-03-02" {
		t.Errorf("got last smoked %v, want 2026-03-02", c.LastSmokedOn)
	}
}
