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
	var request alarmRequest

	if !decodeBody(w, r, &request) {
		return
	}

	al := request.toDomain()

	if err := a.services.Alarm.Create(r.Context(), &al); err != nil {
		writeAlarmError(w, err, http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, alarmResponse{Alarm: al})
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
	var request alarmRequest

	if !decodeBody(w, r, &request) {
		return
	}

	al := request.toDomain()
	al.ID = r.PathValue("id")

	if err := a.services.Alarm.Update(r.Context(), &al); err != nil {
		writeAlarmError(w, err, http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, alarmResponse{Alarm: al})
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
	writeMappedError(w, err, errorTranslation{
		mappings: []errorMapping{
			{err: alarm.ErrNotFound, status: http.StatusNotFound, message: "alarm not found"},
		},
		fallbackStatus: fallbackStatus,
	})
}
