package app

import (
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	h "github.com/taskflow/backend/internal/handlers"
	appmw "github.com/taskflow/backend/internal/middleware"
)

// NewRouter builds the HTTP handler (routes + middleware). Used by cmd/api and integration tests.
func NewRouter(hand *h.Handler, jwtSecret []byte) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(60 * time.Second))
	r.Use(corsMiddleware)

	r.Post("/auth/register", hand.Register)
	r.Post("/auth/login", hand.Login)

	r.Group(func(r chi.Router) {
		r.Use(appmw.BearerJWT(jwtSecret))
		r.Get("/projects", hand.ListProjects)
		r.Post("/projects", hand.CreateProject)
		r.Get("/projects/{id}", hand.GetProject)
		r.Patch("/projects/{id}", hand.UpdateProject)
		r.Delete("/projects/{id}", hand.DeleteProject)
		r.Get("/projects/{id}/stats", hand.ProjectStats)
		r.Get("/projects/{id}/tasks", hand.ListTasks)
		r.Post("/projects/{id}/tasks", hand.CreateTask)
		r.Patch("/tasks/{id}", hand.PatchTask)
		r.Delete("/tasks/{id}", hand.DeleteTask)
	})

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o := os.Getenv("CORS_ORIGIN")
		if o == "" {
			o = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", o)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
