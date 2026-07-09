package middleware_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lestrrat-go/jwx/v3/jwt"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/chronowheel/gateway/internal/api/middleware"
)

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

func TestJWSVerification(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("success - valid request passes through middleware", func(t *testing.T) {
		mockToken := jwt.New()
		require.NoError(t, mockToken.Set("sub", "user-123"))

		mockValidator := new(mockJWSValidator)
		mockValidator.On("ValidateJWS", mock.Anything, "valid-token").Return(mockToken, nil)

		mw, err := middleware.JWSVerification(mockValidator, logger)
		require.NoError(t, err)

		handlerCalled := false
		nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handlerCalled = true
			w.WriteHeader(http.StatusOK)
		})

		wrappedHandler := mw(nextHandler)

		req, err := http.NewRequest(http.MethodGet, "/projects", nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer valid-token")

		rr := httptest.NewRecorder()
		wrappedHandler.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)
		require.True(t, handlerCalled, "The inner HTTP handler should have been called")
		mockValidator.AssertExpectations(t)
	})

	t.Run("failure - authentication fails triggers ErrorHandler", func(t *testing.T) {
		mockValidator := new(mockJWSValidator)
		mockValidator.On("ValidateJWS", mock.Anything, "bad-token").Return(nil, errors.New("invalid signature"))

		mw, err := middleware.JWSVerification(mockValidator, logger)
		require.NoError(t, err)

		nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("The inner handler should not be called on auth failure")
		})

		wrappedHandler := mw(nextHandler)

		req, err := http.NewRequest(http.MethodGet, "/projects", nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer bad-token")

		rr := httptest.NewRecorder()
		wrappedHandler.ServeHTTP(rr, req)

		require.Equal(t, http.StatusUnauthorized, rr.Code) // Or whatever status code your authenticator assigns
		require.Equal(t, "application/json", rr.Header().Get("Content-Type"))
		require.Contains(t, rr.Body.String(), `"message":`)
		mockValidator.AssertExpectations(t)
	})
}
