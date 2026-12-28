// Package user implements the User API: the signed-in user's profile and password.
//
// The email address and the password live in Cognito. The users table keeps the profile
// (userName, emailAddress) that the other features show.
package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/config"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/user"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type UserStore interface {
	Get(ctx context.Context, userID string) (*repository.UserItem, error)
	Put(ctx context.Context, item repository.UserItem) error
	PutIfAbsent(ctx context.Context, item repository.UserItem) (bool, error)
}

// Cognito is the part of the Cognito client used here. Every call acts as the user with their access token,
// so the Lambda needs no Cognito permission.
type Cognito interface {
	GetUser(ctx context.Context, in *cognitoidentityprovider.GetUserInput, opts ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.GetUserOutput, error)
	UpdateUserAttributes(ctx context.Context, in *cognitoidentityprovider.UpdateUserAttributesInput, opts ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.UpdateUserAttributesOutput, error)
	ChangePassword(ctx context.Context, in *cognitoidentityprovider.ChangePasswordInput, opts ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ChangePasswordOutput, error)
}

type Deps struct {
	Users   UserStore
	Cognito Cognito
}

// Handler implements the generated StrictServerInterface.
type Handler struct {
	Deps
}

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(deps Deps) *Handler {
	return &Handler{Deps: deps}
}

func New(db repository.DynamoDB, awsCfg aws.Config, cfg config.Config) *Handler {
	return NewHandler(Deps{
		Users:   repository.NewUserRepository(db, cfg),
		Cognito: cognitoidentityprovider.NewFromConfig(awsCfg),
	})
}

// Register mounts the User routes on mux under basePath (e.g. "/api/v1").
func Register(mux *http.ServeMux, basePath string, h *Handler) {
	strict := gen.NewStrictHandlerWithOptions(h, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  apperror.WriteRequestError,
		ResponseErrorHandlerFunc: apperror.WriteResponseError,
	})
	gen.HandlerWithOptions(strict, gen.StdHTTPServerOptions{
		BaseURL:          basePath,
		BaseRouter:       mux,
		ErrorHandlerFunc: apperror.WriteParamError,
	})
}

// Mount registers the User routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, New(deps.DynamoDB, deps.AWS, deps.Config))
}

// GetUsers returns the user's profile. A user without one gets a profile made from their
// email address (as both the name and the address), which is saved.
func (h *Handler) GetUsers(ctx context.Context, _ gen.GetUsersRequestObject) (gen.GetUsersResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.Users.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		email, err := h.email(ctx)
		if err != nil {
			return nil, err
		}
		init := repository.UserItem{UserID: userID, UserName: email, EmailAddress: email}
		saved, err := h.Users.PutIfAbsent(ctx, init)
		if err != nil {
			return nil, err
		}
		item = &init
		if !saved {
			// Another request saved a profile in the meantime: return that one.
			if item, err = h.Users.Get(ctx, userID); err != nil {
				return nil, err
			}
		}
	}
	return gen.GetUsers200JSONResponse(openapi.User{
		UserId:       &item.UserID,
		UserName:     item.UserName,
		EmailAddress: openapi_types.Email(item.EmailAddress),
	}), nil
}

// email returns the signed-in user's email address: the "email" claim, or Cognito's attribute,
// because access tokens from Cognito have no "email" claim.
func (h *Handler) email(ctx context.Context) (string, error) {
	if c, ok := auth.FromContext(ctx); ok && c.Email != "" {
		return c.Email, nil
	}
	token, err := auth.AccessToken(ctx)
	if err != nil {
		return "", err
	}
	email, err := h.cognitoEmail(ctx, token)
	if err != nil {
		return "", err
	}
	if email == "" {
		return "", errors.New("the user has no email address")
	}
	return email, nil
}

// cognitoEmail returns the email attribute the user has in Cognito, or "" for none.
func (h *Handler) cognitoEmail(ctx context.Context, token string) (string, error) {
	out, err := h.Cognito.GetUser(ctx, &cognitoidentityprovider.GetUserInput{AccessToken: aws.String(token)})
	if err != nil {
		return "", err
	}
	for _, a := range out.UserAttributes {
		if aws.ToString(a.Name) == "email" {
			return aws.ToString(a.Value), nil
		}
	}
	return "", nil
}

// PutUsers updates the profile. The email address is changed in Cognito first: if that fails,
// the users table stays untouched and the two do not diverge. An unchanged address is not sent to
// Cognito, because every update sends a verification email, and Cognito limits the emails per day.
func (h *Handler) PutUsers(ctx context.Context, req gen.PutUsersRequestObject) (gen.PutUsersResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, apperror.BadRequest("Request body is required.")
	}
	token, err := auth.AccessToken(ctx)
	if err != nil {
		return nil, err
	}
	email := string(req.Body.EmailAddress)
	current, err := h.cognitoEmail(ctx, token)
	if err != nil {
		return nil, err
	}
	if email != current {
		_, err = h.Cognito.UpdateUserAttributes(ctx, &cognitoidentityprovider.UpdateUserAttributesInput{
			AccessToken:    aws.String(token),
			UserAttributes: []types.AttributeType{{Name: aws.String("email"), Value: aws.String(email)}},
		})
		if err != nil {
			return nil, err
		}
	}
	item := repository.UserItem{UserID: userID, UserName: req.Body.UserName, EmailAddress: email}
	if err := h.Users.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PutUsers204Response{}, nil
}

// PutPassword changes the password in Cognito. A Cognito error (a wrong old password, ...) is a 500
// response.
func (h *Handler) PutPassword(ctx context.Context, req gen.PutPasswordRequestObject) (gen.PutPasswordResponseObject, error) {
	if _, err := auth.UserID(ctx); err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, apperror.BadRequest("Request body is required.")
	}
	token, err := auth.AccessToken(ctx)
	if err != nil {
		return nil, err
	}
	_, err = h.Cognito.ChangePassword(ctx, &cognitoidentityprovider.ChangePasswordInput{
		AccessToken:      aws.String(token),
		PreviousPassword: aws.String(req.Body.OldPassword),
		ProposedPassword: aws.String(req.Body.NewPassword),
	})
	if err != nil {
		return nil, err
	}
	return gen.PutPassword204Response{}, nil
}
