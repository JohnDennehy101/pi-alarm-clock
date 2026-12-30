package database

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // decodes PNG uploads; JPEG decoders register with the image/jpeg import
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/files"
)

var (
	ErrMediaNotFound = errors.New("media item not found")
	ErrMediaInUse    = errors.New("media item is referenced by calendars")
	// ErrUnsupportedMedia reports an upload the image decoder cannot
	// decode — a non-image file or an unsupported format. Only the
	// JPEG and PNG decoders are registered, so those are the formats
	// the library stores.
	ErrUnsupportedMedia = errors.New("unsupported image format")
)

// storedMediaQuality is the JPEG quality for stored normalised
// originals; it matches the board panel renders' quality.
const storedMediaQuality = 85

// MediaItem is a stored library image. ReferencedBy names the calendars
// whose pool, entries, or assignments point at the item, sorted by name.
type MediaItem struct {
	ID           string
	Name         string
	FilePath     string
	ThumbPath    string
	ByteSize     int64
	CreatedAt    time.Time
	ReferencedBy []string
}

// MediaRepository CRUDs the media_items table. Insert normalises the
// source image to the board canvas and generates the library thumbnail,
// storing both under the media data directory; Delete is refused by the
// database's ON DELETE RESTRICT reference while any calendar still
// points at the item.
type MediaRepository struct {
	db       *sql.DB
	mediaDir string
}

func NewMediaRepository(db *sql.DB, mediaDir string) *MediaRepository {
	return &MediaRepository{db: db, mediaDir: mediaDir}
}

