package platform_auth_transport_http

import (
	"fmt"
	"net/http"
	platform_logger "speaklink/internal/platform/logger"
	platform_transport_http_request "speaklink/internal/platform/transport/http/request"
	platform_transport_http_response "speaklink/internal/platform/transport/http/response"
	"speaklink/internal/users"
	"time"

	"github.com/google/uuid"
)

type RegisterUserRequest struct {
	Role        users.Role `json:"role" validate:"required,max=20"`
	Email       string     `json:"email" validate:"required,email,max=255"`
	Password    string     `json:"password" validate:"required,min=6,max=255"`
	FullName    string     `json:"full_name" validate:"required,max=255"`
	PhoneNumber *string    `json:"phone_number,omitempty" validate:"omitnil,max=20"`
	DateOfBirth *string    `json:"date_of_birth,omitempty" validate:"omitnil,datetime=2006-01-02"`
	ParentID    *string    `json:"parent_id,omitempty" validate:"omitnil,uuid_rfc4122"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	logger := platform_logger.GetFromContext(r)
	respHandler := platform_transport_http_response.NewHandler(w, logger)

	var req RegisterUserRequest
	if err := platform_transport_http_request.DecodeJSON(r, &req); err != nil {
		respHandler.Error("Request body could not be read properly", err)
		return
	}

	if fieldErrors, ok := platform_transport_http_request.Validate(&req); !ok {
		respHandler.ValidationError("Validation failed", fieldErrors)
		return
	}

	userDomain, err := mapRegisterUserRequestToDomain(&req)
	if err != nil {
		respHandler.Error("Failed to register user", err)
		return
	}

	createdUser, err := h.s.Register(r.Context(), userDomain, req.Password)
	if err != nil {
		respHandler.Error("Failed to register user", err)
		return
	}

	respHandler.JSON(http.StatusCreated, createdUser)
}

func mapRegisterUserRequestToDomain(req *RegisterUserRequest) (*users.User, error) {
	var dateOfBirth *time.Time
	if req.DateOfBirth != nil {
		parsedDate, err := time.Parse("2006-01-02", *req.DateOfBirth)
		if err != nil {
			return nil, fmt.Errorf("parsing date of birth: %w", err)
		}
		dateOfBirth = &parsedDate
	}

	var parentID *uuid.UUID
	if req.ParentID != nil {
		parsedID, err := uuid.Parse(*req.ParentID)
		if err != nil {
			return nil, fmt.Errorf("parsing parent ID: %w", err)
		}
		parentID = &parsedID
	}

	return &users.User{
		Role:        req.Role,
		Email:       req.Email,
		FullName:    req.FullName,
		PhoneNumber: req.PhoneNumber,
		DateOfBirth: dateOfBirth,
		ParentID:    parentID,
	}, nil
}
