package orders

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/programuoki/pica-backend/db/sqlc"
	_ "modernc.org/sqlite"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	goose.SetDialect("sqlite3")
	if err := goose.Up(db, "../db/migrations"); err != nil {
		t.Fatal(err)
	}
	return db
}

func getOrders(db *sql.DB, userID int) (int, string) {
	r := httptest.NewRequest("GET", "/orders", nil)
	r = r.WithContext(context.WithValue(r.Context(), "userID", userID))
	w := httptest.NewRecorder()
	NewHandler(sqlc.New(db)).GetOrders(w, r)
	return w.Code, strings.TrimSpace(w.Body.String())
}

// A user with no orders gets an empty JSON list. The app can't read null and
// showed an error instead of "No orders yet".
func TestGetOrdersEmpty(t *testing.T) {
	if code, body := getOrders(newTestDB(t), 1); code != 200 || body != "[]" {
		t.Errorf("GET /orders = %d %s, want 200 []", code, body)
	}
}

func TestGetOrdersOnlyOwn(t *testing.T) {
	db := newTestDB(t)
	for _, q := range []string{
		"INSERT INTO users (id, email, password_hash) VALUES (1, 'a@test.lt', 'x'), (2, 'b@test.lt', 'x')",
		"INSERT INTO orders (user_id, total_cents) VALUES (1, 850)",
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if code, body := getOrders(db, 1); code != 200 || !strings.Contains(body, `"total_cents":850`) {
		t.Errorf("user 1: GET /orders = %d %s, want their order", code, body)
	}
	if code, body := getOrders(db, 2); code != 200 || body != "[]" {
		t.Errorf("user 2: GET /orders = %d %s, want 200 []", code, body)
	}
}

func TestGetOrderItemsEmpty(t *testing.T) {
	items, err := sqlc.New(newTestDB(t)).GetOrderItems(context.Background(), 1)
	if err != nil || items == nil {
		t.Errorf("GetOrderItems = %v, %v, want an empty list", items, err)
	}
}
