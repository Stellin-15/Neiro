package tests

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
	"github.com/Stellin-15/Neiro/backend/internal/platform/redisx"
)

func TestRateLimiterWindowEnds(t *testing.T) {
	ctx := context.Background()
	limiter := auth.NewRateLimiter(testRedis(t), "neiro:test:"+uuid.NewString()+":")
	allow := func() (bool, time.Duration) {
		ok, retry, err := limiter.Allow(ctx, "k", 2, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		return ok, retry
	}
	for range 2 {
		if ok, _ := allow(); !ok {
			t.Fatal("refused within the limit")
		}
	}
	if ok, retry := allow(); ok || retry <= 0 || retry > time.Second {
		t.Errorf("over the limit: allowed=%v retry=%v", ok, retry)
	}
	time.Sleep(1100 * time.Millisecond)
	if ok, _ := allow(); !ok {
		t.Error("still refused after the window")
	}
}

func TestRateLimiterReportsRedisFailure(t *testing.T) {
	rdb, err := redisx.NewClient("redis://127.0.0.1:1/0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rdb.Close() }()
	ok, _, err := auth.NewRateLimiter(rdb, "x:").Allow(context.Background(), "k", 5, time.Minute)
	if ok || err == nil {
		t.Errorf("an outage must not switch the limit off: %v, %v", ok, err)
	}
}
