package api

import (
	"errors"
	"net/http"

	"example.com/app/internal/domain"
)

func HTTPStatusFor(err error) int {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, domain.ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden
	default:
		var ve domain.ErrValidation
		if errors.As(err, &ve) {
			return http.StatusUnprocessableEntity
		}
		var mve domain.ErrMultiValidation
		if errors.As(err, &mve) {
			return http.StatusUnprocessableEntity
		}
		var rl domain.ErrRateLimit
		if errors.As(err, &rl) {
			return http.StatusTooManyRequests
		}
		return http.StatusInternalServerError
	}
}

func RespondError(w http.ResponseWriter, err error) {
	status := HTTPStatusFor(err)

	msg := "internal server error"
	if status < 500 {
		msg = err.Error()
	}

	if status >= 500 {
		slog.Error("server error", "error", err, "status", status)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"error":%q}`, msg)
}
