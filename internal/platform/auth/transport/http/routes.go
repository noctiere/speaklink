package platform_auth_transport_http

import (
	"net/http"
	platform_transport_http_router "speaklink/internal/platform/transport/http/router"
)

func (h *Handler) RegisterRoutes() []platform_transport_http_router.Route {
	return []platform_transport_http_router.Route{
		{Pattern: "/register", Handlers: map[string]http.Handler{http.MethodPost: http.HandlerFunc(h.Register)}},
		{Pattern: "/login", Handlers: map[string]http.Handler{http.MethodPost: http.HandlerFunc(h.Login)}},
	}
}
