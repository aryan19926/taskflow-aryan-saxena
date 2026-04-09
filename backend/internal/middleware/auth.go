package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/taskflow/backend/internal/auth"
	"github.com/taskflow/backend/internal/response"
)

type ctxKey string

const UserIDKey ctxKey = "userID"

func BearerJWT(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if h == "" || !strings.HasPrefix(strings.ToLower(h), "bearer ") {
				response.Error(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			raw := strings.TrimSpace(h[7:])
			if raw == "" {
				response.Error(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			claims, err := auth.ParseToken(secret, raw)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserID(r *http.Request) (uuid.UUID, bool) {
	v := r.Context().Value(UserIDKey)
	id, ok := v.(uuid.UUID)
	return id, ok
}
