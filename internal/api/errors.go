package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/inthepocket/home-garden-case/internal/service"
)

// ErrorBody is the JSON body of every error response.
type ErrorBody struct {
	status   int
	ErrorMsg string   `json:"error" doc:"Short error category" example:"Validation error"`
	Details  []string `json:"details" doc:"Human readable error details"`
}

// Error implements error.
func (errorBody *ErrorBody) Error() string { return errorBody.ErrorMsg }

// GetStatus implements huma.StatusError.
func (errorBody *ErrorBody) GetStatus() int { return errorBody.status }

func newErrorBody(status int, title string, details ...string) *ErrorBody {
	if details == nil {
		details = []string{}
	}
	return &ErrorBody{status: status, ErrorMsg: title, Details: details}
}

func init() {
	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		details := make([]string, 0, len(errs)+1)
		for _, err := range errs {
			if err == nil {
				continue
			}
			var detailer huma.ErrorDetailer
			if errors.As(err, &detailer) {
				errorDetail := detailer.ErrorDetail()
				if errorDetail.Location != "" {
					details = append(details, errorDetail.Location+": "+errorDetail.Message)
				} else {
					details = append(details, errorDetail.Message)
				}
				continue
			}
			details = append(details, err.Error())
		}
		if len(details) == 0 {
			details = append(details, msg)
		}
		switch status {
		case http.StatusBadRequest, http.StatusUnprocessableEntity:
			return newErrorBody(http.StatusBadRequest, "Validation error", details...)
		case http.StatusNotFound:
			return newErrorBody(status, "Not found error", details...)
		case http.StatusConflict:
			return newErrorBody(status, "Conflict error", details...)
		case http.StatusInternalServerError:
			return newErrorBody(status, "Internal server error", details...)
		default:
			return newErrorBody(status, http.StatusText(status), details...)
		}
	}
}

// toHTTPError maps a service/repository error to an HTTP error.
func toHTTPError(log *slog.Logger, err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return huma.NewError(http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrConflict):
		return huma.NewError(http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrValidation):
		return huma.NewError(http.StatusBadRequest, err.Error())
	default:
		log.Error("internal error", "error", err)
		return huma.NewError(http.StatusInternalServerError, "Internal server error")
	}
}
