package user

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
)

type fakeUsers struct {
	items map[string]repository.UserItem
}

func (f *fakeUsers) Get(_ context.Context, userID string) (*repository.UserItem, error) {
	if item, ok := f.items[userID]; ok {
		return &item, nil
	}
	return nil, nil
}

func (f *fakeUsers) Put(_ context.Context, item repository.UserItem) error {
	f.items[item.UserID] = item
	return nil
}

func (f *fakeUsers) PutIfAbsent(_ context.Context, item repository.UserItem) (bool, error) {
	if _, ok := f.items[item.UserID]; ok {
		return false, nil
	}
	f.items[item.UserID] = item
	return true, nil
}

type fakeCognito struct {
	email     string // the email attribute GetUser returns ("" for none)
	err       error  // returned by every call
	updateErr error  // returned by UpdateUserAttributes only

	calls []string // "<operation> <token> <args>"
}

func (f *fakeCognito) GetUser(_ context.Context, in *cognitoidentityprovider.GetUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.GetUserOutput, error) {
	f.calls = append(f.calls, "GetUser "+aws.ToString(in.AccessToken))
	if f.err != nil {
		return nil, f.err
	}
	out := &cognitoidentityprovider.GetUserOutput{UserAttributes: []types.AttributeType{{Name: aws.String("sub"), Value: aws.String("user-1")}}}
	if f.email != "" {
		out.UserAttributes = append(out.UserAttributes, types.AttributeType{Name: aws.String("email"), Value: aws.String(f.email)})
	}
	return out, nil
}

func (f *fakeCognito) UpdateUserAttributes(_ context.Context, in *cognitoidentityprovider.UpdateUserAttributesInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.UpdateUserAttributesOutput, error) {
	attrs := make([]string, 0, len(in.UserAttributes))
	for _, a := range in.UserAttributes {
		attrs = append(attrs, aws.ToString(a.Name)+"="+aws.ToString(a.Value))
	}
	f.calls = append(f.calls, "UpdateUserAttributes "+aws.ToString(in.AccessToken)+" "+strings.Join(attrs, ","))
	return &cognitoidentityprovider.UpdateUserAttributesOutput{}, errors.Join(f.err, f.updateErr)
}

func (f *fakeCognito) ChangePassword(_ context.Context, in *cognitoidentityprovider.ChangePasswordInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ChangePasswordOutput, error) {
	f.calls = append(f.calls, "ChangePassword "+aws.ToString(in.AccessToken)+" "+aws.ToString(in.PreviousPassword)+" "+aws.ToString(in.ProposedPassword))
	return &cognitoidentityprovider.ChangePasswordOutput{}, f.err
}

// request describes the signed-in user of a test request.
type request struct {
	method, path, body string
	claims             *auth.Claims
}

func serve(t *testing.T, users *fakeUsers, cognito *fakeCognito, req request) *httptest.ResponseRecorder {
	t.Helper()
	h := testutil.ServerWithClaims(t, func(*http.Request) (auth.Claims, bool) {
		if req.claims == nil {
			return auth.Claims{}, false
		}
		return *req.claims, true
	}, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{Users: users, Cognito: cognito}))
	})
	return testutil.Do(h, req.method, req.path, "", req.body)
}

var user1 = &auth.Claims{Subject: "user-1", AccessToken: "token-1"}

const unexpected = `{"errors":[{"errorCode":"UNEXPECTED_ERROR","errorLevel":"ERROR","errorMessage":"Unexpected error occurred."}]}`

