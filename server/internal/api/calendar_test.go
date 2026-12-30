package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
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

// calendarAPI bundles the test and its handler so the request helpers
// read as methods with few arguments.
type calendarAPI struct {
	t       *testing.T
	handler http.Handler
}

// jsonRequest sends one request, asserts the expected status, and
// decodes the response body into out when out is non-nil. It answers
// the recorder so callers can inspect the raw body.
func (a calendarAPI) jsonRequest(
	method, path, body string,
	wantStatus int,
	out any,
) *httptest.ResponseRecorder {
	a.t.Helper()

	rec := calendarRequest(a.t, a.handler, method, path, body)
	if rec.Code != wantStatus {
		a.t.Fatalf("%s %s = %d, want %d: %s", method, path, rec.Code, wantStatus, rec.Body)
	}

	if out == nil {
		return rec
	}

	if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
		a.t.Fatalf("%s %s parse: %v", method, path, err)
	}

	return rec
}

// createCalendarRow stores one calendar directly through the repository,
// failing the test on error.
func createCalendarRow(t *testing.T, db *database.Database, draft database.CalendarDraft) database.Calendar {
	t.Helper()

	created, err := db.CalendarRepository.Create(context.Background(), draft)
	if err != nil {
		t.Fatalf("Create %s: %v", draft.Name, err)
	}

	return created
}

// calendarListItemByName answers the named calendar from a list
// response, failing the test when the listing lacks it.
func calendarListItemByName(t *testing.T, listing calendarListResponse, name string) calendarItem {
	t.Helper()

	for _, item := range listing.Items {
		if item.Name == name {
			return item
		}
	}

	t.Fatalf("listing lacks %s: %+v", name, listing.Items)

	return calendarItem{}
}

// assertCalendarItemFields checks a list item's name, type, range, and
// pool count against the expected values.
func assertCalendarItemFields(t *testing.T, item, want calendarItem) {
	t.Helper()

	if item.Name != want.Name || item.StartDate != want.StartDate || item.EndDate != want.EndDate {
		t.Errorf("calendar = %+v, want name %q, range %s..%s", item, want.Name, want.StartDate, want.EndDate)
	}

	if item.Type != want.Type {
		t.Errorf("calendar type = %q, want %q", item.Type, want.Type)
	}

	if item.Summary.PoolItems != want.Summary.PoolItems {
		t.Errorf("calendar summary = %+v, want %d pool items", item.Summary, want.Summary.PoolItems)
	}
}

// boardCalendarAlarm builds an enabled alarm whose board cast
// references the given calendar.
func boardCalendarAlarm(calendarID string) *alarm.Alarm {
	return &alarm.Alarm{
		Name:    "morning board",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:    true,
			DeviceID:   "cast-uuid",
			CalendarID: calendarID,
		},
	}
}

