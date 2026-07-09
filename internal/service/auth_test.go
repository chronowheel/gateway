//go:build integration
// +build integration

package service_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/lib/pq" // Ensure your database driver is imported
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"golang.org/x/crypto/bcrypt"

	"github.com/chronowheel/gateway/internal/auth"
	"github.com/chronowheel/gateway/internal/service"
)

func TestAuthImpl_Login_Integration(t *testing.T) {
	_, privKey, err := ed25519.GenerateKey(rand.Reader)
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

	issuer, err := auth.NewTokenIssuer(privKeyPath, "chronowheel-auth-integration")
	require.NoError(t, err)

	pgContainer, err := postgres.Run(
		t.Context(),
		"postgres:16-alpine",
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("test_user"),
		postgres.WithPassword("test_pass"),
		postgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, testcontainers.TerminateContainer(pgContainer))
	})

	connStr, err := pgContainer.ConnectionString(t.Context(), "sslmode=disable")
	require.NoError(t, err)

	db, err := sql.Open("postgres", connStr)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL
		);
	`)
	require.NoError(t, err)

	userID := "user-uuid-123"
	userEmail := "integration@chronowheel.com"
	rawPassword := "SuperSecure123!"

	hash, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	require.NoError(t, err)

	_, err = db.Exec("INSERT INTO users (id, email, password_hash) VALUES ($1, $2, $3)", userID, userEmail, string(hash))
	require.NoError(t, err)

	authSvc := &service.AuthImpl{
		DB:          db,
		TokenIssuer: issuer,
	}

	t.Run("success - valid login returns a signed JWT token", func(t *testing.T) {
		token, err := authSvc.Login(t.Context(), userEmail, rawPassword)

		require.NoError(t, err)
		require.NotEmpty(t, token)
	})

	t.Run("failure - invalid password returns ErrInvalidCredentials", func(t *testing.T) {
		token, err := authSvc.Login(t.Context(), userEmail, "wrong-password")

		require.ErrorIs(t, err, service.ErrInvalidCredentials)
		require.Empty(t, token)
	})

	t.Run("failure - unregistered email returns ErrInvalidCredentials", func(t *testing.T) {
		token, err := authSvc.Login(t.Context(), "unknown@chronowheel.com", rawPassword)

		require.ErrorIs(t, err, service.ErrInvalidCredentials)
		require.Empty(t, token)
	})
}
