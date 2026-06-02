package users_transport_http

import (
	"fmt"
	"net/http"
	platform_logger "speaklink/internal/platform/logger"
	platform_transport_http "speaklink/internal/platform/transport/http"
	platform_transport_http_response "speaklink/internal/platform/transport/http/response"
	"strconv"
)

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	log := platform_logger.GetFromContext(r)
	respHandler := platform_transport_http_response.NewHandler(w, log)

	limit, offset, err := parsePaginationParams(r)
	if err != nil {
		respHandler.Error("Invalid pagination parameters", err)
		return
	}

	users, err := h.s.ListUsers(r.Context(), limit, offset)
	if err != nil {
		respHandler.Error("Failed to fetch users", err)
		return
	}
	respHandler.JSON(http.StatusOK, users)
}

func parsePaginationParams(r *http.Request) (limit, offset int, err error) {
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	if limitStr == "" {
		limit = 20 // default limit
	} else {
		limit, err = strconv.Atoi(limitStr)
		if err != nil || limit <= 0 {
			return 0, 0, fmt.Errorf("%w: invalid 'limit' parameter", platform_transport_http.ErrBadRequest)
		}
	}

	if offsetStr == "" {
		offset = 0 // default offset
	} else {
		offset, err = strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			return 0, 0, fmt.Errorf("%w: invalid 'offset' parameter", platform_transport_http.ErrBadRequest)
		}
	}

	return limit, offset, nil
}
