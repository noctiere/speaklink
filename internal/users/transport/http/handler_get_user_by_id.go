package users_transport_http

import (
	"fmt"
	"net/http"
	platform_logger "speaklink/internal/platform/logger"
	platform_transport_http "speaklink/internal/platform/transport/http"
	platform_transport_http_response "speaklink/internal/platform/transport/http/response"

	"github.com/google/uuid"
)

func (h *Handler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	log := platform_logger.GetFromContext(r)
	respHandler := platform_transport_http_response.NewHandler(w, log)

	id := r.PathValue("userID")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		respHandler.Error(
			"Invalid user ID format provided in URL path",
			fmt.Errorf(
				"%w: invalid user id format in URL path: %s",
				platform_transport_http.ErrBadRequest,
				id,
			),
		)
		return
	}

	user, err := h.s.GetUserByID(r.Context(), parsedID)
	if err != nil {
		respHandler.Error("Failed to fetch user", err)
		return
	}

	respHandler.JSON(http.StatusOK, user)
}
