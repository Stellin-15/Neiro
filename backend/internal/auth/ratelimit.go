package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Counting and setting the expiry happen in one script. Done as two commands, a
// crash between them would leave a counter that never expires, locking someone
// out for good.
var countScript = redis.NewScript(`
local count = redis.call("INCR", KEYS[1])
if count == 1 then redis.call("PEXPIRE", KEYS[1], ARGV[1]) end
return {count, redis.call("PTTL", KEYS[1])}
`)

// RateLimiter counts attempts in fixed windows. It keeps the counts in Redis,
// so every copy of the API shares them.
type RateLimiter struct {
	rdb    *redis.Client
	prefix string
}

// NewRateLimiter uses rdb, which must be the durable Redis: an evicted counter
// would hand an attacker fresh attempts.
func NewRateLimiter(rdb *redis.Client, prefix string) *RateLimiter {
	return &RateLimiter{rdb: rdb, prefix: prefix}
}

// Allow records one attempt for key. When more than limit have been made in the
// window it returns false and how long until the window ends. If Redis fails it
// returns false with the error, so an outage does not switch the limit off.
func (l *RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	reply, err := countScript.Run(ctx, l.rdb, []string{l.prefix + key}, window.Milliseconds()).Int64Slice()
	if err != nil {
		return false, 0, fmt.Errorf("count attempt: %w", err)
	}
	if reply[0] <= int64(limit) {
		return true, 0, nil
	}
	return false, time.Duration(reply[1]) * time.Millisecond, nil
}
