package platform_transport_http_middleware

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"

	"github.com/google/uuid"
)

type ctxKeyReqID string

var reqid atomic.Uint64

const (
	RequestIDHeader             = "X-Request-ID"
	CtxKeyReqID     ctxKeyReqID = "request_id"
)

func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			requestID := r.Header.Get(RequestIDHeader)
			if requestID == "" {
				myid := reqid.Add(1)
				requestID = fmt.Sprintf("%s-%06d", uuid.New(), myid)
			}
			ctx = context.WithValue(ctx, CtxKeyReqID, requestID)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
		return http.HandlerFunc(fn)
	}
}

func GetRequestID(r *http.Request) string {
	if reqID, ok := r.Context().Value(CtxKeyReqID).(string); ok {
		return reqID
	}
	panic(fmt.Sprintf("request ID not found in context for HTTP request %s %s", r.Method, r.URL.Path))
}

func NextRequestID() uint64 {
	return reqid.Add(1)
}
