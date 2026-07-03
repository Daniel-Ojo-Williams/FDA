package helpers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

type ErrWithStatus struct {
	status int
	err    error
	code   string
}

func (e ErrWithStatus) Error() string {
	return e.err.Error()
}

func NewErrWithStatus(status int, err, code string) ErrWithStatus {
	return ErrWithStatus{
		status: status,
		err:    errors.New(err),
		code:   code,
	}
}

func Handler(logger *slog.Logger, name string, f func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			status := http.StatusInternalServerError
			msg := "Something went wrong"
			code := "UNKNOWN_ERROR"

			if e, ok := errors.AsType[ErrWithStatus](err); ok {
				status = e.status
				msg = e.err.Error()
				code = e.code
			}

			if status == http.StatusInternalServerError {
				msg = "Something went wrong"
				logger.Error(fmt.Sprintf("error executing %s", name), "error", err, "status", status)
			}

			if err := Encode(
				w,
				status,
				ApiResponse[struct{}]{
					Message: msg,
					Code:    code,
				},
			); err != nil {
				logger.Error("Error encoding response", "error", err, "code", code)
			}
		}
	}
}
