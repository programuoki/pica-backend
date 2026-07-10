package payment

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/paymentintent"
)

type Handler struct{}

func NewHandler() *Handler {
	key := os.Getenv("STRIPE_SECRET_KEY")
	if key == "" {
		log.Println("WARNING: STRIPE_SECRET_KEY is not set — payments will fail")
	}
	stripe.Key = key
	return &Handler{}
}

type createIntentRequest struct {
	AmountCents int `json:"amount_cents"`
}

type createIntentResponse struct {
	ClientSecret string `json:"client_secret"`
}

// POST /create-payment-intent  (PROTECTED)
func (h *Handler) CreatePaymentIntent(w http.ResponseWriter, r *http.Request) {
	// user must be authenticated (reuse your RequireAuth middleware)
	_, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req createIntentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if req.AmountCents <= 0 {
		http.Error(w, "invalid amount", http.StatusBadRequest)
		return
	}

	// Create a PaymentIntent with Stripe
	params := &stripe.PaymentIntentParams{
		Amount:   new(int64(req.AmountCents)),
		Currency: new(string(stripe.CurrencyEUR)),
	}
	// enable automatic payment methods (cards, etc.)
	params.AutomaticPaymentMethods = &stripe.PaymentIntentAutomaticPaymentMethodsParams{
		Enabled: new(true),
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		log.Printf("stripe error: %v", err) // ← see the real cause
		http.Error(w, "could not create payment intent", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(createIntentResponse{
		ClientSecret: pi.ClientSecret,
	})
}
