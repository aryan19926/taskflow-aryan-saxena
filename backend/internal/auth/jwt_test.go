package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSignParseRoundTrip(t *testing.T) {
	secret := []byte("test-secret-key-min-32-bytes-long!!")
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	email := "a@b.com"
	tok, err := SignToken(secret, id, email, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseToken(secret, tok)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != id || claims.Email != email {
		t.Fatalf("claims mismatch: %+v", claims)
	}
}

func TestParseInvalidSecret(t *testing.T) {
	secret := []byte("test-secret-key-min-32-bytes-long!!")
	tok, err := SignToken(secret, uuid.New(), "x@y.com", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ParseToken([]byte("wrong-secret------------------------"), tok)
	if err == nil {
		t.Fatal("expected error")
	}
}
