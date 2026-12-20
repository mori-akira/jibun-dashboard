// Package auth reads the claims of the signed-in user from the request.
//
// In AWS, the API Gateway JWT authorizer (Cognito) verifies the token before the Lambda runs,
// and passes the verified claims in the request context. Handlers only read them.
package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/awslabs/aws-lambda-go-api-proxy/core"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
)

// Claims are the JWT claims of the signed-in user.
type Claims struct {
	// Subject is the "sub" claim: the Cognito user ID, used as userId in every table.
	Subject string
	// Email is the "email" claim. Access tokens from Cognito do not have it, so it may be empty.
	Email string
	// AccessToken is the Bearer token itself, for the Cognito APIs that act as the user
	// (GetUser, UpdateUserAttributes, ChangePassword).
	AccessToken string
}

// Source reads the claims of a request. It returns false when the request has none.
type Source func(r *http.Request) (Claims, bool)

type contextKey struct{}

// Middleware stores the claims that source finds in the request context.
// It does not reject a request without claims: the handlers that need a user do that.
func Middleware(source Source, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, ok := source(r); ok {
			r = r.WithContext(context.WithValue(r.Context(), contextKey{}, c))
		}
		next.ServeHTTP(w, r)
	})
}

// FromContext returns the claims stored by Middleware.
func FromContext(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(contextKey{}).(Claims)
	return c, ok
}

// UserID returns the signed-in user's ID, or a 401 error when the request has no user.
func UserID(ctx context.Context) (string, error) {
	c, ok := FromContext(ctx)
	if !ok || c.Subject == "" {
		return "", apperror.Unauthorized()
	}
	return c.Subject, nil
}

// APIGateway reads the claims verified by the API Gateway JWT authorizer.
// Use it in the Lambdas.
func APIGateway(r *http.Request) (Claims, bool) {
	rc, ok := core.GetAPIGatewayV2ContextFromContext(r.Context())
	if !ok || rc.Authorizer == nil || rc.Authorizer.JWT == nil {
		return Claims{}, false
	}
	claims := rc.Authorizer.JWT.Claims
	return Claims{Subject: claims["sub"], Email: claims["email"], AccessToken: bearer(r)}, claims["sub"] != ""
}

// UnverifiedBearer reads the claims from the Authorization header WITHOUT verifying the signature.
// Use it only in the local server (cmd/local), where no API Gateway sits in front,
// together with a token from tool/dev-jwt.
func UnverifiedBearer(r *http.Request) (Claims, bool) {
	token := bearer(r)
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, false
	}
	var claims struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil || claims.Sub == "" {
		return Claims{}, false
	}
	return Claims{Subject: claims.Sub, Email: claims.Email, AccessToken: token}, true
}

// bearer returns the token of the Authorization header, or "" when there is none.
func bearer(r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return ""
	}
	return token
}

// AccessToken returns the signed-in user's Bearer token, or a 401 error when the request has none.
func AccessToken(ctx context.Context) (string, error) {
	c, ok := FromContext(ctx)
	if !ok || c.AccessToken == "" {
		return "", apperror.Unauthorized()
	}
	return c.AccessToken, nil
}