// List returns every media item with the calendars referencing it.
func (r *MediaRepository) List(ctx context.Context) ([]MediaItem, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, file_path, thumb_path, byte_size, created_at
		 FROM media_items ORDER BY created_at DESC, name`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing media items: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items, err := scanMediaItems(rows)
	if err != nil {
		return nil, err
	}

	refByMedia, err := r.mediaReferences(ctx)
	if err != nil {
		return nil, err
	}

	attachMediaReferences(items, refByMedia)

	return items, nil
}

// scanMediaItems scans the media_items rows into items.
func scanMediaItems(rows *sql.Rows) ([]MediaItem, error) {
	items := make([]MediaItem, 0)

	for rows.Next() {
		item, err := scanMediaItem(rows)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating media items: %w", err)
	}

	return items, nil
}

// scanMediaItem scans one media_items row, parsing its created_at
// timestamp and starting its reference list empty.
func scanMediaItem(rows *sql.Rows) (MediaItem, error) {
	var item MediaItem
	var thumb sql.NullString
	var createdAt string

	if err := rows.Scan(
		&item.ID, &item.Name, &item.FilePath, &thumb,
		&item.ByteSize, &createdAt,
	); err != nil {
		return MediaItem{}, fmt.Errorf("scanning media item: %w", err)
	}

	item.ThumbPath = thumb.String

	parsed, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return MediaItem{}, fmt.Errorf("parsing media created_at %q: %w", createdAt, err)
	}
	item.CreatedAt = parsed

	item.ReferencedBy = make([]string, 0)

	return item, nil
}

// attachMediaReferences fills each item's ReferencedBy from the
// reference map, keeping each media's references in the map's order.
func attachMediaReferences(items []MediaItem, refByMedia map[string][]mediaReference) {
	indexByID := make(map[string]int, len(items))
	for i, item := range items {
		indexByID[item.ID] = i
	}

	for _, refs := range refByMedia {
		for _, ref := range refs {
			if i, ok := indexByID[ref.mediaID]; ok {
				items[i].ReferencedBy = append(items[i].ReferencedBy, ref.calendarName)
			}
		}
	}
}

// Insert stores source as a normalised 1280x720 original with a
// generated thumbnail under the media data directory, then registers the
// media row. The stored files are re-encoded JPEGs regardless of the
// source format.
func (r *MediaRepository) Insert(ctx context.Context, name string, source []byte) (MediaItem, error) {
	img, _, err := image.Decode(bytes.NewReader(source))
	if err != nil {
		return MediaItem{}, fmt.Errorf(
			"decoding media image %q: %w: %w", name, ErrUnsupportedMedia, err,
		)
	}

	id, err := newID()
	if err != nil {
		return MediaItem{}, fmt.Errorf("generating media id: %w", err)
	}

	original, thumb, err := encodeMediaImages(name, img)
	if err != nil {
		return MediaItem{}, err
	}

	item := MediaItem{
		ID:           id,
		Name:         name,
		FilePath:     filepath.Join(r.mediaDir, id+".jpg"),
		ThumbPath:    filepath.Join(r.mediaDir, "thumbs", id+".jpg"),
		ByteSize:     int64(len(original)),
		ReferencedBy: make([]string, 0),
	}

	if err := r.storeMediaFiles(item, original, thumb); err != nil {
		return MediaItem{}, err
	}

	item.CreatedAt = time.Now().UTC()

	if err := r.insertMediaRow(ctx, item); err != nil {
		return MediaItem{}, err
	}

	return item, nil
}

// encodeMediaImages encodes the normalised board-canvas original and
// the library thumbnail.
func encodeMediaImages(name string, img image.Image) ([]byte, []byte, error) {
	original, err := encodeMediaJPEG(img, display.BoardWidth, display.BoardHeight, storedMediaQuality)
	if err != nil {
		return nil, nil, fmt.Errorf("normalising media image %q: %w", name, err)
	}

	thumb, err := encodeMediaJPEG(img, thumbnailWidth, thumbnailHeight, thumbnailQuality)
	if err != nil {
		return nil, nil, fmt.Errorf("generating thumbnail for media image %q: %w", name, err)
	}

	return original, thumb, nil
}

// storeMediaFiles writes the item's original and thumbnail under the
// media directory, removing the original when the thumbnail write fails.
func (r *MediaRepository) storeMediaFiles(item MediaItem, original, thumb []byte) error {
	if err := os.MkdirAll(r.mediaDir, 0o750); err != nil {
		return fmt.Errorf("creating media dir: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(item.ThumbPath), 0o750); err != nil {
		return fmt.Errorf("creating thumbnail dir: %w", err)
	}

	if err := files.WriteFileAtomic(item.FilePath, original, 0o600); err != nil {
		return fmt.Errorf("storing media image %q: %w", item.Name, err)
	}

	if err := files.WriteFileAtomic(item.ThumbPath, thumb, 0o600); err != nil {
		_ = os.Remove(item.FilePath)

		return fmt.Errorf("storing thumbnail for media image %q: %w", item.Name, err)
	}

	return nil
}

// insertMediaRow registers the item's row, removing its stored files
// when the insert fails.
func (r *MediaRepository) insertMediaRow(ctx context.Context, item MediaItem) error {
	if _, err := r.db.ExecContext(ctx,
		`INSERT INTO media_items (id, name, file_path, thumb_path, byte_size, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		item.ID, item.Name, item.FilePath, item.ThumbPath, item.ByteSize,
		item.CreatedAt.Format(time.RFC3339Nano),
	); err != nil {
		_ = os.Remove(item.FilePath)
		_ = os.Remove(item.ThumbPath)

		return fmt.Errorf("inserting media item %q: %w", item.Name, err)
	}

	return nil
}

// Delete removes a media item's row and its library files. The
// database refuses the delete while any calendar references the item.
// An imported item's original is the user's own file outside the media
// data directory, so only files stored under that directory are
// removed.
func (r *MediaRepository) Delete(ctx context.Context, id string) error {
	item, err := r.get(ctx, id)
	if err != nil {
		return err
	}

	result, err := r.db.ExecContext(ctx, `DELETE FROM media_items WHERE id = ?`, id)
	if err != nil {
		// The ON DELETE RESTRICT references from pool, entry, and
		// assignment rows refuse deleting referenced media; surface
		// that as a typed error instead of an opaque constraint failure.
		if strings.Contains(err.Error(), foreignKeyViolation) {
			return ErrMediaInUse
		}

		return fmt.Errorf("deleting media item: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking deleted media item: %w", err)
	}

	if affected == 0 {
		return ErrMediaNotFound
	}

	r.removeLibraryFiles(item)

	return nil
}

