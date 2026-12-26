package media

import (
	"errors"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

// repositoryAdapter bridges the concrete database.MediaRepository to
// the Repository port, converting between database and media types.
type repositoryAdapter struct {
	repo *database.MediaRepository
}

// NewRepositoryPort adapts a concrete database.MediaRepository to the
// Repository port.
func NewRepositoryPort(repo *database.MediaRepository) Repository {
	return &repositoryAdapter{repo: repo}
}

func (a *repositoryAdapter) List() ([]Item, error) {
	items, err := a.repo.List()
	if err != nil {
		return nil, err
	}

	result := make([]Item, 0, len(items))
	for _, item := range items {
		result = append(result, Item{
			ID:           item.ID,
			Name:         item.Name,
			ByteSize:     item.ByteSize,
			CreatedAt:    item.CreatedAt,
			ReferencedBy: item.ReferencedBy,
		})
	}

	return result, nil
}

func (a *repositoryAdapter) Insert(name string, source []byte) (Item, error) {
	item, err := a.repo.Insert(name, source)
	if err != nil {
		return Item{}, adaptError(err)
	}

	return Item{
		ID:           item.ID,
		Name:         item.Name,
		ByteSize:     item.ByteSize,
		CreatedAt:    item.CreatedAt,
		ReferencedBy: item.ReferencedBy,
	}, nil
}

func (a *repositoryAdapter) Delete(id string) error {
	return adaptError(a.repo.Delete(id))
}

func (a *repositoryAdapter) CalendarsReferencingMedia(id string) ([]string, error) {
	return a.repo.CalendarsReferencingMedia(id)
}

func (a *repositoryAdapter) StoredPaths(id string) (original, thumbnail string, err error) {
	original, thumbnail, err = a.repo.StoredPaths(id)
	if err != nil {
		return "", "", adaptError(err)
	}

	return original, thumbnail, nil
}

func adaptError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, database.ErrMediaNotFound):
		return ErrNotFound
	case errors.Is(err, database.ErrMediaInUse):
		return ErrInUse
	case errors.Is(err, database.ErrUnsupportedMedia):
		return ErrUnsupported
	default:
		return err
	}
}
