package auth

import (
	"fmt"
	"os"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

const (
	EmailClaim       = "email"
	PermissionsClaim = "perms"

	KeyID = "ed25519-v1"
)

type (
	TokenIssuer struct {
		privateKey jwk.Key
		issuer     string
	}
)

func NewTokenIssuer(privateKeyPath string, issuer string) (*TokenIssuer, error) {
	raw, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}

	key, err := jwk.ParseKey(raw, jwk.WithPEM(true))
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	if err := key.Set(jwk.KeyIDKey, KeyID); err != nil {
		return nil, fmt.Errorf("failed to set kid: %w", err)
	}

	if err := key.Set(jwk.AlgorithmKey, jwa.EdDSA()); err != nil {
		return nil, fmt.Errorf("failed to set algorithm: %w", err)
	}

	return &TokenIssuer{
		privateKey: key,
		issuer:     issuer,
	}, nil
}

func (i *TokenIssuer) Generate(userID string, email string, permissions []string) (string, error) {
	tok, err := jwt.NewBuilder().
		Subject(userID).
		Issuer(i.issuer).
		IssuedAt(time.Now()).
		Expiration(time.Now().Add(24*time.Hour)).
		Claim(EmailClaim, email).
		Claim(PermissionsClaim, permissions).
		Build()
	if err != nil {
		return "", fmt.Errorf("failed to build token: %w", err)
	}

	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.EdDSA(), i.privateKey))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return string(signed), nil
}
