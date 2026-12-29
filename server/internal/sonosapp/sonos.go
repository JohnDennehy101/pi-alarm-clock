package sonosapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/files"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonos"
)

const sonosDiscoveryAttempts = 2

// sonosClient is the speaker-control surface the Sonos service needs
// from the internal/sonos adapter: playback control and volume read
// and write. The service depends on this interface instead of the
// concrete adapter so service tests run without hardware; in
// production the real *sonos.Client satisfies it (asserted below).
type sonosClient interface {
	PlayURI(ctx context.Context, uri string, metadata string) error
	PlayRadioStation(ctx context.Context, name string) error
	GetRadioStations(ctx context.Context) ([]sonos.RadioStation, error)
	SetVolume(ctx context.Context, volume int) error
	GetVolume(ctx context.Context) (int, error)
	Stop(ctx context.Context) error
}

// Compile-time check that the real adapter satisfies the interface.
var _ sonosClient = (*sonos.Client)(nil)

type SonosService struct {
	mu sync.Mutex

	speakers          []sonos.Speaker
	client            sonosClient
	selectedSpeakerID string
	available         bool
	lastError         string
	persistPath       string
}

type persistedSpeakerSelection struct {
	SpeakerID string `json:"speakerId"`
	Name      string `json:"name,omitempty"`
	IP        string `json:"ip"`
}

type SonosStatus struct {
	Available         bool   `json:"available"`
	Connected         bool   `json:"connected"`
	SelectedSpeakerID string `json:"selectedSpeakerId,omitempty"`
	Error             string `json:"error,omitempty"`
}

func NewSonosService(persistPath string) *SonosService {
	return &SonosService{
		persistPath: persistPath,
	}
}

// NewSonosServiceWithClient returns a service whose speaker client is
// already set, mirroring NewKasaService's injected client so tests can
// run without hardware. Production code uses NewSonosService and
// connects through discovery.
func NewSonosServiceWithClient(
	persistPath string,
	client sonosClient,
) *SonosService {
	return &SonosService{
		persistPath: persistPath,
		client:      client,
	}
}

// connectedClient answers the connected speaker client, or an error
// when no speaker is connected.
func (s *SonosService) connectedClient() (sonosClient, error) {
	s.mu.Lock()
	client := s.client
	s.mu.Unlock()

	if client == nil {
		return nil, fmt.Errorf("no Sonos speaker connected")
	}

	return client, nil
}

// callThrough resolves a client and runs one call through it,
// answering the resolution error when no client is available. The
// call closure captures the caller's context and arguments.
func callThrough[C any](
	resolve func() (C, error),
	call func(C) error,
) error {
	client, err := resolve()
	if err != nil {
		return err
	}

	return call(client)
}

// callThrough1 is callThrough for a method with one argument, passed
// as a method expression.
func callThrough1[C, A any](
	resolve func() (C, error),
	ctx context.Context,
	arg A,
	call func(C, context.Context, A) error,
) error {
	return callThrough(resolve, func(c C) error { return call(c, ctx, arg) })
}

// callThrough2 is callThrough for a method with two arguments, passed
// as a method expression.
func callThrough2[C, A, B any](
	resolve func() (C, error),
	ctx context.Context,
	a A,
	b B,
	call func(C, context.Context, A, B) error,
) error {
	return callThrough(resolve, func(c C) error { return call(c, ctx, a, b) })
}

// callThroughValue is callThrough for a method that answers a value,
// passed as a method expression; the zero value is answered alongside
// a resolution error.
func callThroughValue[C, R any](
	resolve func() (C, error),
	ctx context.Context,
	call func(C, context.Context) (R, error),
) (R, error) {
	var result R

	err := callThrough(resolve, func(c C) error {
		var err error
		result, err = call(c, ctx)
		return err
	})

	return result, err
}

func (s *SonosService) Discover(
	ctx context.Context,
) ([]sonos.Speaker, error) {
	speakers, err := sonos.DiscoverSpeakers(ctx)
	if err != nil {
		s.mu.Lock()
		s.lastError = err.Error()
		s.mu.Unlock()

		return nil, fmt.Errorf("discovering speakers: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.speakers = speakers
	s.available = true
	s.lastError = ""

	return append([]sonos.Speaker(nil), speakers...), nil
}

func (s *SonosService) Speakers() []sonos.Speaker {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]sonos.Speaker(nil), s.speakers...)
}

