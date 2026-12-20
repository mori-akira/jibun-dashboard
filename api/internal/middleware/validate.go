package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
)

// ValidateRequest checks each request against openapi/openapi.yaml before the handler runs:
// parameters and the request body, including constraints (minimum, pattern, ...) that the
// generated code does not check. It plays the role of Bean Validation in back/.
//
// basePath is the prefix of every route (e.g. "/api/v1"); the spec's paths do not include it.
// A request whose route is not in the spec goes on to next, which answers 404 or 405.
func ValidateRequest(basePath string, next http.Handler) (http.Handler, error) {
	// "email" is not checked unless registered. Bean Validation checks it (@Email), so check it too.
	openapi3.DefineStringFormatValidator("email", openapi3.NewRegexpFormatValidator(openapi3.FormatOfStringForEmail))

	spec, err := openapi.GetSwagger()
	if err != nil {
		return nil, fmt.Errorf("load openapi spec: %w", err)
	}
	// Match paths only: the servers in the spec are for the mock server.
	spec.Servers = nil
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		return nil, fmt.Errorf("build openapi router: %w", err)
	}
	options := &openapi3filter.Options{
		MultiError: true,
		// The API Gateway JWT authorizer has already checked the token.
		AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
	}
	noBodyOptions := *options
	noBodyOptions.ExcludeRequestBody = true

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, ok := strings.CutPrefix(r.URL.Path, basePath)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		// Look up the route with the path the spec uses, but validate the original request.
		lookup := r.Clone(r.Context())
		lookup.URL.Path = path
		lookup.URL.RawPath = ""
		route, pathParams, err := router.FindRoute(lookup)
		if errors.Is(err, routers.ErrPathNotFound) || errors.Is(err, routers.ErrMethodNotAllowed) {
			next.ServeHTTP(w, r)
			return
		}
		if err != nil {
			apperror.WriteUnexpected(w, r, err)
			return
		}
		input := &openapi3filter.RequestValidationInput{
			Request:    r,
			PathParams: pathParams,
			Route:      route,
			Options:    options,
		}
		if r.ContentLength == 0 {
			// Leave a missing body to the handler, which answers "Request body is required." as back/ does.
			input.Options = &noBodyOptions
		}
		if err := openapi3filter.ValidateRequest(r.Context(), input); err != nil {
			apperror.WriteValidationError(w, r, route.Operation.OperationID, err)
			return
		}
		next.ServeHTTP(w, r)
	}), nil
}
