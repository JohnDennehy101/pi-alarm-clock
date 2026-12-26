package display

import (
	"net/http"
	"path/filepath"
	"strconv"
	"time"
)

func Handler(renderer *BoardRenderer, boardsRoot string) http.Handler {
	mux := http.NewServeMux()

	if renderer != nil {
		mux.HandleFunc("/display/board.png", liveBoard(renderer))
	}

	if boardsRoot != "" {
		fileServer := http.FileServer(http.Dir(filepath.Join(boardsRoot)))
		mux.Handle(
			"/display/boards/",
			noStoreHeaders(http.StripPrefix("/display/boards/", fileServer)),
		)
	}

	return mux
}

func liveBoard(renderer *BoardRenderer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		panel := PanelWeather
		if value := r.URL.Query().Get("panel"); value != "" {
			parsed, err := ParsePanel(value)
			if err != nil {
				http.Error(w, "unknown board panel", http.StatusBadRequest)
				return
			}

			panel = parsed
		}

		// The optional calendar parameter addresses the calendar the
		// preview renders; without one, calendar panels render their
		// no-content state.
		calendarID := r.URL.Query().Get("calendar")

		now := time.Now()

		// A cached render within the TTL is served as stored — repeated
		// builder fetches neither re-render nor repeat the upstream calls.
		if renderer.preview != nil {
			if png, ok := renderer.preview.lookup(panel, calendarID); ok {
				writeBoardPNG(w, r, png)
				return
			}
		}

		view := BoardView{
			Panel:    panel,
			Calendar: renderer.CalendarViewFor(r.Context(), now, panel, calendarID),
		}

		// Bus panels resolve their payload through the attached source —
		// the same loaders the cast path uses, with the configured stop —
		// so previews show what the board renders; without one they
		// render their no-data state.
		view.Departures, view.Map, view.Progress = renderer.BusViewFor(
			r.Context(),
			now,
			panel,
		)

		png, err := renderer.RenderBoard(r.Context(), now, view)
		if err != nil {
			http.Error(w, "rendering board failed", http.StatusInternalServerError)
			return
		}

		if renderer.preview != nil {
			renderer.preview.store(panel, calendarID, png)
		}

		writeBoardPNG(w, r, png)
	}
}

// writeBoardPNG answers a rendered (or cached) board PNG, skipping the body
// for HEAD requests.
func writeBoardPNG(w http.ResponseWriter, r *http.Request, png []byte) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(png)))
	w.WriteHeader(http.StatusOK)

	if r.Method == http.MethodHead {
		return
	}

	_, _ = w.Write(png)
}

func noStoreHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
