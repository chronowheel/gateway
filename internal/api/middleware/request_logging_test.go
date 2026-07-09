package middleware_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/chronowheel/gateway/internal/api/middleware"
)

type logRecord struct {
	Message string `json:"msg"`
	Level   string `json:"level"`
	Method  string `json:"method"`
	Path    string `json:"path"`
	Elapsed int64  `json:"elapsed"`
}

func TestRequestLogger(t *testing.T) {
	var logBuffer bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuffer, nil))

	mw := middleware.RequestLogger(logger)
	require.NotNil(t, mw)

	handlerCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		w.WriteHeader(http.StatusOK)
		n, err := w.Write([]byte("OK"))
		require.NoError(t, err)
		require.Greater(t, n, 0)
	})

	wrappedHandler := mw(nextHandler)

	req, err := http.NewRequest(http.MethodPost, "/v1/test-route", nil)
	require.NoError(t, err)

	rr := httptest.NewRecorder()
	wrappedHandler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	require.True(t, handlerCalled, "The underlying HTTP handler should have been executed")

	require.NotEmpty(t, logBuffer.String(), "Log output should not be empty")

	var record logRecord
	err = json.Unmarshal(logBuffer.Bytes(), &record)
	require.NoError(t, err, "The logged output should be valid JSON")

	require.Equal(t, "Request", record.Message)
	require.Equal(t, "INFO", record.Level)
	require.Equal(t, http.MethodPost, record.Method)
	require.Equal(t, "/v1/test-route", record.Path)

	require.GreaterOrEqual(t, record.Elapsed, int64(0), "Elapsed time should be a non-negative number")
}