func (s *SonosService) Connect(
	ctx context.Context,
	speakerID string,
) error {
	s.mu.Lock()

	var selected *sonos.Speaker

	for i := range s.speakers {
		if s.speakers[i].ID == speakerID {
			speaker := s.speakers[i]
			selected = &speaker
			break
		}
	}

	s.mu.Unlock()

	if selected == nil {
		return fmt.Errorf("sonos speaker %q not found", speakerID)
	}

	client, err := sonos.NewClient(ctx, selected.IP)
	if err != nil {
		return fmt.Errorf("connecting to %s: %w", selected.Name, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.client = client
	s.selectedSpeakerID = selected.ID
	s.lastError = ""

	s.persistSelection(*selected)

	return nil
}

// DiscoverWithRetries retries discovery a few times before giving up.
func (s *SonosService) DiscoverWithRetries(
	ctx context.Context,
	attempts int,
) error {
	var err error

	for attempt := 1; attempt <= attempts; attempt++ {
		if _, err = s.Discover(ctx); err == nil {
			return nil
		}

		if attempt < attempts {
			select {
			case <-ctx.Done():
				return ctx.Err()

			case <-time.After(3 * time.Second):
			}
		}
	}

	return err
}

func (s *SonosService) Restore(ctx context.Context) error {
	persisted := s.readPersistedSelection()

	if persisted == nil {
		return s.DiscoverWithRetries(ctx, sonosDiscoveryAttempts)
	}

	client, err := sonos.NewClient(ctx, persisted.IP)
	if err == nil {
		s.mu.Lock()
		s.client = client
		s.selectedSpeakerID = persisted.SpeakerID
		s.available = true
		s.lastError = ""
		s.mu.Unlock()

		if listErr := s.DiscoverWithRetries(ctx, 1); listErr != nil {
			log.Printf("Sonos: refreshing speaker list failed: %v", listErr)
		}

		return nil
	}

	if err := s.DiscoverWithRetries(ctx, sonosDiscoveryAttempts); err != nil {
		return err
	}

	return s.Connect(ctx, persisted.SpeakerID)
}

func (s *SonosService) readPersistedSelection() *persistedSpeakerSelection {
	if s.persistPath == "" {
		return nil
	}

	data, err := os.ReadFile(s.persistPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("Sonos: reading persisted selection: %v", err)
		}

		return nil
	}

	var persisted persistedSpeakerSelection

	if err := json.Unmarshal(data, &persisted); err != nil {
		log.Printf("Sonos: parsing persisted selection: %v", err)
		return nil
	}

	if persisted.SpeakerID == "" || persisted.IP == "" {
		return nil
	}

	return &persisted
}

func (s *SonosService) persistSelection(speaker sonos.Speaker) {
	if s.persistPath == "" {
		return
	}

	data, err := json.Marshal(persistedSpeakerSelection{
		SpeakerID: speaker.ID,
		Name:      speaker.Name,
		IP:        speaker.IP,
	})
	if err != nil {
		log.Printf("Sonos: encoding persisted selection: %v", err)
		return
	}

	if err := files.WriteFileAtomic(s.persistPath, data, 0o600); err != nil {
		log.Printf("Sonos: saving persisted selection: %v", err)
	}
}

func (s *SonosService) SelectedSpeaker() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.selectedSpeakerID
}

func (s *SonosService) PlayURI(
	ctx context.Context,
	uri string,
	metadata string,
) error {
	return callThrough2(s.connectedClient, ctx, uri, metadata, sonosClient.PlayURI)
}

func (s *SonosService) PlayRadioStation(
	ctx context.Context,
	name string,
) error {
	return callThrough1(s.connectedClient, ctx, name, sonosClient.PlayRadioStation)
}

func (s *SonosService) GetRadioStations(
	ctx context.Context,
) ([]sonos.RadioStation, error) {
	return callThroughValue(s.connectedClient, ctx, sonosClient.GetRadioStations)
}

func (s *SonosService) SetVolume(
	ctx context.Context,
	volume int,
) error {
	return callThrough1(s.connectedClient, ctx, volume, sonosClient.SetVolume)
}

func (s *SonosService) GetVolume(ctx context.Context) (int, error) {
	return callThroughValue(s.connectedClient, ctx, sonosClient.GetVolume)
}

func (s *SonosService) Stop(ctx context.Context) error {
	return callThrough(s.connectedClient, func(c sonosClient) error { return c.Stop(ctx) })
}

