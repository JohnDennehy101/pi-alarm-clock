package chromecastapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecast"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/fsutil"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hueapp"
)

const (
	chromecastDefaultDisplayDurationMinutes = 60
	loadRetries                             = 2
	loadRetryDelay                          = 5 * time.Second
)

type ChromecastStatus struct {
	Available        bool   `json:"available"`
	Connected        bool   `json:"connected"`
	SelectedDeviceID string `json:"selectedDeviceId,omitempty"`
	Error            string `json:"error,omitempty"`
}

type ChromecastService struct {
	mu sync.Mutex

	devices          []chromecast.Device
	selectedDeviceID string
	connected        bool
	available        bool
	lastError        string
	persistPath      string

	// dialer abstracts the chromecast adapter's discovery, lookup, and
	// dial functions so tests inject a fake without hardware.
	dialer deviceDialer

	boardProvider board.BoardProvider
	busStopNumber string

	hue           *hueapp.HueService
	festiveLights func(time.Time) ([]string, int, bool)

	// resumeBoardSession reconnects and reloads a frame after a load
	// failure, relaunching the receiver app on the fresh connection.
	// Defaults to connectBoardRetry (bounded retries); tests replace it.
	resumeBoardSession func(ctx context.Context, deviceID, imageURL string) (boardSessionClient, error)

	clipCast clipCast
}

type persistedCastSelection struct {
	DeviceID string `json:"deviceId"`
	Name     string `json:"name,omitempty"`
	IP       string `json:"ip"`
	Port     int    `json:"port"`
}

func NewChromecastService(persistPath string) *ChromecastService {
	s := &ChromecastService{
		persistPath: persistPath,
		dialer:      adapterDialer{},
	}

	// The production backend casts through this same service.
	s.clipCast = serviceClipCast{service: s}
	s.resumeBoardSession = func(
		ctx context.Context,
		deviceID, imageURL string,
	) (boardSessionClient, error) {
		return s.connectBoardRetry(ctx, deviceID, imageURL)
	}

	return s
}

// NewChromecastServiceWithDialer wires a device dialer into the service
// so tests drive discovery, lookup, and connect through a fake without
// hardware. The interface is unexported; Go's structural interfaces let
// a fake defined outside the package satisfy it.
func NewChromecastServiceWithDialer(
	persistPath string,
	dialer deviceDialer,
) *ChromecastService {
	s := NewChromecastService(persistPath)
	s.dialer = dialer

	return s
}

// NewChromecastServiceWithClipCast wires a clip-cast backend into the
// service so tests record the cast target without hardware. The
// interface is unexported; Go's structural interfaces let a fake defined
// outside the package satisfy it, mirroring NewKasaService's injection.
func NewChromecastServiceWithClipCast(
	persistPath string,
	cast clipCast,
) *ChromecastService {
	s := NewChromecastService(persistPath)
	s.clipCast = cast

	return s
}

// clipCast is the cast-side behaviour behind the calendar clip cast: it
// resolves the paired device and plays the finished clip on it. The
// service depends on this interface instead of the concrete adapter so
// API tests run without hardware; the production backend dials the
// device and loads the clip through the chromecast adapter — the
// connect-and-load pattern the board cast uses.
type clipCast interface {
	// CastClip plays videoURL on the paired device and returns the
	// targeted device's ID for the caller's answer.
	CastClip(ctx context.Context, videoURL string) (string, error)
}

// CastVideo plays a finished clip on the paired Chromecast device and
// returns the targeted device's ID. The cast goes through the injected
// clip-cast backend; the production backend connects to the device and
// loads the clip, so a clip cast never double-encodes or stalls a
// session.
func (s *ChromecastService) CastVideo(
	ctx context.Context,
	videoURL string,
) (string, error) {
	s.mu.Lock()
	cast := s.clipCast
	s.mu.Unlock()

	return cast.CastClip(ctx, videoURL)
}

