package auth_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"github.com/chronowheel/gateway/internal/auth"
	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
	"github.com/stretchr/testify/require"
)

func TestLocalValidator(t *testing.T) {
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	pubBytes, err := x509.MarshalPKIXPublicKey(pubKey)
	require.NoError(t, err)

	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	})

	tmpDir := t.TempDir()
	pubKeyPath := filepath.Join(tmpDir, "public_key.pem")
	err = os.WriteFile(pubKeyPath, pubPEM, 0644)
	require.NoError(t, err)

	token := jwt.New()
	require.NoError(t, token.Set("sub", "user-456"))

	signerKey, err := jwk.Import(privKey)
	require.NoError(t, err)
	require.NoError(t, signerKey.Set(jwk.KeyIDKey, auth.KeyID))
	require.NoError(t, signerKey.Set(jwk.AlgorithmKey, jwa.EdDSA()))

	validTokenBytes, err := jwt.Sign(token, jwt.WithKey(jwa.EdDSA(), signerKey))
	require.NoError(t, err)

	t.Run("success - initializes validator and verifies valid token string", func(t *testing.T) {
		validator, err := auth.NewLocalValidator(pubKeyPath)
		require.NoError(t, err)
		require.NotNil(t, validator)

		parsedToken, err := validator.ValidateJWS(context.Background(), string(validTokenBytes))
		require.NoError(t, err)
		require.NotNil(t, parsedToken)

		subject, ok := parsedToken.Subject()
		require.True(t, ok, "Subject claim should exist on parsed token")
		require.Equal(t, "user-456", subject)
	})

	t.Run("failure - validation fails on malformed or invalid signatures", func(t *testing.T) {
		validator, err := auth.NewLocalValidator(pubKeyPath)
		require.NoError(t, err)

		_, err = validator.ValidateJWS(context.Background(), "invalid.token.string")
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to parse token")
	})

	t.Run("failure - initialization missing public key file error handling", func(t *testing.T) {
		_, err := auth.NewLocalValidator(filepath.Join(tmpDir, "does_not_exist.pem"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to read public key file")
	})

	t.Run("failure - initialization breaks on corrupted PEM file contents", func(t *testing.T) {
		badKeyPath := filepath.Join(tmpDir, "bad_key.pem")
		err = os.WriteFile(badKeyPath, []byte("this is not a valid PEM block"), 0644)
		require.NoError(t, err)

		_, err = auth.NewLocalValidator(badKeyPath)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to parse public key")
	})
}
