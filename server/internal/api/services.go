package api

import (
	"context"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecast"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hueapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasa"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasaapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/media"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonos"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonosapp"
	"github.com/openhue/openhue-go"
)

// AudioURLResolver resolves a media filename to a playable URL.
// *audio.AudioManager satisfies this port in production.
type AudioURLResolver interface {
	GetAudioURL(filename string) (string, error)
}

// AlarmService is the portion of alarmapp.Service the alarm handlers
// call. *alarmapp.Service satisfies this port in production.
type AlarmService interface {
	List(ctx context.Context) ([]alarm.Alarm, error)
	Get(ctx context.Context, id string) (*alarm.Alarm, error)
	Create(ctx context.Context, a *alarm.Alarm) error
	Update(ctx context.Context, a *alarm.Alarm) error
	Delete(ctx context.Context, id string) error
}

// MediaLibrary is the portion of media.Service the media handlers and
// media-serving handler call. *media.Service satisfies this port in
// production.
type MediaLibrary interface {
	List(ctx context.Context) ([]media.Item, error)
	Insert(ctx context.Context, name string, source []byte) (media.Item, error)
	Delete(ctx context.Context, id string) error
	CalendarsReferencingMedia(ctx context.Context, id string) ([]string, error)
	StoredPaths(ctx context.Context, id string) (original, thumbnail string, err error)
}

// CalendarService is the portion of calendar.Service the calendar
// handlers call. *calendar.Service satisfies this port in production.
type CalendarService interface {
	List(ctx context.Context) ([]calendar.Calendar, error)
	Get(ctx context.Context, id calendar.CalendarID) (calendar.Calendar, error)
	Create(ctx context.Context, draft calendar.CalendarDraft) (calendar.Calendar, error)
	Update(ctx context.Context, id calendar.CalendarID, draft calendar.CalendarDraft) (calendar.Calendar, error)
	Delete(ctx context.Context, id calendar.CalendarID) error
	Pool(ctx context.Context, calendarID calendar.CalendarID) ([]calendar.MediaID, error)
	SetEntry(ctx context.Context, calendarID calendar.CalendarID, date calendar.CalendarDate, mediaID calendar.MediaID, message string) error
	DeleteEntry(ctx context.Context, calendarID calendar.CalendarID, date calendar.CalendarDate) error
	ListAssignments(ctx context.Context, calendarID calendar.CalendarID) ([]calendar.Assignment, error)
	ReplaceAssignments(ctx context.Context, calendarID calendar.CalendarID, assignments map[calendar.CalendarDate]calendar.MediaID) error
	RandomAssignments(ctx context.Context, calendarID calendar.CalendarID) (map[calendar.CalendarDate]calendar.MediaID, error)
	DayView(ctx context.Context, calendarID calendar.CalendarID, date calendar.CalendarDate) (*calendar.DayResult, error)
}

// KasaController is the portion of kasaapp.KasaService the kasa
// handlers call. *kasaapp.KasaService satisfies this port in production.
type KasaController interface {
	Status() kasaapp.KasaStatus
	Plugs() []kasa.Plug
	Discover(ctx context.Context) error
	SwitchOn(ctx context.Context, plugID string) error
	SwitchOff(ctx context.Context, plugID string) error
}

// SonosController is the portion of sonosapp.SonosService the sonos and
// audio handlers call. *sonosapp.SonosService satisfies this port in
// production.
type SonosController interface {
	Status() sonosapp.SonosStatus
	Speakers() []sonos.Speaker
	Discover(ctx context.Context) ([]sonos.Speaker, error)
	Connect(ctx context.Context, speakerID string) error
	Groups(ctx context.Context) ([]sonos.Group, error)
	PlayURI(ctx context.Context, uri, metadata string) error
	PlayRadioStation(ctx context.Context, name string) error
	GetRadioStations(ctx context.Context) ([]sonos.RadioStation, error)
	Stop(ctx context.Context) error
	GetVolume(ctx context.Context) (int, error)
	SetVolume(ctx context.Context, volume int) error
	PlayGroupURI(ctx context.Context, groupID, uri, metadata string) error
	PlayGroupRadioStation(ctx context.Context, groupID, name string) error
	GetGroupRadioStations(ctx context.Context, groupID string) ([]sonos.RadioStation, error)
	StopGroup(ctx context.Context, groupID string) error
	SetGroupVolume(ctx context.Context, groupID string, volume int) error
}

// HueController is the portion of hueapp.HueService the hue handlers
// call. *hueapp.HueService satisfies this port in production. The
// openhue.LightGet return type is a type-only DTO dependency, matching
// the approved shared-contract exception for display.Panel.
type HueController interface {
	Status() hueapp.HueStatus
	Connect(ctx context.Context) error
	GetLights(ctx context.Context) (map[string]openhue.LightGet, error)
	SetBrightness(ctx context.Context, brightness int) error
	TurnOn(ctx context.Context) error
	TurnOff(ctx context.Context) error
}

// ChromecastController is the portion of chromecastapp.ChromecastService
// the chromecast and calendar video handlers call.
// *chromecastapp.ChromecastService satisfies this port in production.
type ChromecastController interface {
	Status() chromecastapp.ChromecastStatus
	Devices() []chromecast.Device
	Discover(ctx context.Context) ([]chromecast.Device, error)
	Connect(ctx context.Context, deviceID string) error
	SelectedDevice() string
	CastBoard(ctx context.Context, params chromecastapp.CastBoardParams) error
	StopBoard(ctx context.Context, deviceID string) error
	CastVideo(ctx context.Context, videoURL string) (string, error)
}

// BoardController is the portion of board.BoardService the board
// timeline and calendar video handlers call. *board.BoardService
// satisfies this port in production.
type BoardController interface {
	TimelineSettings(ctx context.Context) board.BoardTimelineSettings
	ListPresets(ctx context.Context) []board.BoardPreset
	GetPreset(ctx context.Context, name string) (board.BoardPreset, error)
	CreatePreset(ctx context.Context, name string, order []string) error
	UpdatePreset(ctx context.Context, name string, order []string) error
	DeletePreset(ctx context.Context, name string) error
	UpdateViewSettings(name string, durationSeconds, refreshSeconds *int64) error
	SetTimelineOrder(expr string) error
	SetTimelineOrderViews(views []string) error
	SetTimelineIntro(views []string) error
	StartPreviewVideoRender(ctx context.Context, calendarID calendar.CalendarID, panel display.Panel, at time.Time) (board.VideoClipStatus, error)
	VideoPreviewStatus(calendarID calendar.CalendarID, panel display.Panel, at time.Time) (board.VideoClipStatus, error)
}

// Services is the dependency container for the API handlers. The
// composition root (cmd/api) constructs and wires all services, then
// hands this struct to NewRouter.
type Services struct {
	Sonos        SonosController
	Hue          HueController
	Kasa         KasaController
	Chromecast   ChromecastController
	Board        BoardController
	Calendar     CalendarService
	MediaService MediaLibrary
	Audio        AudioURLResolver
	Alarm        AlarmService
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