// serviceClipCast casts clips through the chromecast adapter: it dials
// the paired device and loads the clip, mirroring the board cast's
// connect-and-load pattern.
type serviceClipCast struct {
	service *ChromecastService
}

var _ clipCast = serviceClipCast{}

func (c serviceClipCast) CastClip(
	ctx context.Context,
	videoURL string,
) (string, error) {
	s := c.service

	deviceID := s.pairedClipDevice()
	if deviceID == "" {
		return "", fmt.Errorf("no Chromecast device is paired")
	}

	client, err := s.connectBoard(ctx, deviceID)
	if err != nil {
		return "", err
	}

	// Client.Close maps to go-chromecast's Close(false): it disconnects
	// without stopping the receiver, so the clip keeps playing after
	// the session ends.
	defer client.Close()

	if err := client.LoadVideo(ctx, castURL(videoURL)); err != nil {
		return "", err
	}

	return deviceID, nil
}

// pairedClipDevice resolves the device a clip cast targets: the
// selected device, then the first discovered one — the app only holds a
// server-side selection after a Connect, so a cast before any Connect
// still reaches a discovered device instead of failing.
func (s *ChromecastService) pairedClipDevice() string {
	if deviceID := s.SelectedDevice(); deviceID != "" {
		return deviceID
	}

	if devices := s.Devices(); len(devices) > 0 {
		return devices[0].ID
	}

	return ""
}

// SetFestiveLighting wires the optional Hue ceremony lighting: when a board
// session starts whose intro includes calendar steps, the active theme's
// configured lights glow for the intro duration.
func (s *ChromecastService) SetFestiveLighting(
	hue *hueapp.HueService,
	resolver func(time.Time) ([]string, int, bool),
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.hue = hue
	s.festiveLights = resolver
}

func (s *ChromecastService) SetBoardProvider(provider board.BoardProvider) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.boardProvider = provider
}

func (s *ChromecastService) SetBusStopNumber(stopNumber string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.busStopNumber = stopNumber
}

func (s *ChromecastService) Discover(
	ctx context.Context,
) ([]chromecast.Device, error) {
	devices, err := s.dialer.DiscoverDevices(ctx)
	if err != nil {
		s.mu.Lock()
		s.lastError = err.Error()
		s.mu.Unlock()

		return nil, fmt.Errorf("discovering Chromecast devices: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.devices = devices
	s.available = true
	s.lastError = ""

	return append([]chromecast.Device(nil), devices...), nil
}

func (s *ChromecastService) Devices() []chromecast.Device {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]chromecast.Device(nil), s.devices...)
}

func (s *ChromecastService) Connect(
	ctx context.Context,
	deviceID string,
) error {
	device, err := s.device(ctx, deviceID)
	if err != nil {
		return err
	}

	if err := s.verifyConnection(ctx, device); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.selectedDeviceID = device.ID
	s.connected = true
	s.lastError = ""

	s.persistSelection(device)

	return nil
}

func (s *ChromecastService) verifyConnection(
	ctx context.Context,
	device chromecast.Device,
) error {
	client, err := s.dialer.Connect(ctx, device)
	if err != nil {
		s.mu.Lock()
		s.lastError = err.Error()
		s.mu.Unlock()

		return err
	}

	defer client.Close()

	return nil
}

func (s *ChromecastService) SelectedDevice() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.selectedDeviceID
}

func (s *ChromecastService) Status() ChromecastStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	return ChromecastStatus{
		Available:        s.available,
		Connected:        s.connected,
		SelectedDeviceID: s.selectedDeviceID,
		Error:            s.lastError,
	}
}

func recoverCastPanic(scope string) {
	if r := recover(); r != nil {
		// The stack is the only way to localise a cast panic: the cast
		// client and the forked go-chromecast library both hide
		// failures behind a bare recovered error otherwise.
		log.Printf("Chromecast: recovered from panic in %s: %v\n%s", scope, r, debug.Stack())
	}
}

