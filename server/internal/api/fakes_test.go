package api

import (
	"context"
	"fmt"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecast"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasa"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasaapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonos"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonosapp"
)

// --- AlarmService fake ---

type fakeAlarmService struct {
	alarms    map[string]*alarm.Alarm
	nextID    int
	listErr   error
	getErr    error
	createErr error
	updateErr error
	deleteErr error
}

func newFakeAlarmService() *fakeAlarmService {
	return &fakeAlarmService{alarms: make(map[string]*alarm.Alarm)}
}

func (f *fakeAlarmService) List(ctx context.Context) ([]alarm.Alarm, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}

	result := make([]alarm.Alarm, 0, len(f.alarms))
	for _, a := range f.alarms {
		result = append(result, *a)
	}
	return result, nil
}

func (f *fakeAlarmService) Get(ctx context.Context, id string) (*alarm.Alarm, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}

	a, ok := f.alarms[id]
	if !ok {
		return nil, alarm.ErrNotFound
	}

	copy := *a
	return &copy, nil
}

func (f *fakeAlarmService) Create(ctx context.Context, a *alarm.Alarm) error {
	if f.createErr != nil {
		return f.createErr
	}

	f.nextID++
	stored := *a
	stored.ID = fmt.Sprintf("alarm-%d", f.nextID)
	f.alarms[stored.ID] = &stored
	a.ID = stored.ID
	return nil
}

func (f *fakeAlarmService) Update(ctx context.Context, a *alarm.Alarm) error {
	if f.updateErr != nil {
		return f.updateErr
	}

	if _, ok := f.alarms[a.ID]; !ok {
		return alarm.ErrNotFound
	}

	stored := *a
	f.alarms[a.ID] = &stored
	return nil
}

func (f *fakeAlarmService) Delete(ctx context.Context, id string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}

	if _, ok := f.alarms[id]; !ok {
		return alarm.ErrNotFound
	}

	delete(f.alarms, id)
	return nil
}

// --- CalendarService fake ---

type fakeCalendarService struct {
	listResult       []calendar.Calendar
	listErr          error
	getResult        calendar.Calendar
	getErr           error
	createResult     calendar.Calendar
	createErr        error
	updateResult     calendar.Calendar
	updateErr        error
	deleteErr        error
	poolResult       []calendar.MediaID
	poolErr          error
	setEntryErr      error
	deleteEntryErr   error
	listAssignResult []calendar.Assignment
	listAssignErr    error
	replaceAssignErr error
	randomResult     map[calendar.CalendarDate]calendar.MediaID
	randomErr        error
	dayViewResult    *calendar.DayResult
	dayViewErr       error
}

func (f *fakeCalendarService) List(ctx context.Context) ([]calendar.Calendar, error) {
	return f.listResult, f.listErr
}

func (f *fakeCalendarService) Get(ctx context.Context, id calendar.CalendarID) (calendar.Calendar, error) {
	return f.getResult, f.getErr
}

func (f *fakeCalendarService) Create(ctx context.Context, draft calendar.CalendarDraft) (calendar.Calendar, error) {
	return f.createResult, f.createErr
}

func (f *fakeCalendarService) Update(ctx context.Context, id calendar.CalendarID, draft calendar.CalendarDraft) (calendar.Calendar, error) {
	return f.updateResult, f.updateErr
}

func (f *fakeCalendarService) Delete(ctx context.Context, id calendar.CalendarID) error {
	return f.deleteErr
}

func (f *fakeCalendarService) Pool(ctx context.Context, calendarID calendar.CalendarID) ([]calendar.MediaID, error) {
	return f.poolResult, f.poolErr
}

func (f *fakeCalendarService) SetEntry(ctx context.Context, calendarID calendar.CalendarID, date calendar.CalendarDate, mediaID calendar.MediaID, message string) error {
	return f.setEntryErr
}

func (f *fakeCalendarService) DeleteEntry(ctx context.Context, calendarID calendar.CalendarID, date calendar.CalendarDate) error {
	return f.deleteEntryErr
}

func (f *fakeCalendarService) ListAssignments(ctx context.Context, calendarID calendar.CalendarID) ([]calendar.Assignment, error) {
	return f.listAssignResult, f.listAssignErr
}