// assertReferencingAlarm checks that a calendar view carries exactly
// the one alarm referencing it.
func assertReferencingAlarm(t *testing.T, alarms []calendarAlarmView, wantID, wantName string) {
	t.Helper()

	if len(alarms) != 1 || alarms[0].ID != wantID || alarms[0].Name != wantName {
		t.Errorf("alarms = %+v, want the referencing alarm %s %q", alarms, wantID, wantName)
	}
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
	api := calendarAPI{t: t, handler: handler}

	item := insertCalendarTestMedia(t, db, "santa.jpg")

	var created calendarItem
	api.jsonRequest(http.MethodPost, "/api/v1/calendars", fmt.Sprintf(
		`{"name":"Summer","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14","pool":[%q]}`, item.ID,
	), http.StatusCreated, &created)

	if created.ID == "" {
		t.Fatalf("created calendar = %+v", created)
	}
	assertCalendarItemFields(t, created, calendarItem{
		Name: "Summer", Type: database.CalendarTypeStandard,
		StartDate: "2026-07-01", EndDate: "2026-07-14",
		Summary: calendarSummary{PoolItems: 1},
	})

	var updated calendarItem
	api.jsonRequest(http.MethodPut, "/api/v1/calendars/"+created.ID, `{
		"name":"Summer Vacation",
		"type":"standard",
		"startDate":"2026-08-01",
		"endDate":"2026-08-15",
		"pool":[]
	}`, http.StatusOK, &updated)
	assertCalendarItemFields(t, updated, calendarItem{
		Name: "Summer Vacation", Type: database.CalendarTypeStandard,
		StartDate: "2026-08-01", EndDate: "2026-08-15",
	})

	listing := calendarListGET(t, handler)
	if len(listing.Items) != 2 {
		t.Fatalf("items = %d, want Advent and Summer Vacation: %+v", len(listing.Items), listing.Items)
	}

	summer := calendarListItemByName(t, listing, "Summer Vacation")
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

// calendarValidationCase is one refused-request scenario: the request,
// and the status and error-field its answer must carry.
type calendarValidationCase struct {
	name       string
	method     string
	path       string
	body       string
	wantStatus int
	wantField  string
}

// calendarCreateValidationCases answers the refused create scenarios.
func calendarCreateValidationCases(itemID string) []calendarValidationCase {
	return []calendarValidationCase{
		{
			name:       "empty name",
			method:     http.MethodPost,
			path:       "/api/v1/calendars",
			body:       `{"name":"  ","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14"}`,
			wantStatus: http.StatusBadRequest,
			wantField:  "name",
		},
		{
			name:       "unknown type",
			method:     http.MethodPost,
			path:       "/api/v1/calendars",
			body:       `{"name":"Summer","type":"bogus","startDate":"2026-07-01","endDate":"2026-07-14"}`,
			wantStatus: http.StatusBadRequest,
			wantField:  "type",
		},
		{
			name:       "inverted range",
			method:     http.MethodPost,
			path:       "/api/v1/calendars",
			body:       `{"name":"Summer","type":"standard","startDate":"2026-07-14","endDate":"2026-07-01"}`,
			wantStatus: http.StatusBadRequest,
			wantField:  "endDate",
		},
		{
			name:       "unknown pool media",
			method:     http.MethodPost,
			path:       "/api/v1/calendars",
			body:       fmt.Sprintf(`{"name":"Summer","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14","pool":[%q,"missing"]}`, itemID),
			wantStatus: http.StatusBadRequest,
			wantField:  "pool",
		},
		{
			name:       "bad start date",
			method:     http.MethodPost,
			path:       "/api/v1/calendars",
			body:       `{"name":"Summer","type":"standard","startDate":"not-a-date","endDate":"2026-07-14"}`,
			wantStatus: http.StatusBadRequest,
			wantField:  "startDate",
		},
		{
			name:       "taken name",
			method:     http.MethodPost,
			path:       "/api/v1/calendars",
			body:       `{"name":"Advent","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14"}`,
			wantStatus: http.StatusConflict,
			wantField:  "name",
		},
	}
}

// calendarContentValidationCases answers the refused update, entry, and
// assignment scenarios against the imported Advent calendar.
func calendarContentValidationCases(adventID string) []calendarValidationCase {
	return []calendarValidationCase{
		{
			name:       "update unknown calendar",
			method:     http.MethodPut,
			path:       "/api/v1/calendars/no-such-id",
			body:       `{"name":"Summer","type":"standard","startDate":"2026-07-01","endDate":"2026-07-14"}`,
			wantStatus: http.StatusNotFound,
			wantField:  "",
		},
		{
			name:       "update unknown type",
			method:     http.MethodPut,
			path:       "/api/v1/calendars/" + adventID,
			body:       `{"name":"Summer","type":"bogus","startDate":"2026-07-01","endDate":"2026-07-14"}`,
			wantStatus: http.StatusBadRequest,
			wantField:  "type",
		},
		{
			name:       "entry unknown media",
			method:     http.MethodPost,
			path:       "/api/v1/calendars/" + adventID + "/entries/2025-12-24",
			body:       `{"mediaId":"missing","message":"x"}`,
			wantStatus: http.StatusBadRequest,
			wantField:  "mediaId",
		},
		{
			name:       "assignment unknown media",
			method:     http.MethodPut,
			path:       "/api/v1/calendars/" + adventID + "/assignments",
			body:       `{"assignments":{"2025-12-24":"missing"}}`,
			wantStatus: http.StatusBadRequest,
			wantField:  "media",
		},
		{
			name:       "bad entry date",
			method:     http.MethodPost,
			path:       "/api/v1/calendars/" + adventID + "/entries/not-a-date",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantField:  "date",
		},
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

	cases := append(calendarCreateValidationCases(item.ID), calendarContentValidationCases(adventID)...)

	for _, test := range cases {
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
	api := calendarAPI{t: t, handler: handler}

	var created calendarItem
	rec := api.jsonRequest(http.MethodPost, "/api/v1/calendars",
		`{"name":"Winter","type":"advent","startDate":"2026-12-01","endDate":"2026-12-24"}`,
		http.StatusCreated, &created)

	assertNoActiveFlag(t, rec.Body.String())

	if created.Type != database.CalendarTypeAdvent {
		t.Fatalf("created calendar type = %q, want %q", created.Type, database.CalendarTypeAdvent)
	}

	a := boardCalendarAlarm(created.ID)
	if err := db.AlarmRepository.Create(context.Background(), a); err != nil {
		t.Fatalf("create alarm: %v", err)
	}

	winter := calendarListItemByName(t, calendarListGET(t, handler), "Winter")
	if winter.ID != created.ID {
		t.Fatalf("listed calendar = %+v, want the created calendar", winter)
	}

	if winter.Type != database.CalendarTypeAdvent {
		t.Errorf("listed type = %q, want %q", winter.Type, database.CalendarTypeAdvent)
	}
	assertReferencingAlarm(t, winter.Alarms, a.ID, a.Name)

	var detail calendarDetailResponse
	rec = api.jsonRequest(http.MethodGet, "/api/v1/calendars/"+created.ID, "",
		http.StatusOK, &detail)

	assertNoActiveFlag(t, rec.Body.String())

	if detail.Type != database.CalendarTypeAdvent {
		t.Errorf("detail type = %q, want %q", detail.Type, database.CalendarTypeAdvent)
	}
	assertReferencingAlarm(t, detail.Alarms, a.ID, a.Name)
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
	api := calendarAPI{t: t, handler: handler}

	listing := calendarListGET(t, handler)
	if len(listing.Items) != 1 {
		t.Fatalf("listing = %+v, want the imported Advent calendar", listing.Items)
	}

	adventID := listing.Items[0].ID

	item := insertCalendarTestMedia(t, db, "santa.jpg")

	summer := createCalendarRow(t, db, database.CalendarDraft{
		Name:      "Summer",
		Type:      "standard",
		StartDate: "2026-07-01",
		EndDate:   "2026-07-14",
		Pool:      []string{item.ID},
	})

	api.jsonRequest(http.MethodDelete, "/api/v1/calendars/"+summer.ID, "",
		http.StatusNoContent, nil)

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

	api.jsonRequest(http.MethodDelete, "/api/v1/calendars/no-such-id", "",
		http.StatusNotFound, nil)

	// Activation is gone from the router: the activate path answers 404.
	api.jsonRequest(http.MethodPost, "/api/v1/calendars/"+adventID+"/activate", "",
		http.StatusNotFound, nil)

	// A calendar an alarm references refuses the delete: the answer is
	// 409 naming the alarm, and the calendar stays.
	a := boardCalendarAlarm(adventID)
	if err := db.AlarmRepository.Create(context.Background(), a); err != nil {
		t.Fatalf("create alarm: %v", err)
	}

	rec := api.jsonRequest(http.MethodDelete, "/api/v1/calendars/"+adventID, "",
		http.StatusConflict, nil)
	if !strings.Contains(rec.Body.String(), "morning board") {
		t.Errorf("delete refusal does not name the alarm: %s", rec.Body)
	}

	listing = calendarListGET(t, handler)
	if len(listing.Items) != 1 || listing.Items[0].ID != adventID {
		t.Fatalf("listing after refused delete = %+v, want the calendar kept", listing.Items)
	}
}

func TestCalendarEntriesAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)
	api := calendarAPI{t: t, handler: handler}

	itemA := insertCalendarTestMedia(t, db, "a.jpg")
	itemB := insertCalendarTestMedia(t, db, "b.jpg")

	calendarA := createCalendarRow(t, db, database.CalendarDraft{
		Name:      "A",
		Type:      "standard",
		StartDate: "2025-12-01",
		EndDate:   "2025-12-24",
		Pool:      []string{itemA.ID},
	})
	calendarB := createCalendarRow(t, db, database.CalendarDraft{
		Name:      "B",
		Type:      "standard",
		StartDate: "2025-12-01",
		EndDate:   "2025-12-24",
		Pool:      []string{itemB.ID},
	})

	var entry calendarEntryView
	api.jsonRequest(http.MethodPost,
		"/api/v1/calendars/"+calendarA.ID+"/entries/2025-12-24",
		fmt.Sprintf(`{"mediaId":%q,"message":"midwinter"}`, itemA.ID),
		http.StatusOK, &entry)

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
	api.jsonRequest(http.MethodDelete,
		"/api/v1/calendars/"+calendarA.ID+"/entries/2025-12-24", "",
		http.StatusNoContent, nil)

	day = calendarDayGET(t, handler, calendarA.ID, "2025-12-24")
	if day.Entry != nil {
		t.Errorf("day entry = %+v, want none after delete", day.Entry)
	}

	api.jsonRequest(http.MethodDelete,
		"/api/v1/calendars/"+calendarA.ID+"/entries/2025-12-24", "",
		http.StatusNotFound, nil)
}

func TestCalendarAssignmentsAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)
	api := calendarAPI{t: t, handler: handler}

	itemA := insertCalendarTestMedia(t, db, "a.jpg")
	itemB := insertCalendarTestMedia(t, db, "b.jpg")

	calendarA := createCalendarRow(t, db, database.CalendarDraft{
		Name:      "A",
		Type:      "standard",
		StartDate: "2025-12-01",
		EndDate:   "2025-12-24",
		Pool:      []string{itemA.ID},
	})
	calendarB := createCalendarRow(t, db, database.CalendarDraft{
		Name:      "B",
		Type:      "standard",
		StartDate: "2025-12-01",
		EndDate:   "2025-12-24",
		Pool:      []string{itemB.ID},
	})

	// Pin and remove an entry so the day later falls back to the
	// assignment.
	api.jsonRequest(http.MethodPost,
		"/api/v1/calendars/"+calendarA.ID+"/entries/2025-12-24",
		fmt.Sprintf(`{"mediaId":%q,"message":"midwinter"}`, itemA.ID),
		http.StatusOK, nil)
	api.jsonRequest(http.MethodDelete,
		"/api/v1/calendars/"+calendarA.ID+"/entries/2025-12-24", "",
		http.StatusNoContent, nil)

	// The assignment swap replaces the addressed calendar's set.
	var swapped calendarAssignmentsResponse
	api.jsonRequest(http.MethodPut,
		"/api/v1/calendars/"+calendarA.ID+"/assignments",
		fmt.Sprintf(`{"assignments":{"2025-12-24":%q}}`, itemA.ID),
		http.StatusOK, &swapped)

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
	day := calendarDayGET(t, handler, calendarA.ID, "2025-12-24")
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
	api := calendarAPI{t: t, handler: handler}

	itemA := insertCalendarTestMedia(t, db, "a.jpg")
	itemB := insertCalendarTestMedia(t, db, "b.jpg")

	cal := createCalendarRow(t, db, database.CalendarDraft{
		Name:      "A",
		Type:      "standard",
		StartDate: "2025-12-01",
		EndDate:   "2025-12-24",
		Pool:      []string{itemA.ID, itemB.ID},
	})

	day := calendarDayGET(t, handler, cal.ID, "2025-12-10")
	if !day.Available {
		t.Fatal("day available = false, want true inside the range")
	}
	assertWouldDraw(t, day, "2025-12-10", itemA.ID, itemB.ID)

	// The would-draw answer records nothing.
	listed := calendarAssignmentsGET(t, handler, cal.ID)
	if len(listed.Assignments) != 0 {
		t.Fatalf("assignments = %+v, want none: the would-draw must not record", listed.Assignments)
	}

	// A pinned entry replaces the would-draw.
	api.jsonRequest(http.MethodPost,
		"/api/v1/calendars/"+cal.ID+"/entries/2025-12-11",
		fmt.Sprintf(`{"mediaId":%q,"message":"midwinter"}`, itemA.ID),
		http.StatusOK, nil)

	day = calendarDayGET(t, handler, cal.ID, "2025-12-11")
	if day.Entry == nil {
		t.Fatal("day entry = nil, want the pinned entry")
	}
	assertNoWouldDraw(t, day, "under a pinned entry")

	// A recorded assignment replaces the would-draw.
	api.jsonRequest(http.MethodPut,
		"/api/v1/calendars/"+cal.ID+"/assignments",
		fmt.Sprintf(`{"assignments":{"2025-12-12":%q}}`, itemB.ID),
		http.StatusOK, nil)

	day = calendarDayGET(t, handler, cal.ID, "2025-12-12")
	if day.Assignment == nil || day.Assignment.MediaID != itemB.ID {
		t.Fatalf("day assignment = %+v, want the recorded assignment", day.Assignment)
	}
	assertNoWouldDraw(t, day, "under an assignment")

	// An out-of-range date carries no would-draw.
	outOfDay := calendarDayGET(t, handler, cal.ID, "2026-01-05")
	if outOfDay.Available {
		t.Error("out-of-range day available = true, want false")
	}
	assertNoWouldDraw(t, outOfDay, "for an out-of-range date")
}

