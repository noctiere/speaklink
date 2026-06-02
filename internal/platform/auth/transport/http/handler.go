package platform_auth_transport_http

import "speaklink/internal/users"

type Handler struct {
	s users.Service
}

func NewHandler(s users.Service) *Handler {
	return &Handler{
		s: s,
	}
}
