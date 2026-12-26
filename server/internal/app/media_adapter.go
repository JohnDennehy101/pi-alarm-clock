package app

import (
	"errors"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/media"
)

// mediaRepositoryAdapter bridges the concrete database.MediaRepository to
// the media.Repository port, converting between database and media types.
// This is a temporary facade during the migration to the media package.
type mediaRepositoryAdapter struct {
	repo *database.MediaRepository
}

// NewMediaRepositoryPort adapts a concrete database.MediaRepository to the
// media.Repository port. This is a temporary facade during the migration
// to the media package.
func NewMediaRepositoryPort(repo *database.MediaRepository) media.Repository {
	return &mediaRepositoryAdapter{repo: repo}
}

func newMediaRepositoryAdapter(repo *database.MediaRepository) *mediaRepositoryAdapter {
	return &mediaRepositoryAdapter{repo: repo}
}

func (a *mediaRepositoryAdapter) List() ([]media.Item, error) {
	items, err := a.repo.List()
	if err != nil {
		return nil, err
	}

	result := make([]media.Item, 0, len(items))
	for _, item := range items {
		result = append(result, mediaItemToMedia(item))
	}

	return result, nil
}

func (a *mediaRepositoryAdapter) Insert(name string, source []byte) (media.Item, error) {
	item, err := a.repo.Insert(name, source)
	if err != nil {
		return media.Item{}, adaptMediaError(err)
	}

	return mediaItemToMedia(item), nil
}

func (a *mediaRepositoryAdapter) Delete(id string) error {
	return adaptMediaError(a.repo.Delete(id))
}

func (a *mediaRepositoryAdapter) CalendarsReferencingMedia(id string) ([]string, error) {
	return a.repo.CalendarsReferencingMedia(id)
}

func (a *mediaRepositoryAdapter) StoredPaths(id string) (original, thumbnail string, err error) {
	original, thumbnail, err = a.repo.StoredPaths(id)
	if err != nil {
		return "", "", adaptMediaError(err)
	}

	return original, thumbnail, nil
}

func mediaItemToMedia(item database.MediaItem) media.Item {
	return media.Item{
		ID:           item.ID,
		Name:         item.Name,
		ByteSize:     item.ByteSize,
		CreatedAt:    item.CreatedAt,
		ReferencedBy: item.ReferencedBy,
	}
}

func adaptMediaError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, database.ErrMediaNotFound):
		return media.ErrNotFound
	case errors.Is(err, database.ErrMediaInUse):
		return media.ErrInUse
	case errors.Is(err, database.ErrUnsupportedMedia):
		return media.ErrUnsupported
	default:
		return err
	}
}