// The random proposal answers the calendar's date-to-media mapping
// without recording anything: the recorded assignments stay untouched,
// and an unknown calendar answers 404.
func TestCalendarRandomProposalsAPI(t *testing.T) {
	handler, db, _ := newCalendarTestAPI(t)
	api := calendarAPI{t: t, handler: handler}

	itemA := insertCalendarTestMedia(t, db, "a.jpg")
	itemB := insertCalendarTestMedia(t, db, "b.jpg")

	cal := createCalendarRow(t, db, database.CalendarDraft{
		Name:      "A",
		Type:      "advent",
		StartDate: "2025-12-01",
		EndDate:   "2025-12-02",
		Pool:      []string{itemA.ID, itemB.ID},
	})

	var proposal calendarAssignmentsResponse
	api.jsonRequest(http.MethodPost,
		"/api/v1/calendars/"+cal.ID+"/assignments/random", "",
		http.StatusOK, &proposal)

	if len(proposal.Assignments) != 2 {
		t.Fatalf("proposal = %+v, want one entry per in-range date", proposal.Assignments)
	}
	assertProposalDraw(t, proposal.Assignments, []string{"2025-12-01", "2025-12-02"}, itemA.ID, itemB.ID)

	// The proposal records nothing.
	listed := calendarAssignmentsGET(t, handler, cal.ID)
	if len(listed.Assignments) != 0 {
		t.Fatalf("assignments = %+v, want none: the proposal must not record", listed.Assignments)
	}

	// A recorded assignment survives the proposal untouched.
	api.jsonRequest(http.MethodPut,
		"/api/v1/calendars/"+cal.ID+"/assignments",
		fmt.Sprintf(`{"assignments":{"2025-12-01":%q}}`, itemB.ID),
		http.StatusOK, nil)

	api.jsonRequest(http.MethodPost,
		"/api/v1/calendars/"+cal.ID+"/assignments/random", "",
		http.StatusOK, nil)

	listed = calendarAssignmentsGET(t, handler, cal.ID)
	if len(listed.Assignments) != 1 || listed.Assignments[0].Date != "2025-12-01" || listed.Assignments[0].MediaID != itemB.ID {
		t.Fatalf("assignments = %+v, want the one recorded entry unchanged", listed.Assignments)
	}

	api.jsonRequest(http.MethodPost,
		"/api/v1/calendars/does-not-exist/assignments/random", "",
		http.StatusNotFound, nil)
}

