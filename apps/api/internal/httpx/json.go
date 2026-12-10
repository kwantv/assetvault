package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

func DecodeJSON[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var data T

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&data); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return data, &APIError{Status: http.StatusRequestEntityTooLarge, Msg: "request body too large"}
		}
		return data, InvalidJSON()
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return data, InvalidJSON()
	}

	return data, nil
}
