// Package dbtest gives each test its own empty database, so tests cannot
// disturb each other or anything already stored on the server.
package dbtest

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Stellin-15/Neiro/backend/internal/platform/postgres"
)

// Empty returns a pool on a new database with no tables. It is dropped after
// the test. The test is skipped if no server is configured, except in CI.
func Empty(t *testing.T) *pgxpool.Pool {
	t.Helper()
	server := os.Getenv("NEIRO_TEST_DATABASE_URL")
	if server == "" {
		if os.Getenv("CI") == "true" {
			t.Fatal("NEIRO_TEST_DATABASE_URL is required in CI")
		}
		t.Skip("NEIRO_TEST_DATABASE_URL is not set; see docs/testing.md")
	}
	ctx := context.Background()

	admin, err := pgxpool.New(ctx, server)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	name := "neiro_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	// Cleanups run last first: the test's pool closes before the drop.
	t.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	})

	target, err := url.Parse(server)
	if err != nil {
		t.Fatal(err)
	}
	target.Path = "/" + name
	pool, err := postgres.NewPool(ctx, target.String(), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// New returns a pool on a new database with every migration applied.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := Empty(t)
	if err := postgres.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	return pool
}