func TestGetUsers(t *testing.T) {
	get := request{method: http.MethodGet, path: "/api/v1/users", claims: user1}

	t.Run("stored profile", func(t *testing.T) {
		users := &fakeUsers{items: map[string]repository.UserItem{"user-1": {UserID: "user-1", UserName: "Name", EmailAddress: "a@example.com"}}}
		cognito := &fakeCognito{}
		rec := serve(t, users, cognito, get)
		testutil.AssertJSON(t, rec, 200, `{"userId":"user-1","userName":"Name","emailAddress":"a@example.com"}`)
		if len(cognito.calls) != 0 {
			t.Errorf("called Cognito: %v", cognito.calls)
		}
	})

	t.Run("new user with an email claim", func(t *testing.T) {
		users := &fakeUsers{items: map[string]repository.UserItem{}}
		cognito := &fakeCognito{}
		req := get
		req.claims = &auth.Claims{Subject: "user-1", Email: "claim@example.com", AccessToken: "token-1"}
		rec := serve(t, users, cognito, req)
		testutil.AssertJSON(t, rec, 200, `{"userId":"user-1","userName":"claim@example.com","emailAddress":"claim@example.com"}`)
		if len(cognito.calls) != 0 {
			t.Errorf("called Cognito: %v", cognito.calls)
		}
		if users.items["user-1"].EmailAddress != "claim@example.com" {
			t.Errorf("saved %+v", users.items["user-1"])
		}
	})

	t.Run("new user gets the email from Cognito", func(t *testing.T) {
		users := &fakeUsers{items: map[string]repository.UserItem{}}
		cognito := &fakeCognito{email: "cognito@example.com"}
		rec := serve(t, users, cognito, get)
		testutil.AssertJSON(t, rec, 200, `{"userId":"user-1","userName":"cognito@example.com","emailAddress":"cognito@example.com"}`)
		if want := []string{"GetUser token-1"}; !reflect.DeepEqual(cognito.calls, want) {
			t.Errorf("calls = %v, want %v", cognito.calls, want)
		}
		if _, ok := users.items["user-1"]; !ok {
			t.Error("the profile was not saved")
		}
	})

	t.Run("new user without an email", func(t *testing.T) {
		users := &fakeUsers{items: map[string]repository.UserItem{}}
		rec := serve(t, users, &fakeCognito{}, get)
		testutil.AssertJSON(t, rec, 500, unexpected)
		if len(users.items) != 0 {
			t.Error("saved a profile without an email")
		}
	})

	t.Run("Cognito failure", func(t *testing.T) {
		rec := serve(t, &fakeUsers{items: map[string]repository.UserItem{}}, &fakeCognito{err: errors.New("boom")}, get)
		testutil.AssertJSON(t, rec, 500, unexpected)
	})

	t.Run("without a user", func(t *testing.T) {
		req := get
		req.claims = nil
		rec := serve(t, &fakeUsers{items: map[string]repository.UserItem{}}, &fakeCognito{}, req)
		if rec.Code != 401 {
			t.Errorf("status = %d", rec.Code)
		}
	})
}

