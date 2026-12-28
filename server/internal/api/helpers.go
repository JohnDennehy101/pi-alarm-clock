package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		return
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

// writeInternalError logs the full error server-side and answers the
// client with a generic message, so internal details (SQL errors, file
// paths, network addresses) never reach the wire.
func writeInternalError(w http.ResponseWriter, err error) {
	log.Printf("internal error: %v", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}

// errorMapping pairs a sentinel error with the HTTP status it
// translates to. A non-empty message overrides the error's own text;
// an empty message uses err.Error(). Mappings are checked in order via
// errors.Is; the first match wins.
type errorMapping struct {
	err     error
	status  int
	message string
}

// errorTranslation groups the mappings and fallback that
// writeMappedError applies, so the function takes a single config
// value instead of a long parameter list.
type errorTranslation struct {
	mappings []errorMapping

	// fallbackStatus and fallbackMessage answer requests whose error
	// matches no mapping. An empty fallbackMessage uses the error's own
	// text, except on a 500 fallback, which answers a generic message.
	fallbackStatus  int
	fallbackMessage string
}

// writeMappedError translates err through the translation's mappings,
// writing the first match's status and message. When no mapping
// matches, it writes the fallback status with the fallback message (or
// the error's own message when the fallback message is empty and the
// status is not 500). For 500 fallbacks the full error is logged
// server-side and the client receives a generic message, so internal
// details never reach the wire.
func writeMappedError(
	w http.ResponseWriter,
	err error,
	translation errorTranslation,
) {
	for _, m := range translation.mappings {
		if errors.Is(err, m.err) {
			message := m.message
			if message == "" {
				message = err.Error()
			}

			writeError(w, m.status, message)
			return
		}
	}

	if translation.fallbackStatus == http.StatusInternalServerError && translation.fallbackMessage == "" {
		log.Printf("internal error: %v", err)
		writeError(w, translation.fallbackStatus, "internal error")
		return
	}

	message := err.Error()
	if translation.fallbackMessage != "" {
		message = translation.fallbackMessage
	}

	writeError(w, translation.fallbackStatus, message)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("invalid JSON request: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return fmt.Errorf("request must contain a single JSON value")
	}

	return nil
}

// decodeBody decodes the request body into destination, writing a 400
// response and returning false if the body is invalid.
func decodeBody(w http.ResponseWriter, r *http.Request, destination any) bool {
	if err := decodeJSON(w, r, destination); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return false
	}

	return true
}

func validateRange(value, min, max int, field string) error {
	if value < min || value > max {
		return fmt.Errorf("%s must be between %d and %d", field, min, max)
	}

	return nil
}
