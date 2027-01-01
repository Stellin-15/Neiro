package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Stellin-15/Neiro/backend/internal/platform/db"
)

// InviteLifetime is how long an invite link works.
const InviteLifetime = 7 * 24 * time.Hour

var (
	ErrInvalidEmail  = errors.New("not a valid email address")
	ErrInvalidName   = errors.New("name must be 1 to 80 characters")
	ErrAlreadyUser   = errors.New("that email already has an account")
	ErrOwnerExists   = errors.New("an owner already exists")
	ErrInviteInvalid = errors.New("this link has expired or was already used")
)

// cleanEmail accepts a bare address and returns it in lower case. No mail is
// ever sent: the address is only the name someone signs in with.
func cleanEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > 254 {
		return "", ErrInvalidEmail
	}
	return email, nil
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 80 {
		return "", ErrInvalidName
	}
	return name, nil
}

func isDuplicate(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" // unique_violation
}

// CreateOwner makes the first account. It is run from the command line on the
// server, because nobody exists yet who could invite them.
func (s *Service) CreateOwner(ctx context.Context, email, name, password string) (db.User, error) {
	email, err := cleanEmail(email)
	if err != nil {
		return db.User{}, err
	}
	if name, err = cleanName(name); err != nil {
		return db.User{}, err
	}
	owners, err := s.queries.CountOwners(ctx)
	if err != nil {
		return db.User{}, fmt.Errorf("count owners: %w", err)
	}
	if owners > 0 {
		return db.User{}, ErrOwnerExists
	}
	hash, err := HashPassword(password)
	if err != nil {
		return db.User{}, err
	}
	user, err := s.queries.CreateUser(ctx, db.CreateUserParams{
		Email: email, DisplayName: name, PasswordHash: hash, Role: string(RoleOwner),
	})
	if isDuplicate(err) {
		return db.User{}, ErrAlreadyUser
	}
	if err != nil {
		return db.User{}, fmt.Errorf("create owner: %w", err)
	}
	return user, nil
}

// CreateInvite returns the invite and the secret for its link. The secret is
// not stored, so the link can only be shown now.
func (s *Service) CreateInvite(ctx context.Context, by uuid.UUID, email string) (db.Invite, string, error) {
	email, err := cleanEmail(email)
	if err != nil {
		return db.Invite{}, "", err
	}
	_, err = s.queries.GetUserByEmail(ctx, email)
	if err == nil {
		return db.Invite{}, "", ErrAlreadyUser
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return db.Invite{}, "", fmt.Errorf("find user: %w", err)
	}
	token, hash, err := NewToken()
	if err != nil {
		return db.Invite{}, "", err
	}
	invite, err := s.queries.CreateInvite(ctx, db.CreateInviteParams{
		TokenHash: hash, Email: email, CreatedBy: by, ExpiresAt: time.Now().Add(InviteLifetime),
	})
	if err != nil {
		return db.Invite{}, "", fmt.Errorf("save invite: %w", err)
	}
	return invite, token, nil
}

// OpenInvites lists the invites that can still be used.
func (s *Service) OpenInvites(ctx context.Context) ([]db.Invite, error) {
	invites, err := s.queries.ListOpenInvites(ctx)
	if err != nil {
		return nil, fmt.Errorf("list invites: %w", err)
	}
	return invites, nil
}

// RevokeInvite cancels an unused invite.
func (s *Service) RevokeInvite(ctx context.Context, id uuid.UUID) error {
	rows, err := s.queries.RevokeInvite(ctx, id)
	if err != nil {
		return fmt.Errorf("revoke invite: %w", err)
	}
	if rows == 0 {
		return ErrInviteInvalid
	}
	return nil
}

// LookupInvite returns the email a link was made for, if it still works.
func (s *Service) LookupInvite(ctx context.Context, token string) (string, error) {
	invite, err := s.queries.GetOpenInvite(ctx, HashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInviteInvalid
	}
	if err != nil {
		return "", fmt.Errorf("find invite: %w", err)
	}
	return invite.Email, nil
}

// Accept turns an invite into an account and signs the new user in.
func (s *Service) Accept(ctx context.Context, token, name, password string) (string, Session, db.User, error) {
	fail := func(err error) (string, Session, db.User, error) { return "", Session{}, db.User{}, err }

	name, err := cleanName(name)
	if err != nil {
		return fail(err)
	}
	// Refuse a bad link before doing expensive work for it.
	if _, err := s.LookupInvite(ctx, token); err != nil {
		return fail(err)
	}
	// Hash outside the transaction: it is slow, and a transaction holds a
	// database connection.
	release, err := s.takeSlot(ctx)
	if err != nil {
		return fail(err)
	}
	hash, err := HashPassword(password)
	release()
	if err != nil {
		return fail(err)
	}

	var user db.User
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		// Only one request can get the row back. If creating the user fails,
		// the rollback makes the invite usable again.
		invite, err := q.UseInvite(ctx, HashToken(token))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInviteInvalid
		}
		if err != nil {
			return fmt.Errorf("use invite: %w", err)
		}
		user, err = q.CreateUser(ctx, db.CreateUserParams{
			Email: invite.Email, DisplayName: name, PasswordHash: hash, Role: string(RoleMember),
		})
		if isDuplicate(err) {
			return ErrAlreadyUser
		}
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		return nil
	})
	if err != nil {
		return fail(err)
	}
	session, data, err := s.sessions.Create(ctx, user.ID)
	if err != nil {
		return fail(err)
	}
	return session, data, user, nil
}
