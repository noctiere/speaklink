package platform_transport_http_middleware

import "net/http"

type Middleware func(http.Handler) http.Handler

func Chain(finalHandler http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		finalHandler = middlewares[i](finalHandler)
	}
	return finalHandler
}
