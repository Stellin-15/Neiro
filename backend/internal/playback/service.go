// Package playback records what people listen to.
package playback

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Stellin-15/Neiro/backend/internal/platform/db"
)

// Event is one listen, as the player reports it.
type Event struct {
	ID        uuid.UUID  `json:"id"` // chosen by the client, so sending again is harmless
	TrackID   uuid.UUID  `json:"track_id"`
	StartedAt time.Time  `json:"started_at"`
	MsPlayed  int64      `json:"ms_played"`
	Skipped   bool       `json:"skipped"`
	Source    string     `json:"source"`
	ContextID *uuid.UUID `json:"context_id"`
}

var sources = map[string]bool{"library": true, "search": true, "playlist": true, "album": true, "recommendation": true}

func (e Event) valid() bool {
	return e.ID != uuid.Nil && e.TrackID != uuid.Nil && e.StartedAt.Year() >= 2000 &&
		e.MsPlayed >= 0 && sources[e.Source]
}

// Service holds the rules for listening history.
type Service struct{ queries *db.Queries }

// NewService builds the service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{queries: db.New(pool)} }

// Record stores the events and returns how many were new. Bad events, unknown
// tracks and repeats are left out rather than failing the batch: a client
// retries a failed batch, so one bad event would block every later one.
func (s *Service) Record(ctx context.Context, userID uuid.UUID, events []Event) (int, error) {
	good := make([]Event, 0, len(events))
	for _, e := range events {
		if !e.valid() {
			continue
		}
		e.MsPlayed = min(e.MsPlayed, math.MaxInt32) // the query clamps to the track's length
		good = append(good, e)
	}
	if len(good) == 0 {
		return 0, nil
	}
	data, err := json.Marshal(good)
	if err != nil {
		return 0, fmt.Errorf("encode events: %w", err)
	}
	stored, err := s.queries.InsertPlayEvents(ctx, db.InsertPlayEventsParams{UserID: userID, Events: data})
	if err != nil {
		return 0, fmt.Errorf("save play events: %w", err)
	}
	return int(stored), nil
}
