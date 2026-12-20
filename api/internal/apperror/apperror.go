// Package apperror defines application errors and writes them as ErrorInfo responses.
//
// Handlers return an *Error for expected failures (not found, forbidden, ...).
// Any other error is treated as unexpected and becomes a 500 response.
// This plays the role of ApiExceptionHandler in back/.
package apperror

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
)

// Error is an expected failure that maps to a 4xx response.
type Error struct {
	Status  int
	Code    openapi.ErrorDetailErrorCode
	Message string
	Items   []string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%d %s: %s", e.Status, e.Code, e.Message)
}

// BadRequest is for invalid arguments that the generated code cannot detect.
func BadRequest(message string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: openapi.INVALIDARGUMENT, Message: message}
}

// Unauthorized is for a request without a signed-in user. In AWS, API Gateway rejects those first.
func Unauthorized() *Error {
	return &Error{Status: http.StatusUnauthorized, Code: openapi.INVALIDARGUMENT, Message: "Unauthorized."}
}

func Forbidden(message string) *Error {
	return &Error{Status: http.StatusForbidden, Code: openapi.INVALIDARGUMENT, Message: message}
}

func NotFound(message string) *Error {
	return &Error{Status: http.StatusNotFound, Code: openapi.INVALIDARGUMENT, Message: message}
}

func Conflict(message string) *Error {
	return &Error{Status: http.StatusConflict, Code: openapi.INVALIDARGUMENT, Message: message}
}

func Gone(message string) *Error {
	return &Error{Status: http.StatusGone, Code: openapi.INVALIDARGUMENT, Message: message}
}

// WriteResponseError writes the error returned by a strict handler.
// Use it as StrictHTTPServerOptions.ResponseErrorHandlerFunc.
func WriteResponseError(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *Error
	if errors.As(err, &appErr) {
		slog.DebugContext(r.Context(), "request failed", "status", appErr.Status, "error", appErr.Message)
		write(w, appErr.Status, openapi.ErrorDetail{
			ErrorCode:    appErr.Code,
			ErrorLevel:   openapi.WARN,
			ErrorMessage: appErr.Message,
			ErrorItem:    optional(appErr.Items),
		})
		return
	}
	WriteUnexpected(w, r, err)
}

// WriteUnexpected logs err and writes a 500 response without exposing the cause.
func WriteUnexpected(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "unhandled error", "error", err)
	write(w, http.StatusInternalServerError, openapi.ErrorDetail{
		ErrorCode:    openapi.UNEXPECTEDERROR,
		ErrorLevel:   openapi.ERROR,
		ErrorMessage: "Unexpected error occurred.",
	})
}

// WriteRequestError writes a request body decoding failure.
// Use it as StrictHTTPServerOptions.RequestErrorHandlerFunc.
func WriteRequestError(w http.ResponseWriter, r *http.Request, err error) {
	slog.DebugContext(r.Context(), "invalid request body", "error", err)
	write(w, http.StatusBadRequest, openapi.ErrorDetail{
		ErrorCode:    openapi.INVALIDREQUESTBODY,
		ErrorLevel:   openapi.WARN,
		ErrorMessage: "Request body is invalid or unreadable.",
	})
}

// WriteParamError writes a path, query or header parameter binding failure.
// Use it as StdHTTPServerOptions.ErrorHandlerFunc.
//
// Every tag package generates its own error types (RequiredParamError, InvalidParamFormatError, ...),
// so they are told apart by type name, and the parameter name is read from their ParamName field.
func WriteParamError(w http.ResponseWriter, r *http.Request, err error) {
	slog.DebugContext(r.Context(), "invalid parameter", "error", err)
	name := paramName(err)
	detail := openapi.ErrorDetail{
		ErrorCode:    openapi.TYPEMISMATCH,
		ErrorLevel:   openapi.WARN,
		ErrorMessage: fmt.Sprintf("Parameter '%s' is invalid.", name),
		ErrorItem:    optional([]string{name}),
	}
	if typeName(err) == "RequiredParamError" {
		detail.ErrorCode = openapi.MISSINGPARAMETER
		detail.ErrorMessage = fmt.Sprintf("Required request parameter '%s' is missing.", name)
	}
	write(w, http.StatusBadRequest, detail)
}

func write(w http.ResponseWriter, status int, detail openapi.ErrorDetail) {
	writeDetails(w, status, []openapi.ErrorDetail{detail})
}

func writeDetails(w http.ResponseWriter, status int, details []openapi.ErrorDetail) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(openapi.ErrorInfo{Errors: &details})
}

func optional(items []string) *[]string {
	if len(items) == 0 {
		return nil
	}
	return &items
}

func typeName(err error) string {
	t := reflect.TypeOf(err)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Name()
}

func paramName(err error) string {
	v := reflect.ValueOf(err)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() == reflect.Struct {
		if f := v.FieldByName("ParamName"); f.IsValid() && f.Kind() == reflect.String {
			return f.String()
		}
	}
	return "unknown"
}

// RequireBody rejects a request without a body, with back/'s message.
func RequireBody[T any](body *T) error {
	if body == nil {
		return BadRequest("Request body is required.")
	}
	return nil
}