// boardSessionStart resolves when a board session starts: the current
// minute by default, or an explicitly provided moment. An explicit start
// recasts a session at its original time - the prewarmer keys board videos
// by the truncated session start, so a recast that reuses it hits the warm
// cache instead of encoding fresh clips.
func boardSessionStart(sessionStart time.Time) time.Time {
	if sessionStart.IsZero() {
		return time.Now().Truncate(time.Minute)
	}

	return sessionStart.Truncate(time.Minute)
}

// CastBoardParams carries everything a manual board cast needs, so the
// cast takes one value instead of a long argument list. A manual cast
// has no alarm context: it addresses no calendar and resolves its
// timeline from the order and intro expressions alone.
type CastBoardParams struct {
	DeviceID      string
	WindowMinutes int
	StopNumber    string
	Order         string
	Intro         string
	SessionStart  time.Time
}

func (s *ChromecastService) CastBoard(
	ctx context.Context,
	params CastBoardParams,
) error {
	timeline, err := s.timelineFor("", params.Order, params.Intro, nil)
	if err != nil {
		return err
	}

	windowMinutes := params.WindowMinutes
	if windowMinutes <= 0 {
		windowMinutes = 1
	}

	start := boardSessionStart(params.SessionStart)

	session := boardCastSession{
		deviceID:      params.DeviceID,
		start:         start,
		windowMinutes: windowMinutes,
		stopNumber:    params.StopNumber,
		timeline:      timeline,
	}

	// A manual cast has no alarm context, so it addresses no calendar
	// and the calendar panels render their no-content state.
	firstURL, err := s.boardURL(ctx, session, start)
	if err != nil {
		return err
	}

	client, err := s.connectBoardRetry(ctx, params.DeviceID, firstURL)
	if err != nil {
		return err
	}

	s.playInitialBoardVideo(ctx, client, session)

	if windowMinutes == 1 {
		return client.Close()
	}

	go func() {
		// A panic inside the cast client must never take down the API
		// server; log and let the display end instead.
		defer recoverCastPanic("board cast")

		defer client.Close()

		s.refreshBoardCast(context.Background(), client, session)
	}()

	return nil
}

// RunBoardCast casts an alarm's board session. The board selection is
// the alarm's stored preset reference (resolved through the preset
// store) or, when no reference is set, its custom-order expression;
// exactly one is set. params.IntroDuration, when set, rescales the
// resolved intro steps so the intro totals it. params.CalendarID is the
// alarm's stored calendar reference; the cast renders that calendar, and
// an empty reference renders no calendar content.
func (s *ChromecastService) RunBoardCast(
	ctx context.Context,
	params alarmapp.BoardCastParams,
) error {
	windowMinutes := params.WindowMinutes
	if windowMinutes <= 0 {
		windowMinutes = chromecastDefaultDisplayDurationMinutes
	}

	timeline, err := s.timelineFor(params.Preset, params.Order, params.Intro, params.IntroDuration)
	if err != nil {
		log.Printf(
			"Chromecast: board preset %q, timeline %q or intro %q invalid, adapting: %v",
			params.Preset,
			params.Order,
			params.Intro,
			err,
		)

		if timeline, err = s.timelineFor(params.Preset, params.Order, "", nil); err != nil {
			log.Printf(
				"Chromecast: board preset %q or timeline %q invalid, using default: %v",
				params.Preset,
				params.Order,
				err,
			)

			if timeline, err = s.timelineFor("", "", "", nil); err != nil {
				return err
			}
		}
	}

	start := boardSessionStart(params.SessionStart)

	session := boardCastSession{
		deviceID:      params.DeviceID,
		start:         start,
		windowMinutes: windowMinutes,
		stopNumber:    params.StopNumber,
		timeline:      timeline,
		calendarID:    params.CalendarID,
	}

	firstURL, err := s.boardURL(ctx, session, start)
	if err != nil {
		return err
	}

	client, err := s.connectBoardRetry(ctx, params.DeviceID, firstURL)
	if err != nil {
		return err
	}

	defer client.Close()

	s.playInitialBoardVideo(ctx, client, session)

	return s.refreshBoardCast(ctx, client, session)
}

