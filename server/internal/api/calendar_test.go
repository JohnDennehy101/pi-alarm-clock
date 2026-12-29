package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	calpkg "github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

// newCalendarTestAPI builds the calendar routes over a fresh database
// and returns its handler, database, and data directory (the board
// service caches its clips under <dataDir>/boards).
func newCalendarTestAPI(t *testing.T) (http.Handler, *database.Database, string) {
	t.Helper()

	return newCalendarTestAPIWithChromecast(t, chromecastapp.NewChromecastService(""))
}

// newCalendarTestAPIWithChromecast builds the calendar routes over a
// fresh database with the given Chromecast service wired in, so cast
// handler tests can inject a recording backend.
func newCalendarTestAPIWithChromecast(
	t *testing.T,
	cast *chromecastapp.ChromecastService,
) (http.Handler, *database.Database, string) {
	t.Helper()

	dataDir := t.TempDir()

	db, err := database.New(context.Background(), dataDir)
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	boardSvc := board.NewBoardService(
		filepath.Join(dataDir, "boards"),
		nil,
		nil,
		board.BoardTimelineConfig{TimelinePath: filepath.Join(dataDir, "board-timeline.yml")},
	)

	// The day endpoint's would-draw answer and the video endpoints'
	// cache keys resolve day content, so the API keeps a
	// content-backed calendar service.
	calendarSvc := calpkg.NewServiceWithContent(
		dataDir,
		calpkg.NewRepositoryPort(db.CalendarRepository),
		calpkg.NewContentPort(db.MediaRepository),
	)
	boardSvc.SetCalendar(calendarSvc)

	a := &API{services: &Services{
		Board:      boardSvc,
		Calendar:   calendarSvc,
		Chromecast: cast,
	}}

	mux := http.NewServeMux()
	a.registerCalendarRoutes(mux)

	return mux, db, dataDir
}

// calendarCastRecorder records the clip casts the API dispatches so the
// handler test asserts the target device and clip URL without hardware.
// It satisfies the app package's clipCast interface structurally (Go
// interfaces are satisfied by method sets, so this package can inject
// the fake without seeing the unexported interface type).
type calendarCastRecorder struct {
	deviceID string
	err      error

	castedURLs []string
}

func (f *calendarCastRecorder) CastClip(
	_ context.Context,
	videoURL string,
) (string, error) {
	if f.err != nil {
		return "", f.err
	}

	f.castedURLs = append(f.castedURLs, videoURL)

	return f.deviceID, nil
}

func calendarRequest(
	t *testing.T,
	handler http.Handler,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

// insertCalendarTestMedia stores one library item for a calendar's pool
// or content to reference.
func insertCalendarTestMedia(t *testing.T, db *database.Database, name string) database.MediaItem {
	t.Helper()

	item, err := db.MediaRepository.Insert(context.Background(), name, encodeMediaTestJPEG(t))
	if err != nil {
		t.Fatalf("Insert %s: %v", name, err)
	}

	return item
}

type calendarItem struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Type      string              `json:"type"`
	StartDate string              `json:"startDate"`
	EndDate   string              `json:"endDate"`
	Alarms    []calendarAlarmView `json:"alarms"`
	Summary   calendarSummary     `json:"summary"`
}

type calendarListResponse struct {
	Items []calendarItem `json:"items"`
}

type calendarDayResponse struct {
	Date       string                  `json:"date"`
	Available  bool                    `json:"available"`
	Entry      *calendarEntryView      `json:"entry"`
	Assignment *calendarAssignmentView `json:"assignment"`
	WouldDraw  *calendarAssignmentView `json:"wouldDraw"`
}

// calendarListGET fetches the calendar list and fails the test on a
// non-200 answer.
func calendarListGET(t *testing.T, handler http.Handler) calendarListResponse {
	t.Helper()

	rec := calendarRequest(t, handler, http.MethodGet, "/api/v1/calendars", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d: %s", rec.Code, rec.Body)
	}

	var listing calendarListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &listing); err != nil {
		t.Fatalf("list parse: %v", err)
	}

	return listing
}

func TestCalendarListAPI(t *testing.T) {
	handler, _, _ := newCalendarTestAPI(t)

	listing := calendarListGET(t, handler)

	// The import leaves one Advent calendar with empty content.
	if len(listing.Items) != 1 {
		t.Fatalf("items = %d, want the imported Advent calendar: %+v", len(listing.Items), listing.Items)
	}

	advent := listing.Items[0]
	if advent.Name != "Advent" {
		t.Errorf("imported calendar = %+v, want Advent", advent)
	}

	// The migration types the imported Advent calendar as advent.
	if advent.Type != database.CalendarTypeAdvent {
		t.Errorf("imported calendar type = %q, want %q", advent.Type, database.CalendarTypeAdvent)
	}

	if len(advent.Alarms) != 0 {
		t.Errorf("imported calendar alarms = %+v, want none", advent.Alarms)
	}

	if advent.StartDate == "" || advent.EndDate == "" {
		t.Errorf("imported calendar range = %s..%s, want the configured range", advent.StartDate, advent.EndDate)
	}

	if advent.Summary.PoolItems != 0 || advent.Summary.Entries != 0 || advent.Summary.Assignments != 0 {
		t.Errorf("imported calendar summary = %+v, want an empty calendar", advent.Summary)
	}
}

func TestCalendarCRUDAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)

	item := insertCalendarTestMedia(t, db, "santa.jpg")

	rec := calendarRequest(t, handler, http.MethodPost, "/api/v1/calendars", fmt.Sprintf(
		`{"name":"Summer","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14","pool":[%q]}`, item.ID,
	))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d: %s", rec.Code, rec.Body)
	}

	var created calendarItem
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("create parse: %v", err)
	}

	if created.ID == "" || created.Name != "Summer" {
		t.Fatalf("created calendar = %+v", created)
	}

	if created.Type != database.CalendarTypeStandard {
		t.Errorf("created calendar type = %q, want %q", created.Type, database.CalendarTypeStandard)
	}

	if created.StartDate != "2026-07-01" || created.EndDate != "2026-07-14" {
		t.Errorf("created calendar range = %s..%s", created.StartDate, created.EndDate)
	}

	if created.Summary.PoolItems != 1 {
		t.Errorf("created calendar summary = %+v, want one pool item", created.Summary)
	}

	rec = calendarRequest(t, handler, http.MethodPut, "/api/v1/calendars/"+created.ID, `{
		"name":"Summer Vacation",
		"type":"standard",
		"startDate":"2026-08-01",
		"endDate":"2026-08-15",
		"pool":[]
	}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update = %d: %s", rec.Code, rec.Body)
	}

	var updated calendarItem
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("update parse: %v", err)
	}

	if updated.Name != "Summer Vacation" || updated.StartDate != "2026-08-01" || updated.EndDate != "2026-08-15" {
		t.Errorf("updated calendar = %+v, want the new name and range", updated)
	}

	if updated.Type != database.CalendarTypeStandard {
		t.Errorf("updated calendar type = %q, want %q", updated.Type, database.CalendarTypeStandard)
	}

	if updated.Summary.PoolItems != 0 {
		t.Errorf("updated calendar summary = %+v, want an empty pool", updated.Summary)
	}

	listing := calendarListGET(t, handler)
	if len(listing.Items) != 2 {
		t.Fatalf("items = %d, want Advent and Summer Vacation: %+v", len(listing.Items), listing.Items)
	}

	byName := map[string]calendarItem{}
	for _, calendar := range listing.Items {
		byName[calendar.Name] = calendar
	}

	summer, ok := byName["Summer Vacation"]
	if !ok {
		t.Fatalf("listing lacks Summer Vacation: %+v", listing.Items)
	}

	if summer.ID != created.ID {
		t.Errorf("Summer Vacation = %+v, want the updated calendar", summer)
	}
}

func TestCalendarGetAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)

	first := insertCalendarTestMedia(t, db, "santa.jpg")
	second := insertCalendarTestMedia(t, db, "reindeer.jpg")

	rec := calendarRequest(t, handler, http.MethodPost, "/api/v1/calendars", fmt.Sprintf(
		`{"name":"Summer","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14","pool":[%q,%q]}`,
		second.ID, first.ID,
	))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d: %s", rec.Code, rec.Body)
	}

	var created calendarItem
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("create parse: %v", err)
	}

	rec = calendarRequest(t, handler, http.MethodGet, "/api/v1/calendars/"+created.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get = %d: %s", rec.Code, rec.Body)
	}

	var detail calendarDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("get parse: %v", err)
	}

	if detail.ID != created.ID || detail.Name != "Summer" {
		t.Fatalf("detail = %+v, want the created calendar", detail)
	}

	if detail.Type != database.CalendarTypeStandard {
		t.Errorf("detail type = %q, want %q", detail.Type, database.CalendarTypeStandard)
	}

	if detail.StartDate != "2026-07-01" || detail.EndDate != "2026-07-14" {
		t.Errorf("detail range = %s..%s", detail.StartDate, detail.EndDate)
	}

	if len(detail.Alarms) != 0 {
		t.Errorf("detail alarms = %+v, want none", detail.Alarms)
	}

	if len(detail.Pool) != 2 || detail.Pool[0] != second.ID || detail.Pool[1] != first.ID {
		t.Errorf("pool = %v, want [%s %s] in position order", detail.Pool, second.ID, first.ID)
	}

	rec = calendarRequest(t, handler, http.MethodGet, "/api/v1/calendars/no-such-id", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown id get = %d, want 404: %s", rec.Code, rec.Body)
	}
}

func TestCalendarValidationAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)

	listing := calendarListGET(t, handler)
	if len(listing.Items) == 0 {
		t.Fatal("listing is empty, want the imported Advent calendar")
	}

	adventID := listing.Items[0].ID
	item := insertCalendarTestMedia(t, db, "santa.jpg")

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantField  string
	}{
		{
			"empty name",
			http.MethodPost, "/api/v1/calendars",
			`{"name":"  ","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14"}`,
			http.StatusBadRequest, "name",
		},
		{
			"unknown type",
			http.MethodPost, "/api/v1/calendars",
			`{"name":"Summer","type":"bogus","startDate":"2026-07-01","endDate":"2026-07-14"}`,
			http.StatusBadRequest, "type",
		},
		{
			"inverted range",
			http.MethodPost, "/api/v1/calendars",
			`{"name":"Summer","type":"standard","startDate":"2026-07-14","endDate":"2026-07-01"}`,
			http.StatusBadRequest, "endDate",
		},
		{
			"unknown pool media",
			http.MethodPost, "/api/v1/calendars",
			fmt.Sprintf(`{"name":"Summer","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14","pool":[%q,"missing"]}`, item.ID),
			http.StatusBadRequest, "pool",
		},
		{
			"bad start date",
			http.MethodPost, "/api/v1/calendars",
			`{"name":"Summer","type":"standard","startDate":"not-a-date","endDate":"2026-07-14"}`,
			http.StatusBadRequest, "startDate",
		},
		{
			"taken name",
			http.MethodPost, "/api/v1/calendars",
			`{"name":"Advent","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14"}`,
			http.StatusConflict, "name",
		},
		{
			"update unknown calendar",
			http.MethodPut, "/api/v1/calendars/no-such-id",
			`{"name":"Summer","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14"}`,
			http.StatusNotFound, "",
		},
		{
			"update unknown type",
			http.MethodPut, "/api/v1/calendars/" + adventID,
			`{"name":"Summer","type":"bogus","startDate":"2026-07-01","endDate":"2026-07-14"}`,
			http.StatusBadRequest, "type",
		},
		{
			"entry unknown media",
			http.MethodPost, "/api/v1/calendars/" + adventID + "/entries/2025-12-24",
			`{"mediaId":"missing","message":"x"}`,
			http.StatusBadRequest, "mediaId",
		},
		{
			"assignment unknown media",
			http.MethodPut, "/api/v1/calendars/" + adventID + "/assignments",
			`{"assignments":{"2025-12-24":"missing"}}`,
			http.StatusBadRequest, "media",
		},
		{
			"bad entry date",
			http.MethodPost, "/api/v1/calendars/" + adventID + "/entries/not-a-date",
			`{}`,
			http.StatusBadRequest, "date",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rec := calendarRequest(t, handler, test.method, test.path, test.body)

			if rec.Code != test.wantStatus {
				t.Fatalf("%s %s = %d, want %d: %s", test.method, test.path, rec.Code, test.wantStatus, rec.Body)
			}

			var failure struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &failure); err != nil {
				t.Fatalf("error parse: %v", err)
			}

			if test.wantField != "" && !strings.Contains(failure.Error, test.wantField) {
				t.Errorf("error = %q, want it to name %q", failure.Error, test.wantField)
			}
		})
	}
}

// TestCalendarTypeAndAlarmAssociationsAPI covers the type surface's
// create-and-read round trip: an advent create answers with its type,
// and a calendar referenced by an alarm's board cast carries the alarm's
// id and name in both the list and the get view. No view emits the
// removed active flag.
func TestCalendarTypeAndAlarmAssociationsAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)

	rec := calendarRequest(t, handler, http.MethodPost, "/api/v1/calendars", `{"name":"Winter","type":"advent","startDate":"2026-12-01","endDate":"2026-12-24"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d: %s", rec.Code, rec.Body)
	}

	assertNoActiveFlag(t, rec.Body.String())

	var created calendarItem
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("create parse: %v", err)
	}
	if created.Type != database.CalendarTypeAdvent {
		t.Fatalf("created calendar type = %q, want %q", created.Type, database.CalendarTypeAdvent)
	}

	a := &alarm.Alarm{
		Name:    "morning board",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:    true,
			DeviceID:   "cast-uuid",
			CalendarID: created.ID,
		},
	}
	if err := db.AlarmRepository.Create(context.Background(), a); err != nil {
		t.Fatalf("create alarm: %v", err)
	}

	listing := calendarListGET(t, handler)

	var winter calendarItem
	for _, item := range listing.Items {
		if item.Name == "Winter" {
			winter = item
		}
	}
	if winter.ID != created.ID {
		t.Fatalf("listing lacks Winter: %+v", listing.Items)
	}

	if winter.Type != database.CalendarTypeAdvent {
		t.Errorf("listed type = %q, want %q", winter.Type, database.CalendarTypeAdvent)
	}
	if len(winter.Alarms) != 1 || winter.Alarms[0].ID != a.ID || winter.Alarms[0].Name != a.Name {
		t.Errorf("listed alarms = %+v, want the referencing alarm %s %q", winter.Alarms, a.ID, a.Name)
	}

	rec = calendarRequest(t, handler, http.MethodGet, "/api/v1/calendars/"+created.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get = %d: %s", rec.Code, rec.Body)
	}

	assertNoActiveFlag(t, rec.Body.String())

	var detail calendarDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("get parse: %v", err)
	}
	if detail.Type != database.CalendarTypeAdvent {
		t.Errorf("detail type = %q, want %q", detail.Type, database.CalendarTypeAdvent)
	}
	if len(detail.Alarms) != 1 || detail.Alarms[0].ID != a.ID || detail.Alarms[0].Name != a.Name {
		t.Errorf("detail alarms = %+v, want the referencing alarm %s %q", detail.Alarms, a.ID, a.Name)
	}
}

