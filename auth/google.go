package auth

import (
	"context"
	"fmt"
	"os"

	"google.golang.org/api/idtoken"
)

// WEB client ID from Google Cloud Console (the audience the token must match).
// Read from env — set GOOGLE_WEB_CLIENT_ID locally (.env) and on Railway.
func googleWebClientID() string {
	return os.Getenv("GOOGLE_WEB_CLIENT_ID")
}

type GoogleUser struct {
	Email string
	Sub   string // Google's unique user ID — use THIS as the identity, not email
}

func VerifyGoogleToken(idTokenString string) (*GoogleUser, error) {
	clientID := googleWebClientID()
	if clientID == "" {
		return nil, fmt.Errorf("GOOGLE_WEB_CLIENT_ID not set")
	}

	payload, err := idtoken.Validate(context.Background(), idTokenString, clientID)
	if err != nil {
		return nil, fmt.Errorf("invalid google token: %w", err)
	}
	// idtoken.Validate already checked signature, aud, exp, iss — we just read claims
	email, _ := payload.Claims["email"].(string)
	return &GoogleUser{
		Email: email,
		Sub:   payload.Subject, // the "sub" claim — stable unique ID
	}, nil
}
