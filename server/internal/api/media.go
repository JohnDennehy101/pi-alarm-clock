package api

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/media"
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
	items, err := a.services.MediaService.List(r.Context())
	if err != nil {
		writeInternalError(w, err)

		return
	}

	list := make([]mediaItem, 0, len(items))
	for _, item := range items {
		list = append(list, a.newMediaItem(item))
	}

	writeJSON(w, http.StatusOK, listMediaResponse{Items: list})
}

// uploadMedia stores a multipart image upload carried in the "file"
// field through the media repository. A refusal names its reason — an
// unsupported image answers 400, an over-cap upload 413 — and stores
// nothing; a stored upload answers 201 with the new item.
func (a *API) uploadMedia(w http.ResponseWriter, r *http.Request) {
	data, filename, ok := readUpload(w, r)
	if !ok {
		return
	}

	item, err := a.services.MediaService.Insert(r.Context(), uploadName(filename), data)
	if err != nil {
		writeUploadInsertError(w, err)

		return
	}

	writeJSON(w, http.StatusCreated, a.newMediaItem(item))
}

// readUpload parses the multipart body and returns the image bytes and
// the client-supplied filename. When the upload is refused it writes
// the error response and returns false.
func readUpload(w http.ResponseWriter, r *http.Request) ([]byte, string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxMediaUploadBytes+multipartUploadSlack)

	// #nosec G120 -- the body is capped at maxMediaUploadBytes plus
	// slack by the MaxBytesReader above, form memory is bounded to
	// multipartUploadMemory with file parts spilling to disk, and the
	// file read below is capped and refused with 413 past the limit.
	if err := r.ParseMultipartForm(multipartUploadMemory); err != nil {
		writeMultipartError(w, err)

		return nil, "", false
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, `upload must carry the image in a "file" field`)

		return nil, "", false
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxMediaUploadBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("reading uploaded image: %v", err))

		return nil, "", false
	}

	if int64(len(data)) > maxMediaUploadBytes {
		writeMediaTooLarge(w)

		return nil, "", false
	}

	return data, header.Filename, true
}

// writeMultipartError answers a multipart parsing failure: an over-cap
// body answers 413, anything else 400.
func writeMultipartError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeMediaTooLarge(w)

		return
	}

	writeError(w, http.StatusBadRequest, "upload must be a multipart image upload")
}

// writeUploadInsertError answers a refused insert: an unsupported image
// answers 400, anything else is an internal error.
func writeUploadInsertError(w http.ResponseWriter, err error) {
	if errors.Is(err, media.ErrUnsupported) {
		writeError(w, http.StatusBadRequest, "unsupported image: only JPEG and PNG images are stored")

		return
	}

	writeInternalError(w, err)
}

// deleteMedia removes an unreferenced library item and its files,
// answering 204. The database refuses a delete while calendars
// reference the item; that refusal answers 409 naming them. Unknown
// ids answer 404.
func (a *API) deleteMedia(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := a.services.MediaService.Delete(r.Context(), id)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, media.ErrInUse):
		names, namesErr := a.services.MediaService.CalendarsReferencingMedia(r.Context(), id)
		if namesErr != nil {
			writeInternalError(w, namesErr)

			return
		}

		writeError(w, http.StatusConflict, fmt.Sprintf(
			"delete refused: media item is referenced by %s", strings.Join(names, ", "),
		))
	case errors.Is(err, media.ErrNotFound):
		writeError(w, http.StatusNotFound, "media item not found")
	default:
		writeInternalError(w, err)
	}
}

func (a *API) newMediaItem(item media.Item) mediaItem {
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