// assertNoActiveFlag guards the removed global active pointer: no
// calendar view may carry an active field anymore.
func assertNoActiveFlag(t *testing.T, body string) {
	t.Helper()

	if strings.Contains(body, `"active"`) {
		t.Errorf("response emits an active flag: %s", body)
	}
}

func TestCalendarDeleteAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)

	listing := calendarListGET(t, handler)
	if len(listing.Items) != 1 {
		t.Fatalf("listing = %+v, want the imported Advent calendar", listing.Items)
	}

	adventID := listing.Items[0].ID

	item := insertCalendarTestMedia(t, db, "santa.jpg")

	summer, err := db.CalendarRepository.Create(context.Background(), database.CalendarDraft{
		Name:      "Summer",
		Type:      "standard",
		StartDate: "2026-07-01",
		EndDate:   "2026-07-14",
		Pool:      []string{item.ID},
	})
	if err != nil {
		t.Fatalf("Create Summer: %v", err)
	}

	rec := calendarRequest(t, handler, http.MethodDelete, "/api/v1/calendars/"+summer.ID, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d: %s", rec.Code, rec.Body)
	}

	listing = calendarListGET(t, handler)
	if len(listing.Items) != 1 || listing.Items[0].ID != adventID {
		t.Fatalf("listing after delete = %+v, want only the imported calendar", listing.Items)
	}

	// Deleting a calendar keeps its media in the library.
	items, err := db.MediaRepository.List(context.Background())
	if err != nil {
		t.Fatalf("List media: %v", err)
	}
	if len(items) != 1 || items[0].ID != item.ID {
		t.Fatalf("media after calendar delete = %+v, want the item kept", items)
	}

	rec = calendarRequest(t, handler, http.MethodDelete, "/api/v1/calendars/no-such-id", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete unknown = %d: %s", rec.Code, rec.Body)
	}

	// Activation is gone from the router: the activate path answers 404.
	rec = calendarRequest(t, handler, http.MethodPost, "/api/v1/calendars/"+adventID+"/activate", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("activate = %d: %s", rec.Code, rec.Body)
	}

	// A calendar an alarm references refuses the delete: the answer is
	// 409 naming the alarm, and the calendar stays.
	a := &alarm.Alarm{
		Name:    "morning board",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:    true,
			DeviceID:   "cast-uuid",
			CalendarID: adventID,
		},
	}
	if err := db.AlarmRepository.Create(context.Background(), a); err != nil {
		t.Fatalf("create alarm: %v", err)
	}

	rec = calendarRequest(t, handler, http.MethodDelete, "/api/v1/calendars/"+adventID, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("delete referenced = %d: %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), "morning board") {
		t.Errorf("delete refusal does not name the alarm: %s", rec.Body)
	}

	listing = calendarListGET(t, handler)
	if len(listing.Items) != 1 || listing.Items[0].ID != adventID {
		t.Fatalf("listing after refused delete = %+v, want the calendar kept", listing.Items)
	}
}

func TestCalendarContentAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)

	itemA := insertCalendarTestMedia(t, db, "a.jpg")
	itemB := insertCalendarTestMedia(t, db, "b.jpg")

	calendarA, err := db.CalendarRepository.Create(context.Background(), database.CalendarDraft{
		Name:      "A",
		Type:      "standard",
		StartDate: "2025-12-01",
		EndDate:   "2025-12-24",
		Pool:      []string{itemA.ID},
	})
	if err != nil {
		t.Fatalf("Create A: %v", err)
	}

	calendarB, err := db.CalendarRepository.Create(context.Background(), database.CalendarDraft{
		Name:      "B",
		Type:      "standard",
		StartDate: "2025-12-01",
		EndDate:   "2025-12-24",
		Pool:      []string{itemB.ID},
	})
	if err != nil {
		t.Fatalf("Create B: %v", err)
	}

	rec := calendarRequest(t, handler, http.MethodPost,
		"/api/v1/calendars/"+calendarA.ID+"/entries/2025-12-24",
		fmt.Sprintf(`{"mediaId":%q,"message":"midwinter"}`, itemA.ID),
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("put entry = %d: %s", rec.Code, rec.Body)
	}

	var entry calendarEntryView
	if err := json.Unmarshal(rec.Body.Bytes(), &entry); err != nil {
		t.Fatalf("entry parse: %v", err)
	}
	if entry.Date != "2025-12-24" || entry.MediaID != itemA.ID || entry.Message != "midwinter" {
		t.Fatalf("entry = %+v, want the echoed entry", entry)
	}

	// The addressed calendar's day shows the pinned entry.
	day := calendarDayGET(t, handler, calendarA.ID, "2025-12-24")
	if !day.Available {
		t.Error("day available = false, want true inside the range")
	}
	if day.Entry == nil || day.Entry.MediaID != itemA.ID || day.Entry.Message != "midwinter" {
		t.Errorf("day entry = %+v, want the pinned entry", day.Entry)
	}

	// The sibling calendar's day is unaffected: the calls scope to the
	// addressed calendar.
	otherDay := calendarDayGET(t, handler, calendarB.ID, "2025-12-24")
	if otherDay.Entry != nil {
		t.Errorf("B day entry = %+v, want none", otherDay.Entry)
	}

	// A date outside the calendar's range reports no content.
	outOfDay := calendarDayGET(t, handler, calendarA.ID, "2026-01-05")
	if outOfDay.Available {
		t.Error("out-of-range day available = true, want false")
	}

	// Deleting the entry unpins the date, and a second delete 404s.
	rec = calendarRequest(t, handler, http.MethodDelete,
		"/api/v1/calendars/"+calendarA.ID+"/entries/2025-12-24", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete entry = %d: %s", rec.Code, rec.Body)
	}

	day = calendarDayGET(t, handler, calendarA.ID, "2025-12-24")
	if day.Entry != nil {
		t.Errorf("day entry = %+v, want none after delete", day.Entry)
	}

	rec = calendarRequest(t, handler, http.MethodDelete,
		"/api/v1/calendars/"+calendarA.ID+"/entries/2025-12-24", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete absent entry = %d: %s", rec.Code, rec.Body)
	}

	// The assignment swap replaces the addressed calendar's set.
	rec = calendarRequest(t, handler, http.MethodPut,
		"/api/v1/calendars/"+calendarA.ID+"/assignments",
		fmt.Sprintf(`{"assignments":{"2025-12-24":%q}}`, itemA.ID),
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("put assignments = %d: %s", rec.Code, rec.Body)
	}

	var swapped calendarAssignmentsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &swapped); err != nil {
		t.Fatalf("assignments parse: %v", err)
	}
	if len(swapped.Assignments) != 1 || swapped.Assignments[0].Date != "2025-12-24" || swapped.Assignments[0].MediaID != itemA.ID {
		t.Fatalf("swapped assignments = %+v, want the one entry", swapped.Assignments)
	}

	listed := calendarAssignmentsGET(t, handler, calendarA.ID)
	if len(listed.Assignments) != 1 || listed.Assignments[0].MediaID != itemA.ID {
		t.Errorf("A assignments = %+v, want the one entry", listed.Assignments)
	}

	sibling := calendarAssignmentsGET(t, handler, calendarB.ID)
	if len(sibling.Assignments) != 0 {
		t.Errorf("B assignments = %+v, want none", sibling.Assignments)
	}

	// The day view falls back to the assignment once the entry is gone.
	day = calendarDayGET(t, handler, calendarA.ID, "2025-12-24")
	if day.Entry != nil {
		t.Errorf("day entry = %+v, want none", day.Entry)
	}
	if day.Assignment == nil || day.Assignment.MediaID != itemA.ID {
		t.Errorf("day assignment = %+v, want the recorded assignment", day.Assignment)
	}
}

