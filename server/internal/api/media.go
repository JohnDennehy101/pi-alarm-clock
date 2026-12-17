package api

import (
	"net/http"
	"time"
)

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
		list = append(list, mediaItem{
			ID:           item.ID,
			Name:         item.Name,
			ByteSize:     item.ByteSize,
			CreatedAt:    item.CreatedAt,
			URL:          a.services.MediaURL("/media/" + item.ID + ".jpg"),
			PreviewURL:   a.services.MediaURL("/media/thumbs/" + item.ID + ".jpg"),
			ReferencedBy: item.ReferencedBy,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": list})
}
