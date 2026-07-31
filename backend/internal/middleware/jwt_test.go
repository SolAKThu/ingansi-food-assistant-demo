package middleware

import "testing"

func TestJWTSignAndParse(t *testing.T) {
	token, err := SignToken(42, "admin", "admin", "test-secret")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseToken(token, "test-secret")
	if err != nil {
		t.Fatal(err)
	}
	if claims.AdminID != 42 || claims.Username != "admin" || claims.Role != "admin" {
		t.Fatalf("unexpected claims: %#v", claims)
	}
	if _, err := ParseToken(token, "wrong-secret"); err == nil {
		t.Fatal("expected signature failure")
	}
}
