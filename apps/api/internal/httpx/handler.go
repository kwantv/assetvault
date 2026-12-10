package httpx

import (
	"errors"
	"log/slog"
	"net/http"
)

type APIFunc func(w http.ResponseWriter, r *http.Request) error

func Make(h APIFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			if apiErr, ok := errors.AsType[*APIError](err); ok {
				if apiErr.Status >= 500 {
					slog.Error("API", "path", r.URL.Path, "err", err)
				}

				WriteJSON(w, apiErr.Status, apiErr)
				return
			}

			slog.Error("API", "path", r.URL.Path, "err", err)

			WriteJSON(w, http.StatusInternalServerError, map[string]string{
				"msg": "internal server error",
			})
		}
	}
}