// timelineFor resolves an alarm's board selection for casting: a
// preset reference resolves through the preset store directly; without
// one, the order expression resolves as before.
func (s *ChromecastService) timelineFor(
	preset, order, intro string,
	introDuration *time.Duration,
) (*board.Timeline, error) {
	s.mu.Lock()
	provider := s.boardProvider
	s.mu.Unlock()

	if provider == nil {
		return nil, fmt.Errorf("board provider is not configured")
	}

	if strings.TrimSpace(preset) != "" {
		return provider.ResolvePresetTimelineForCast(preset, intro, introDuration)
	}

	return provider.ResolveTimelineForCast(order, intro, introDuration)
}

// boardSessionClient is the cast-client behaviour the board session loop
// drives. *chromecast.Client satisfies it in production; tests inject a
// fake to cover the resume path without a device, mirroring the clipCast
// injection.
type boardSessionClient interface {
	LoadImage(ctx context.Context, uri string) error
	LoadVideo(ctx context.Context, uri string) error
	Stop() error
	Close() error
}

// deviceDialer abstracts the chromecast adapter's discovery, lookup, and
// dial functions so tests inject a fake without hardware. The production
// implementation (adapterDialer) delegates to the chromecast package.
type deviceDialer interface {
	DiscoverDevices(ctx context.Context) ([]chromecast.Device, error)
	FindDevice(devices []chromecast.Device, deviceID string) (chromecast.Device, error)
	Connect(ctx context.Context, device chromecast.Device) (boardSessionClient, error)
}

// adapterDialer is the production deviceDialer: it delegates to the
// chromecast adapter package.
type adapterDialer struct{}

func (adapterDialer) DiscoverDevices(ctx context.Context) ([]chromecast.Device, error) {
	return chromecast.DiscoverDevices(ctx)
}

func (adapterDialer) FindDevice(devices []chromecast.Device, deviceID string) (chromecast.Device, error) {
	return chromecast.FindDevice(devices, deviceID)
}

func (adapterDialer) Connect(ctx context.Context, device chromecast.Device) (boardSessionClient, error) {
	return chromecast.Connect(ctx, device)
}

// boardCastSession carries everything one board cast session needs
// beyond the connection itself: the device it casts to, the session
// clock and display window, the bus stop, the timeline, and the
// calendar the cast renders.
type boardCastSession struct {
	deviceID      string
	start         time.Time
	windowMinutes int
	stopNumber    string
	timeline      *board.Timeline
	calendarID    string
}

func (s *ChromecastService) refreshBoardCast(
	ctx context.Context,
	client boardSessionClient,
	session boardCastSession,
) error {
	if session.timeline == nil {
		return fmt.Errorf("board timeline is not configured")
	}

	deadline := session.start.Add(time.Duration(session.windowMinutes) * time.Minute)

	log.Printf(
		"Chromecast: board session %s: intro %s + loop %s, window %dm (until %s)",
		session.start.Format("2006-01-02T15:04"),
		session.timeline.IntroTotal(),
		session.timeline.Total(),
		session.windowMinutes,
		deadline.Format("15:04:05"),
	)

	now := time.Now()

	s.prewarmBoardVideos(ctx, session.start, session.timeline, session.calendarID)
	s.startFestiveLighting(ctx, session.start, session.timeline)

	for now.Before(deadline) {
		boundary := session.timeline.NextBoundary(session.start, now)
		if !boundary.Before(deadline) {
			break
		}

		timer := time.NewTimer(time.Until(boundary))

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()

		case <-timer.C:
		}

		now = time.Now()
		if !now.Before(deadline) {
			break
		}

		client = s.refreshBoundary(ctx, client, session, now)
	}

	log.Printf(
		"Chromecast: board session %s: display window reached (deadline %s); stopping",
		session.start.Format("15:04"),
		deadline.Format("15:04:05"),
	)

	if err := client.Stop(); err != nil {
		log.Printf("Chromecast: stopping board after display window failed: %v", err)
	}

	return nil
}

