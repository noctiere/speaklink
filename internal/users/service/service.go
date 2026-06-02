package users_service

import (
	"time"

	platform_auth "speaklink/internal/platform/auth"
	"speaklink/internal/users"
)

type Service struct {
	userRepo       users.Repository
	jwtSecret      string
	tokenDuration  time.Duration
	passwordHasher platform_auth.PasswordHasher
}

func NewService(repo users.Repository, secret string, tokenDuration time.Duration, passwordHasher platform_auth.PasswordHasher) users.Service {
	return &Service{
		userRepo:       repo,
		jwtSecret:      secret,
		tokenDuration:  tokenDuration,
		passwordHasher: passwordHasher,
	}
}
