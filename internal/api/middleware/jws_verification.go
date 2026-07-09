package middleware

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/chronowheel/gateway/internal/api"
	"github.com/chronowheel/gateway/internal/auth"
	"github.com/getkin/kin-openapi/openapi3filter"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"
)

func JWSVerification(v auth.JWSValidator, logger *slog.Logger) (func(http.Handler) http.Handler, error) {
	spec, err := api.GetSwagger()
	if err != nil {
		return nil, fmt.Errorf("loading spec: %w", err)
	}

	return nethttpmiddleware.OapiRequestValidatorWithOptions(spec,
		&nethttpmiddleware.Options{
			Options: openapi3filter.Options{
				AuthenticationFunc: auth.NewAuthenticator(v),
			},
			ErrorHandler: func(w http.ResponseWriter, message string, statusCode int) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(statusCode)

				if err := json.NewEncoder(w).Encode(api.ErrorResponse{
					Message: message,
				}); err != nil {
					logger.Error("encoding error", "error", err)
				}
			},
		},
	), nil
}
