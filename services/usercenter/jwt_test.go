package usercenter

import (
	"testing"
	"time"
)

func TestSignAndVerifyToken(t *testing.T) {
	key := []byte("unit-test-key")
	now := time.Now()
	token, err := SignToken(key, 42, "alice", "https://example.invalid/a.png", now)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	claims, err := VerifyToken(key, token)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if claims.UserID != 42 || claims.Name != "alice" || claims.Avatar != "https://example.invalid/a.png" {
		t.Fatalf("claims = %+v", claims)
	}
	if _, err := VerifyToken([]byte("other-key"), token); err == nil {
		t.Fatal("expected wrong key to fail")
	}
	if _, err := VerifyToken(key, token+"x"); err == nil {
		t.Fatal("expected tampered token to fail")
	}
	expired, err := SignToken(key, 42, "alice", "", now.Add(-TokenTTL-time.Hour))
	if err != nil {
		t.Fatalf("sign expired: %v", err)
	}
	if _, err := VerifyToken(key, expired); err == nil {
		t.Fatal("expected expired token to fail")
	}
}

func TestDeriveKeyIsStableAndDistinct(t *testing.T) {
	a := DeriveKey("secret")
	b := DeriveKey("secret")
	if string(a) != string(b) || len(a) == 0 {
		t.Fatal("derived key must be stable")
	}
	if string(a) == "secret" || string(a) == string(DeriveKey("secret2")) {
		t.Fatal("derived key must be distinct")
	}
}
