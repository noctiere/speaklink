package platform_transport_http_response

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	platform_logger "speaklink/internal/platform/logger"
	platform_transport_http "speaklink/internal/platform/transport/http"

	"go.uber.org/zap"
)

type Handler struct {
	w   http.ResponseWriter
	log *platform_logger.Logger
}

func NewHandler(w http.ResponseWriter, log *platform_logger.Logger) *Handler {
	return &Handler{
		w:   w,
		log: log,
	}
}

func (h *Handler) JSON(statusCode int, payload any) {
	h.w.Header().Set("Content-Type", "application/json")
	h.w.WriteHeader(statusCode)

	if err := json.NewEncoder(h.w).Encode(payload); err != nil {
		h.log.Error("Failed to write JSON response", zap.Error(err))
	}
}

func (h *Handler) Error(msg string, err error) {
	var (
		statusCode int
		logFunc    func(msg string, fields ...zap.Field)
	)

	switch {
	case errors.Is(err, platform_transport_http.ErrBadRequest):
		statusCode = http.StatusBadRequest
		logFunc = h.log.Warn
	case errors.Is(err, platform_transport_http.ErrUnauthorized):
		statusCode = http.StatusUnauthorized
		logFunc = h.log.Info
	case errors.Is(err, platform_transport_http.ErrForbidden):
		statusCode = http.StatusForbidden
		logFunc = h.log.Warn
	case errors.Is(err, platform_transport_http.ErrNotFound):
		statusCode = http.StatusNotFound
		logFunc = h.log.Debug
	case errors.Is(err, platform_transport_http.ErrConflict):
		statusCode = http.StatusConflict
		logFunc = h.log.Warn
	case errors.Is(err, platform_transport_http.ErrContentTooLarge):
		statusCode = http.StatusRequestEntityTooLarge
		logFunc = h.log.Warn
	case errors.Is(err, platform_transport_http.ErrUnprocessableEntity):
		statusCode = http.StatusUnprocessableEntity
		logFunc = h.log.Warn
	default:
		statusCode = http.StatusInternalServerError
		logFunc = h.log.Error
	}

	h.errorResponse(logFunc, statusCode, msg, err)
}

func (h *Handler) Panic(msg string, rvr any) {
	statusCode := http.StatusInternalServerError
	err := fmt.Errorf("panic details: %v", rvr)

	h.errorResponse(h.log.Error, statusCode, msg, err)
}

func (h *Handler) errorResponse(logFunc func(msg string, fields ...zap.Field), statusCode int, msg string, err error) {
	response := map[string]any{
		"message": msg,
		"error":   err.Error(),
	}

	logFunc(msg, zap.Int("status_code", statusCode), zap.Error(err))

	h.JSON(statusCode, response)
}

func (h *Handler) ValidationError(msg string, fieldErrors map[string]string) {
	response := map[string]any{
		"message": msg,
		"errors":  fieldErrors,
	}

	h.log.Warn(msg, zap.Any("validation_errors", fieldErrors))
	h.JSON(http.StatusBadRequest, response)
}
