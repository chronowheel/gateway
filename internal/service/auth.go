package service

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"

	"github.com/chronowheel/gateway/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

var (
	//go:embed sql/auth/login.sql
	loginSQL string

	ErrInvalidCredentials = errors.New("invalid credentials")
)

type (
	Auth interface {
		Login(ctx context.Context, email, password string) (string, error)
	}

	AuthImpl struct {
		DB          *sql.DB
		TokenIssuer *auth.TokenIssuer
	}
)

func (a *AuthImpl) Login(ctx context.Context, email, password string) (string, error) {
	var id, passwordHash string
	if err := a.DB.QueryRowContext(ctx, loginSQL, email).Scan(&id, &passwordHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrInvalidCredentials
		}

		return "", fmt.Errorf("failed to query login from DB: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := a.TokenIssuer.Generate(id, email, []string{})
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}
