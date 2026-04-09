package handlers

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestValidStatus(t *testing.T) {
	for _, s := range []string{"todo", "in_progress", "done"} {
		if !validStatus(s) {
			t.Fatalf("expected valid: %q", s)
		}
	}
	for _, s := range []string{"", "nope", "TODO"} {
		if validStatus(s) {
			t.Fatalf("expected invalid: %q", s)
		}
	}
}

func TestValidPriority(t *testing.T) {
	for _, s := range []string{"low", "medium", "high"} {
		if !validPriority(s) {
			t.Fatalf("expected valid: %q", s)
		}
	}
	if validPriority("urgent") {
		t.Fatal("expected invalid")
	}
}

func TestDocumentedSeedPasswordHash(t *testing.T) {
	hash := []byte("$2a$12$a8Fxutj1elNstkSNffSvWOda99jF/k74Lm4JKa/MNmuBaeYDRZP.G")
	if err := bcrypt.CompareHashAndPassword(hash, []byte("password123")); err != nil {
		t.Fatal(err)
	}
}