func TestPutUsers(t *testing.T) {
	put := request{method: http.MethodPut, path: "/api/v1/users", body: `{"userName":"New","emailAddress":"new@example.com"}`, claims: user1}

	t.Run("updates Cognito, then the profile", func(t *testing.T) {
		users := &fakeUsers{items: map[string]repository.UserItem{"user-1": {UserID: "user-1", UserName: "Old", EmailAddress: "old@example.com"}}}
		cognito := &fakeCognito{email: "old@example.com"}
		rec := serve(t, users, cognito, put)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d; body %s", rec.Code, rec.Body)
		}
		if want := []string{"GetUser token-1", "UpdateUserAttributes token-1 email=new@example.com"}; !reflect.DeepEqual(cognito.calls, want) {
			t.Errorf("calls = %v, want %v", cognito.calls, want)
		}
		if want := (repository.UserItem{UserID: "user-1", UserName: "New", EmailAddress: "new@example.com"}); users.items["user-1"] != want {
			t.Errorf("saved %+v", users.items["user-1"])
		}
	})

	t.Run("an unchanged email is not sent to Cognito", func(t *testing.T) {
		// The stored address differs from the one in Cognito: the latter decides, and the profile follows it.
		users := &fakeUsers{items: map[string]repository.UserItem{"user-1": {UserID: "user-1", UserName: "Old", EmailAddress: "old@example.com"}}}
		cognito := &fakeCognito{email: "new@example.com"}
		rec := serve(t, users, cognito, put)
		testutil.AssertStatus(t, rec, http.StatusNoContent)
		if want := []string{"GetUser token-1"}; !reflect.DeepEqual(cognito.calls, want) {
			t.Errorf("calls = %v, want %v", cognito.calls, want)
		}
		if want := (repository.UserItem{UserID: "user-1", UserName: "New", EmailAddress: "new@example.com"}); users.items["user-1"] != want {
			t.Errorf("saved %+v", users.items["user-1"])
		}
	})

	for name, cognito := range map[string]*fakeCognito{
		"GetUser":              {err: errors.New("boom")},
		"UpdateUserAttributes": {email: "old@example.com", updateErr: errors.New("boom")},
	} {
		t.Run("Cognito failure leaves the profile untouched: "+name, func(t *testing.T) {
			old := repository.UserItem{UserID: "user-1", UserName: "Old", EmailAddress: "old@example.com"}
			users := &fakeUsers{items: map[string]repository.UserItem{"user-1": old}}
			rec := serve(t, users, cognito, put)
			testutil.AssertJSON(t, rec, 500, unexpected)
			if users.items["user-1"] != old {
				t.Errorf("profile changed to %+v", users.items["user-1"])
			}
		})
	}

	t.Run("invalid email is rejected before Cognito", func(t *testing.T) {
		cognito := &fakeCognito{}
		req := put
		req.body = `{"userName":"New","emailAddress":"not-an-email"}`
		rec := serve(t, &fakeUsers{items: map[string]repository.UserItem{}}, cognito, req)
		testutil.AssertJSON(t, rec, 400, `{"errors":[{"errorCode":"VALIDATION_ERROR","errorItem":["emailAddress"],"errorLevel":"WARN","errorMessage":"must be a well-formed email address"}]}`)
		if len(cognito.calls) != 0 {
			t.Errorf("called Cognito: %v", cognito.calls)
		}
	})

	t.Run("empty body", func(t *testing.T) {
		req := put
		req.body = ""
		rec := serve(t, &fakeUsers{items: map[string]repository.UserItem{}}, &fakeCognito{}, req)
		testutil.AssertJSON(t, rec, 400, `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Request body is required."}]}`)
	})
}

func TestPutPassword(t *testing.T) {
	put := request{method: http.MethodPut, path: "/api/v1/users/password", body: `{"oldPassword":"oldPass123","newPassword":"newPass456"}`, claims: user1}

	t.Run("changes the password in Cognito", func(t *testing.T) {
		cognito := &fakeCognito{}
		rec := serve(t, &fakeUsers{items: map[string]repository.UserItem{}}, cognito, put)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d; body %s", rec.Code, rec.Body)
		}
		if want := []string{"ChangePassword token-1 oldPass123 newPass456"}; !reflect.DeepEqual(cognito.calls, want) {
			t.Errorf("calls = %v, want %v", cognito.calls, want)
		}
	})

	t.Run("Cognito rejects the old password", func(t *testing.T) {
		rec := serve(t, &fakeUsers{items: map[string]repository.UserItem{}}, &fakeCognito{err: &types.NotAuthorizedException{}}, put)
		testutil.AssertJSON(t, rec, 500, unexpected)
	})

	t.Run("too short", func(t *testing.T) {
		req := put
		req.body = `{"oldPassword":"oldPass123","newPassword":"short"}`
		rec := serve(t, &fakeUsers{items: map[string]repository.UserItem{}}, &fakeCognito{}, req)
		testutil.AssertJSON(t, rec, 400, `{"errors":[{"errorCode":"VALIDATION_ERROR","errorItem":["newPassword"],"errorLevel":"WARN","errorMessage":"size must be between 8 and 32"}]}`)
	})
}
