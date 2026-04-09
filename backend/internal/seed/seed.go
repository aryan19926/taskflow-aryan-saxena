package seed

import (
	"context"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Run executes seed SQL if the file exists (idempotent inserts). Safe to run every startup.
func Run(ctx context.Context, pool *pgxpool.Pool, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	_, err = pool.Exec(ctx, string(b))
	return err
}

// Path resolves seed file next to working dir or explicit SEED_SQL_PATH.
func Path() string {
	if p := os.Getenv("SEED_SQL_PATH"); p != "" {
		return p
	}
	for _, c := range []string{
		filepath.Join("seed", "seed.sql"),
		filepath.Join("..", "seed", "seed.sql"),
		"/app/seed/seed.sql",
	} {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return filepath.Join("seed", "seed.sql")
}
