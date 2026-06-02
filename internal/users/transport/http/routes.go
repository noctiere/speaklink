package users_transport_http

import (
	"net/http"
	platform_transport_http_router "speaklink/internal/platform/transport/http/router"
)

func (h *Handler) RegisterRoutes() []platform_transport_http_router.Route {
	return []platform_transport_http_router.Route{
		{
			Pattern: "/",
			Handlers: map[string]http.Handler{
				http.MethodGet: http.HandlerFunc(h.ListUsers),
			},
		},
		{
			Pattern: "/{userID}",
			Handlers: map[string]http.Handler{
				http.MethodGet: http.HandlerFunc(h.GetUserByID),
			},
		},
	}
}
