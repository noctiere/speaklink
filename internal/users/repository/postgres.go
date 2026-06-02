package users_repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"speaklink/internal/database/postgres"
	platform_transport_http "speaklink/internal/platform/transport/http"
	"speaklink/internal/users"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// postgresRepository implements the Repository interface using sqlc-generated code.
// It remains unexported (private) to force the rest of the application to rely
// strictly on the domain.Repository interface.
type postgresRepository struct {
	q postgres.Querier
}

// NewPostgresRepository constructs a new PostgreSQL-backed user repository.
// It accepts the sqlc Querier interface, allowing seamless switching between
// a standard database connection pool and a database transaction.
func NewPostgresRepository(q postgres.Querier) users.Repository {
	return &postgresRepository{
		q: q,
	}
}

func (r *postgresRepository) Create(ctx context.Context, u *users.User) (*users.User, error) {
	params := postgres.CreateUserParams{
		ID:           u.ID,
		Role:         u.Role,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		FullName:     u.FullName,
		PhoneNumber:  u.PhoneNumber,
		DateOfBirth:  u.DateOfBirth,
		ParentID:     u.ParentID,
	}

	createdUser, err := r.q.CreateUser(ctx, params)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // Unique violation
			if pgErr.ConstraintName == "users_email_key" {
				return nil, fmt.Errorf("%w: email already exists", platform_transport_http.ErrUnprocessableEntity)
			}
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &users.User{
		ID:          createdUser.ID,
		Role:        createdUser.Role,
		Status:      createdUser.Status,
		Email:       createdUser.Email,
		FullName:    createdUser.FullName,
		PhoneNumber: createdUser.PhoneNumber,
		DateOfBirth: createdUser.DateOfBirth,
		ParentID:    createdUser.ParentID,
		CreatedAt:   createdUser.CreatedAt.Time,
		UpdatedAt:   createdUser.UpdatedAt.Time,
	}, nil
}

func (r *postgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*users.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: user not found", platform_transport_http.ErrNotFound)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	u := &users.User{
		ID:          row.ID,
		Role:        row.Role,
		Status:      row.Status,
		Email:       row.Email,
		FullName:    row.FullName,
		PhoneNumber: row.PhoneNumber,
		DateOfBirth: row.DateOfBirth,
		ParentID:    row.ParentID,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}

	return u, nil
}

// GetUserByEmailForLogin retrieves a user by their email address for login purposes.
func (r *postgresRepository) GetByEmail(ctx context.Context, email string) (*users.User, error) {
	row, err := r.q.GetUserByEmailForLogin(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: user not found", platform_transport_http.ErrNotFound)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if row.Status != users.StatusActive {
		return nil, fmt.Errorf("%w: user account is not active", platform_transport_http.ErrForbidden)
	}

	u := &users.User{
		ID:           row.ID,
		Role:         row.Role,
		Status:       row.Status,
		PasswordHash: row.PasswordHash,
	}

	return u, nil
}

func (r *postgresRepository) ListUsers(ctx context.Context, limit, offset int) ([]*users.User, error) {
	listUsersParams := postgres.ListUsersParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	}
	rows, err := r.q.ListUsers(ctx, listUsersParams)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	usersList := make([]*users.User, 0, len(rows))
	for _, row := range rows {
		u := &users.User{
			ID:          row.ID,
			Role:        row.Role,
			Status:      row.Status,
			Email:       row.Email,
			FullName:    row.FullName,
			PhoneNumber: row.PhoneNumber,
			DateOfBirth: row.DateOfBirth,
			ParentID:    row.ParentID,
			CreatedAt:   row.CreatedAt.Time,
			UpdatedAt:   row.UpdatedAt.Time,
		}
		usersList = append(usersList, u)
	}

	return usersList, nil
}

func (r *postgresRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	if err := r.q.SoftDeleteUser(ctx, id); err != nil {
		return fmt.Errorf("failed to soft delete user: %w", err)
	}
	return nil
}
