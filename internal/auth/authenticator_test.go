package auth_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/lestrrat-go/jwx/v3/jwt"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/chronowheel/gateway/internal/auth"
)

const PermissionsClaim = "perms"

type mockJWSValidator struct {
	mock.Mock
}

func (m *mockJWSValidator) ValidateJWS(ctx context.Context, jws string) (jwt.Token, error) {
	args := m.Called(ctx, jws)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(jwt.Token), args.Error(1)
}

func TestNewAuthenticator(t *testing.T) {
	t.Run("success - valid scheme, token, and scopes adds token to context", func(t *testing.T) {
		mockValidator := new(mockJWSValidator)

		mockToken := jwt.New()
		require.NoError(t, mockToken.Set(PermissionsClaim, []interface{}{"projects:read", "projects:write"}))

		mockValidator.On("ValidateJWS", mock.Anything, "super-secret-jws").Return(mockToken, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
		req.Header.Set("Authorization", "Bearer super-secret-jws")

		input := &openapi3filter.AuthenticationInput{
			SecuritySchemeName: auth.BearerAuthScheme,
			Scopes:             []string{"projects:read"}, // Request requires this scope
			RequestValidationInput: &openapi3filter.RequestValidationInput{
				Request: req,
			},
		}

		authenticator := auth.NewAuthenticator(mockValidator)
		require.NoError(t, authenticator(t.Context(), input))

		ctxToken := input.RequestValidationInput.Request.Context().Value(auth.JWTClaimsContextKey)
		require.NotNil(t, ctxToken)
		require.Equal(t, mockToken, ctxToken)

		mockValidator.AssertExpectations(t)
	})

	t.Run("failure - wrong security scheme name", func(t *testing.T) {
		mockValidator := new(mockJWSValidator)
		authenticator := auth.NewAuthenticator(mockValidator)

		input := &openapi3filter.AuthenticationInput{
			SecuritySchemeName: "basicAuth",
		}

		require.ErrorContains(t, authenticator(t.Context(), input), "security scheme basicAuth != bearerAuth")
	})

	t.Run("failure - missing authorization header", func(t *testing.T) {
		mockValidator := new(mockJWSValidator)
		authenticator := auth.NewAuthenticator(mockValidator)

		req := httptest.NewRequest(http.MethodGet, "/projects", nil)
		input := &openapi3filter.AuthenticationInput{
			SecuritySchemeName: auth.BearerAuthScheme,
			RequestValidationInput: &openapi3filter.RequestValidationInput{
				Request: req,
			},
		}

		require.ErrorIs(t, authenticator(t.Context(), input), auth.ErrNoAuthHeader)
	})

	t.Run("failure - malformed authorization header prefix", func(t *testing.T) {
		mockValidator := new(mockJWSValidator)
		authenticator := auth.NewAuthenticator(mockValidator)

		req := httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
		req.Header.Set("Authorization", "Token super-secret-jws") // Missing "Bearer " prefix

		input := &openapi3filter.AuthenticationInput{
			SecuritySchemeName: auth.BearerAuthScheme,
			RequestValidationInput: &openapi3filter.RequestValidationInput{
				Request: req,
			},
		}

		require.ErrorIs(t, authenticator(t.Context(), input), auth.ErrInvalidAuthHeader)
	})

	t.Run("failure - token signature validation fails", func(t *testing.T) {
		mockValidator := new(mockJWSValidator)
		mockValidator.On("ValidateJWS", mock.Anything, "bad-jws").
			Return(nil, errors.New("signature mismatch"))

		req := httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
		req.Header.Set("Authorization", "Bearer bad-jws")

		input := &openapi3filter.AuthenticationInput{
			SecuritySchemeName: auth.BearerAuthScheme,
			RequestValidationInput: &openapi3filter.RequestValidationInput{
				Request: req,
			},
		}

		authenticator := auth.NewAuthenticator(mockValidator)
		err := authenticator(t.Context(), input)

		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to validate jws token")
		mockValidator.AssertExpectations(t)
	})

	t.Run("failure - token missing required scope permissions", func(t *testing.T) {
		mockValidator := new(mockJWSValidator)

		mockToken := jwt.New()
		err := mockToken.Set(PermissionsClaim, []interface{}{"projects:read"})
		require.NoError(t, err)

		mockValidator.On("ValidateJWS", mock.Anything, "secret-jws").Return(mockToken, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
		req.Header.Set("Authorization", "Bearer secret-jws")

		input := &openapi3filter.AuthenticationInput{
			SecuritySchemeName: auth.BearerAuthScheme,
			Scopes:             []string{"projects:write"},
			RequestValidationInput: &openapi3filter.RequestValidationInput{
				Request: req,
			},
		}

		authenticator := auth.NewAuthenticator(mockValidator)
		require.ErrorIs(t, authenticator(t.Context(), input), auth.ErrClaimsInvalid)
		mockValidator.AssertExpectations(t)
	})
}
