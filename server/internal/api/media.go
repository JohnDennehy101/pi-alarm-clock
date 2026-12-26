package api

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

// maxMediaUploadBytes caps an upload body: the library stores stills
// normalised to the 1280x720 board canvas, so larger uploads — a
// full-resolution phone photo, say — are refused instead of filling
// the Pi's disk.
const maxMediaUploadBytes = 10 << 20

// multipartUploadSlack is the multipart overhead (boundary and part
// headers) the size cap allows on top of the file itself, so a file
// at the cap still parses.
const multipartUploadSlack = 4 << 10

// multipartUploadMemory is the in-memory buffer for multipart parsing;
// anything larger spills to a temporary file the handler removes.
const multipartUploadMemory = 1 << 20

// mediaItem is the media listing's view of a library item: the stored
// metadata with its fetchable media-server URLs and the calendars
// referencing it.
type mediaItem struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	ByteSize     int64     `json:"byteSize"`
	CreatedAt    time.Time `json:"createdAt"`
	URL          string    `json:"url"`
	PreviewURL   string    `json:"previewUrl"`
	ReferencedBy []string  `json:"referencedBy"`
}

func (a *API) listMedia(w http.ResponseWriter, r *http.Request) {
	items, err := a.services.Media.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())

		return
	}

	list := make([]mediaItem, 0, len(items))
	for _, item := range items {
		list = append(list, a.newMediaItem(item))
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": list})
}

// uploadMedia stores a multipart image upload carried in the "file"
// field through the media repository. A refusal names its reason — an
// unsupported image answers 400, an over-cap upload 413 — and stores
// nothing; a stored upload answers 201 with the new item.
func (a *API) uploadMedia(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxMediaUploadBytes+multipartUploadSlack)

	if err := r.ParseMultipartForm(multipartUploadMemory); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeMediaTooLarge(w)

			return
		}

		writeError(w, http.StatusBadRequest, "upload must be a multipart image upload")

		return
	}
	defer r.MultipartForm.RemoveAll()

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, `upload must carry the image in a "file" field`)

		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxMediaUploadBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("reading uploaded image: %v", err))

		return
	}

	if int64(len(data)) > maxMediaUploadBytes {
		writeMediaTooLarge(w)

		return
	}

	item, err := a.services.Media.Insert(uploadName(header.Filename), data)
	if err != nil {
		if errors.Is(err, database.ErrUnsupportedMedia) {
			writeError(w, http.StatusBadRequest, "unsupported image: only JPEG and PNG images are stored")

			return
		}

		writeError(w, http.StatusInternalServerError, err.Error())

		return
	}

	writeJSON(w, http.StatusCreated, a.newMediaItem(item))
}

// deleteMedia removes an unreferenced library item and its files,
// answering 204. The database refuses a delete while calendars
// reference the item; that refusal answers 409 naming them. Unknown
// ids answer 404.
func (a *API) deleteMedia(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := a.services.Media.Delete(id)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, database.ErrMediaInUse):
		names, namesErr := a.services.Media.CalendarsReferencingMedia(id)
		if namesErr != nil {
			writeError(w, http.StatusInternalServerError, namesErr.Error())

			return
		}

		writeError(w, http.StatusConflict, fmt.Sprintf(
			"delete refused: media item is referenced by %s", strings.Join(names, ", "),
		))
	case errors.Is(err, database.ErrMediaNotFound):
		writeError(w, http.StatusNotFound, "media item not found")
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func (a *API) newMediaItem(item database.MediaItem) mediaItem {
	return mediaItem{
		ID:           item.ID,
		Name:         item.Name,
		ByteSize:     item.ByteSize,
		CreatedAt:    item.CreatedAt,
		URL:          a.services.MediaURL("/media/" + item.ID + ".jpg"),
		PreviewURL:   a.services.MediaURL("/media/thumbs/" + item.ID + ".jpg"),
		ReferencedBy: item.ReferencedBy,
	}
}

// uploadName keeps a client-supplied filename from carrying path
// separators into the library listing, with a fallback for an empty
// one.
func uploadName(filename string) string {
	name := filepath.Base(filename)
	if name == "." || name == string(filepath.Separator) {
		return "upload.jpg"
	}

	return name
}

func writeMediaTooLarge(w http.ResponseWriter) {
	writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf(
		"image exceeds the %d MB upload limit", maxMediaUploadBytes>>20,
	))
}