// The day view reports the would-draw media for an in-range date with
// no entry or assignment, without recording it; a pinned entry, a
// recorded assignment, and an out-of-range date carry no would-draw.
func TestCalendarDayWouldDrawAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)

	itemA := insertCalendarTestMedia(t, db, "a.jpg")
	itemB := insertCalendarTestMedia(t, db, "b.jpg")

	calendar, err := db.CalendarRepository.Create(context.Background(), database.CalendarDraft{
		Name:      "A",
		Type:      "standard",
		StartDate: "2025-12-01",
		EndDate:   "2025-12-24",
		Pool:      []string{itemA.ID, itemB.ID},
	})
	if err != nil {
		t.Fatalf("Create A: %v", err)
	}

	day := calendarDayGET(t, handler, calendar.ID, "2025-12-10")
	if !day.Available {
		t.Fatal("day available = false, want true inside the range")
	}
	if day.WouldDraw == nil {
		t.Fatal("day would-draw = nil, want the draw's media")
	}
	if day.WouldDraw.Date != "2025-12-10" {
		t.Errorf("would-draw date = %q, want 2025-12-10", day.WouldDraw.Date)
	}
	if day.WouldDraw.MediaID != itemA.ID && day.WouldDraw.MediaID != itemB.ID {
		t.Errorf("would-draw media = %q, want a pool item", day.WouldDraw.MediaID)
	}

	// The would-draw answer records nothing.
	listed := calendarAssignmentsGET(t, handler, calendar.ID)
	if len(listed.Assignments) != 0 {
		t.Fatalf("assignments = %+v, want none: the would-draw must not record", listed.Assignments)
	}

	// A pinned entry replaces the would-draw.
	rec := calendarRequest(t, handler, http.MethodPost,
		"/api/v1/calendars/"+calendar.ID+"/entries/2025-12-11",
		fmt.Sprintf(`{"mediaId":%q,"message":"midwinter"}`, itemA.ID),
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("put entry = %d: %s", rec.Code, rec.Body)
	}

	day = calendarDayGET(t, handler, calendar.ID, "2025-12-11")
	if day.Entry == nil {
		t.Fatal("day entry = nil, want the pinned entry")
	}
	if day.WouldDraw != nil {
		t.Errorf("day would-draw = %+v, want none under a pinned entry", day.WouldDraw)
	}

	// A recorded assignment replaces the would-draw.
	rec = calendarRequest(t, handler, http.MethodPut,
		"/api/v1/calendars/"+calendar.ID+"/assignments",
		fmt.Sprintf(`{"assignments":{"2025-12-12":%q}}`, itemB.ID),
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("put assignments = %d: %s", rec.Code, rec.Body)
	}

	day = calendarDayGET(t, handler, calendar.ID, "2025-12-12")
	if day.Assignment == nil || day.Assignment.MediaID != itemB.ID {
		t.Fatalf("day assignment = %+v, want the recorded assignment", day.Assignment)
	}
	if day.WouldDraw != nil {
		t.Errorf("day would-draw = %+v, want none under an assignment", day.WouldDraw)
	}

	// An out-of-range date carries no would-draw.
	outOfDay := calendarDayGET(t, handler, calendar.ID, "2026-01-05")
	if outOfDay.Available {
		t.Error("out-of-range day available = true, want false")
	}
	if outOfDay.WouldDraw != nil {
		t.Errorf("out-of-range would-draw = %+v, want none", outOfDay.WouldDraw)
	}
}

