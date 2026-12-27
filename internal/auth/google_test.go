package auth

import (
	"context"
	"testing"
)

func TestDevGoogleVerifier(t *testing.T) {
	v := NewGoogleVerifier("", true)
	id, err := v.Verify(context.Background(), "dev:Rider@Example.com")
	if err != nil {
		t.Fatal(err)
	}
	if id.Email != "rider@example.com" || !id.EmailVerified {
		t.Fatalf("%+v", id)
	}
}

func TestGoogleVerifierRequiresConfig(t *testing.T) {
	v := NewGoogleVerifier("", false)
	if _, err := v.Verify(context.Background(), "not-a-real-token"); err == nil {
		t.Fatal("expected error")
	}
}
