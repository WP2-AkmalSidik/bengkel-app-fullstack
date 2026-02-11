package validator

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"

	"bengkel-api/pkg/apperror"
)

// Validator wraps go-playground/validator.
type Validator struct {
	validate *validator.Validate
}

// New creates a new Validator instance.
func New() *Validator {
	v := validator.New(validator.WithRequiredStructEnabled())
	return &Validator{validate: v}
}

// Validate validates a struct and returns an AppError with details.
func (v *Validator) Validate(s interface{}) error {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return apperror.NewValidation("invalid input")
	}

	var messages []string
	for _, e := range validationErrors {
		messages = append(messages, formatValidationError(e))
	}

	return &apperror.AppError{
		Code:       apperror.CodeValidation,
		Message:    "validation failed",
		Detail:     strings.Join(messages, "; "),
		HTTPStatus: 422,
	}
}

func formatValidationError(e validator.FieldError) string {
	field := strings.ToLower(e.Field())
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s", field, e.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s", field, e.Param())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, e.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, e.Param())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", field)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, e.Param())
	default:
		return fmt.Sprintf("%s failed validation: %s", field, e.Tag())
	}
}

// GetValidator returns the underlying validator instance for custom registrations.
func (v *Validator) GetValidator() *validator.Validate {
	return v.validate
}
