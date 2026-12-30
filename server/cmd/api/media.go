package main

import (
	"net/http"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/api"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/audio"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

func newMediaHandler(renderer *display.BoardRenderer, boardsRoot string, mediaSvc api.MediaLibrary) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/audio/", http.StripPrefix("/audio/", audio.Handler()))
	mux.Handle(
		"/display/",
		display.Handler(renderer, boardsRoot),
	)

	if mediaSvc != nil {
		mux.Handle(
			"/media/",
			http.StripPrefix("/media/", api.NewMediaHandler(mediaSvc)),
		)
	}

	return mux
}