// The random proposal answers the calendar's date-to-media mapping
// without recording anything: the recorded assignments stay untouched,
// and an unknown calendar answers 404.
func TestCalendarRandomProposalsAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)

	itemA := insertCalendarTestMedia(t, db, "a.jpg")
	itemB := insertCalendarTestMedia(t, db, "b.jpg")

	calendar, err := db.CalendarRepository.Create(context.Background(), database.CalendarDraft{
		Name:      "A",
		Type:      "advent",
		StartDate: "2025-12-01",
		EndDate:   "2025-12-02",
		Pool:      []string{itemA.ID, itemB.ID},
	})
	if err != nil {
		t.Fatalf("Create A: %v", err)
	}

	rec := calendarRequest(t, handler, http.MethodPost,
		"/api/v1/calendars/"+calendar.ID+"/assignments/random", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("proposal = %d: %s", rec.Code, rec.Body)
	}

	var proposal calendarAssignmentsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &proposal); err != nil {
		t.Fatalf("proposal parse: %v", err)
	}

	if len(proposal.Assignments) != 2 {
		t.Fatalf("proposal = %+v, want one entry per in-range date", proposal.Assignments)
	}

	seenDates := map[string]bool{}
	seenMedia := map[string]bool{}
	for _, assignment := range proposal.Assignments {
		if assignment.Date != "2025-12-01" && assignment.Date != "2025-12-02" {
			t.Errorf("proposal date %q outside the calendar's range", assignment.Date)
		}
		if seenDates[assignment.Date] {
			t.Errorf("proposal date %q repeated", assignment.Date)
		}
		seenDates[assignment.Date] = true

		if assignment.MediaID != itemA.ID && assignment.MediaID != itemB.ID {
			t.Errorf("proposal media %q outside the pool", assignment.MediaID)
		}
		if seenMedia[assignment.MediaID] {
			t.Errorf("proposal media %q drawn twice", assignment.MediaID)
		}
		seenMedia[assignment.MediaID] = true
	}

	// The proposal records nothing.
	listed := calendarAssignmentsGET(t, handler, calendar.ID)
	if len(listed.Assignments) != 0 {
		t.Fatalf("assignments = %+v, want none: the proposal must not record", listed.Assignments)
	}

	// A recorded assignment survives the proposal untouched.
	rec = calendarRequest(t, handler, http.MethodPut,
		"/api/v1/calendars/"+calendar.ID+"/assignments",
		fmt.Sprintf(`{"assignments":{"2025-12-01":%q}}`, itemB.ID),
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("put assignments = %d: %s", rec.Code, rec.Body)
	}

	rec = calendarRequest(t, handler, http.MethodPost,
		"/api/v1/calendars/"+calendar.ID+"/assignments/random", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("proposal after record = %d: %s", rec.Code, rec.Body)
	}

	listed = calendarAssignmentsGET(t, handler, calendar.ID)
	if len(listed.Assignments) != 1 || listed.Assignments[0].Date != "2025-12-01" || listed.Assignments[0].MediaID != itemB.ID {
		t.Fatalf("assignments = %+v, want the one recorded entry unchanged", listed.Assignments)
	}

	rec = calendarRequest(t, handler, http.MethodPost,
		"/api/v1/calendars/does-not-exist/assignments/random", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("proposal for unknown calendar = %d: %s", rec.Code, rec.Body)
	}
}

// calendarDayGET fetches one calendar's day view and fails the test on a
// non-200 answer.
func calendarDayGET(t *testing.T, handler http.Handler, calendarID, date string) calendarDayResponse {
	t.Helper()

	rec := calendarRequest(
		t, handler, http.MethodGet,
		"/api/v1/calendars/"+calendarID+"/day?date="+date, "",
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("day = %d: %s", rec.Code, rec.Body)
	}

	var day calendarDayResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &day); err != nil {
		t.Fatalf("day parse: %v", err)
	}

	return day
}

// calendarAssignmentsGET fetches one calendar's assignments and fails
// the test on a non-200 answer.
func calendarAssignmentsGET(t *testing.T, handler http.Handler, calendarID string) calendarAssignmentsResponse {
	t.Helper()

	rec := calendarRequest(
		t, handler, http.MethodGet,
		"/api/v1/calendars/"+calendarID+"/assignments", "",
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("assignments = %d: %s", rec.Code, rec.Body)
	}

	var listed calendarAssignmentsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("assignments parse: %v", err)
	}

	return listed
}

func TestCalendarVideoStatusAPI(t *testing.T) {
	handler, _, _ := newCalendarTestAPI(t)

	listing := calendarListGET(t, handler)
	if len(listing.Items) == 0 {
		t.Fatal("listing is empty, want the imported Advent calendar")
	}

	rec := calendarRequest(
		t, handler, http.MethodGet,
		"/api/v1/calendars/"+listing.Items[0].ID+
			"/video/status?panel=calendar.reveal&date=2025-12-14",
		"",
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}

	var status struct {
		State string `json:"state"`
		URL   string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("status parse: %v", err)
	}

	if status.State != "missing" ||
		!strings.Contains(status.URL, "/videos/") ||
		!strings.Contains(status.URL, "preview-") {
		t.Fatalf("status = %+v, want a missing preview-namespaced clip", status)
	}
}

