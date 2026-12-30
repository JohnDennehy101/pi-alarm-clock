package api

import (
	"log"
	"net/http"
)

func (a *API) listDevices(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.devices.List())
}

func (a *API) revokeDevice(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if !a.devices.Revoke(id) {
		writeError(w, http.StatusNotFound, "unknown device")
		return
	}

	// #nosec G706 -- id is logged with %q (escaped); the context device
	// ID is a server-generated newID() hex string set by the auth
	// middleware.
	log.Printf("device %q revoked by %s", id, deviceIDFromContext(r.Context()))

	writeJSON(w, http.StatusOK, messageResponse{Message: "device revoked"})
}
