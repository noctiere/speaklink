package users_service

import (
	"context"
	"fmt"
	"net/mail"
	platform_transport_http "speaklink/internal/platform/transport/http"
	"speaklink/internal/users"
	"time"

	"github.com/google/uuid"
)

func (s *Service) Register(ctx context.Context, u *users.User, passwordPlainText string) (*users.User, error) {
	u.ID = uuid.New()
	u.Status = users.StatusActive

	parsedEmail, err := mail.ParseAddress(u.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email format: %w", err)
	}
	u.Email = parsedEmail.Address
	if _, err := s.userRepo.GetByEmail(ctx, u.Email); err == nil {
		return nil, fmt.Errorf("%w: email already in use", platform_transport_http.ErrUnprocessableEntity)
	}

	hashedPassword, err := s.passwordHasher.Hash(passwordPlainText)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}
	u.PasswordHash = hashedPassword

	// TODO: Validate fullName, phoneNumber, and parentID if necessary

	if u.DateOfBirth != nil {
		if time.Since(*u.DateOfBirth) < 0 {
			return nil, fmt.Errorf("%w: date of birth cannot be in the future", platform_transport_http.ErrUnprocessableEntity)
		}
	}

	createdUser, err := s.userRepo.Create(ctx, u)
	if err != nil {
		return nil, err
	}

	return createdUser, nil
}
