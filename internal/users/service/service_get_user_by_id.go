package users_service

import (
	"context"
	"speaklink/internal/users"

	"github.com/google/uuid"
)

func (s *Service) GetUserByID(ctx context.Context, id uuid.UUID) (*users.User, error) {
	u, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return u, nil
}
