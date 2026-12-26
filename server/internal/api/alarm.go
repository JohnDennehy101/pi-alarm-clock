package api

import (
	"net/http"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

func (a *API) listAlarms(w http.ResponseWriter, r *http.Request) {
	alarms, err := a.services.Alarm.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, listAlarmsResponse{Alarms: alarms})
}

func (a *API) createAlarm(w http.ResponseWriter, r *http.Request) {
	var alarmRequest alarm.Alarm

	if !decodeBody(w, r, &alarmRequest) {
		return
	}

	if err := a.services.Alarm.Create(r.Context(), &alarmRequest); err != nil {
		writeAlarmError(w, err, http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, alarmResponse{Alarm: alarmRequest})
}

func (a *API) getAlarm(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	alarmResult, err := a.services.Alarm.Get(r.Context(), id)
	if err != nil {
		writeAlarmError(w, err, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, alarmResponse{Alarm: *alarmResult})
}

func (a *API) updateAlarm(w http.ResponseWriter, r *http.Request) {
	var alarmRequest alarm.Alarm

	if !decodeBody(w, r, &alarmRequest) {
		return
	}

	alarmRequest.ID = r.PathValue("id")

	if err := a.services.Alarm.Update(r.Context(), &alarmRequest); err != nil {
		writeAlarmError(w, err, http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, alarmResponse{Alarm: alarmRequest})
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
	writeMappedError(w, err, []errorMapping{
		{err: alarm.ErrNotFound, status: http.StatusNotFound, message: "alarm not found"},
	}, fallbackStatus, "")
}