// assertWouldDraw checks the day view's transient draw: present, on the
// wanted date, and carrying one of the pool items.
func assertWouldDraw(t *testing.T, day calendarDayResponse, wantDate string, pool ...string) {
	t.Helper()

	if day.WouldDraw == nil {
		t.Fatal("day would-draw = nil, want the draw's media")
	}
	if day.WouldDraw.Date != wantDate {
		t.Errorf("would-draw date = %q, want %s", day.WouldDraw.Date, wantDate)
	}
	if !slices.Contains(pool, day.WouldDraw.MediaID) {
		t.Errorf("would-draw media = %q, want a pool item", day.WouldDraw.MediaID)
	}
}

// assertNoWouldDraw checks the day view carries no transient draw.
func assertNoWouldDraw(t *testing.T, day calendarDayResponse, want string) {
	t.Helper()

	if day.WouldDraw != nil {
		t.Errorf("day would-draw = %+v, want none %s", day.WouldDraw, want)
	}
}

// assertProposalDraw checks the random proposal: every assignment sits
// on an in-range date drawn once, and carries a pool item drawn at most
// once.
func assertProposalDraw(t *testing.T, assignments []calendarAssignmentView, wantDates []string, pool ...string) {
	t.Helper()

	seenDates := map[string]bool{}
	seenMedia := map[string]bool{}
	for _, assignment := range assignments {
		if !slices.Contains(wantDates, assignment.Date) {
			t.Errorf("proposal date %q outside the calendar's range", assignment.Date)
		}
		if seenDates[assignment.Date] {
			t.Errorf("proposal date %q repeated", assignment.Date)
		}
		seenDates[assignment.Date] = true

		if !slices.Contains(pool, assignment.MediaID) {
			t.Errorf("proposal media %q outside the pool", assignment.MediaID)
		}
		if seenMedia[assignment.MediaID] {
			t.Errorf("proposal media %q drawn twice", assignment.MediaID)
		}
		seenMedia[assignment.MediaID] = true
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
