package platform_transport_http_middleware

import (
	"net/http"
	platform_logger "speaklink/internal/platform/logger"
	platform_transport_http_response "speaklink/internal/platform/transport/http/response"
)

func Recoverer() Middleware {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rvr := recover(); rvr != nil {
					if rvr == http.ErrAbortHandler {
						// Don't log or write a response for http.ErrAbortHandler, as it's used by the net/http package to signal that the connection should be closed.
						return
					}
					log := platform_logger.GetFromContext(r)
					respHandler := platform_transport_http_response.NewHandler(w, log)
					respHandler.Panic("[PANIC] Recovered during HTTP request handling", rvr)
				}
			}()
			next.ServeHTTP(w, r)
		}
		return http.HandlerFunc(fn)
	}
}
