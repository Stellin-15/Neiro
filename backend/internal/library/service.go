// Package library holds the shared music collection.
package library

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Stellin-15/Neiro/backend/internal/platform/db"
	"github.com/Stellin-15/Neiro/backend/internal/storage"
)

var (
	// ErrNotFound means there is no such track.
	ErrNotFound = errors.New("no such track")
	// ErrNoSpace means the disk is nearly full.
	ErrNoSpace = errors.New("the server is out of space")
)

// DuplicateError means this exact file is already in the library.
type DuplicateError struct{ TrackID uuid.UUID }

func (e *DuplicateError) Error() string { return "already in the library" }

// Artist is one credit on a track.
type Artist struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Role string    `json:"role"`
}

// Track is a track as clients see it.
type Track struct {
	ID         uuid.UUID `json:"id"`
	Title      string    `json:"title"`
	Artists    []Artist  `json:"artists"`
	Album      *string   `json:"album"`
	DurationMs int32     `json:"duration_ms"`
	MimeType   string    `json:"mime_type"`
	AddedBy    uuid.UUID `json:"added_by"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Service holds the library's rules.
type Service struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	store   storage.Store
	minFree uint64
}

// NewService builds the service. Uploads are refused when less than minFree
// bytes are left, because a full disk would also stop the database.
func NewService(pool *pgxpool.Pool, store storage.Store, minFree uint64) *Service {
	return &Service{pool: pool, queries: db.New(pool), store: store, minFree: minFree}
}

// Upload checks a file and adds it to the library. No database connection is
// held while the file is copied and inspected.
func (s *Service) Upload(ctx context.Context, userID uuid.UUID, filename string, content io.Reader) (Track, error) {
	free, err := s.store.FreeBytes()
	if err != nil {
		return Track{}, fmt.Errorf("check free space: %w", err)
	}
	if free < s.minFree {
		return Track{}, ErrNoSpace
	}

	tmp, err := s.store.TempFile()
	if err != nil {
		return Track{}, fmt.Errorf("create temporary file: %w", err)
	}
	// After a successful Put the file has moved and this finds nothing.
	defer func() { _ = os.Remove(tmp.Name()) }()

	// One pass over the data writes the file and computes its fingerprint.
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(tmp, hash), content)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return Track{}, fmt.Errorf("receive file: %w", err)
	}
	if size == 0 {
		return Track{}, ErrUnsupported
	}

	audio, err := Probe(ctx, tmp.Name())
	if err != nil {
		return Track{}, err
	}
	checksum := hash.Sum(nil)
	if err := s.duplicate(ctx, checksum); err != nil {
		return Track{}, err
	}

	id := uuid.New()
	key := "audio/" + id.String()[:2] + "/" + id.String() + audio.Extension
	if err := s.store.Put(ctx, key, tmp.Name()); err != nil {
		return Track{}, fmt.Errorf("keep file: %w", err)
	}
	// File first, rows second: if the rows fail, an unused file is removed.
	// The other order could leave a track that cannot play.
	err = s.insert(ctx, db.InsertTrackParams{
		ID: id, FileKey: key, MimeType: audio.MimeType, DurationMs: audio.DurationMs,
		SizeBytes: size, Checksum: checksum, AddedBy: userID,
	}, audio.Tags, filename)
	if err != nil {
		if removeErr := s.store.Delete(context.WithoutCancel(ctx), key); removeErr != nil {
			err = errors.Join(err, removeErr)
		}
		// Someone uploaded the same file at the same moment.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.ConstraintName == "tracks_checksum_key" {
			if dup := s.duplicate(ctx, checksum); dup != nil {
				return Track{}, dup
			}
		}
		return Track{}, err
	}
	return s.Get(ctx, id)
}

func (s *Service) duplicate(ctx context.Context, checksum []byte) error {
	id, err := s.queries.GetTrackIDByChecksum(ctx, checksum)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("look for duplicate: %w", err)
	}
	return &DuplicateError{TrackID: id}
}

// insert writes the track with its artists and album: all of it or none.
func (s *Service) insert(ctx context.Context, track db.InsertTrackParams, tags map[string]string, filename string) error {
	title, credit := clean(tags["title"]), clean(tags["artist"])
	if title == "" {
		title = titleFromFile(filename)
		// Untagged files are very often named "Artist - Title".
		if before, after, ok := strings.Cut(title, " - "); ok && credit == "" {
			credit, title = strings.TrimSpace(before), strings.TrimSpace(after)
		}
	}
	track.Title = title
	main, featured := SplitArtists(credit)
	if NameKey(main) == "" {
		main = unknownArtist
	}

	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		artistIDs := make([]uuid.UUID, 0, 1+len(featured))
		for _, name := range append([]string{main}, featured...) {
			id, err := q.UpsertArtist(ctx, db.UpsertArtistParams{Name: name, NameKey: NameKey(name)})
			if err != nil {
				return fmt.Errorf("save artist: %w", err)
			}
			artistIDs = append(artistIDs, id)
		}
		if album := clean(tags["album"]); album != "" {
			id, err := q.UpsertAlbum(ctx, db.UpsertAlbumParams{ArtistID: artistIDs[0], Title: album, Year: year(tags["date"])})
			if err != nil {
				return fmt.Errorf("save album: %w", err)
			}
			track.AlbumID = &id
		}
		if err := q.InsertTrack(ctx, track); err != nil {
			return fmt.Errorf("save track: %w", err)
		}
		for position, artistID := range artistIDs {
			role := "featured"
			if position == 0 {
				role = "main"
			}
			err := q.InsertTrackArtist(ctx, db.InsertTrackArtistParams{
				TrackID: track.ID, ArtistID: artistID, Position: int16(position), Role: role,
			})
			if err != nil {
				return fmt.Errorf("save credit: %w", err)
			}
		}
		return nil
	})
}

// year reads the start of dates such as "2016" or "2016-04-23".
func year(date string) *int16 {
	if len(date) < 4 {
		return nil
	}
	n, err := strconv.ParseInt(date[:4], 10, 16)
	if err != nil || n < 1000 {
		return nil
	}
	y := int16(n)
	return &y
}

// Get returns one track.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (Track, error) {
	row, err := s.queries.GetTrack(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Track{}, ErrNotFound
	}
	if err != nil {
		return Track{}, fmt.Errorf("find track: %w", err)
	}
	tracks, err := s.withArtists(ctx, []Track{toTrack(row.Track, row.AlbumTitle)})
	if err != nil {
		return Track{}, err
	}
	return tracks[0], nil
}

// Position is where a page of the list ended.
type Position struct {
	CreatedAt time.Time `json:"t"`
	ID        uuid.UUID `json:"id"`
}

// List returns up to limit tracks, newest first, starting after from (nil for
// the beginning). next is nil on the last page.
func (s *Service) List(ctx context.Context, from *Position, limit int32) (tracks []Track, next *Position, err error) {
	params := db.ListTracksParams{PageSize: limit + 1} // one extra shows whether there is more
	if from != nil {
		params.BeforeTime, params.BeforeID = &from.CreatedAt, &from.ID
	}
	rows, err := s.queries.ListTracks(ctx, params)
	if err != nil {
		return nil, nil, fmt.Errorf("list tracks: %w", err)
	}
	if len(rows) > int(limit) {
		rows = rows[:limit]
		last := rows[len(rows)-1].Track
		next = &Position{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	tracks = make([]Track, len(rows))
	for i, row := range rows {
		tracks[i] = toTrack(row.Track, row.AlbumTitle)
	}
	tracks, err = s.withArtists(ctx, tracks)
	return tracks, next, err
}

func toTrack(t db.Track, album *string) Track {
	return Track{
		ID: t.ID, Title: t.Title, Artists: []Artist{}, Album: album, DurationMs: t.DurationMs,
		MimeType: t.MimeType, AddedBy: t.AddedBy, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}

func (s *Service) withArtists(ctx context.Context, tracks []Track) ([]Track, error) {
	ids := make([]uuid.UUID, len(tracks))
	index := make(map[uuid.UUID]int, len(tracks))
	for i, t := range tracks {
		ids[i], index[t.ID] = t.ID, i
	}
	rows, err := s.queries.ArtistsForTracks(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("find artists: %w", err)
	}
	for _, row := range rows {
		i := index[row.TrackID]
		tracks[i].Artists = append(tracks[i].Artists, Artist{ID: row.ID, Name: row.Name, Role: row.Role})
	}
	return tracks, nil
}
