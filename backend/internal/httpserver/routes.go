package httpserver

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"

	"github.com/ismailahmed/daily-doodle-backend/internal/handlers"
	"github.com/ismailahmed/daily-doodle-backend/internal/middleware"
)

type Handlers struct {
	Auth   *handlers.AuthHandler
	Doodle *handlers.DoodleHandler
}

// RegisterRoutes wires the full route table under /api/v1, plus the
// unauthenticated health check at /health.
func RegisterRoutes(app *fiber.App, h *Handlers, jwtSecret string) {
	app.Get("/health", handlers.HealthCheck)

	api := app.Group("/api/v1")

	authRoutes := api.Group("/auth")
	authLimiter := limiter.New(limiter.Config{Max: 10, Expiration: 60})
	authRoutes.Post("/signup", authLimiter, h.Auth.SignUp)
	authRoutes.Post("/login", authLimiter, h.Auth.Login)
	authRoutes.Post("/refresh", h.Auth.Refresh)
	authRoutes.Post("/logout", h.Auth.Logout)

	authRequired := middleware.RequireAuth(jwtSecret)
	authRoutes.Post("/logout-all", authRequired, h.Auth.LogoutAll)
	authRoutes.Get("/me", authRequired, h.Auth.Me)
	authRoutes.Patch("/me", authRequired, h.Auth.UpdateMe)

	doodleRoutes := api.Group("/doodles", authRequired)
	doodleRoutes.Get("/", h.Doodle.List)
	doodleRoutes.Get("/today", h.Doodle.GetToday)
	doodleRoutes.Get("/:date", h.Doodle.Get)
	doodleRoutes.Put("/:date", h.Doodle.Upsert)
	doodleRoutes.Delete("/:date", h.Doodle.Delete)
}
