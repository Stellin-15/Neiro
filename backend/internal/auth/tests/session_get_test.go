package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
	"github.com/Stellin-15/Neiro/backend/internal/platform/redisx"
)

const day = 24 * time.Hour

func TestGetSession(t *testing.T) {
	ctx := context.Background()
	store := auth.NewSessionStore(testRedis(t), nil)
	token, want, err := store.Create(ctx, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if got.UserID != want.UserID || got.CSRFToken != want.CSRFToken || !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for _, unknown := range []string{"", "nonsense"} {
		if _, err := store.Get(ctx, unknown); !errors.Is(err, auth.ErrNoSession) {
			t.Errorf("token %q: got %v", unknown, err)
		}
	}
}

func TestGetPushesExpiryBack(t *testing.T) {
	ctx := context.Background()
	rdb := testRedis(t)
	store := auth.NewSessionStore(rdb, nil)
	token, _, err := store.Create(ctx, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	key := auth.SessionKey(auth.HashToken(token))
	rdb.Expire(ctx, key, time.Hour) // as if almost 30 days had passed
	if _, err := store.Get(ctx, token); err != nil {
		t.Fatal(err)
	}
	if ttl := rdb.TTL(ctx, key).Val(); ttl < 29*day {
		t.Errorf("expiry not renewed: %v", ttl)
	}
}

func TestSessionNeverOutlivesMaxAge(t *testing.T) {
	ctx := context.Background()
	rdb := testRedis(t)
	clock := time.Now()
	store := auth.NewSessionStore(rdb, func() time.Time { return clock })
	token, _, err := store.Create(ctx, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	key := auth.SessionKey(auth.HashToken(token))

	clock = clock.Add(80 * day) // 10 days of life left, so not another 30
	if _, err := store.Get(ctx, token); err != nil {
		t.Fatal(err)
	}
	if ttl := rdb.TTL(ctx, key).Val(); ttl > 10*day {
		t.Errorf("expiry goes past the maximum age: %v", ttl)
	}

	clock = clock.Add(11 * day) // now 91 days old
	if _, err := store.Get(ctx, token); !errors.Is(err, auth.ErrNoSession) {
		t.Errorf("too old: got %v", err)
	}
	if rdb.Exists(ctx, key).Val() != 0 {
		t.Error("old session was not deleted")
	}
}

func TestGetReportsRedisFailure(t *testing.T) {
	rdb, err := redisx.NewClient("redis://127.0.0.1:1/0") // nothing listens here
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rdb.Close() }()
	_, err = auth.NewSessionStore(rdb, nil).Get(context.Background(), "token")
	if err == nil || errors.Is(err, auth.ErrNoSession) {
		t.Errorf("an outage must not look like being signed out: %v", err)
	}
}