func TestCalendarVideoStatusAnswersCachedAlarmCastClip(t *testing.T) {
	handler, _, dataDir := newCalendarTestAPI(t)

	listing := calendarListGET(t, handler)
	if len(listing.Items) == 0 {
		t.Fatal("listing is empty, want the imported Advent calendar")
	}

	base := "/api/v1/calendars/" + listing.Items[0].ID +
		"/video/status?panel=calendar.reveal&date=2025-12-14"

	// The missing status reports the preview key; the alarm's cast clip
	// is the same key without the preview marker.
	rec := calendarRequest(t, handler, http.MethodGet, base, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}

	var status struct {
		State string `json:"state"`
		URL   string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("status parse: %v", err)
	}

	if status.State != "missing" {
		t.Fatalf("status = %+v, want missing before any clip is cached", status)
	}

	key := strings.TrimSuffix(strings.TrimPrefix(status.URL, "/videos/"), ".mp4")
	if !strings.HasPrefix(key, "preview-") {
		t.Fatalf("key = %q, want the preview marker", key)
	}

	castKey := strings.TrimPrefix(key, "preview-")

	// Seed the cached clip the alarm's board cast rendered for this
	// calendar, panel, and date.
	videoDir := filepath.Join(dataDir, "boards", "videos")
	if err := os.MkdirAll(videoDir, 0o750); err != nil {
		t.Fatalf("video dir: %v", err)
	}

	if err := os.WriteFile(
		filepath.Join(videoDir, castKey+".mp4"), []byte("fake mp4"), 0o600,
	); err != nil {
		t.Fatalf("seeding cast clip: %v", err)
	}

	// The cast-namespaced clip answers ready with its own URL, without
	// encoding a preview clip.
	rec = calendarRequest(t, handler, http.MethodGet, base, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("status parse: %v", err)
	}

	if status.State != "ready" || status.URL != "/videos/"+castKey+".mp4" {
		t.Fatalf("status = %+v, want ready with the alarm cast's clip URL", status)
	}
}

func TestCalendarVideoCastReadyClip(t *testing.T) {
	recorder := &calendarCastRecorder{deviceID: "device-1"}
	handler, _, dataDir := newCalendarTestAPIWithChromecast(
		t, chromecastapp.NewChromecastServiceWithClipCast("", recorder),
	)

	listing := calendarListGET(t, handler)
	if len(listing.Items) == 0 {
		t.Fatal("listing is empty, want the imported Advent calendar")
	}

	base := "/api/v1/calendars/" + listing.Items[0].ID +
		"/video/status?panel=calendar.reveal&date=2025-12-14"

	// The missing status reports the preview key; the cast target is the
	// same key without the preview marker.
	rec := calendarRequest(t, handler, http.MethodGet, base, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}

	var status struct {
		State string `json:"state"`
		URL   string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("status parse: %v", err)
	}

	if status.State != "missing" {
		t.Fatalf("status = %+v, want missing before any clip is cached", status)
	}

	key := strings.TrimSuffix(strings.TrimPrefix(status.URL, "/videos/"), ".mp4")
	castKey := strings.TrimPrefix(key, "preview-")

	// Seed the finished clip the cast resolves ready.
	videoDir := filepath.Join(dataDir, "boards", "videos")
	if err := os.MkdirAll(videoDir, 0o750); err != nil {
		t.Fatalf("video dir: %v", err)
	}

	if err := os.WriteFile(
		filepath.Join(videoDir, castKey+".mp4"), []byte("fake mp4"), 0o600,
	); err != nil {
		t.Fatalf("seeding clip: %v", err)
	}

	castPath := "/api/v1/calendars/" + listing.Items[0].ID +
		"/video/cast?panel=calendar.reveal&date=2025-12-14"

	rec = calendarRequest(t, handler, http.MethodPost, castPath, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("cast = %d: %s", rec.Code, rec.Body)
	}

	var cast struct {
		DeviceID string `json:"deviceId"`
		URL      string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cast); err != nil {
		t.Fatalf("cast parse: %v", err)
	}

	if cast.DeviceID != "device-1" || cast.URL != "/videos/"+castKey+".mp4" {
		t.Fatalf("cast = %+v, want the selected device and the ready clip's URL", cast)
	}

	if len(recorder.castedURLs) != 1 || recorder.castedURLs[0] != cast.URL {
		t.Fatalf("cast targets = %v, want [%s]", recorder.castedURLs, cast.URL)
	}
}

func TestCalendarVideoCastWhileEncodingAnswersConflict(t *testing.T) {
	recorder := &calendarCastRecorder{deviceID: "device-1"}
	handler, _, dataDir := newCalendarTestAPIWithChromecast(
		t, chromecastapp.NewChromecastServiceWithClipCast("", recorder),
	)

	listing := calendarListGET(t, handler)
	if len(listing.Items) == 0 {
		t.Fatal("listing is empty, want the imported Advent calendar")
	}

	base := "/api/v1/calendars/" + listing.Items[0].ID +
		"/video/status?panel=calendar.reveal&date=2025-12-14"

	rec := calendarRequest(t, handler, http.MethodGet, base, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}

	var status struct {
		State string `json:"state"`
		URL   string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("status parse: %v", err)
	}

	key := strings.TrimSuffix(strings.TrimPrefix(status.URL, "/videos/"), ".mp4")
	if !strings.HasPrefix(key, "preview-") {
		t.Fatalf("key = %q, want the preview marker", key)
	}

	// The encoder writes the clip to a .tmp sibling while it runs; the
	// status reads that file as an encode in progress, so the cast must
	// refuse while the clip is encoding.
	videoDir := filepath.Join(dataDir, "boards", "videos")
	if err := os.MkdirAll(videoDir, 0o750); err != nil {
		t.Fatalf("video dir: %v", err)
	}

	if err := os.WriteFile(
		filepath.Join(videoDir, key+".mp4.tmp"), []byte("partial"), 0o600,
	); err != nil {
		t.Fatalf("seeding in-flight clip: %v", err)
	}

	castPath := "/api/v1/calendars/" + listing.Items[0].ID +
		"/video/cast?panel=calendar.reveal&date=2025-12-14"

	rec = calendarRequest(t, handler, http.MethodPost, castPath, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("cast = %d, want 409: %s", rec.Code, rec.Body)
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("cast body parse: %v", err)
	}

	if !strings.Contains(body.Error, "encoding") {
		t.Errorf("cast error = %q, want the encoding state named", body.Error)
	}

	if len(recorder.castedURLs) != 0 {
		t.Errorf("cast targets = %v, want none while the clip encodes", recorder.castedURLs)
	}
}

