package app

import (
	"errors"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hueapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasaapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonosapp"
)

// boardPresetStoreAdapter bridges *database.BoardPresetRepository to the
// alarmapp.BoardPresetStore port.
type boardPresetStoreAdapter struct {
	repo *database.BoardPresetRepository
}

// NewBoardPresetStorePort adapts a concrete BoardPresetRepository to the
// alarmapp.BoardPresetStore port. Returns nil for a nil repository.
func NewBoardPresetStorePort(repo *database.BoardPresetRepository) alarmapp.BoardPresetStore {
	if repo == nil {
		return nil
	}

	return &boardPresetStoreAdapter{repo: repo}
}

func (a *boardPresetStoreAdapter) Get(name string) (alarmapp.BoardPreset, error) {
	preset, err := a.repo.Get(name)
	if err != nil {
		if errors.Is(err, database.ErrBoardPresetNotFound) {
			return alarmapp.BoardPreset{}, alarmapp.ErrBoardPresetNotFound
		}

		return alarmapp.BoardPreset{}, err
	}

	return alarmapp.BoardPreset{Name: preset.Name}, nil
}

// calendarStoreAdapter bridges *database.CalendarRepository to the
// alarmapp.CalendarStore port.
type calendarStoreAdapter struct {
	repo *database.CalendarRepository
}

// NewCalendarStorePort adapts a concrete CalendarRepository to the
// alarmapp.CalendarStore port. Returns nil for a nil repository.
func NewCalendarStorePort(repo *database.CalendarRepository) alarmapp.CalendarStore {
	if repo == nil {
		return nil
	}

	return &calendarStoreAdapter{repo: repo}
}

func (a *calendarStoreAdapter) Get(id string) (alarmapp.Calendar, error) {
	cal, err := a.repo.Get(id)
	if err != nil {
		if errors.Is(err, database.ErrCalendarNotFound) {
			return alarmapp.Calendar{}, alarmapp.ErrCalendarNotFound
		}

		return alarmapp.Calendar{}, err
	}

	return alarmapp.Calendar{ID: cal.ID}, nil
}

// The device service adapters rely on structural typing: the concrete
// *sonosapp.SonosService, *hueapp.HueService, *kasaapp.KasaService, and
// *chromecastapp.ChromecastService types already satisfy the alarmapp port interfaces. These constructor
// helpers handle the nil case, returning a nil interface when the concrete
// service is nil so the executor's nil checks work correctly.

// NewSonosPlayerPort adapts a *sonosapp.SonosService to the
// alarmapp.SonosPlayer port. Returns nil for a nil service.
func NewSonosPlayerPort(svc *sonosapp.SonosService) alarmapp.SonosPlayer {
	if svc == nil {
		return nil
	}

	return svc
}

// NewHueLightingPort adapts a *hueapp.HueService to the alarmapp.HueLighting
// port. Returns nil for a nil service.
func NewHueLightingPort(svc *hueapp.HueService) alarmapp.HueLighting {
	if svc == nil {
		return nil
	}

	return svc
}

// NewKasaPlugControlPort adapts a *kasaapp.KasaService to the
// alarmapp.KasaPlugControl port. Returns nil for a nil service.
func NewKasaPlugControlPort(svc *kasaapp.KasaService) alarmapp.KasaPlugControl {
	if svc == nil {
		return nil
	}

	return svc
}

// NewChromecastBoardCastPort adapts a *chromecastapp.ChromecastService to the
// alarmapp.ChromecastBoardCast port. Returns nil for a nil service.
func NewChromecastBoardCastPort(svc *chromecastapp.ChromecastService) alarmapp.ChromecastBoardCast {
	if svc == nil {
		return nil
	}

	return svc
}
