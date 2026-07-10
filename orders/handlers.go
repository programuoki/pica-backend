package orders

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

// Request body from the app
type createOrderRequest struct {
	TableNumber *string          `json:"table_number"` // nullable
	Items       []orderItemInput `json:"items"`
}

type orderItemInput struct {
	MenuItemID int    `json:"menu_item_id"`
	Name       string `json:"name"`
	PriceCents int    `json:"price_cents"`
	Quantity   int    `json:"quantity"`
}

// POST /orders  (PROTECTED — userID comes from the JWT middleware)
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	// The auth middleware put userID in the context
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if len(req.Items) == 0 {
		http.Error(w, "order must have items", http.StatusBadRequest)
		return
	}

	// Compute total server-side (NEVER trust a total sent by the client)
	total := 0
	for _, it := range req.Items {
		total += it.PriceCents * it.Quantity
	}

	// Create the order
	order, err := h.queries.CreateOrder(r.Context(), sqlc.CreateOrderParams{
		UserID:      int64(userID),
		TotalCents:  int64(total),
		TableNumber: req.TableNumber,
	})

	if err != nil {
		http.Error(w, "could not create order", http.StatusInternalServerError)
		return
	}

	// Add each line item
	for _, it := range req.Items {
		err := h.queries.AddOrderItem(r.Context(), sqlc.AddOrderItemParams{
			OrderID:    order.ID,
			MenuItemID: int64(it.MenuItemID),
			Name:       it.Name,
			PriceCents: int64(it.PriceCents),
			Quantity:   int64(it.Quantity),
		})
		if err != nil {
			http.Error(w, "could not add order item", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"id":          order.ID,
		"total_cents": order.TotalCents,
		"status":      order.Status,
	})
}

// GET /orders  (PROTECTED — returns the user's order history)
func (h *Handler) GetOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ordersList, err := h.queries.GetOrdersByUser(r.Context(), int64(userID))
	if err != nil {
		http.Error(w, "could not fetch orders", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ordersList)
}
