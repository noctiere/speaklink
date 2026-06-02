package platform_transport_http_request

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	platform_transport_http "speaklink/internal/platform/transport/http"
)

func DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var syntaxErr *json.SyntaxError
	var unmarshalTypeErr *json.UnmarshalTypeError
	var maxBytesErr *http.MaxBytesError

	if err := dec.Decode(dst); err != nil {
		switch {
		case errors.As(err, &syntaxErr):
			return fmt.Errorf("%w: malformed JSON: %w", platform_transport_http.ErrBadRequest, err)
		case errors.As(err, &unmarshalTypeErr):
			return fmt.Errorf("%w: invalid JSON type: %w", platform_transport_http.ErrBadRequest, err)
		case errors.As(err, &maxBytesErr):
			return fmt.Errorf("%w: request body too large: %w", platform_transport_http.ErrContentTooLarge, err)
		case errors.Is(err, io.EOF):
			return fmt.Errorf("%w: empty request body: %w", platform_transport_http.ErrBadRequest, err)
		default:
			return fmt.Errorf("%w: decoding JSON request body: %w", platform_transport_http.ErrInternalServer, err)
		}
	}

	return nil
}
