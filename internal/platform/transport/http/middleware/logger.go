package platform_transport_http_middleware

import (
	"net/http"
	platform_logger "speaklink/internal/platform/logger"
	"time"

	"go.uber.org/zap"
)

func Logger(log *platform_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			if log == nil {
				panic("nil logger passed to Logger middleware")
			}

			ctx := r.Context()
			requestID := GetRequestID(r)

			l := log.With(
				zap.String("request_id", requestID),
				zap.String("method", r.Method),
				zap.String("url", r.URL.Path),
			)

			t1 := time.Now()

			ctx = platform_logger.PutInContext(r, &platform_logger.Logger{Logger: l})

			l.Info(">>> Received request", zap.Time("start_time", t1))

			ww := NewWrapResponseWriter(w)

			next.ServeHTTP(ww, r.WithContext(ctx))

			if ww.Status() < 500 {
				l.Info(
					"<<< Succeeded request",
					zap.Int("status_code", ww.Status()),
					zap.Duration("duration", time.Since(t1)),
				)
			}
		}
		return http.HandlerFunc(fn)
	}
}
