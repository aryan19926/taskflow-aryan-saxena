package handlers

import (
	"net/http"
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

func TestPaginationFromRequest(t *testing.T) {
	r, _ := http.NewRequest(http.MethodGet, "/x?page=2&limit=10", nil)
	use, page, limit, off, fe := paginationFromRequest(r)
	if fe != nil || !use || page != 2 || limit != 10 || off != 10 {
		t.Fatalf("got use=%v page=%d limit=%d off=%d fields=%v", use, page, limit, off, fe)
	}
	r2, _ := http.NewRequest(http.MethodGet, "/x", nil)
	use2, _, _, _, fe2 := paginationFromRequest(r2)
	if fe2 != nil || use2 {
		t.Fatalf("expected no pagination, got use=%v", use2)
	}
}
