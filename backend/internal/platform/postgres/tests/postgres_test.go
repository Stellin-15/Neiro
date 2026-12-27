package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Stellin-15/Neiro/backend/internal/platform/db"
	"github.com/Stellin-15/Neiro/backend/internal/platform/dbtest"
	"github.com/Stellin-15/Neiro/backend/internal/platform/postgres"
)

func TestMigrationsGoUpDownAndUpAgain(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.Empty(t)

	tables := func() (n int) {
		err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name <> 'goose_db_version'`).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, step := range []struct {
		name string
		run  func(context.Context) error
		want int
	}{
		{"up", func(ctx context.Context) error { return postgres.Migrate(ctx, pool) }, 9},
		{"up again", func(ctx context.Context) error { return postgres.Migrate(ctx, pool) }, 9},
		{"down", func(ctx context.Context) error { return postgres.Rollback(ctx, pool) }, 0},
		{"back up", func(ctx context.Context) error { return postgres.Migrate(ctx, pool) }, 9},
	} {
		if err := step.run(ctx); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if got := tables(); got != step.want {
			t.Fatalf("%s: %d tables, want %d", step.name, got, step.want)
		}
	}
}

// code returns the Postgres error code, such as 23505 for a duplicate.
func code(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func createUser(t *testing.T, q *db.Queries, email, role string) db.User {
	t.Helper()
	user, err := q.CreateUser(context.Background(), db.CreateUserParams{
		Email: email, DisplayName: "A", PasswordHash: "x", Role: role,
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func TestUsers(t *testing.T) {
	ctx := context.Background()
	q := db.New(dbtest.New(t))
	user := createUser(t, q, "Ana@example.com", "owner")

	found, err := q.GetUserByEmail(ctx, "ana@EXAMPLE.com")
	if err != nil || found.ID != user.ID {
		t.Errorf("lookup ignoring case: %v", err)
	}
	_, err = q.CreateUser(ctx, db.CreateUserParams{Email: "ANA@example.com", DisplayName: "B", PasswordHash: "x", Role: "member"})
	if code(err) != "23505" {
		t.Errorf("duplicate email: got %v", err)
	}
	_, err = q.CreateUser(ctx, db.CreateUserParams{Email: "b@example.com", DisplayName: "B", PasswordHash: "x", Role: "admin"})
	if code(err) != "23514" {
		t.Errorf("unknown role: got %v", err)
	}
}

func TestInviteCanBeUsedOnceAndNotAfterExpiry(t *testing.T) {
	ctx := context.Background()
	q := db.New(dbtest.New(t))
	owner := createUser(t, q, "owner@example.com", "owner")
	for hash, expires := range map[string]time.Duration{"open": time.Hour, "old": -time.Hour} {
		_, err := q.CreateInvite(ctx, db.CreateInviteParams{
			TokenHash: []byte(hash), Email: "new@example.com", CreatedBy: owner.ID, ExpiresAt: time.Now().Add(expires),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := q.UseInvite(ctx, []byte("open")); err != nil {
		t.Errorf("first use: %v", err)
	}
	for _, hash := range []string{"open", "old"} {
		if _, err := q.UseInvite(ctx, []byte(hash)); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: got %v, want no rows", hash, err)
		}
	}
}

func TestDeviceTokens(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := db.New(pool)
	user := createUser(t, q, "a@example.com", "member")
	device, err := q.CreateDeviceToken(ctx, db.CreateDeviceTokenParams{
		UserID: user.ID, TokenHash: []byte("t"), DeviceName: "phone", Platform: "android",
	})
	if err != nil {
		t.Fatal(err)
	}

	rows, err := q.RevokeDeviceToken(ctx, db.RevokeDeviceTokenParams{ID: device.ID, UserID: uuid.New()})
	if err != nil || rows != 0 {
		t.Errorf("another user revoked it: %d, %v", rows, err)
	}
	if _, err := q.GetDeviceUser(ctx, []byte("t")); err != nil {
		t.Errorf("valid token: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE users SET disabled_at = now()"); err != nil {
		t.Fatal(err)
	}
	if _, err := q.GetDeviceUser(ctx, []byte("t")); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("disabled user still allowed: %v", err)
	}
}

func TestDuplicateChecksumIsRefused(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	user := createUser(t, db.New(pool), "a@example.com", "member")
	insert := func(key string) error {
		_, err := pool.Exec(ctx, `INSERT INTO tracks (title, duration_ms, file_key, mime_type, size_bytes, checksum, added_by)
			VALUES ('t', 1, $1, 'audio/mpeg', 1, '\x01', $2)`, key, user.ID)
		return err
	}
	if err := insert("a"); err != nil {
		t.Fatal(err)
	}
	if err := insert("b"); code(err) != "23505" {
		t.Errorf("same file twice: got %v", err)
	}
}

func TestPoolSizeComesFromTheCaller(t *testing.T) {
	pool, err := postgres.NewPool(context.Background(), "postgres://u@localhost:1/x", 7)
	if err != nil {
		t.Fatal(err) // connecting is lazy, so an unreachable database is not an error here
	}
	defer pool.Close()
	if got := pool.Config().MaxConns; got != 7 {
		t.Errorf("max connections: got %d", got)
	}
}
