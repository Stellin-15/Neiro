package tests

import (
	"context"
	"os"
	"testing"

	"github.com/Stellin-15/Neiro/backend/internal/platform/redisx"
)

func TestPing(t *testing.T) {
	url := os.Getenv("NEIRO_TEST_REDIS_URL")
	if url == "" {
		if os.Getenv("CI") == "true" {
			t.Fatal("NEIRO_TEST_REDIS_URL is required in CI")
		}
		t.Skip("NEIRO_TEST_REDIS_URL is not set")
	}
	client, err := redisx.NewClient(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	if err := client.Ping(context.Background()).Err(); err != nil {
		t.Fatal(err)
	}
}

func TestBadURLIsRefused(t *testing.T) {
	if _, err := redisx.NewClient("http://localhost"); err == nil {
		t.Error("expected an error")
	}
}
