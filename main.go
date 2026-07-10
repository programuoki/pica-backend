package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
	"github.com/programuoki/pica-backend/auth"
	"github.com/programuoki/pica-backend/db/sqlc"
	"github.com/programuoki/pica-backend/menu"
	"github.com/programuoki/pica-backend/orders"
	"github.com/programuoki/pica-backend/payment"
	_ "modernc.org/sqlite"
)

func main() {

	_ = godotenv.Load()
	// DB path from env (Railway volume) — falls back to local file
	dbPath := getEnv("DB_PATH", "pica.db")
	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal("failed to open db:", err)
	}
	defer database.Close()

	goose.SetDialect("sqlite3")
	if err := goose.Up(database, "db/migrations"); err != nil {
		log.Fatal("migration failed:", err)
	}

	queries := sqlc.New(database)
	authHandler := auth.NewHandler(queries)
	menuHandler := menu.NewHandler(queries)
	ordersHandler := orders.NewHandler(queries)

	paymentHandler := payment.NewHandler()

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	r.Get("/menu", menuHandler.GetMenu)

	// Auth (public — no token required)
	r.Post("/register", authHandler.Register)
	r.Post("/login", authHandler.Login)

	r.Post("/auth/google", authHandler.GoogleAuth)

	// Protected routes — RequireAuth middleware guards all of these
	r.Group(func(protected chi.Router) {
		protected.Use(auth.RequireAuth)

		protected.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			userID := r.Context().Value("userID")
			w.Write([]byte("you are user " + fmt.Sprint(userID)))
		})

		// Orders (authed — userID read from the JWT)
		protected.Post("/orders", ordersHandler.CreateOrder)
		protected.Get("/orders", ordersHandler.GetOrders)

		// stripe Payment
		protected.Post("/create-payment-intent", paymentHandler.CreatePaymentIntent)

	})

	// Port from env (Railway sets PORT) — falls back to 8080 locally
	port := getEnv("PORT", "8080")
	log.Println("Pica backend running on port " + port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}

// getEnv reads an env var, returning fallback if unset
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
