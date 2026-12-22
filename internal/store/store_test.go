package store

import (
	"path/filepath"
	"testing"
)

func TestReopenAndBackup(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "log with spaces.db")

	st, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateCigar(ctx, "Test", ""); err != nil {
		t.Fatal(err)
	}
	st.Close()

	// Opening again must not rerun migrations.
	st, err = Open(ctx, path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer st.Close()

	backupPath := filepath.Join(t.TempDir(), "backup.db")
	if err := st.Backup(ctx, backupPath); err != nil {
		t.Fatal(err)
	}
	backup, err := Open(ctx, backupPath)
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	defer backup.Close()

	var n int
	if err := backup.DB.QueryRowContext(ctx, `SELECT count(*) FROM cigars`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("backup has %d cigars, want 1", n)
	}
}

func TestForeignKeysAreOn(t *testing.T) {
	st, err := Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	_, err = st.DB.ExecContext(t.Context(),
		`INSERT INTO smokes (cigar_id, smoked_on, rating) VALUES (99, '2026-01-01', 3)`)
	if err == nil {
		t.Error("inserted a smoke for a cigar that doesn't exist")
	}
}
