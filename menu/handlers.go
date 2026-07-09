package menu

import (
	"encoding/json"
	"net/http"

	"github.com/programuoki/pica-backend/db/sqlc"
)

type Handler struct {
	queries *sqlc.Queries
}

func NewHandler(q *sqlc.Queries) *Handler {
	return &Handler{queries: q}
}

func (h *Handler) GetMenu(w http.ResponseWriter, r *http.Request) {
	items, err := h.queries.GetMenu(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}
