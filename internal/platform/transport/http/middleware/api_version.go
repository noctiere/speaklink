package platform_transport_http_middleware

import (
	"context"
	"fmt"
	"net/http"
)

type ctxKeyApiVersion string

type apiVersion string

const (
	ApiVersionHeader                  = "X-API-Version"
	CtxKeyApiVersion ctxKeyApiVersion = "api_version"
	ApiVersionV1     apiVersion       = "v1"
	ApiVersionV2     apiVersion       = "v2"
)

func ApiVersionCtx(apiVerCtx apiVersion) Middleware {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if v := ctx.Value(CtxKeyApiVersion); v != nil {
				panic(fmt.Sprintf("api version already exists in context for HTTP request %s %s: %v", r.Method, r.URL.Path, v))
			}
			ctx = context.WithValue(ctx, CtxKeyApiVersion, apiVerCtx)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
		return http.HandlerFunc(fn)
	}
}

func GetApiVersion(r *http.Request) string {
	if v := r.Context().Value(CtxKeyApiVersion); v != nil {
		if apiVer, ok := v.(string); ok {
			return apiVer
		}
	}
	panic(fmt.Sprintf("api version not found in context for HTTP request %s %s", r.Method, r.URL.Path))
}
