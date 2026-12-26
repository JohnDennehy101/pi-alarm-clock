package api

import (
	"errors"
	"net/http"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasaapp"
)

// kasaPlugResponse is the wire shape of a discovered plug: the
// service's cache of internal/kasa.Plug values, tagged for JSON so
// the device API keeps its camelCase field names.
type kasaPlugResponse struct {
	ID    string `json:"id"`
	Alias string `json:"alias"`
	Model string `json:"model"`
	IP    string `json:"ip"`
	On    bool   `json:"on"`
}

func (a *API) getKasa(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.services.Kasa.Status())
}

func (a *API) connectKasa(w http.ResponseWriter, r *http.Request) {
	if err := a.services.Kasa.Discover(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, a.services.Kasa.Status())
}

func (a *API) getKasaPlugs(w http.ResponseWriter, r *http.Request) {
	plugs := a.services.Kasa.Plugs()

	response := make([]kasaPlugResponse, len(plugs))
	for i, plug := range plugs {
		response[i] = kasaPlugResponse{
			ID:    plug.ID,
			Alias: plug.Alias,
			Model: plug.Model,
			IP:    plug.IP,
			On:    plug.On,
		}
	}

	writeJSON(w, http.StatusOK, response)
}

func (a *API) turnKasaPlugOn(w http.ResponseWriter, r *http.Request) {
	a.switchKasaPlug(w, r, true)
}

func (a *API) turnKasaPlugOff(w http.ResponseWriter, r *http.Request) {
	a.switchKasaPlug(w, r, false)
}

// switchKasaPlug is the shared body of the on and off handlers: it
// decodes the plug ID from the request body, dispatches to the
// service, and maps an unknown plug to a 404 (the service wraps
// ErrKasaPlugNotFound) with other failures to a 503, matching the Hue
// handlers' use of 503 for unreachable devices.
func (a *API) switchKasaPlug(
	w http.ResponseWriter,
	r *http.Request,
	on bool,
) {
	var request struct {
		PlugID string `json:"plugId"`
	}

	if !decodeBody(w, r, &request) {
		return
	}

	if request.PlugID == "" {
		writeError(w, http.StatusBadRequest, "plugId is required")
		return
	}

	var err error
	if on {
		err = a.services.Kasa.SwitchOn(r.Context(), request.PlugID)
	} else {
		err = a.services.Kasa.SwitchOff(r.Context(), request.PlugID)
	}

	if err != nil {
		if errors.Is(err, kasaapp.ErrKasaPlugNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	message := "Plug switched off"
	if on {
		message = "Plug switched on"
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": message,
		"plugId":  request.PlugID,
	})
}