func TestCalendarVideoEndpointsValidateTarget(t *testing.T) {
	handler, _, _ := newCalendarTestAPI(t)

	listing := calendarListGET(t, handler)
	if len(listing.Items) == 0 {
		t.Fatal("listing is empty, want the imported Advent calendar")
	}

	base := "/api/v1/calendars/" + listing.Items[0].ID + "/video/"

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"status bad panel", http.MethodGet, base + "status?panel=bogus"},
		{"status bad date", http.MethodGet, base + "status?date=yesterday"},
		{"render bad panel", http.MethodPost, base + "render?panel=bogus"},
		{"render bad date", http.MethodPost, base + "render?date=yesterday"},
		{"cast bad panel", http.MethodPost, base + "cast?panel=bogus"},
		{"cast bad date", http.MethodPost, base + "cast?date=yesterday"},
	}

	for _, test := range tests {
		rec := calendarRequest(t, handler, test.method, test.path, "")

		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s = %d, want 400: %s", test.name, test.path, rec.Code, rec.Body)
		}
	}
}

func TestCalendarVideoEndpointsUnknownCalendar(t *testing.T) {
	handler, _, _ := newCalendarTestAPI(t)

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"status", http.MethodGet, "/api/v1/calendars/missing/video/status"},
		{"render", http.MethodPost, "/api/v1/calendars/missing/video/render"},
		{"cast", http.MethodPost, "/api/v1/calendars/missing/video/cast"},
	}

	for _, test := range tests {
		rec := calendarRequest(t, handler, test.method, test.path, "")

		if rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404: %s", test.name, rec.Code, rec.Body)
		}
	}
}

func TestCalendarVideoLegacyRoutesRemoved(t *testing.T) {
	handler, _, _ := newCalendarTestAPI(t)

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"legacy render", http.MethodPost, "/api/v1/calendar/video/render"},
		{"legacy status", http.MethodGet, "/api/v1/calendar/video/status"},
	}

	for _, test := range tests {
		rec := calendarRequest(t, handler, test.method, test.path, "")

		if rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404: %s", test.name, rec.Code, rec.Body)
		}
	}
}

func TestCalendarAPIInvalidJSON(t *testing.T) {
	handler, _, _ := newCalendarTestAPI(t)

	listing := calendarListGET(t, handler)
	if len(listing.Items) == 0 {
		t.Fatal("listing is empty, want the imported Advent calendar")
	}

	tests := []struct {
		method string
		path   string
	}{
		{http.MethodPut, "/api/v1/calendars/" + listing.Items[0].ID},
		{http.MethodPost, "/api/v1/calendars/" + listing.Items[0].ID + "/entries/2025-01-01"},
		{http.MethodPut, "/api/v1/calendars/" + listing.Items[0].ID + "/assignments"},
	}

	for _, test := range tests {
		rec := calendarRequest(t, handler, test.method, test.path, "{")

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s %s = %d, want 400", test.method, test.path, rec.Code)
		}

		var payload struct {
			Error string `json:"error"`
		}

		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s %s body parse: %v", test.method, test.path, err)
		}

		if payload.Error == "" {
			t.Errorf("%s %s error field is empty, want a message", test.method, test.path)
		}
	}
}

func TestCalendarVideoRenderStartsAsynchronously(t *testing.T) {
	handler, _, _ := newCalendarTestAPI(t)

	listing := calendarListGET(t, handler)
	if len(listing.Items) == 0 {
		t.Fatal("listing is empty, want the imported Advent calendar")
	}

	path := "/api/v1/calendars/" + listing.Items[0].ID +
		"/video/render?panel=calendar.reveal&date=2025-12-14"

	rec := calendarRequest(t, handler, http.MethodPost, path, "")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("render = %d, want 202: %s", rec.Code, rec.Body)
	}

	var status struct {
		State string `json:"state"`
		URL   string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("status parse: %v", err)
	}

	if status.State != "encoding" ||
		!strings.Contains(status.URL, "/videos/") ||
		!strings.Contains(status.URL, "preview-") {
		t.Fatalf("render status = %+v, want an encoding preview-namespaced clip", status)
	}

	// A second trigger of the in-flight clip answers the encoding
	// status rather than starting another encode. The test board has
	// no renderer configured, so its background encode cannot run and
	// no clip ever lands cached: the answer is the encoding status
	// whether the first claim is still held or was released.
	rec = calendarRequest(t, handler, http.MethodPost, path, "")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("second render = %d, want 202: %s", rec.Code, rec.Body)
	}

	var second struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &second); err != nil {
		t.Fatalf("second status parse: %v", err)
	}

	if second.State != "encoding" {
		t.Fatalf("second render status = %+v, want encoding", second)
	}
}