func (s *SonosService) Status() SonosStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	return SonosStatus{
		Available:         s.available,
		Connected:         s.client != nil,
		SelectedSpeakerID: s.selectedSpeakerID,
		Error:             s.lastError,
	}
}

func (s *SonosService) Groups(
	ctx context.Context,
) ([]sonos.Group, error) {
	speakers := s.Speakers()

	groups, err := sonos.DiscoverGroups(ctx, speakers)
	if err != nil {
		return nil, fmt.Errorf("discovering Sonos groups: %w", err)
	}

	return groups, nil
}

func (s *SonosService) groupClient(
	ctx context.Context,
	groupID string,
) (*sonos.Client, sonos.Group, error) {
	speakers, group, err := s.groupDetails(ctx, groupID)
	if err != nil {
		return nil, sonos.Group{}, err
	}

	client, err := sonos.NewGroupClient(ctx, group, speakers)
	if err != nil {
		return nil, sonos.Group{}, fmt.Errorf(
			"creating client for group %q: %w",
			groupID,
			err,
		)
	}

	return client, group, nil
}

// groupClientOnly answers the group's client, dropping the group, so
// group wrappers can resolve through the callThrough helpers.
func (s *SonosService) groupClientOnly(
	ctx context.Context,
	groupID string,
) (*sonos.Client, error) {
	client, _, err := s.groupClient(ctx, groupID)
	return client, err
}

func (s *SonosService) groupDetails(
	ctx context.Context,
	groupID string,
) ([]sonos.Speaker, sonos.Group, error) {
	speakers := s.Speakers()

	if len(speakers) == 0 {
		return nil, sonos.Group{}, fmt.Errorf(
			"no speakers discovered; discover speakers first",
		)
	}

	groups, err := sonos.DiscoverGroups(ctx, speakers)
	if err != nil {
		return nil, sonos.Group{}, fmt.Errorf(
			"discovering Sonos groups: %w",
			err,
		)
	}

	for _, group := range groups {
		if group.ID == groupID {
			return speakers, group, nil
		}
	}

	return nil, sonos.Group{}, fmt.Errorf(
		"sonos group %q not found",
		groupID,
	)
}

func (s *SonosService) PlayGroupURI(
	ctx context.Context,
	groupID string,
	uri string,
	metadata string,
) error {
	resolve := func() (*sonos.Client, error) { return s.groupClientOnly(ctx, groupID) }
	return callThrough2(resolve, ctx, uri, metadata, (*sonos.Client).PlayURI)
}

func (s *SonosService) PlayGroupRadioStation(
	ctx context.Context,
	groupID string,
	name string,
) error {
	resolve := func() (*sonos.Client, error) { return s.groupClientOnly(ctx, groupID) }
	return callThrough1(resolve, ctx, name, (*sonos.Client).PlayRadioStation)
}

func (s *SonosService) GetGroupRadioStations(
	ctx context.Context,
	groupID string,
) ([]sonos.RadioStation, error) {
	resolve := func() (*sonos.Client, error) { return s.groupClientOnly(ctx, groupID) }
	return callThroughValue(resolve, ctx, (*sonos.Client).GetRadioStations)
}

func (s *SonosService) StopGroup(
	ctx context.Context,
	groupID string,
) error {
	resolve := func() (*sonos.Client, error) { return s.groupClientOnly(ctx, groupID) }
	return callThrough(resolve, func(c *sonos.Client) error { return c.Stop(ctx) })
}

func (s *SonosService) SetGroupVolume(
	ctx context.Context,
	groupID string,
	volume int,
) error {
	if volume < 0 || volume > 100 {
		return fmt.Errorf("volume must be between 0 and 100")
	}

	speakers, group, err := s.groupDetails(ctx, groupID)
	if err != nil {
		return err
	}

	if len(group.Members) == 0 {
		return fmt.Errorf("sonos group %q has no members", groupID)
	}

	for _, member := range group.Members {
		if err := setMemberVolume(ctx, speakers, member, volume); err != nil {
			return err
		}
	}

	return nil
}

