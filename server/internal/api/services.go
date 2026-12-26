package api

import (
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hueapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasaapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/media"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonosapp"
)

// AudioURLResolver resolves a media filename to a playable URL.
// *audio.AudioManager satisfies this port in production.
type AudioURLResolver interface {
	GetAudioURL(filename string) (string, error)
}

// Services is the dependency container for the API handlers. The
// composition root (cmd/api) constructs and wires all services, then
// hands this struct to NewRouter.
type Services struct {
	Sonos        *sonosapp.SonosService
	Hue          *hueapp.HueService
	Kasa         *kasaapp.KasaService
	Chromecast   *chromecastapp.ChromecastService
	Board        *board.BoardService
	Calendar     *calendar.Service
	MediaService *media.Service
	Audio        AudioURLResolver
	Alarm        *alarmapp.Service
	Executor     *alarmapp.Executor

	// mediaBaseURL is the media server's base URL, used to build the
	// absolute library-media URLs the listing answers.
	mediaBaseURL string
}

// MediaURL resolves a media-server path (for example
// "/media/thumbs/<id>.jpg") to an absolute URL clients fetch directly,
// the same way the video endpoints answer. It falls back to the bare
// path when the local IP lookup failed at startup.
func (s *Services) MediaURL(path string) string {
	if s.mediaBaseURL == "" {
		return path
	}

	return s.mediaBaseURL + path
}

// SetMediaBaseURL records the media server's base URL. Called by the
// composition root during startup.
func (s *Services) SetMediaBaseURL(url string) {
	s.mediaBaseURL = url
}
