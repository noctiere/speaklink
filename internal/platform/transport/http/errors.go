package platform_transport_http

import "errors"

var (
	ErrBadRequest          = errors.New("bad request")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrNotFound            = errors.New("not found")
	ErrConflict            = errors.New("conflict")
	ErrContentTooLarge     = errors.New("content too large")
	ErrUnprocessableEntity = errors.New("unprocessable entity")
	ErrInternalServer      = errors.New("internal server error")
)
