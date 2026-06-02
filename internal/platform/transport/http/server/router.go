package platform_transport_http_server

import (
	"speaklink/internal/database/postgres"
	auth "speaklink/internal/platform/auth"
	auth_http "speaklink/internal/platform/auth/transport/http"
	logger "speaklink/internal/platform/logger"
	http_middleware "speaklink/internal/platform/transport/http/middleware"
	http_router "speaklink/internal/platform/transport/http/router"
	users_repository "speaklink/internal/users/repository"
	users_service "speaklink/internal/users/service"
	users_http "speaklink/internal/users/transport/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func SetupRouter(db *postgres.Queries, log *logger.Logger) *http_router.Mux {
	r := chi.NewRouter()

	usersRepo := users_repository.NewPostgresRepository(db)
	usersService := users_service.NewService(usersRepo, "secret", time.Hour, auth.NewArgon2idHasher())
	usersHandler := users_http.NewHandler(usersService)

	authHandler := auth_http.NewHandler(usersService)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(
			http_middleware.ApiVersionCtx(http_middleware.ApiVersionV1),
			http_middleware.RequestID(),
			http_middleware.Logger(log),
			http_middleware.Recoverer(),
		)

		r.Route("/auth", func(r chi.Router) {
			authRoutes := authHandler.RegisterRoutes()
			for _, route := range authRoutes {
				for method, handler := range route.Handlers {
					r.Method(method, route.Pattern, handler)
				}
			}
		})

		r.Route("/users", func(r chi.Router) {
			usersRoutes := usersHandler.RegisterRoutes()
			for _, route := range usersRoutes {
				for method, handler := range route.Handlers {
					r.Method(method, route.Pattern, handler)
				}
			}
		})
	})

	return r
}
