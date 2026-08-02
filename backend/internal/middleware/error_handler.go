package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v2"
)

// APIError is the canonical error type handlers/services return when they
// want a specific machine-readable code and HTTP status in the response.
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Message }

func NewAPIError(status int, code, message string) *APIError {
	return &APIError{Status: status, Code: code, Message: message}
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// StatusForError computes the HTTP status a given error will resolve to
// once ErrorHandler runs. Fiber only invokes ErrorHandler after the entire
// middleware chain has unwound (see app.handler in router.go), so any
// middleware that wants to log/observe the real status of an error
// response — before ErrorHandler has actually run — needs this to avoid
// reading the ctx's still-default status code.
func StatusForError(err error) int {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Status
	}
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return fiberErr.Code
	}
	return fiber.StatusInternalServerError
}

// ErrorHandler is Fiber's global error handler, producing a consistent
// {"error": {"code", "message"}} envelope for every error path, whether it
// came from a handler's explicit APIError or an unexpected internal error.
func ErrorHandler(c *fiber.Ctx, err error) error {
	status := StatusForError(err)

	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return c.Status(status).JSON(errorBody{
			Error: errorDetail{Code: apiErr.Code, Message: apiErr.Message},
		})
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return c.Status(status).JSON(errorBody{
			Error: errorDetail{Code: "request_error", Message: fiberErr.Message},
		})
	}

	return c.Status(status).JSON(errorBody{
		Error: errorDetail{Code: "internal_error", Message: "Something went wrong."},
	})
}
