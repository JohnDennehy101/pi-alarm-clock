package chromecastapp

import (
	"context"
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

const (
	chromecastDefaultDisplayDurationMinutes = 60
	loadRetries                             = 2
	loadRetryDelay                          = 5 * time.Second
)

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
	timeline, err := s.timelineFor(ctx, "", params.Order, params.Intro, nil)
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

	// #nosec G118 -- the board cast deliberately detaches from the
	// request context's cancellation so the display window survives
	// the API call returning.
	go func() {
		// A panic inside the cast client must never take down the API
		// server; log and let the display end instead.
		defer recoverCastPanic("board cast")

		defer func() { _ = client.Close() }()

		if err := s.refreshBoardCast(context.WithoutCancel(ctx), client, session); err != nil {
			log.Printf("Chromecast: board cast refresh failed: %v", err)
		}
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

	timeline, err := s.timelineFor(ctx, params.Preset, params.Order, params.Intro, params.IntroDuration)
	if err != nil {
		log.Printf(
			"Chromecast: board preset %q, timeline %q or intro %q invalid, adapting: %v",
			params.Preset,
			params.Order,
			params.Intro,
			err,
		)

		if timeline, err = s.timelineFor(ctx, params.Preset, params.Order, "", nil); err != nil {
			log.Printf(
				"Chromecast: board preset %q or timeline %q invalid, using default: %v",
				params.Preset,
				params.Order,
				err,
			)

			if timeline, err = s.timelineFor(ctx, "", "", "", nil); err != nil {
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

	defer func() { _ = client.Close() }()

	s.playInitialBoardVideo(ctx, client, session)

	return s.refreshBoardCast(ctx, client, session)
}

// timelineFor resolves an alarm's board selection for casting: a
// preset reference resolves through the preset store directly; without
// one, the order expression resolves as before.
func (s *ChromecastService) timelineFor(
	ctx context.Context,
	preset, order, intro string,
	introDuration *time.Duration,
) (*board.Timeline, error) {
	s.mu.Lock()
	provider := s.boardProvider
	s.mu.Unlock()

	if provider == nil {
		return nil, errors.New("board provider is not configured")
	}

	if strings.TrimSpace(preset) != "" {
		return provider.ResolvePresetTimelineForCast(ctx, preset, intro, introDuration)
	}

	return provider.ResolveTimelineForCast(order, intro, introDuration)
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

func (s *ChromecastService) refreshBoardCast(
	ctx context.Context,
	client boardSessionClient,
	session boardCastSession,
) error {
	if session.timeline == nil {
		return errors.New("board timeline is not configured")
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

	_ = client.Close()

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

func (s *ChromecastService) boardURL(
	ctx context.Context,
	session boardCastSession,
	renderTime time.Time,
) (string, error) {
	if session.timeline == nil {
		return "", errors.New("board timeline is not configured")
	}

	stopNumber := session.stopNumber

	s.mu.Lock()
	provider := s.boardProvider
	if stopNumber == "" {
		stopNumber = s.busStopNumber
	}
	s.mu.Unlock()

	if provider == nil {
		return "", errors.New("board provider is not configured")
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
		_ = client.Close()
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

	defer func() { _ = client.Close() }()

	return client.Stop()
}

func castURL(imageURL string) string {
	separator := "?"
	if strings.Contains(imageURL, "?") {
		separator = "&"
	}

	return imageURL + separator + "t=" +
		strconv.FormatInt(time.Now().UnixNano(), 10)
}
