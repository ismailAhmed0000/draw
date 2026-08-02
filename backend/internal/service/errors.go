package service

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ismailahmed/daily-doodle-backend/internal/middleware"
)

var (
	ErrEmailTaken          = middleware.NewAPIError(fiber.StatusConflict, "email_taken", "An account with this email already exists.")
	ErrInvalidCredentials  = middleware.NewAPIError(fiber.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect.")
	ErrInvalidRefreshToken = middleware.NewAPIError(fiber.StatusUnauthorized, "invalid_refresh_token", "Refresh token is invalid, expired, or revoked.")
	ErrInvalidTimezone     = middleware.NewAPIError(fiber.StatusBadRequest, "invalid_timezone", "Timezone is not a recognized IANA timezone name.")
	ErrDoodleNotFound      = middleware.NewAPIError(fiber.StatusNotFound, "doodle_not_found", "No doodle exists for that date.")
	ErrInvalidDate         = middleware.NewAPIError(fiber.StatusBadRequest, "invalid_date", "Date must be in YYYY-MM-DD format and not in the future.")
	ErrInvalidDateRange    = middleware.NewAPIError(fiber.StatusBadRequest, "invalid_date_range", "Date range is invalid or exceeds 366 days.")
)