func (f *fakeCalendarService) ReplaceAssignments(ctx context.Context, calendarID calendar.CalendarID, assignments map[calendar.CalendarDate]calendar.MediaID) error {
	return f.replaceAssignErr
}

func (f *fakeCalendarService) RandomAssignments(ctx context.Context, calendarID calendar.CalendarID) (map[calendar.CalendarDate]calendar.MediaID, error) {
	return f.randomResult, f.randomErr
}

func (f *fakeCalendarService) DayView(ctx context.Context, calendarID calendar.CalendarID, date calendar.CalendarDate) (*calendar.DayResult, error) {
	return f.dayViewResult, f.dayViewErr
}

// --- KasaController fake ---

type fakeKasaController struct {
	status       kasaapp.KasaStatus
	plugs        []kasa.Plug
	discoverErr  error
	switchOnErr  error
	switchOffErr error

	switchedOn  []string
	switchedOff []string
}

func (f *fakeKasaController) Status() kasaapp.KasaStatus {
	return f.status
}

func (f *fakeKasaController) Plugs() []kasa.Plug {
	return f.plugs
}

func (f *fakeKasaController) Discover(ctx context.Context) error {
	return f.discoverErr
}

func (f *fakeKasaController) SwitchOn(ctx context.Context, plugID string) error {
	if f.switchOnErr != nil {
		return f.switchOnErr
	}

	found := false
	for _, p := range f.plugs {
		if p.ID == plugID {
			found = true
			break
		}
	}
	if !found {
		return kasaapp.ErrKasaPlugNotFound
	}

	f.switchedOn = append(f.switchedOn, plugID)
	return nil
}

func (f *fakeKasaController) SwitchOff(ctx context.Context, plugID string) error {
	if f.switchOffErr != nil {
		return f.switchOffErr
	}

	found := false
	for _, p := range f.plugs {
		if p.ID == plugID {
			found = true
			break
		}
	}
	if !found {
		return kasaapp.ErrKasaPlugNotFound
	}

	f.switchedOff = append(f.switchedOff, plugID)
	return nil
}

// --- SonosController fake ---

type fakeSonosController struct {
	status              sonosapp.SonosStatus
	speakers            []sonos.Speaker
	discoverResult      []sonos.Speaker
	discoverErr         error
	connectErr          error
	groupsResult        []sonos.Group
	groupsErr           error
	playURIErr          error
	playRadioErr        error
	radioStationsResult []sonos.RadioStation
	radioStationsErr    error
	stopErr             error
	volumeResult        int
	volumeErr           error
	setVolumeErr        error
	playGroupURIErr     error
	playGroupRadioErr   error
	groupStationsResult []sonos.RadioStation
	groupStationsErr    error
	stopGroupErr        error
	setGroupVolumeErr   error
}

func (f *fakeSonosController) Status() sonosapp.SonosStatus {
	return f.status
}

func (f *fakeSonosController) Speakers() []sonos.Speaker {
	return f.speakers
}

func (f *fakeSonosController) Discover(ctx context.Context) ([]sonos.Speaker, error) {
	return f.discoverResult, f.discoverErr
}

func (f *fakeSonosController) Connect(ctx context.Context, speakerID string) error {
	return f.connectErr
}

func (f *fakeSonosController) Groups(ctx context.Context) ([]sonos.Group, error) {
	return f.groupsResult, f.groupsErr
}

func (f *fakeSonosController) PlayURI(ctx context.Context, uri, metadata string) error {
	return f.playURIErr
}

func (f *fakeSonosController) PlayRadioStation(ctx context.Context, name string) error {
	return f.playRadioErr
}

func (f *fakeSonosController) GetRadioStations(ctx context.Context) ([]sonos.RadioStation, error) {
	return f.radioStationsResult, f.radioStationsErr
}

func (f *fakeSonosController) Stop(ctx context.Context) error {
	return f.stopErr
}

func (f *fakeSonosController) GetVolume(ctx context.Context) (int, error) {
	return f.volumeResult, f.volumeErr
}

func (f *fakeSonosController) SetVolume(ctx context.Context, volume int) error {
	return f.setVolumeErr
}

func (f *fakeSonosController) PlayGroupURI(ctx context.Context, groupID, uri, metadata string) error {
	return f.playGroupURIErr
}