// removeLibraryFiles deletes the item's stored files that live under
// the media data directory. Cleanup is best-effort: the row is already
// gone, so a leftover file is inert.
func (r *MediaRepository) removeLibraryFiles(item MediaItem) {
	root := filepath.Clean(r.mediaDir) + string(filepath.Separator)

	for _, path := range []string{item.FilePath, item.ThumbPath} {
		if path == "" || !strings.HasPrefix(path, root) {
			continue
		}

		_ = os.Remove(path)
	}
}

// CalendarsReferencingMedia names the calendars whose pool, entries, or
// assignments point at the media item, sorted by name. It explains a
// delete the RESTRICT references refused.
func (r *MediaRepository) CalendarsReferencingMedia(ctx context.Context, id string) ([]string, error) {
	if _, err := r.get(ctx, id); err != nil {
		return nil, err
	}

	refByMedia, err := r.mediaReferences(ctx)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0)
	for _, ref := range refByMedia[id] {
		names = append(names, ref.calendarName)
	}

	return names, nil
}

// StoredPaths returns the item's stored original and thumbnail paths
// for the media server to serve under /media/. An imported item's
// original is the user's own advent file outside the media data
// directory, so serving resolves through the repository instead of a
// directory root.
func (r *MediaRepository) StoredPaths(ctx context.Context, id string) (original, thumbnail string, err error) {
	item, err := r.get(ctx, id)
	if err != nil {
		return "", "", err
	}

	return item.FilePath, item.ThumbPath, nil
}

func (r *MediaRepository) get(ctx context.Context, id string) (MediaItem, error) {
	var item MediaItem
	var createdAt string

	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, file_path, thumb_path, byte_size, created_at
		 FROM media_items WHERE id = ?`,
		id,
	).Scan(&item.ID, &item.Name, &item.FilePath, &item.ThumbPath, &item.ByteSize, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return MediaItem{}, ErrMediaNotFound
	}
	if err != nil {
		return MediaItem{}, fmt.Errorf("getting media item: %w", err)
	}

	if item.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt); err != nil {
		return MediaItem{}, fmt.Errorf("parsing media created_at %q: %w", createdAt, err)
	}

	return item, nil
}

// mediaReference pairs a media item with a calendar referencing it.
type mediaReference struct {
	mediaID      string
	calendarName string
}

// mediaReferences lists every (media, calendar) reference across the
// pool, entry, and assignment tables.
func (r *MediaRepository) mediaReferences(ctx context.Context) (map[string][]mediaReference, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT refs.media_id, calendars.name
		 FROM (
		 	SELECT media_id, calendar_id FROM calendar_pool
		 	UNION ALL
		 	SELECT media_id, calendar_id FROM calendar_entries WHERE media_id IS NOT NULL
		 	UNION ALL
		 	SELECT media_id, calendar_id FROM calendar_assignments
		 ) refs
		 JOIN calendars ON calendars.id = refs.calendar_id
		 ORDER BY calendars.name`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing media references: %w", err)
	}
	defer func() { _ = rows.Close() }()

	byMedia := map[string][]mediaReference{}
	seen := map[string]bool{}

	for rows.Next() {
		var ref mediaReference

		if err := rows.Scan(&ref.mediaID, &ref.calendarName); err != nil {
			return nil, fmt.Errorf("scanning media reference: %w", err)
		}

		// One calendar can reference an item through several tables;
		// name it once.
		key := ref.mediaID + "\x00" + ref.calendarName
		if seen[key] {
			continue
		}
		seen[key] = true

		byMedia[ref.mediaID] = append(byMedia[ref.mediaID], ref)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating media references: %w", err)
	}

	return byMedia, nil
}

// encodeMediaJPEG contain-fits img to width x height and encodes it as a
// JPEG.
func encodeMediaJPEG(img image.Image, width, height, quality int) ([]byte, error) {
	var buf bytes.Buffer

	if err := jpeg.Encode(
		&buf,
		display.ContainFit(img, width, height),
		&jpeg.Options{Quality: quality},
	); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
