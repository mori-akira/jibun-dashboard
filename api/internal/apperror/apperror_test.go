package apperror

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// RequiredParamError and InvalidParamFormatError stand in for the types generated in each tag package.
type RequiredParamError struct{ ParamName string }

func (e *RequiredParamError) Error() string { return "required: " + e.ParamName }

type InvalidParamFormatError struct {
	ParamName string
	Err       error
}

func (e *InvalidParamFormatError) Error() string { return "invalid: " + e.ParamName }

func TestWriteParamError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"missing parameter", &RequiredParamError{ParamName: "cardbookId"}, `"errorCode":"MISSING_PARAMETER","errorItem":["cardbookId"]`},
		{"invalid format", &InvalidParamFormatError{ParamName: "token"}, `"errorCode":"TYPE_MISMATCH","errorItem":["token"]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			WriteParamError(rec, httptest.NewRequest(http.MethodGet, "/", nil), tt.err)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("body %s does not contain %s", rec.Body.String(), tt.want)
			}
		})
	}
}

func TestWriteResponseErrorUnwrapsAppError(t *testing.T) {
	rec := httptest.NewRecorder()
	wrapped := fmt.Errorf("load link: %w", NotFound("Token not found."))
	WriteResponseError(rec, httptest.NewRequest(http.MethodGet, "/", nil), wrapped)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestWriteResponseErrorHidesUnexpectedCause(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteResponseError(rec, httptest.NewRequest(http.MethodGet, "/", nil), errors.New("secret detail"))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret detail") {
		t.Errorf("body leaks the cause: %s", rec.Body.String())
	}
}