func (f *fakeSonosController) PlayGroupRadioStation(ctx context.Context, groupID, name string) error {
	return f.playGroupRadioErr
}

func (f *fakeSonosController) GetGroupRadioStations(ctx context.Context, groupID string) ([]sonos.RadioStation, error) {
	return f.groupStationsResult, f.groupStationsErr
}

func (f *fakeSonosController) StopGroup(ctx context.Context, groupID string) error {
	return f.stopGroupErr
}

func (f *fakeSonosController) SetGroupVolume(ctx context.Context, groupID string, volume int) error {
	return f.setGroupVolumeErr
}

// --- ChromecastController fake ---

type fakeChromecastController struct {
	status          chromecastapp.ChromecastStatus
	devices         []chromecast.Device
	discoverResult  []chromecast.Device
	discoverErr     error
	connectErr      error
	selectedDevice  string
	castBoardErr    error
	stopBoardErr    error
	castVideoResult string
	castVideoErr    error
}

func (f *fakeChromecastController) Status() chromecastapp.ChromecastStatus {
	return f.status
}

func (f *fakeChromecastController) Devices() []chromecast.Device {
	return f.devices
}

func (f *fakeChromecastController) Discover(ctx context.Context) ([]chromecast.Device, error) {
	return f.discoverResult, f.discoverErr
}

func (f *fakeChromecastController) Connect(ctx context.Context, deviceID string) error {
	return f.connectErr
}

func (f *fakeChromecastController) SelectedDevice() string {
	return f.selectedDevice
}

func (f *fakeChromecastController) CastBoard(ctx context.Context, params chromecastapp.CastBoardParams) error {
	return f.castBoardErr
}

func (f *fakeChromecastController) StopBoard(ctx context.Context, deviceID string) error {
	return f.stopBoardErr
}

func (f *fakeChromecastController) CastVideo(ctx context.Context, videoURL string) (string, error) {
	return f.castVideoResult, f.castVideoErr
}

// --- BoardController fake ---

type fakeBoardController struct {
	timelineSettings  board.BoardTimelineSettings
	listPresetsResult []board.BoardPreset
	getPresetResult   board.BoardPreset
	getPresetErr      error
	createPresetErr   error
	updatePresetErr   error
	deletePresetErr   error
	updateViewErr     error
	setOrderErr       error
	setOrderViewsErr  error
	setIntroErr       error
	startRenderResult board.VideoClipStatus
	startRenderErr    error
	videoStatusResult board.VideoClipStatus
	videoStatusErr    error
}

func (f *fakeBoardController) TimelineSettings(ctx context.Context) board.BoardTimelineSettings {
	return f.timelineSettings
}

func (f *fakeBoardController) ListPresets(ctx context.Context) []board.BoardPreset {
	return f.listPresetsResult
}

func (f *fakeBoardController) GetPreset(ctx context.Context, name string) (board.BoardPreset, error) {
	return f.getPresetResult, f.getPresetErr
}

func (f *fakeBoardController) CreatePreset(ctx context.Context, name string, order []string) error {
	return f.createPresetErr
}

func (f *fakeBoardController) UpdatePreset(ctx context.Context, name string, order []string) error {
	return f.updatePresetErr
}

func (f *fakeBoardController) DeletePreset(ctx context.Context, name string) error {
	return f.deletePresetErr
}

func (f *fakeBoardController) UpdateViewSettings(name string, durationSeconds, refreshSeconds *int64) error {
	return f.updateViewErr
}

func (f *fakeBoardController) SetTimelineOrder(expr string) error {
	return f.setOrderErr
}

func (f *fakeBoardController) SetTimelineOrderViews(views []string) error {
	return f.setOrderViewsErr
}

func (f *fakeBoardController) SetTimelineIntro(views []string) error {
	return f.setIntroErr
}

func (f *fakeBoardController) StartPreviewVideoRender(ctx context.Context, calendarID calendar.CalendarID, panel display.Panel, at time.Time) (board.VideoClipStatus, error) {
	return f.startRenderResult, f.startRenderErr
}

func (f *fakeBoardController) VideoPreviewStatus(calendarID calendar.CalendarID, panel display.Panel, at time.Time) (board.VideoClipStatus, error) {
	return f.videoStatusResult, f.videoStatusErr
}
