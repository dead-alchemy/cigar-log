package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/dead-alchemy/cigar-log/internal/store"
)

func TestCreateSmoke(t *testing.T) {
	t.Skip("TODO(3): delete this line when you start on createSmoke")

	app := newTestApp(t)
	app.seed()
	rec := app.do("POST", "/api/smokes",
		`{"cigarId":2,"smokedOn":"2026-04-05","rating":4,"notes":" Cedar ","wouldBuyAgain":true}`,
		http.StatusCreated)

	got := decode[store.Smoke](t, rec)
	want := store.Smoke{
		ID: 4, CigarID: 2, CigarName: "Test Habano", CigarSize: "Robusto",
		SmokedOn: "2026-04-05", Rating: 4, Notes: "Cedar", WouldBuyAgain: true,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCreateSmokeErrors(t *testing.T) {
	t.Skip("TODO(3): delete this line when you start on createSmoke")

	tests := []struct {
		name string
		body string
	}{
		{"rating too low", `{"cigarId":1,"smokedOn":"2026-04-05","rating":0}`},
		{"rating too high", `{"cigarId":1,"smokedOn":"2026-04-05","rating":6}`},
		{"missing date", `{"cigarId":1,"rating":3}`},
		{"wrong date format", `{"cigarId":1,"smokedOn":"04/05/2026","rating":3}`},
		{"date that doesn't exist", `{"cigarId":1,"smokedOn":"2026-02-30","rating":3}`},
		{"unknown cigar", `{"cigarId":99,"smokedOn":"2026-04-05","rating":3}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp(t)
			app.seed()
			app.do("POST", "/api/smokes", tt.body, http.StatusBadRequest)
		})
	}
}

func TestListSmokes(t *testing.T) {
	t.Skip("TODO(4): delete this line when you start on listSmokes")

	app := newTestApp(t)
	if got := strings.TrimSpace(app.do("GET", "/api/smokes", "", http.StatusOK).Body.String()); got != "[]" {
		t.Errorf("empty list: got %s, want []", got)
	}

	app.seed()
	got := decode[[]store.Smoke](t, app.do("GET", "/api/smokes", "", http.StatusOK))
	if len(got) != 3 {
		t.Fatalf("got %d smokes, want 3", len(got))
	}
	if got[0].ID != 3 || got[1].ID != 1 || got[2].ID != 2 {
		t.Errorf("got ids %d, %d, %d, want 3, 1, 2 (newest first)", got[0].ID, got[1].ID, got[2].ID)
	}
	if got[0].CigarName != "Test Maduro" || got[0].CigarSize != "Corona" {
		t.Errorf("got cigar %q %q, want Test Maduro Corona", got[0].CigarName, got[0].CigarSize)
	}
}

func TestDeleteSmoke(t *testing.T) {
	t.Skip("TODO(5): delete this line when you start on deleteSmoke")

	app := newTestApp(t)
	app.seed()
	app.do("DELETE", "/api/smokes/1", "", http.StatusNoContent)
	app.do("DELETE", "/api/smokes/1", "", http.StatusNotFound)
	app.do("DELETE", "/api/smokes/abc", "", http.StatusBadRequest)

	var cigars, smokes int
	err := app.store.DB.QueryRowContext(t.Context(),
		`SELECT (SELECT count(*) FROM cigars), (SELECT count(*) FROM smokes)`,
	).Scan(&cigars, &smokes)
	if err != nil {
		t.Fatal(err)
	}
	if cigars != 3 || smokes != 2 {
		t.Errorf("got %d cigars and %d smokes left, want 3 and 2", cigars, smokes)
	}
}
