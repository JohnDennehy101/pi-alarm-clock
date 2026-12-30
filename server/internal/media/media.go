// Package media provides the media library application service and
// transport handler. It defines a narrow repository port that
// infrastructure adapters implement, keeping the application logic
// decoupled from concrete storage.
package media

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotFound reports an unknown media item ID.
	ErrNotFound = errors.New("media item not found")

	// ErrInUse reports a delete refused because calendars reference the item.
	ErrInUse = errors.New("media item is referenced by calendars")

	// ErrUnsupported reports an upload the image decoder cannot decode.
	ErrUnsupported = errors.New("unsupported media type")
)

// Item is a library media item with its stored metadata.
type Item struct {
	ID           string
	Name         string
	ByteSize     int64
	CreatedAt    time.Time
	ReferencedBy []string
}

// Repository is the consumer-owned port for media storage. Infrastructure
// adapters (for example the SQLite-backed repository) implement this
// interface.
type Repository interface {
	List(ctx context.Context) ([]Item, error)
	Insert(ctx context.Context, name string, source []byte) (Item, error)
	Delete(ctx context.Context, id string) error
	CalendarsReferencingMedia(ctx context.Context, id string) ([]string, error)
	StoredPaths(ctx context.Context, id string) (original, thumbnail string, err error)
}

// Service provides the media library use cases against a Repository port.
type Service struct {
	repo Repository
}

// NewService builds the media application service around a repository port.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// List returns every library item.
func (s *Service) List(ctx context.Context) ([]Item, error) {
	return s.repo.List(ctx)
}

// Insert stores a new library item from an uploaded image.
func (s *Service) Insert(ctx context.Context, name string, source []byte) (Item, error) {
	return s.repo.Insert(ctx, name, source)
}

// Delete removes an unreferenced library item and its files.
func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// CalendarsReferencingMedia returns the names of calendars that reference
// the given media item.
func (s *Service) CalendarsReferencingMedia(ctx context.Context, id string) ([]string, error) {
	return s.repo.CalendarsReferencingMedia(ctx, id)
}

// StoredPaths resolves the on-disk paths for a media item's original and
// thumbnail files.
func (s *Service) StoredPaths(ctx context.Context, id string) (original, thumbnail string, err error) {
	return s.repo.StoredPaths(ctx, id)
}
