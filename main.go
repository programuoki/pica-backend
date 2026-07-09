package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/pressly/goose/v3"
	"github.com/programuoki/pica-backend/db/sqlc"
	_ "modernc.org/sqlite"
)

var queries *sqlc.Queries

func main() {

	database, err := sql.Open("sqlite", "pica.db")
	if err != nil {
		log.Fatal(err)
	}

	goose.SetDialect("sqlite3")
	if err := goose.Up(database, "db/migrations"); err != nil {
		log.Fatal("migration failed:", err)
	}

	defer database.Close()

	// (run schema once — see note below)
	queries = sqlc.New(database)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	r.Get("/menu", handleGetMenu)

	log.Println("Pica backend on http://localhost:8080")
	http.ListenAndServe(":8080", r)
}

func handleGetMenu(w http.ResponseWriter, r *http.Request) {
	items, err := queries.GetMenu(context.Background()) // ← generated, type-safe
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}
