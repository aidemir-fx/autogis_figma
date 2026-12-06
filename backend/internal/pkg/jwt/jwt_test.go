package jwt

import (
	"testing"
	"time"
)

func TestTokenTypeIsBoundIntoClaims(t *testing.T) {
	service := New("test-only-signing-secret")
	token, err := service.GenerateToken("user-1", "+71111111111", "customer", TypeRefresh, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := service.ValidateToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Type != TypeRefresh {
		t.Fatalf("expected refresh token type, got %q", claims.Type)
	}
}
