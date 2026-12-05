package api

import (
	"errors"
	"net/http"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

func (a *API) listAlarms(w http.ResponseWriter, r *http.Request) {
	alarms, err := a.services.Alarm.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"alarms": alarms,
	})
}

func (a *API) createAlarm(w http.ResponseWriter, r *http.Request) {
	var alarmRequest alarm.Alarm

	if err := decodeJSON(w, r, &alarmRequest); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := a.services.Alarm.Create(r.Context(), &alarmRequest); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"alarm": alarmRequest,
	})
}

func (a *API) getAlarm(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	alarmResponse, err := a.services.Alarm.Get(r.Context(), id)
	if err != nil {
		writeAlarmError(w, err, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"alarm": alarmResponse,
	})
}

func (a *API) updateAlarm(w http.ResponseWriter, r *http.Request) {
	var alarmRequest alarm.Alarm

	if err := decodeJSON(w, r, &alarmRequest); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	alarmRequest.ID = r.PathValue("id")

	if err := a.services.Alarm.Update(r.Context(), &alarmRequest); err != nil {
		writeAlarmError(w, err, http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"alarm": alarmRequest,
	})
}

func (a *API) deleteAlarm(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := a.services.Alarm.Delete(r.Context(), id); err != nil {
		writeAlarmError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeAlarmError(w http.ResponseWriter, err error, fallbackStatus int) {
	if errors.Is(err, alarm.ErrNotFound) {
		writeError(w, http.StatusNotFound, "alarm not found")
		return
	}

	writeError(w, fallbackStatus, err.Error())
}
