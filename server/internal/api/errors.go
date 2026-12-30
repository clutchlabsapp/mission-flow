// Package api is the HTTP side of the server: errors, JSON in and out, CORS,
// and the routes.
package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Abort is a failure the caller is told about as it is: a status and a
// reason.
type Abort struct {
	Status int
	Reason string
}

func (a Abort) Error() string { return a.Reason }

// Fail is an Abort with the reason written out.
func Fail(status int, reason string) Abort { return Abort{Status: status, Reason: reason} }

// BadRequest is a 400 with a reason in fmt's format, for something asked for
// in a way that can't be done as it is.
func BadRequest(format string, args ...any) error {
	return Fail(http.StatusBadRequest, fmt.Sprintf(format, args...))
}

// FieldError is one problem with one field, which the web app highlights.
// Field is empty for a problem with the record as a whole.
type FieldError struct {
	Field   *string `json:"field,omitempty"`
	Message string  `json:"message"`
}

// ValidationFailure is a 422 listing every field that was wrong.
type ValidationFailure struct {
	Errors []FieldError
}

func (v ValidationFailure) Error() string {
	messages := make([]string, len(v.Errors))
	for i, e := range v.Errors {
		messages[i] = e.Message
	}
	return strings.Join(messages, "; ")
}

// errorBody is every error response: the web app reads reason, and errors
// for the fields to mark.
type errorBody struct {
	Error  bool         `json:"error"`
	Reason string       `json:"reason"`
	Errors []FieldError `json:"errors"`
}

// genericReason is all a caller learns of an unexpected failure in release.
const genericReason = "Something went wrong."

// describe turns any error into its status and body. Unexpected errors are a
// 500, with the detail shown only outside release.
func describe(err error, release bool) (int, errorBody) {
	body := errorBody{Error: true, Errors: []FieldError{}}
	switch e := err.(type) {
	case ValidationFailure:
		body.Reason = e.Error()
		body.Errors = e.Errors
		return http.StatusUnprocessableEntity, body
	case Abort:
		body.Reason = e.Reason
		return e.Status, body
	}
	body.Reason = genericReason
	if !release {
		body.Reason = err.Error()
	}
	return http.StatusInternalServerError, body
}

// StatusOf is the status an Abort answers with, or 0 for any other error.
func StatusOf(err error) int {
	var abort Abort
	if errors.As(err, &abort) {
		return abort.Status
	}
	return 0
}

// ReasonOf is the reason an Abort gives, or any other error's text.
func ReasonOf(err error) string {
	var abort Abort
	if errors.As(err, &abort) {
		return abort.Reason
	}
	return err.Error()
}

// IsNotFound is whether an error says the thing asked for doesn't exist,
// rather than that looking for it failed.
func IsNotFound(err error) bool {
	return StatusOf(err) == http.StatusNotFound
}

// IsAbort is whether an error is an answer for the caller, such as "not
// found" or "not allowed", rather than something going wrong.
func IsAbort(err error) bool {
	return StatusOf(err) != 0
}
