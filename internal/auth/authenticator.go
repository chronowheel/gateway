package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

const (
	BearerPrefix     = "Bearer "
	BearerAuthScheme = "bearerAuth"
)

var (
	JWTClaimsContextKey = contextKey{}

	ErrNoAuthHeader      = errors.New("authorization header is missing")
	ErrInvalidAuthHeader = errors.New("authorization header is malformed")
	ErrClaimsInvalid     = errors.New("provided claims do not match expected scopes")
)

type (
	contextKey struct{}
)

func NewAuthenticator(v JWSValidator) openapi3filter.AuthenticationFunc {
	return func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
		if input.SecuritySchemeName != BearerAuthScheme {
			return fmt.Errorf("security scheme %s != %s", input.SecuritySchemeName, BearerAuthScheme)
		}

		jws, err := getJWSFromRequest(input.RequestValidationInput.Request)
		if err != nil {
			return err
		}

		token, err := v.ValidateJWS(ctx, jws)
		if err != nil {
			return fmt.Errorf("failed to validate jws token: %w", err)
		}

		if err := verifyTokenPermissions(input.Scopes, token); err != nil {
			return fmt.Errorf("failed to validate token permissions: %w", err)
		}

		*input.RequestValidationInput.Request = *input.RequestValidationInput.Request.
			WithContext(context.WithValue(ctx, JWTClaimsContextKey, token))

		return nil
	}
}

func getTokenPermissions(t jwt.Token) ([]string, error) {
	if !t.Has(PermissionsClaim) {
		// If the perms aren't found, it means that the token has none, but it has
		// passed signature validation by now, so it's a valid token, so we return
		// the empty list.
		return make([]string, 0), nil
	}

	var rawList []interface{}
	if err := t.Get(PermissionsClaim, &rawList); err != nil {
		return nil, fmt.Errorf("getting %q claim: %w", PermissionsClaim, err)
	}

	claims := make([]string, len(rawList))
	for i, rawClaim := range rawList {
		claim, ok := rawClaim.(string)
		if !ok {
			return nil, fmt.Errorf("%s[%d] is not a string", PermissionsClaim, i)
		}
		claims[i] = claim
	}

	return claims, nil
}

func verifyTokenPermissions(expectedClaims []string, t jwt.Token) error {
	claims, err := getTokenPermissions(t)
	if err != nil {
		return fmt.Errorf("getting claims from token: %w", err)
	}

	claimsMap := make(map[string]bool, len(claims))
	for _, c := range claims {
		claimsMap[c] = true
	}

	for _, e := range expectedClaims {
		if !claimsMap[e] {
			return ErrClaimsInvalid
		}
	}

	return nil
}

func getJWSFromRequest(req *http.Request) (string, error) {
	authHdr := req.Header.Get("Authorization")
	if authHdr == "" {
		return "", ErrNoAuthHeader
	}

	if !strings.HasPrefix(authHdr, BearerPrefix) {
		return "", ErrInvalidAuthHeader
	}

	return strings.TrimPrefix(authHdr, BearerPrefix), nil
}
