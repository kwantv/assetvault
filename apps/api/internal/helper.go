package internal

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type APIError struct {
	Status int `json:"-"`
	Msg    any `json:"msg"`
}

func (e APIError) Error() string {
	return fmt.Sprintf("%d: %v", e.Status, e.Msg)
}

func InvalidRequestData(errors map[string]string) APIError {
	return APIError{
		Status: http.StatusUnprocessableEntity,
		Msg:    errors,
	}
}

func InvalidJSON() APIError {
	return APIError{
		Status: http.StatusBadRequest,
		Msg:    "invalid JSON request data",
	}
}

type APIFunc func(w http.ResponseWriter, r *http.Request) error

func Make(h APIFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			if apiErr, ok := err.(APIError); ok {
				writeJSON(w, apiErr.Status, apiErr)
			} else {
				writeJSON(w, http.StatusInternalServerError, map[string]string{
					"msg": "internal server error",
				})
			}
			slog.Error("HTTP API error", "err", err.Error(), "path", r.URL.Path)
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}
