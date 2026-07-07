package service

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"

	"github.com/clockwerk-labs/daemon/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type (
	Auth struct {
		DB          *sql.DB
		TokenIssuer *auth.TokenIssuer
	}
)

var (
	//go:embed sql/auth/login.sql
	loginSql string

	ErrInvalidCredentials = errors.New("invalid credentials")
)

func (a *Auth) Login(ctx context.Context, email, password string) (string, error) {
	var id, passwordHash string
	if err := a.DB.QueryRowContext(ctx, loginSql, email).Scan(&id, &passwordHash); err != nil {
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
