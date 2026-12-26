package app

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

// NewMediaHandler serves the media library under the media server's
// "/media/" prefix, mounted the same way as "/display/" with a stripped
// prefix. Paths resolve through the media repository instead of a
// directory root because an imported item's original is the user's own
// advent file, outside the media data directory: "/media/<id>.jpg"
// serves the stored original and "/media/thumbs/<id>.jpg" the library
// thumbnail. Unknown ids answer 404.
func NewMediaHandler(repo *database.MediaRepository) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)

			return
		}

		filePath, err := resolveMediaPath(repo, r.URL.Path)
		if err != nil {
			http.Error(w, "media item not found", http.StatusNotFound)

			return
		}

		http.ServeFile(w, r, filePath)
	})
}

// resolveMediaPath maps a prefix-stripped "/media/" request path to the
// addressed item's stored file path.
func resolveMediaPath(repo *database.MediaRepository, path string) (string, error) {
	name := strings.TrimPrefix(path, "/")

	id := name
	isThumbnail := false

	if thumb, ok := strings.CutPrefix(name, "thumbs/"); ok {
		id, isThumbnail = thumb, true
	}

	id = strings.TrimSuffix(id, filepath.Ext(id))

	original, thumbnail, err := repo.StoredPaths(id)
	if err != nil {
		return "", err
	}

	if isThumbnail {
		if thumbnail == "" {
			return "", database.ErrMediaNotFound
		}

		return thumbnail, nil
	}

	return original, nil
}
