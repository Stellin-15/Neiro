package tests

import (
	"context"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
	"github.com/Stellin-15/Neiro/backend/internal/platform/redisx"
)

// testRedis connects to the test server. Keys are random, so tests do not clash.
func testRedis(t *testing.T) *redis.Client {
	t.Helper()
	url := os.Getenv("NEIRO_TEST_REDIS_URL")
	if url == "" {
		if os.Getenv("CI") == "true" {
			t.Fatal("NEIRO_TEST_REDIS_URL is required in CI")
		}
		t.Skip("NEIRO_TEST_REDIS_URL is not set; see docs/testing.md")
	}
	client, err := redisx.NewClient(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestCreateSession(t *testing.T) {
	ctx := context.Background()
	rdb := testRedis(t)
	store := auth.NewSessionStore(rdb, nil)
	userID := uuid.New()

	token, session, err := store.Create(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if session.UserID != userID || session.CSRFToken == "" || session.CSRFToken == token {
		t.Errorf("unexpected session: %+v", session)
	}

	hash := auth.HashToken(token)
	stored, err := rdb.Get(ctx, auth.SessionKey(hash)).Result()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, token) {
		t.Error("the token itself was stored")
	}
	if ttl := rdb.TTL(ctx, auth.SessionKey(hash)).Val(); ttl <= 0 || ttl > auth.SessionIdleTimeout {
		t.Errorf("session expiry: %v", ttl)
	}
	if !rdb.SIsMember(ctx, auth.UserSessionsKey(userID), hex.EncodeToString(hash)).Val() {
		t.Error("session missing from the user's set")
	}

	second, _, err := store.Create(ctx, userID)
	if err != nil || second == token {
		t.Errorf("a second login must get a new token: %v", err)
	}
}
