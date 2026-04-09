package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/taskflow/backend/internal/app"
	"github.com/taskflow/backend/internal/handlers"
	"github.com/taskflow/backend/internal/store"
)

func migrationsPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller")
	}
	dir := filepath.Dir(file)
	abs, err := filepath.Abs(filepath.Join(dir, "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func runMigrations(t *testing.T, dsn string) {
	t.Helper()
	m, err := migrate.New("file://"+migrationsPath(t), dsn)
	if err != nil {
		t.Fatalf("migrate new: %v", err)
	}
	defer m.Close()
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up: %v", err)
	}
}

func testPool(t *testing.T, dsn string) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run integration tests (Postgres DSN)")
	}
	return dsn
}

func testHandler(t *testing.T, pool *pgxpool.Pool) http.Handler {
	t.Helper()
	h := &handlers.Handler{
		Store:     store.New(pool),
		JWTSecret: []byte("integration-test-secret-32-bytes-min"),
		JWTExpiry: 24 * time.Hour,
	}
	return app.NewRouter(h, h.JWTSecret)
}

func TestIntegration_RegisterLogin(t *testing.T) {
	dsn := testDSN(t)
	runMigrations(t, dsn)
	pool := testPool(t, dsn)
	srv := httptest.NewServer(testHandler(t, pool))
	t.Cleanup(srv.Close)

	email := uuid.NewString() + "@test.example"
	body := map[string]string{"name": "A", "email": email, "password": "password123"}
	b, _ := json.Marshal(body)
	res, err := http.Post(srv.URL+"/auth/register", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("register: %d", res.StatusCode)
	}
	var reg struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&reg); err != nil {
		t.Fatal(err)
	}
	if reg.Token == "" {
		t.Fatal("empty token")
	}

	loginBody := map[string]string{"email": email, "password": "password123"}
	lb, _ := json.Marshal(loginBody)
	res2, err := http.Post(srv.URL+"/auth/login", "application/json", bytes.NewReader(lb))
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != http.StatusOK {
		t.Fatalf("login: %d", res2.StatusCode)
	}
}

func TestIntegration_ProjectAndTaskFlow(t *testing.T) {
	dsn := testDSN(t)
	runMigrations(t, dsn)
	pool := testPool(t, dsn)
	srv := httptest.NewServer(testHandler(t, pool))
	t.Cleanup(srv.Close)

	email := uuid.NewString() + "@test.example"
	reg, _ := json.Marshal(map[string]string{"name": "B", "email": email, "password": "password123"})
	res, err := http.Post(srv.URL+"/auth/register", "application/json", bytes.NewReader(reg))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("register %d", res.StatusCode)
	}

	login, _ := json.Marshal(map[string]string{"email": email, "password": "password123"})
	res, err = http.Post(srv.URL+"/auth/login", "application/json", bytes.NewReader(login))
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Token string `json:"token"`
	}
	json.NewDecoder(res.Body).Decode(&out)
	res.Body.Close()
	if out.Token == "" {
		t.Fatal("no token")
	}

	client := &http.Client{}
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/projects", bytes.NewReader([]byte(`{"name":"P1"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+out.Token)
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var proj struct {
		ID string `json:"id"`
	}
	json.NewDecoder(res.Body).Decode(&proj)
	res.Body.Close()
	if proj.ID == "" {
		t.Fatal("no project id")
	}

	taskBody := []byte(`{"title":"T1","priority":"low"}`)
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/projects/"+proj.ID+"/tasks", bytes.NewReader(taskBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+out.Token)
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var task struct {
		ID string `json:"id"`
	}
	json.NewDecoder(res.Body).Decode(&task)
	res.Body.Close()
	if task.ID == "" {
		t.Fatal("no task id")
	}

	patch := []byte(`{"status":"done"}`)
	req, _ = http.NewRequest(http.MethodPatch, srv.URL+"/tasks/"+task.ID, bytes.NewReader(patch))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+out.Token)
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("patch task %d", res.StatusCode)
	}
}

func TestIntegration_ProjectsPaginationQuery(t *testing.T) {
	dsn := testDSN(t)
	runMigrations(t, dsn)
	pool := testPool(t, dsn)
	srv := httptest.NewServer(testHandler(t, pool))
	t.Cleanup(srv.Close)

	email := uuid.NewString() + "@test.example"
	reg, _ := json.Marshal(map[string]string{"name": "C", "email": email, "password": "password123"})
	http.Post(srv.URL+"/auth/register", "application/json", bytes.NewReader(reg))

	login, _ := json.Marshal(map[string]string{"email": email, "password": "password123"})
	res, _ := http.Post(srv.URL+"/auth/login", "application/json", bytes.NewReader(login))
	var out struct {
		Token string `json:"token"`
	}
	json.NewDecoder(res.Body).Decode(&out)
	res.Body.Close()

	client := &http.Client{}
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/projects?page=1&limit=5", nil)
	req.Header.Set("Authorization", "Bearer "+out.Token)
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var page struct {
		Projects []any `json:"projects"`
		Page     int   `json:"page"`
		Limit    int   `json:"limit"`
		Total    int   `json:"total"`
	}
	json.NewDecoder(res.Body).Decode(&page)
	res.Body.Close()
	if page.Page != 1 || page.Limit != 5 || page.Total < 0 {
		t.Fatalf("unexpected pagination: %+v", page)
	}
}