// refreshBoundary renders and loads one board frame at the boundary.
// It returns the client to keep using: a resumed connection when the
// load failed and the session was re-established, otherwise the same
// client.
func (s *ChromecastService) refreshBoundary(
	ctx context.Context,
	client boardSessionClient,
	session boardCastSession,
	now time.Time,
) boardSessionClient {
	slot := session.timeline.At(session.start, now)

	// Video slots cast one clip and play it until the step boundary.
	// Frame loads go out as repeating queue items (Client.LoadImage),
	// so the media session reports PLAYING between refreshes and the
	// receiver holds the board without periodic app restarts.
	if slot.Kind == board.StepKindVideo &&
		s.loadBoardVideo(ctx, client, session, now) {
		return client
	}

	imageURL, err := s.boardURL(ctx, session, now)
	if err != nil {
		log.Printf("Chromecast: rendering board failed: %v", err)
		return client
	}

	if err := client.LoadImage(ctx, castURL(imageURL)); err != nil {
		return s.resumeFailedLoad(ctx, client, session, failedLoad{url: imageURL, err: err})
	}

	return client
}

// failedLoad is one frame load that failed: the URL being loaded and
// the error it failed with.
type failedLoad struct {
	url string
	err error
}

// resumeFailedLoad handles a failed frame load: close the broken
// connection and re-establish the session, logging either outcome. It
// returns the client to keep using — the reconnected one on success,
// the original (closed) one on failure, so the next boundary retries.
func (s *ChromecastService) resumeFailedLoad(
	ctx context.Context,
	client boardSessionClient,
	session boardCastSession,
	failure failedLoad,
) boardSessionClient {
	// The receiver app exited or the load otherwise failed.
	// Resume within a bounded time: reconnecting with retries
	// relaunches the app on the fresh connection and reloads
	// the frame; if that is exhausted the next boundary tries
	// again.
	log.Printf("Chromecast: refreshing board failed: %v; resuming session", failure.err)

	client.Close()

	reconnected, resumeErr := s.resumeBoardSession(ctx, session.deviceID, failure.url)
	if resumeErr != nil {
		log.Printf("Chromecast: resuming board session failed: %v", resumeErr)
		return client
	}

	return reconnected
}

// playInitialBoardVideo replaces the opening frames keyframe with the video
// clip when the cast lands on a video slot. The slot is resolved at cast
// time rather than session start so a recast of an ongoing session resumes
// its current step instead of replaying the opening clip.
func (s *ChromecastService) playInitialBoardVideo(
	ctx context.Context,
	client boardSessionClient,
	session boardCastSession,
) {
	s.mu.Lock()
	provider := s.boardProvider
	s.mu.Unlock()

	if provider == nil {
		return
	}

	now := time.Now()

	slot := session.timeline.At(session.start, now)
	if slot.Kind != board.StepKindVideo {
		return
	}

	videoURL, err := provider.BoardVideoURLForTimeline(ctx, board.BoardRenderRequest{
		SessionStart: session.start,
		RenderTime:   now,
		Timeline:     session.timeline,
		CalendarID:   calendar.CalendarID(session.calendarID),
	})
	if err != nil {
		// Sentinels (encoder unavailable, encode in flight) are logged
		// too: they are why a session opens on the frames keyframe, and
		// silencing them turns a diagnosable fallback invisible.
		log.Printf("Chromecast: opening board video unavailable: %v", err)

		return
	}

	if err := client.LoadVideo(ctx, castURL(videoURL)); err != nil {
		log.Printf("Chromecast: loading opening board video failed: %v", err)
	}
}

