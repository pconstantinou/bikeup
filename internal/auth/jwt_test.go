package auth

import (
	"testing"
	"time"
)

func TestIssueAndParse(t *testing.T) {
	svc := NewTokenService("test-secret", time.Hour)
	token, err := svc.Issue("user-1", "rider@example.com")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := svc.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "user-1" || claims.Email != "rider@example.com" {
		t.Fatalf("claims: %+v", claims)
	}
}

func TestParseRejectsWrongSecret(t *testing.T) {
	a := NewTokenService("secret-a", time.Hour)
	b := NewTokenService("secret-b", time.Hour)
	token, err := a.Issue("user-1", "rider@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Parse(token); err == nil {
		t.Fatal("expected parse error")
	}
}
