package auth

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// How long a web session lasts (docs/security.md).
const (
	SessionIdleTimeout = 30 * 24 * time.Hour // unused for this long: ended
	SessionMaxAge      = 90 * 24 * time.Hour // ended even if used every day
)

// ErrNoSession means the request is not signed in: the token is unknown,
// expired or logged out.
var ErrNoSession = errors.New("no such session")

// Session is what the server remembers about one signed-in browser. It holds no
// role: that is read from the database, so a change applies at once.
type Session struct {
	UserID    uuid.UUID `json:"user_id"`
	CSRFToken string    `json:"csrf_token"`
	CreatedAt time.Time `json:"created_at"`
}

// SessionStore keeps sessions in Redis, so any copy of the API can read them
// and a restart signs nobody out.
type SessionStore struct {
	rdb *redis.Client
	now func() time.Time
}

// NewSessionStore uses rdb, which must be the durable Redis. Pass nil for now
// outside tests.
func NewSessionStore(rdb *redis.Client, now func() time.Time) *SessionStore {
	if now == nil {
		now = time.Now
	}
	return &SessionStore{rdb: rdb, now: now}
}

// SessionKey is where the session for a token hash is stored.
func SessionKey(hash []byte) string {
	return "neiro:v1:session:" + hex.EncodeToString(hash)
}

// UserSessionsKey is the set of one user's session hashes.
func UserSessionsKey(userID uuid.UUID) string {
	return "neiro:v1:user_sessions:" + userID.String()
}

// Create starts a new session and returns the token to put in the cookie. The
// token is returned once and stored nowhere; Redis only sees its hash.
func (s *SessionStore) Create(ctx context.Context, userID uuid.UUID) (string, Session, error) {
	token, hash, err := NewToken()
	if err != nil {
		return "", Session{}, err
	}
	csrf, _, err := NewToken()
	if err != nil {
		return "", Session{}, err
	}
	session := Session{UserID: userID, CSRFToken: csrf, CreatedAt: s.now().UTC()}
	data, err := json.Marshal(session)
	if err != nil {
		return "", Session{}, fmt.Errorf("encode session: %w", err)
	}

	// A transaction: both writes happen or neither does. A session missing from
	// the user's set would survive "sign out everywhere".
	_, err = s.rdb.TxPipelined(ctx, func(tx redis.Pipeliner) error {
		tx.Set(ctx, SessionKey(hash), data, SessionIdleTimeout)
		tx.SAdd(ctx, UserSessionsKey(userID), hex.EncodeToString(hash))
		tx.Expire(ctx, UserSessionsKey(userID), SessionMaxAge)
		return nil
	})
	if err != nil {
		return "", Session{}, fmt.Errorf("save session: %w", err)
	}
	return token, session, nil
}