// loadBoardVideo casts the video clip for the current slot, returning true
// when the clip was loaded. On any failure the caller falls back to the
// frames pipeline, so the board never goes blank mid-sequence.
func (s *ChromecastService) loadBoardVideo(
	ctx context.Context,
	client boardSessionClient,
	session boardCastSession,
	now time.Time,
) bool {
	s.mu.Lock()
	provider := s.boardProvider
	s.mu.Unlock()

	if provider == nil {
		return false
	}

	videoURL, err := provider.BoardVideoURLForTimeline(ctx, board.BoardRenderRequest{
		SessionStart: session.start,
		RenderTime:   now,
		Timeline:     session.timeline,
		CalendarID:   calendar.CalendarID(session.calendarID),
	})
	if err != nil {
		// Sentinels are logged too (see playInitialBoardVideo): a
		// silent fallback here is indistinguishable from success.
		log.Printf("Chromecast: board video unavailable, casting frames: %v", err)

		return false
	}

	if err := client.LoadVideo(ctx, castURL(videoURL)); err != nil {
		log.Printf("Chromecast: loading board video failed: %v", err)

		return false
	}

	log.Printf("Chromecast: board video slot casting %s", videoURL)

	return true
}

// prewarmBoardVideos walks one full timeline cycle and starts background
// encodes for every video slot so the alarm hot path hits a warm cache.
func (s *ChromecastService) prewarmBoardVideos(ctx context.Context,
	start time.Time,
	timeline *board.Timeline,
	calendarID string,
) {
	s.mu.Lock()
	provider := s.boardProvider
	s.mu.Unlock()

	if provider == nil {
		return
	}

	board.PrewarmVideoSlots(ctx, provider, board.VideoCycle{
		SessionStart: start,
		Timeline:     timeline,
		CalendarID:   calendar.CalendarID(calendarID),
	}, func(panel display.Panel, err error) {
		log.Printf("Chromecast: prewarming board video failed: %v", err)
	})
}

// startFestiveLighting glows the theme's Hue lights while the calendar
// ceremony (the board intro) plays, in the colour picked for that day. The
// board session context ends when the session does, so an early end still
// restores the lights. The ceremony takes ownership of the lights through
// the Hue service's arbiter, so a wake-up ramp writing the same lights
// pauses until the ceremony ends and then resumes.
func (s *ChromecastService) startFestiveLighting(
	ctx context.Context,
	start time.Time,
	timeline *board.Timeline,
) {
	s.mu.Lock()
	hue := s.hue
	resolver := s.festiveLights
	s.mu.Unlock()

	if !festiveLightingArmed(hue, resolver, timeline) {
		return
	}

	lights, brightness, ok := resolver(start)
	if !ok {
		return
	}

	go func() {
		defer recoverCastPanic("festive lighting")

		if err := hue.RunFestiveLighting(
			ctx,
			lights,
			brightness,
			timeline.IntroTotal(),
			start,
		); err != nil {
			log.Printf("Chromecast: festive lighting during board intro: %v", err)
		}
	}()
}

// festiveLightingArmed reports whether the ceremony can start: the Hue
// service and the light resolver are both configured, and the timeline
// carries a calendar intro to light.
func festiveLightingArmed(
	hue *hueapp.HueService,
	resolver func(time.Time) ([]string, int, bool),
	timeline *board.Timeline,
) bool {
	return hue != nil && resolver != nil && TimelineHasCalendarIntro(timeline)
}

func TimelineHasCalendarIntro(timeline *board.Timeline) bool {
	if timeline == nil {
		return false
	}

	for _, step := range timeline.Intro {
		if isCalendarPanel(step.Panel) {
			return true
		}
	}

	return false
}

