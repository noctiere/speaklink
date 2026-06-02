package users

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID  `json:"id"`
	Role         Role       `json:"role"`
	Status       Status     `json:"status"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"password_hash,omitempty"`
	FullName     string     `json:"full_name"`
	PhoneNumber  *string    `json:"phone_number,omitempty"`
	DateOfBirth  *time.Time `json:"date_of_birth,omitempty"`
	ParentID     *uuid.UUID `json:"parent_id,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleTeacher Role = "teacher"
	RoleStudent Role = "student"
	RoleParent  Role = "parent"
)

func ParseRole(role string) (Role, error) {
	switch role {
	case "admin":
		return RoleAdmin, nil
	case "teacher":
		return RoleTeacher, nil
	case "student":
		return RoleStudent, nil
	case "parent":
		return RoleParent, nil
	default:
		return "", fmt.Errorf("invalid user role: %s", role)
	}
}

func (r *Role) UnmarshalJSON(data []byte) error {
	var rawString string
	if err := json.Unmarshal(data, &rawString); err != nil {
		return fmt.Errorf("failed to unmarshal role: %w", err)
	}

	parsedRole := Role(rawString)
	switch parsedRole {
	case RoleAdmin, RoleTeacher, RoleStudent, RoleParent:
		*r = parsedRole
		return nil
	default:
		return fmt.Errorf("invalid role provided: '%s'", rawString)
	}
}

type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
	StatusArchived Status = "archived"
)

func ParseStatus(status string) (Status, error) {
	switch status {
	case "active":
		return StatusActive, nil
	case "inactive":
		return StatusInactive, nil
	case "archived":
		return StatusArchived, nil
	default:
		return "", fmt.Errorf("invalid user status: %s", status)
	}
}

func (s *Status) UnmarshalJSON(data []byte) error {
	var statusStr string
	if err := json.Unmarshal(data, &statusStr); err != nil {
		return fmt.Errorf("failed to unmarshal status: %w", err)
	}

	parsedStatus := Status(statusStr)
	switch parsedStatus {
	case StatusActive, StatusInactive, StatusArchived:
		*s = parsedStatus
		return nil
	default:
		return fmt.Errorf("invalid status provided: '%s'", statusStr)
	}
}

type Repository interface {
	Create(ctx context.Context, u *User) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	ListUsers(ctx context.Context, limit, offset int) ([]*User, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
}

type Service interface {
	Register(ctx context.Context, u *User, passwordPlainText string) (*User, error)
	ListUsers(ctx context.Context, limit, offset int) ([]*User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
}
