package response

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"bengkel-api/pkg/apperror"
)

// SuccessResponse is the standard success response structure.
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// ErrorResponse is the standard error response structure.
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   ErrObj `json:"error"`
}

// ErrObj holds error details.
type ErrObj struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

// Meta holds pagination metadata.
type Meta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

// JSON sends a success response.
func JSON(c *fiber.Ctx, status int, data interface{}) error {
	return c.Status(status).JSON(SuccessResponse{
		Success: true,
		Data:    data,
	})
}

// JSONWithMessage sends a success response with a message.
func JSONWithMessage(c *fiber.Ctx, status int, message string, data interface{}) error {
	return c.Status(status).JSON(SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// JSONWithMeta sends a paginated success response.
func JSONWithMeta(c *fiber.Ctx, status int, data interface{}, meta *Meta) error {
	return c.Status(status).JSON(SuccessResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

// JSONError sends an error response based on AppError.
func JSONError(c *fiber.Ctx, err error) error {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		return c.Status(appErr.HTTPStatus).JSON(ErrorResponse{
			Success: false,
			Error: ErrObj{
				Code:    string(appErr.Code),
				Message: appErr.Message,
				Detail:  appErr.Detail,
			},
		})
	}

	// Fallback for unknown errors
	return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
		Success: false,
		Error: ErrObj{
			Code:    string(apperror.CodeInternal),
			Message: "an unexpected error occurred",
		},
	})
}
