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

func TestTokenIssuer(t *testing.T) {
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	privBytes, err := x509.MarshalPKCS8PrivateKey(privKey)
	require.NoError(t, err)

	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privBytes,
	})

	tmpDir := t.TempDir()
	privKeyPath := filepath.Join(tmpDir, "private_key.pem")
	err = os.WriteFile(privKeyPath, privPEM, 0600)
	require.NoError(t, err)

	issuerName := "chronowheel-auth"

	t.Run("success - generates a valid signed token with expected claims", func(t *testing.T) {
		issuer, err := auth.NewTokenIssuer(privKeyPath, issuerName)
		require.NoError(t, err)
		require.NotNil(t, issuer)

		expectedUserID := "user-123"
		expectedEmail := "test@chronowheel.com"
		expectedPerms := []string{"projects:read", "projects:write"}

		tokenString, err := issuer.Generate(expectedUserID, expectedEmail, expectedPerms)
		require.NoError(t, err)
		require.NotEmpty(t, tokenString)

		pubKeyJWK, err := jwk.Import(pubKey)
		require.NoError(t, err)
		require.NoError(t, pubKeyJWK.Set(jwk.KeyIDKey, auth.KeyID))
		require.NoError(t, pubKeyJWK.Set(jwk.AlgorithmKey, jwa.EdDSA()))

		ks := jwk.NewSet()
		err = ks.AddKey(pubKeyJWK)
		require.NoError(t, err)

		parsedToken, err := jwt.ParseString(
			tokenString,
			jwt.WithContext(context.Background()),
			jwt.WithKeySet(ks),
			jwt.WithValidate(true),
		)
		require.NoError(t, err, "The generated token should be readable using its corresponding public layout")

		sub, ok := parsedToken.Subject()
		require.True(t, ok)
		require.Equal(t, expectedUserID, sub)

		iss, ok := parsedToken.Issuer()
		require.True(t, ok)
		require.Equal(t, issuerName, iss)

		_, ok = parsedToken.Expiration()
		require.True(t, ok, "Expiration should be assigned by builder")

		var actualEmail string
		err = parsedToken.Get(auth.EmailClaim, &actualEmail)
		require.NoError(t, err)
		require.Equal(t, expectedEmail, actualEmail)

		var rawPerms []interface{}
		err = parsedToken.Get(auth.PermissionsClaim, &rawPerms)
		require.NoError(t, err)

		actualPerms := make([]string, len(rawPerms))
		for i, p := range rawPerms {
			actualPerms[i] = p.(string)
		}
		require.Equal(t, expectedPerms, actualPerms)
	})

	t.Run("failure - initialization error when key file does not exist", func(t *testing.T) {
		_, err := auth.NewTokenIssuer(filepath.Join(tmpDir, "missing.pem"), issuerName)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to read private key")
	})

	t.Run("failure - initialization error when key file contains garbage data", func(t *testing.T) {
		badKeyPath := filepath.Join(tmpDir, "bad_key.pem")
		err = os.WriteFile(badKeyPath, []byte("definitely not a pem block"), 0600)
		require.NoError(t, err)

		_, err = auth.NewTokenIssuer(badKeyPath, issuerName)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to parse private key")
	})
}
