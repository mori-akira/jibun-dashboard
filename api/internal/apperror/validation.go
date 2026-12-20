package apperror

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"

	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
)

// WriteValidationError writes an error from openapi3filter.ValidateRequest the way back/ answers:
//
//   - A body that does not bind (bad JSON, missing required property, wrong type, unknown enum value)
//     is INVALID_REQUEST_BODY, like Jackson's HttpMessageNotReadableException.
//   - A body or parameter that binds but breaks a constraint (minimum, pattern, size, ...)
//     is VALIDATION_ERROR with Bean Validation's message, one detail per violation.
//   - A parameter that cannot be converted is TYPE_MISMATCH, and a missing one is MISSING_PARAMETER.
//
// operationID prefixes the item of a parameter constraint violation, as in ConstraintViolationException
// ("getResourcesI18n.localeCode").
func WriteValidationError(w http.ResponseWriter, r *http.Request, operationID string, err error) {
	slog.DebugContext(r.Context(), "request validation failed", "error", err)

	var details []openapi.ErrorDetail
	for _, reqErr := range requestErrors(err) {
		if reqErr.Parameter != nil {
			details = append(details, paramDetail(operationID, reqErr))
			continue
		}
		bodyDetails, ok := bodyDetails(reqErr)
		if !ok {
			// One binding failure makes the whole body unreadable, as in back/.
			details = []openapi.ErrorDetail{invalidBody()}
			break
		}
		details = append(details, bodyDetails...)
	}
	if len(details) == 0 {
		details = []openapi.ErrorDetail{invalidBody()}
	}
	writeDetails(w, http.StatusBadRequest, details)
}

func invalidBody() openapi.ErrorDetail {
	return openapi.ErrorDetail{
		ErrorCode:    openapi.INVALIDREQUESTBODY,
		ErrorLevel:   openapi.WARN,
		ErrorMessage: "Request body is invalid or unreadable.",
	}
}

func paramDetail(operationID string, reqErr *openapi3filter.RequestError) openapi.ErrorDetail {
	name := reqErr.Parameter.Name
	detail := openapi.ErrorDetail{
		ErrorCode:    openapi.TYPEMISMATCH,
		ErrorLevel:   openapi.WARN,
		ErrorMessage: fmt.Sprintf("Parameter '%s' is invalid.", name),
		ErrorItem:    &[]string{name},
	}
	if errors.Is(reqErr.Err, openapi3filter.ErrInvalidRequired) {
		detail.ErrorCode = openapi.MISSINGPARAMETER
		detail.ErrorMessage = fmt.Sprintf("Required request parameter '%s' is missing.", name)
		return detail
	}
	for _, schemaErr := range schemaErrors(reqErr.Err) {
		if msg, ok := constraintMessage(schemaErr); ok {
			detail.ErrorCode = openapi.VALIDATIONERROR
			detail.ErrorMessage = msg
			detail.ErrorItem = &[]string{operationID + "." + name}
			return detail
		}
	}
	return detail
}

// bodyDetails returns false when the body does not bind.
func bodyDetails(reqErr *openapi3filter.RequestError) ([]openapi.ErrorDetail, bool) {
	schemaErrs := schemaErrors(reqErr.Err)
	if len(schemaErrs) == 0 {
		return nil, false
	}
	details := make([]openapi.ErrorDetail, 0, len(schemaErrs))
	for _, schemaErr := range schemaErrs {
		msg, ok := constraintMessage(schemaErr)
		if !ok {
			return nil, false
		}
		item := fieldPath(schemaErr.JSONPointer())
		details = append(details, openapi.ErrorDetail{
			ErrorCode:    openapi.VALIDATIONERROR,
			ErrorLevel:   openapi.WARN,
			ErrorMessage: msg,
			ErrorItem:    &[]string{item},
		})
	}
	// The validator does not keep a stable order, so sort by field for a stable response.
	sort.SliceStable(details, func(i, j int) bool { return (*details[i].ErrorItem)[0] < (*details[j].ErrorItem)[0] })
	return details, true
}

// constraintMessage returns Bean Validation's default message for a constraint violation,
// or false when the error is a binding failure instead.
func constraintMessage(e *openapi3.SchemaError) (string, bool) {
	s := e.Schema
	switch e.SchemaField {
	case "minimum":
		return fmt.Sprintf("must be greater than or equal to %s", number(s.Min)), true
	case "maximum":
		return fmt.Sprintf("must be less than or equal to %s", number(s.Max)), true
	case "pattern":
		// Bean Validation prints the regexp as it is, without escaping.
		return `must match "` + s.Pattern + `"`, true
	case "format":
		// Only @Email is a constraint. Other formats (date, uuid, ...) fail to bind in back/.
		if s.Format == "email" {
			return "must be a well-formed email address", true
		}
	case "minLength", "maxLength":
		return sizeMessage(s.MinLength, s.MaxLength), true
	case "minItems", "maxItems":
		return sizeMessage(s.MinItems, s.MaxItems), true
	}
	return "", false
}

func number(v *float64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

// sizeMessage follows @Size, whose bounds default to 0 and Integer.MAX_VALUE.
func sizeMessage(minimum uint64, maximum *uint64) string {
	upper := uint64(math.MaxInt32)
	if maximum != nil {
		upper = *maximum
	}
	return fmt.Sprintf("size must be between %d and %d", minimum, upper)
}

// fieldPath turns a JSON pointer into Spring's field path: ["a", "b", "0"] -> "a.b[0]".
func fieldPath(pointer []string) string {
	var b strings.Builder
	for _, p := range pointer {
		if _, err := strconv.Atoi(p); err == nil {
			fmt.Fprintf(&b, "[%s]", p)
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(p)
	}
	return b.String()
}

// requestErrors flattens the errors of openapi3filter.ValidateRequest with MultiError enabled.
// It checks types level by level instead of using errors.As, because errors.As would also
// find the MultiError nested inside a RequestError and skip the RequestError itself.
func requestErrors(err error) []*openapi3filter.RequestError {
	switch e := err.(type) {
	case openapi3.MultiError:
		var out []*openapi3filter.RequestError
		for _, inner := range e {
			out = append(out, requestErrors(inner)...)
		}
		return out
	case *openapi3filter.RequestError:
		return []*openapi3filter.RequestError{e}
	}
	return nil
}

// schemaErrors flattens the schema errors under the error of a RequestError.
func schemaErrors(err error) []*openapi3.SchemaError {
	switch e := err.(type) {
	case openapi3.MultiError:
		var out []*openapi3.SchemaError
		for _, inner := range e {
			out = append(out, schemaErrors(inner)...)
		}
		return out
	case *openapi3.SchemaError:
		// A body schema built with allOf (e.g. PostVocabulariesRequest) reports one "allOf" error
		// that wraps the errors of its subschemas. Report those, as Bean Validation does.
		var inner openapi3.MultiError
		if e.SchemaField == "allOf" && e.Origin != nil && errors.As(e.Origin, &inner) {
			return schemaErrors(inner)
		}
		return []*openapi3.SchemaError{e}
	}
	return nil
}