// setMemberVolume connects to one group member and sets its volume,
// wrapping each failure with the member's name.
func setMemberVolume(
	ctx context.Context,
	speakers []sonos.Speaker,
	member sonos.GroupMember,
	volume int,
) error {
	speaker, err := sonos.FindSpeaker(speakers, member.SpeakerID)
	if err != nil {
		return fmt.Errorf(
			"finding group member %q: %w",
			member.Name,
			err,
		)
	}

	client, err := sonos.NewClient(ctx, speaker.IP)
	if err != nil {
		return fmt.Errorf(
			"connecting to group member %q: %w",
			member.Name,
			err,
		)
	}

	if err := client.SetVolume(ctx, volume); err != nil {
		return fmt.Errorf(
			"setting volume for group member %q: %w",
			member.Name,
			err,
		)
	}

	return nil
}

func (s *SonosService) PlaySpeakerURI(
	ctx context.Context,
	speakerID string,
	uri string,
	metadata string,
) error {
	resolve := func() (*sonos.Client, error) { return s.speakerClient(ctx, speakerID) }
	return callThrough2(resolve, ctx, uri, metadata, (*sonos.Client).PlayURI)
}

func (s *SonosService) PlaySpeakerRadioStation(
	ctx context.Context,
	speakerID string,
	name string,
) error {
	resolve := func() (*sonos.Client, error) { return s.speakerClient(ctx, speakerID) }
	return callThrough1(resolve, ctx, name, (*sonos.Client).PlayRadioStation)
}

func (s *SonosService) SetSpeakerVolume(
	ctx context.Context,
	speakerID string,
	volume int,
) error {
	resolve := func() (*sonos.Client, error) { return s.speakerClient(ctx, speakerID) }
	return callThrough1(resolve, ctx, volume, (*sonos.Client).SetVolume)
}

func (s *SonosService) SetTargetVolume(
	ctx context.Context,
	target alarm.SonosTarget,
	volume int,
) error {
	switch target.Type {
	case alarm.TargetSpeaker:
		return s.SetSpeakerVolume(ctx, target.ID, volume)

	case alarm.TargetGroup:
		return s.SetGroupVolume(ctx, target.ID, volume)

	default:
		return fmt.Errorf("unsupported Sonos target type %q", target.Type)
	}
}

// gradualVolumeSteps is the number of writes a gradual volume ramp
// makes between its start and target volumes.
const gradualVolumeSteps = 10

func (s *SonosService) RunGradualVolume(
	ctx context.Context,
	params alarmapp.GradualVolumeParams,
) error {
	stepDelay, err := validateGradualVolume(params)
	if err != nil {
		return err
	}

	for step := 1; step <= gradualVolumeSteps; step++ {
		if err := waitVolumeStep(ctx, stepDelay); err != nil {
			return err
		}

		volume := params.StartVolume +
			(params.TargetVolume-params.StartVolume)*step/gradualVolumeSteps

		if err := s.SetTargetVolume(ctx, params.Target, volume); err != nil {
			return fmt.Errorf(
				"setting Sonos volume to %d%%: %w",
				volume,
				err,
			)
		}
	}

	return nil
}

// validateGradualVolume checks the ramp's volumes and duration and
// answers the delay between steps.
func validateGradualVolume(
	params alarmapp.GradualVolumeParams,
) (time.Duration, error) {
	if params.StartVolume < 0 || params.StartVolume > 100 {
		return 0, fmt.Errorf("start volume must be between 0 and 100")
	}

	if params.TargetVolume < 0 || params.TargetVolume > 100 {
		return 0, fmt.Errorf("volume must be between 0 and 100")
	}

	if params.Duration <= 0 {
		return 0, fmt.Errorf("volume duration must be greater than zero")
	}

	stepDelay := params.Duration / gradualVolumeSteps
	if stepDelay <= 0 {
		return 0, fmt.Errorf("volume duration is too short")
	}

	return stepDelay, nil
}

// waitVolumeStep pauses between ramp steps, answering the context's
// error when the ramp is cancelled mid-wait.
func waitVolumeStep(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (s *SonosService) speakerClient(
	ctx context.Context,
	speakerID string,
) (*sonos.Client, error) {
	speakers := s.Speakers()

	speaker, err := sonos.FindSpeaker(speakers, speakerID)
	if err != nil {
		return nil, fmt.Errorf("finding speaker %q: %w", speakerID, err)
	}

	client, err := sonos.NewClient(ctx, speaker.IP)
	if err != nil {
		return nil, fmt.Errorf(
			"connecting to speaker %q: %w",
			speaker.Name,
			err,
		)
	}

	return client, nil
}
