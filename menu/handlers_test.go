package menu

import (
	"database/sql"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/programuoki/pica-backend/db/sqlc"
	_ "modernc.org/sqlite"
)

// An empty menu is an empty JSON list. The app can't read null.
func TestGetMenuEmpty(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	goose.SetDialect("sqlite3")
	if err := goose.Up(db, "../db/migrations"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DELETE FROM menu_items"); err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	NewHandler(sqlc.New(db)).GetMenu(w, httptest.NewRequest("GET", "/menu", nil))

	if got := strings.TrimSpace(w.Body.String()); w.Code != 200 || got != "[]" {
		t.Errorf("GET /menu = %d %s, want 200 []", w.Code, got)
	}
}
