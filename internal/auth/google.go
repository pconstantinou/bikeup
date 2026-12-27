package auth

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/api/idtoken"
)

type GoogleIdentity struct {
	Subject       string
	Email         string
	EmailVerified bool
}

type GoogleVerifier interface {
	Verify(ctx context.Context, idToken string) (*GoogleIdentity, error)
}

type googleVerifier struct {
	clientID string
	devMode  bool
}

func NewGoogleVerifier(clientID string, devMode bool) GoogleVerifier {
	return &googleVerifier{clientID: clientID, devMode: devMode}
}

func (v *googleVerifier) Verify(ctx context.Context, raw string) (*GoogleIdentity, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("id token is required")
	}
	if v.devMode && strings.HasPrefix(raw, "dev:") {
		email := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(raw, "dev:")))
		if email == "" || !strings.Contains(email, "@") {
			return nil, fmt.Errorf("dev token must be dev:<email>")
		}
		return &GoogleIdentity{
			Subject:       "dev-" + email,
			Email:         email,
			EmailVerified: true,
		}, nil
	}
	if v.clientID == "" {
		return nil, fmt.Errorf("google login is not configured")
	}
	payload, err := idtoken.Validate(ctx, raw, v.clientID)
	if err != nil {
		return nil, fmt.Errorf("invalid google token: %w", err)
	}
	email, _ := payload.Claims["email"].(string)
	verified, _ := payload.Claims["email_verified"].(bool)
	if email == "" {
		return nil, fmt.Errorf("google token missing email")
	}
	if !verified {
		return nil, fmt.Errorf("google email is not verified")
	}
	return &GoogleIdentity{
		Subject:       payload.Subject,
		Email:         strings.ToLower(email),
		EmailVerified: true,
	}, nil
}