// isCalendarPanel reports whether a panel renders from a calendar
// payload. It lives in the chromecastapp package so the application
// layer owns this classification rather than depending on the display
// infrastructure package's behavioral helper.
func isCalendarPanel(panel display.Panel) bool {
	switch panel {
	case display.PanelCalendarCountdown,
		display.PanelCalendarGrid,
		display.PanelCalendarReveal,
		display.PanelCalendarContent:
		return true
	default:
		return false
	}
}

func (s *ChromecastService) boardURL(
	ctx context.Context,
	session boardCastSession,
	renderTime time.Time,
) (string, error) {
	if session.timeline == nil {
		return "", fmt.Errorf("board timeline is not configured")
	}

	stopNumber := session.stopNumber

	s.mu.Lock()
	provider := s.boardProvider
	if stopNumber == "" {
		stopNumber = s.busStopNumber
	}
	s.mu.Unlock()

	if provider == nil {
		return "", fmt.Errorf("board provider is not configured")
	}

	return provider.BoardURLForTimeline(ctx, board.BoardRenderRequest{
		SessionStart: session.start,
		RenderTime:   renderTime,
		Timeline:     session.timeline,
		CalendarID:   calendar.CalendarID(session.calendarID),
	}, stopNumber)
}

func (s *ChromecastService) connectBoardRetry(
	ctx context.Context,
	deviceID string,
	imageURL string,
) (boardSessionClient, error) {
	for attempt := 1; ; attempt++ {
		client, attemptErr := s.connectBoardLoad(ctx, deviceID, imageURL)
		if attemptErr == nil {
			return client, nil
		}

		if err := handleFailedAttempt(ctx, attempt, client, attemptErr); err != nil {
			return nil, err
		}
	}
}

