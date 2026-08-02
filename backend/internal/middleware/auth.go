package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/ismailahmed/daily-doodle-backend/internal/auth"
)

const localsUserIDKey = "user_id"

// RequireAuth parses and verifies the Authorization: Bearer <token> header,
// short-circuiting with 401 before any handler runs if it's missing,
// malformed, or the token itself is invalid/expired.
func RequireAuth(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return NewAPIError(fiber.StatusUnauthorized, "unauthorized", "Missing or malformed Authorization header.")
		}

		tokenString := strings.TrimPrefix(header, "Bearer ")
		userID, err := auth.ParseAccessToken(jwtSecret, tokenString)
		if err != nil {
			return NewAPIError(fiber.StatusUnauthorized, "unauthorized", "Invalid or expired access token.")
		}

		c.Locals(localsUserIDKey, userID)
		return c.Next()
	}
}

// UserID reads the authenticated user id set by RequireAuth. Only ever call
// this from handlers mounted behind RequireAuth.
func UserID(c *fiber.Ctx) uuid.UUID {
	return c.Locals(localsUserIDKey).(uuid.UUID)
}
