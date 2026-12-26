package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	writeJSON(w, status, map[string]string{
		"error": message,
	})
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

// writeMappedError translates err through the given mappings, writing
// the first match's status and message. When no mapping matches, it
// writes fallbackStatus with the error's own message (or
// fallbackMessage when that is non-empty). This centralises the
// errors.Is-switch boilerplate while leaving each endpoint's status
// codes and messages exactly as they were.
func writeMappedError(
	w http.ResponseWriter,
	err error,
	mappings []errorMapping,
	fallbackStatus int,
	fallbackMessage string,
) {
	for _, m := range mappings {
		if errors.Is(err, m.err) {
			message := m.message
			if message == "" {
				message = err.Error()
			}

			writeError(w, m.status, message)
			return
		}
	}

	message := err.Error()
	if fallbackMessage != "" {
		message = fallbackMessage
	}

	writeError(w, fallbackStatus, message)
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
