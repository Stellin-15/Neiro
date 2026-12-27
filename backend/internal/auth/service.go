package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Stellin-15/Neiro/backend/internal/platform/db"
)

var (
	// ErrBadCredentials covers an unknown email, a wrong password and a
	// disabled account alike, so nobody can find out which accounts exist.
	ErrBadCredentials = errors.New("email or password is wrong")
	// ErrUnauthenticated means a token is not, or is no longer, valid.
	ErrUnauthenticated = errors.New("not signed in")
)

// Each argon2 run takes about 19 MiB. This many at once is the most we allow,
// so a flood of logins queues instead of exhausting memory.
const hashSlots = 4

// Service holds the rules for signing in and staying signed in.
type Service struct {
	pool     *pgxpool.Pool // for work that needs a transaction
	queries  *db.Queries
	sessions *SessionStore
	slots    chan struct{}
	// dummyHash is checked when the email is unknown, so that answer takes as
	// long as a wrong password.
	dummyHash string
}

// NewService builds the service.
func NewService(pool *pgxpool.Pool, sessions *SessionStore) (*Service, error) {
	dummy, err := HashPassword("a password nobody has")
	if err != nil {
		return nil, fmt.Errorf("make dummy hash: %w", err)
	}
	return &Service{pool: pool, queries: db.New(pool), sessions: sessions, slots: make(chan struct{}, hashSlots), dummyHash: dummy}, nil
}

// checkCredentials returns the user if the email and password are right.
func (s *Service) checkCredentials(ctx context.Context, email, password string) (db.User, error) {
	user, err := s.queries.GetUserByEmail(ctx, strings.TrimSpace(email))
	found := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, fmt.Errorf("find user: %w", err)
	}
	hash := s.dummyHash
	if found {
		hash = user.PasswordHash
	}

	release, err := s.takeSlot(ctx)
	if err != nil {
		return db.User{}, err
	}
	defer release()
	ok, err := VerifyPassword(password, hash)
	if err != nil {
		return db.User{}, fmt.Errorf("check password: %w", err)
	}
	if !found || !ok || user.DisabledAt != nil {
		return db.User{}, ErrBadCredentials
	}
	return user, nil
}

// takeSlot waits for one of the hashing slots, or gives up if the client has gone.
func (s *Service) takeSlot(ctx context.Context) (release func(), err error) {
	select {
	case s.slots <- struct{}{}:
		return func() { <-s.slots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Login signs a browser in and returns the token for its cookie. Every login
// makes a new session, so an attacker cannot choose one in advance.
func (s *Service) Login(ctx context.Context, email, password string) (string, Session, db.User, error) {
	user, err := s.checkCredentials(ctx, email, password)
	if err != nil {
		return "", Session{}, db.User{}, err
	}
	token, session, err := s.sessions.Create(ctx, user.ID)
	if err != nil {
		return "", Session{}, db.User{}, err
	}
	return token, session, user, nil
}

// DeviceLogin signs a phone in and returns its token, which is shown only once.
func (s *Service) DeviceLogin(ctx context.Context, email, password, deviceName, platform string) (string, db.User, error) {
	user, err := s.checkCredentials(ctx, email, password)
	if err != nil {
		return "", db.User{}, err
	}
	token, hash, err := NewToken()
	if err != nil {
		return "", db.User{}, err
	}
	_, err = s.queries.CreateDeviceToken(ctx, db.CreateDeviceTokenParams{
		UserID: user.ID, TokenHash: hash, DeviceName: deviceName, Platform: platform,
	})
	if err != nil {
		return "", db.User{}, fmt.Errorf("save device: %w", err)
	}
	return token, user, nil
}

// SessionUser resolves a cookie token. The user is read from the database each
// time, so disabling or demoting someone takes effect on their next request.
func (s *Service) SessionUser(ctx context.Context, token string) (User, Session, error) {
	session, err := s.sessions.Get(ctx, token)
	if errors.Is(err, ErrNoSession) {
		return User{}, Session{}, ErrUnauthenticated
	}
	if err != nil {
		return User{}, Session{}, err
	}
	row, err := s.queries.GetUserByID(ctx, session.UserID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return User{}, Session{}, fmt.Errorf("find user: %w", err)
	}
	if err != nil || row.DisabledAt != nil {
		return User{}, Session{}, ErrUnauthenticated
	}
	return User{ID: row.ID, Role: Role(row.Role)}, session, nil
}

// DeviceUser resolves a phone's bearer token.
func (s *Service) DeviceUser(ctx context.Context, token string) (User, uuid.UUID, error) {
	row, err := s.queries.GetDeviceUser(ctx, HashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, uuid.Nil, ErrUnauthenticated
	}
	if err != nil {
		return User{}, uuid.Nil, fmt.Errorf("find device: %w", err)
	}
	if err := s.queries.TouchDeviceToken(ctx, row.DeviceID); err != nil {
		return User{}, uuid.Nil, fmt.Errorf("note device use: %w", err)
	}
	return User{ID: row.UserID, Role: Role(row.Role)}, row.DeviceID, nil
}

// Logout ends the session or revokes the device that made the request.
func (s *Service) Logout(ctx context.Context, user User, cred Credential) error {
	if cred.SessionToken != "" {
		return s.sessions.Delete(ctx, cred.SessionToken)
	}
	_, err := s.queries.RevokeDeviceToken(ctx, db.RevokeDeviceTokenParams{ID: cred.DeviceID, UserID: user.ID})
	if err != nil {
		return fmt.Errorf("revoke device: %w", err)
	}
	return nil
}

// Profile returns the stored details of a signed-in user.
func (s *Service) Profile(ctx context.Context, id uuid.UUID) (db.User, error) {
	user, err := s.queries.GetUserByID(ctx, id)
	if err != nil {
		return db.User{}, fmt.Errorf("find user: %w", err)
	}
	return user, nil
}
