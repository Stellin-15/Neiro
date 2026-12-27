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

// Get returns the session for a token and pushes its expiry back.
//
// It returns ErrNoSession if the token is unknown or the session is older than
// SessionMaxAge (which it also deletes). If Redis fails, it returns that error:
// an outage must not look like everyone being signed out.
func (s *SessionStore) Get(ctx context.Context, token string) (Session, error) {
	key := SessionKey(HashToken(token))
	session, err := s.read(ctx, key)
	if err != nil {
		return Session{}, err
	}
	left := SessionMaxAge - s.now().Sub(session.CreatedAt)
	if left <= 0 {
		if err := s.Delete(ctx, token); err != nil {
			return Session{}, err
		}
		return Session{}, ErrNoSession
	}
	// Another idle period, but never past the maximum age.
	if err := s.rdb.Expire(ctx, key, min(SessionIdleTimeout, left)).Err(); err != nil {
		return Session{}, fmt.Errorf("renew session: %w", err)
	}
	return session, nil
}

func (s *SessionStore) read(ctx context.Context, key string) (Session, error) {
	data, err := s.rdb.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return Session{}, ErrNoSession
	}
	if err != nil {
		return Session{}, fmt.Errorf("read session: %w", err)
	}
	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return Session{}, fmt.Errorf("decode session: %w", err)
	}
	return session, nil
}

// Delete ends one session. Ending a session that is already gone is not an error.
func (s *SessionStore) Delete(ctx context.Context, token string) error {
	hash := HashToken(token)
	session, err := s.read(ctx, SessionKey(hash))
	if errors.Is(err, ErrNoSession) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = s.rdb.TxPipelined(ctx, func(tx redis.Pipeliner) error {
		tx.Del(ctx, SessionKey(hash))
		tx.SRem(ctx, UserSessionsKey(session.UserID), hex.EncodeToString(hash))
		return nil
	})
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// A script runs inside Redis with nothing in between, so a login happening at
// the same moment cannot slip a session past "sign out everywhere".
var deleteAllScript = redis.NewScript(`
for _, hash in ipairs(redis.call("SMEMBERS", KEYS[1])) do
  redis.call("DEL", ARGV[1] .. hash)
end
return redis.call("DEL", KEYS[1])
`)

// DeleteAllForUser ends every web session of one user.
func (s *SessionStore) DeleteAllForUser(ctx context.Context, userID uuid.UUID) error {
	err := deleteAllScript.Run(ctx, s.rdb, []string{UserSessionsKey(userID)}, SessionKey(nil)).Err()
	if err != nil {
		return fmt.Errorf("delete sessions: %w", err)
	}
	return nil
}
