package httpx

import (
	"fmt"
	"net/http"
)

type APIError struct {
	Status int `json:"-"`
	Msg    any `json:"msg"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%d: %v", e.Status, e.Msg)
}

func InvalidRequestData(errors map[string]string) *APIError {
	return &APIError{
		Status: http.StatusUnprocessableEntity,
		Msg:    errors,
	}
}

func InvalidJSON() *APIError {
	return &APIError{
		Status: http.StatusBadRequest,
		Msg:    "invalid JSON request data",
	}
}

func NotFound() *APIError {
	return &APIError{
		Status: http.StatusNotFound,
		Msg:    "resource not found",
	}
}
