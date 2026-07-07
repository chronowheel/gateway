package auth

import (
	"context"
	"fmt"
	"os"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

type (
	JWSValidator interface {
		ValidateJWS(ctx context.Context, jws string) (jwt.Token, error)
	}

	localValidator struct {
		keySet jwk.Set
	}
)

func NewLocalValidator(publicKeyPath string) (JWSValidator, error) {
	raw, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read public key file: %w", err)
	}

	key, err := jwk.ParseKey(raw, jwk.WithPEM(true))
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	if err := key.Set(jwk.KeyIDKey, KeyId); err != nil {
		return nil, fmt.Errorf("failed to assign key ID: %w", err)
	}

	if err := key.Set(jwk.AlgorithmKey, jwa.EdDSA()); err != nil {
		return nil, fmt.Errorf("failed to set algorithm: %w", err)
	}

	ks := jwk.NewSet()

	if err := ks.AddKey(key); err != nil {
		return nil, fmt.Errorf("failed to add public key: %w", err)
	}

	return &localValidator{
		keySet: ks,
	}, nil
}

func (v *localValidator) ValidateJWS(ctx context.Context, tokenString string) (jwt.Token, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	token, err := jwt.ParseString(tokenString, jwt.WithContext(ctx), jwt.WithKeySet(v.keySet), jwt.WithValidate(true))
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	return token, nil
}
