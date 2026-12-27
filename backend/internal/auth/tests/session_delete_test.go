package tests

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
)

func TestDeleteSession(t *testing.T) {
	ctx := context.Background()
	rdb := testRedis(t)
	store := auth.NewSessionStore(rdb, nil)
	userID := uuid.New()
	first, _, err := store.Create(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := store.Create(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}

	for range 2 { // deleting twice is fine
		if err := store.Delete(ctx, first); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.Get(ctx, first); !errors.Is(err, auth.ErrNoSession) {
		t.Errorf("deleted session: got %v", err)
	}
	if _, err := store.Get(ctx, second); err != nil {
		t.Errorf("the other session must survive: %v", err)
	}
	if n := rdb.SCard(ctx, auth.UserSessionsKey(userID)).Val(); n != 1 {
		t.Errorf("sessions left in the set: %d", n)
	}
}

func TestDeleteAllForUser(t *testing.T) {
	ctx := context.Background()
	store := auth.NewSessionStore(testRedis(t), nil)
	userID := uuid.New()
	var mine []string
	for range 3 {
		token, _, err := store.Create(ctx, userID)
		if err != nil {
			t.Fatal(err)
		}
		mine = append(mine, token)
	}
	other, _, err := store.Create(ctx, uuid.New())
	if err != nil {
		t.Fatal(err)
	}

	if err := store.DeleteAllForUser(ctx, userID); err != nil {
		t.Fatal(err)
	}
	for _, token := range mine {
		if _, err := store.Get(ctx, token); !errors.Is(err, auth.ErrNoSession) {
			t.Errorf("session survived: %v", err)
		}
	}
	if _, err := store.Get(ctx, other); err != nil {
		t.Errorf("another user was signed out: %v", err)
	}
}
