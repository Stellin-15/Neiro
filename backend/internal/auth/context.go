// Package auth is about who is making a request.
package auth

import (
	"context"

	"github.com/google/uuid"

	"github.com/Stellin-15/Neiro/backend/internal/platform/logging"
)

// Role is what a user is allowed to do.
type Role string

// The two roles in docs/product.md.
const (
	RoleOwner  Role = "owner"
	RoleMember Role = "member"
)

// User is the signed-in user, as handlers see them.
type User struct {
	ID   uuid.UUID
	Role Role
}

type contextKey struct{}

// WithUser stores the user for later handlers and notes the id for the log.
func WithUser(ctx context.Context, user User) context.Context {
	logging.FromContext(ctx).UserID = user.ID.String()
	return context.WithValue(ctx, contextKey{}, user)
}

// UserFrom returns the signed-in user. ok is false for a signed-out request.
func UserFrom(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(contextKey{}).(User)
	return user, ok
}
