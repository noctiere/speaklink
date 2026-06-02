package platform_transport_http_request

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var Validator = validator.New()

// Validate uses the go-playground/validator package to validate struct fields based on tags.
// It returns a map of field errors if validation fails, or nil if validation succeeds.
func Validate(input any) (map[string]string, bool) {
	if err := Validator.Struct(input); err != nil {
		return mapFieldError(err), false
	}

	return nil, true
}

func mapFieldError(err error) map[string]string {
	fieldErrors := make(map[string]string)
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range validationErrors {
			fieldErrors[fieldErr.Field()] = fmt.Sprintf("validation failed on '%s' tag", fieldErr.Tag())
		}
	} else {
		fieldErrors["error"] = err.Error()
	}
	return fieldErrors
}
