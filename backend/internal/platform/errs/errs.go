package errs

import "errors"

// Sentinel errors — dipetakan handler ke HTTP status.
var (
	ErrNotFound        = errors.New("not found")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrForbidden       = errors.New("forbidden")
	ErrConflict        = errors.New("conflict")
	ErrValidation      = errors.New("validation error")
	ErrInvalidCreds    = errors.New("invalid credentials")
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrRateLimited     = errors.New("rate limited")
	ErrInternal        = errors.New("internal error")
)

// HTTPError membawa status code eksplisit (untuk 500/429 dari middleware).
type HTTPError struct {
	Status int
	Code   string
	Msg    string
}

func (e *HTTPError) Error() string { return e.Msg }

// ValidationError membawa detail field-level.
type ValidationError struct {
	Message string            `json:"message"`
	Details map[string]string `json:"details"`
}

func (e *ValidationError) Error() string { return e.Message }

// NewValidation membuat ValidationError.
func NewValidation(message string, details map[string]string) *ValidationError {
	return &ValidationError{Message: message, Details: details}
}

// HTTPStatus memetakan error ke status code.
func HTTPStatus(err error) int {
	var he *HTTPError
	if errors.As(err, &he) {
		return he.Status
	}
	switch {
	case errors.Is(err, ErrNotFound):
		return 404
	case errors.Is(err, ErrUnauthorized), errors.Is(err, ErrInvalidCreds):
		return 401
	case errors.Is(err, ErrForbidden):
		return 403
	case errors.Is(err, ErrConflict):
		return 409
	case errors.Is(err, ErrValidation), errors.Is(err, ErrInvalidTransition):
		return 422
	case errors.Is(err, ErrRateLimited):
		return 429
	default:
		return 500
	}
}

// Code memetakan error ke kode envelope.
func Code(err error) string {
	var he *HTTPError
	if errors.As(err, &he) {
		return he.Code
	}
	switch {
	case errors.Is(err, ErrNotFound):
		return "NOT_FOUND"
	case errors.Is(err, ErrUnauthorized):
		return "UNAUTHORIZED"
	case errors.Is(err, ErrInvalidCreds):
		return "INVALID_CREDENTIALS"
	case errors.Is(err, ErrForbidden):
		return "FORBIDDEN"
	case errors.Is(err, ErrConflict):
		return "CONFLICT"
	case errors.Is(err, ErrInvalidTransition):
		return "INVALID_TRANSITION"
	case errors.Is(err, ErrRateLimited):
		return "RATE_LIMITED"
	default:
		return "INTERNAL"
	}
}
