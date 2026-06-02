package users_service

import (
	"context"
	"speaklink/internal/users"
)

func (s *Service) ListUsers(ctx context.Context, limit, offset int) ([]*users.User, error) {
	users, err := s.userRepo.ListUsers(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	return users, nil
}
