package platform_transport_http_middleware

import (
	"context"
	"net/http"
	platform_logger "speaklink/internal/platform/logger"
	platform_transport_http_response "speaklink/internal/platform/transport/http/response"
	"strconv"
)

type PaginationParams struct {
	Page   int
	Limit  int32
	Offset int32
}

const (
	ctxKeyPagination = "pagination"
	defaultLimit     = 20
	defaultOffset    = 0

	// Security: Enforce a maximum limit to prevent abuse
	maxLimit = 100
)

func Paginate() Middleware {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			logger := platform_logger.GetFromContext(r)
			respHandler := platform_transport_http_response.NewHandler(w, logger)
			params, err := parsePaginationParams(r)
			if err != nil {
				respHandler.Error()
				return
			}

			ctx := context.WithValue(r.Context(), ctxKeyPagination, params)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		}
		return http.HandlerFunc(fn)
	}
}

func parsePaginationParams(r *http.Request) PaginationParams {
	pageStr := r.URL.Query().Get("page")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = defaultPage
	}

	limitStr := r.URL.Query().Get("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = defaultLimit
	}

	if limit > maxLimit {
		limit = maxLimit
	}

	offset := (page - 1) * limit

	params := PaginationParams{
		Page:   page,
		Limit:  int32(limit),
		Offset: int32(offset),
	}

	return params
}
