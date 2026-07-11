package apierror

import (
	"context"
	"errors"
	"net/http"

	"github.com/plaidly/plaidly-cli/internal/exitcode"
)

const (
	CodeInternal    = "INTERNAL_ERROR"
	CodeUsage       = "USAGE_ERROR"
	CodeAuth        = "AUTH_ERROR"
	CodeNotFound    = "NOT_FOUND"
	CodeConflict    = "CONFLICT"
	CodeRateLimited = "RATE_LIMITED"
	CodeValidation  = "VALIDATION_ERROR"
	CodeTimeout     = "TIMEOUT"
	CodeInterrupted = "INTERRUPTED"
)

type Error struct {
	Code       string
	Message    string
	HTTPStatus int
	RequestID  string
	ExitCode   int
}

func (e *Error) Error() string {
	return e.Message
}

func New(code, message string, exit, httpStatus int) *Error {
	return &Error{Code: code, Message: message, ExitCode: exit, HTTPStatus: httpStatus}
}

func Internal(message string) *Error {
	return New(CodeInternal, message, exitcode.Generic, 0)
}

func Usage(message string) *Error {
	return New(CodeUsage, message, exitcode.Usage, 0)
}

func Auth(message string) *Error {
	return New(CodeAuth, message, exitcode.Auth, http.StatusUnauthorized)
}

func NotFound(message string) *Error {
	return New(CodeNotFound, message, exitcode.NotFound, http.StatusNotFound)
}

func Conflict(message string) *Error {
	return New(CodeConflict, message, exitcode.Conflict, http.StatusConflict)
}

func RateLimited(message string) *Error {
	return New(CodeRateLimited, message, exitcode.RateLimited, http.StatusTooManyRequests)
}

func Validation(message string) *Error {
	return New(CodeValidation, message, exitcode.Validation, http.StatusUnprocessableEntity)
}

func Timeout(message string) *Error {
	return New(CodeTimeout, message, exitcode.Timeout, 0)
}

func Interrupted() *Error {
	return New(CodeInterrupted, "interrupted", exitcode.Interrupted, 0)
}

func FromHTTPStatus(status int, message string) *Error {
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return Auth(message)
	case status == http.StatusNotFound:
		return NotFound(message)
	case status == http.StatusConflict:
		return Conflict(message)
	case status == http.StatusTooManyRequests:
		return RateLimited(message)
	case status == http.StatusUnprocessableEntity || status == http.StatusBadRequest:
		return Validation(message)
	case status >= 500:
		return Internal(message)
	default:
		return Internal(message)
	}
}

func FromContextErr(err error) *Error {
	if errors.Is(err, context.DeadlineExceeded) {
		return Timeout("request timed out")
	}
	if errors.Is(err, context.Canceled) {
		return Interrupted()
	}
	return nil
}

func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

func Wrap(err error) *Error {
	if err == nil {
		return nil
	}
	if e, ok := As(err); ok {
		return e
	}
	if ce := FromContextErr(err); ce != nil {
		return ce
	}
	return Internal(err.Error())
}
