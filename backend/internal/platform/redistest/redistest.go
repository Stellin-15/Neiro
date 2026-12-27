// Package redistest connects tests to the test Redis server.
package redistest

import (
	"os"
	"testing"

	"github.com/redis/go-redis/v9"

	"github.com/Stellin-15/Neiro/backend/internal/platform/redisx"
)

// New returns a client, or skips the test if no server is configured (in CI
// that is a failure). Use random keys: tests share the server.
func New(t *testing.T) *redis.Client {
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