// connectBoardLoad makes one connect-and-load attempt: dial the device,
// then load the opening frame. A nil client with an error means the dial
// failed; a non-nil client with an error means the dial succeeded but the
// load failed, and the caller must close the client.
func (s *ChromecastService) connectBoardLoad(
	ctx context.Context,
	deviceID string,
	imageURL string,
) (boardSessionClient, error) {
	client, err := s.connectBoard(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	if err := client.LoadImage(ctx, castURL(imageURL)); err != nil {
		return client, err
	}

	return client, nil
}

// handleFailedAttempt tidies up one failed attempt — closing a half-open
// client, logging the failure, and waiting out the retry backoff. It
// returns nil to retry, the attempt's error once the retries are
// exhausted, or the context's error when cancellation cuts the backoff
// short.
func handleFailedAttempt(
	ctx context.Context,
	attempt int,
	client boardSessionClient,
	attemptErr error,
) error {
	if client != nil {
		client.Close()
	}

	if attempt >= loadRetries {
		return attemptErr
	}

	if client != nil {
		log.Printf(
			"Chromecast: board load failed (attempt %d/%d): %v",
			attempt,
			loadRetries,
			attemptErr,
		)
	} else {
		// A device slow to wake from standby can fail the first
		// dial and be up seconds later; retry rather than losing
		// the board session to a transient connect failure.
		log.Printf(
			"Chromecast: board connect failed (attempt %d/%d): %v",
			attempt,
			loadRetries,
			attemptErr,
		)
	}

	select {
	case <-ctx.Done():
		return ctx.Err()

	case <-time.After(loadRetryDelay):
		return nil
	}
}

func (s *ChromecastService) StopBoard(
	ctx context.Context,
	deviceID string,
) error {
	device, err := s.device(ctx, deviceID)
	if err != nil {
		return err
	}

	client, err := s.dialer.Connect(ctx, device)
	if err != nil {
		return err
	}

	defer client.Close()

	return client.Stop()
}

func (s *ChromecastService) connectBoard(
	ctx context.Context,
	deviceID string,
) (boardSessionClient, error) {
	device, err := s.device(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	return s.dialer.Connect(ctx, device)
}

func castURL(imageURL string) string {
	separator := "?"
	if strings.Contains(imageURL, "?") {
		separator = "&"
	}

	return imageURL + separator + "t=" +
		strconv.FormatInt(time.Now().UnixNano(), 10)
}

func (s *ChromecastService) device(
	ctx context.Context,
	deviceID string,
) (chromecast.Device, error) {
	s.mu.Lock()
	devices := append([]chromecast.Device(nil), s.devices...)
	s.mu.Unlock()

	device, err := s.dialer.FindDevice(devices, deviceID)
	if err == nil {
		return device, nil
	}

	devices, err = s.Discover(ctx)
	if err != nil {
		return chromecast.Device{}, fmt.Errorf(
			"Chromecast device %q not found: %w",
			deviceID,
			err,
		)
	}

	return s.dialer.FindDevice(devices, deviceID)
}

func (s *ChromecastService) Restore(ctx context.Context) error {
	persisted := s.readPersistedSelection()
	if persisted == nil {
		_, err := s.Discover(ctx)
		return err
	}

	device := s.seedRestoredDevice(persisted)

	if err := s.verifyConnection(ctx, device); err == nil {
		return s.markRestoredConnected(ctx, device)
	}

	return s.restoreUnverified(ctx, device)
}

// seedRestoredDevice rebuilds the persisted selection as a Device and
// seeds it as the only known device, so verification and connection
// can address it before rediscovery.
func (s *ChromecastService) seedRestoredDevice(persisted *persistedCastSelection) chromecast.Device {
	device := chromecast.Device{
		ID:   persisted.DeviceID,
		Name: persisted.Name,
		IP:   persisted.IP,
		Port: persisted.Port,
	}

	s.mu.Lock()
	s.devices = []chromecast.Device{device}
	s.mu.Unlock()

	return device
}

// markRestoredConnected records the verified device as the connected
// selection and refreshes the device list, logging a refresh failure
// without failing the restore.
func (s *ChromecastService) markRestoredConnected(ctx context.Context, device chromecast.Device) error {
	s.mu.Lock()
	s.selectedDeviceID = device.ID
	s.connected = true
	s.available = true
	s.lastError = ""
	s.mu.Unlock()

	if _, listErr := s.Discover(ctx); listErr != nil {
		log.Printf("Chromecast: refreshing device list failed: %v", listErr)
	}

	return nil
}

// restoreUnverified refreshes the device list after a failed
// verification, then connects to the persisted device by ID so the
// dial resolves through the freshly discovered address.
func (s *ChromecastService) restoreUnverified(ctx context.Context, device chromecast.Device) error {
	if _, err := s.Discover(ctx); err != nil {
		return err
	}

	return s.Connect(ctx, device.ID)
}

func (s *ChromecastService) readPersistedSelection() *persistedCastSelection {
	if s.persistPath == "" {
		return nil
	}

	data, err := os.ReadFile(s.persistPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("Chromecast: reading persisted selection: %v", err)
		}

		return nil
	}

	var persisted persistedCastSelection

	if err := json.Unmarshal(data, &persisted); err != nil {
		log.Printf("Chromecast: parsing persisted selection: %v", err)
		return nil
	}

	if !persisted.usable() {
		return nil
	}

	return &persisted
}

// usable reports whether a persisted selection carries everything a
// restore needs: a device ID, an address, and a port.
func (p persistedCastSelection) usable() bool {
	return p.DeviceID != "" && p.IP != "" && p.Port != 0
}

func (s *ChromecastService) persistSelection(device chromecast.Device) {
	if s.persistPath == "" {
		return
	}

	data, err := json.Marshal(persistedCastSelection{
		DeviceID: device.ID,
		Name:     device.Name,
		IP:       device.IP,
		Port:     device.Port,
	})
	if err != nil {
		log.Printf("Chromecast: encoding persisted selection: %v", err)
		return
	}

	if err := fsutil.WriteFileAtomic(s.persistPath, data, 0o600); err != nil {
		log.Printf("Chromecast: saving persisted selection: %v", err)
	}
}
