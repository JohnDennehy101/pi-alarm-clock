package media

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRepository struct {
	items     []Item
	listErr   error
	insertErr error
	deleteErr error
	paths     map[string][2]string
	pathsErr  error
}

func (f *fakeRepository) List(ctx context.Context) ([]Item, error) {
	return f.items, f.listErr
}

func (f *fakeRepository) Insert(ctx context.Context, name string, source []byte) (Item, error) {
	if f.insertErr != nil {
		return Item{}, f.insertErr
	}
	item := Item{ID: "new-id", Name: name, ByteSize: int64(len(source)), CreatedAt: time.Now()}
	f.items = append(f.items, item)
	return item, nil
}

func (f *fakeRepository) Delete(ctx context.Context, id string) error {
	return f.deleteErr
}

func (f *fakeRepository) CalendarsReferencingMedia(ctx context.Context, id string) ([]string, error) {
	return nil, nil
}

func (f *fakeRepository) StoredPaths(ctx context.Context, id string) (string, string, error) {
	if f.pathsErr != nil {
		return "", "", f.pathsErr
	}
	p, ok := f.paths[id]
	if !ok {
		return "", "", ErrNotFound
	}
	return p[0], p[1], nil
}

func TestServiceList(t *testing.T) {
	repo := &fakeRepository{
		items: []Item{{ID: "1", Name: "a.jpg"}, {ID: "2", Name: "b.jpg"}},
	}
	svc := NewService(repo)

	items, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("got %d items, want 2", len(items))
	}
}

func TestServiceListError(t *testing.T) {
	repo := &fakeRepository{listErr: errors.New("db error")}
	svc := NewService(repo)

	_, err := svc.List(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestServiceInsert(t *testing.T) {
	repo := &fakeRepository{}
	svc := NewService(repo)

	item, err := svc.Insert(context.Background(), "photo.jpg", []byte("image data"))
	if err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if item.Name != "photo.jpg" {
		t.Errorf("Name = %q, want %q", item.Name, "photo.jpg")
	}
}

func TestServiceDelete(t *testing.T) {
	repo := &fakeRepository{}
	svc := NewService(repo)

	if err := svc.Delete(context.Background(), "id-1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestServiceDeleteInUse(t *testing.T) {
	repo := &fakeRepository{deleteErr: ErrInUse}
	svc := NewService(repo)

	err := svc.Delete(context.Background(), "id-1")
	if !errors.Is(err, ErrInUse) {
		t.Errorf("err = %v, want ErrInUse", err)
	}
}

func TestServiceStoredPaths(t *testing.T) {
	repo := &fakeRepository{
		paths: map[string][2]string{
			"id-1": {"/original.jpg", "/thumb.jpg"},
		},
	}
	svc := NewService(repo)

	orig, thumb, err := svc.StoredPaths(context.Background(), "id-1")
	if err != nil {
		t.Fatalf("StoredPaths: %v", err)
	}
	if orig != "/original.jpg" || thumb != "/thumb.jpg" {
		t.Errorf("got (%q, %q), want (/original.jpg, /thumb.jpg)", orig, thumb)
	}
}

func TestServiceStoredPathsNotFound(t *testing.T) {
	repo := &fakeRepository{paths: map[string][2]string{}}
	svc := NewService(repo)

	_, _, err := svc.StoredPaths(context.Background(), "unknown")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
