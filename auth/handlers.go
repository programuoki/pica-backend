package auth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/programuoki/pica-backend/db/sqlc"
)

type Handler struct {
	queries *sqlc.Queries
}

func NewHandler(q *sqlc.Queries) *Handler {
	return &Handler{queries: q}
}

// Request/response shapes
type authRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	Token string `json:"token"`
}

// POST /register
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password required", http.StatusBadRequest)
		return
	}

	// Hash the password — NEVER store plaintext
	hash, err := HashPassword(req.Password)
	if err != nil {
		http.Error(w, "could not process password", http.StatusInternalServerError)
		return
	}

	// Create the user (password_hash is a nullable column → wrap in sql.NullString)
	user, err := h.queries.CreateUser(r.Context(), sqlc.CreateUserParams{
		Email:        req.Email,
		PasswordHash: &hash,
	})
	if err != nil {
		// Most likely a duplicate email (UNIQUE constraint)
		http.Error(w, "email already registered", http.StatusConflict)
		return
	}

	// Issue a session JWT
	token, err := CreateToken(int(user.ID), user.Email)
	if err != nil {
		http.Error(w, "could not create token", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, authResponse{Token: token})
}

// POST /login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Find the user
	user, err := h.queries.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Same generic error as bad password — don't reveal which failed
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	// A Google-only user has no password_hash → can't log in with password
	if user.PasswordHash == nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	// Verify the password against the stored hash
	if !CheckPassword(req.Password, *user.PasswordHash) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	// Issue a session JWT
	token, err := CreateToken(int(user.ID), user.Email)
	if err != nil {
		http.Error(w, "could not create token", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, authResponse{Token: token})
}

func (h *Handler) GoogleAuth(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDToken string `json:"id_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	googleUser, err := VerifyGoogleToken(body.IDToken)
	if err != nil {
		http.Error(w, "invalid google token", http.StatusUnauthorized)
		return
	}

	// Find or create the user by email (Google users have no password_hash)
	user, err := h.queries.GetUserByEmail(r.Context(), googleUser.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// New Google user — create with NULL password
			user, err = h.queries.CreateUser(r.Context(), sqlc.CreateUserParams{
				Email:        googleUser.Email,
				PasswordHash: nil, // *string nil = no password (Google-only)
			})
			if err != nil {
				http.Error(w, "could not create user", http.StatusInternalServerError)
				return
			}
		} else {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
	}

	// Issue YOUR session JWT — same as email/password login
	token, err := CreateToken(int(user.ID), user.Email)
	if err != nil {
		http.Error(w, "could not create token", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, authResponse{Token: token})
}

// small helper
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
