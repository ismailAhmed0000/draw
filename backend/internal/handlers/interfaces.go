package handlers

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/ismailahmed/daily-doodle-backend/internal/service"
)

// AuthServicer and DoodleServicer are the seams handlers depend on instead
// of the concrete *service.AuthService/*service.DoodleService. They exist
// so handler tests can exercise routing, auth-middleware behavior, request
// validation, and response shaping via app.Test() against an in-memory
// fake, without needing a real Postgres connection.
type AuthServicer interface {
	SignUp(ctx context.Context, email, password, timezone string) (service.AuthResult, error)
	Login(ctx context.Context, email, password string) (service.AuthResult, error)
	Refresh(ctx context.Context, rawToken string) (service.AuthResult, error)
	Logout(ctx context.Context, rawToken string) error
	LogoutAll(ctx context.Context, userID uuid.UUID) error
	GetProfile(ctx context.Context, userID uuid.UUID) (service.UserProfile, error)
	UpdateTimezone(ctx context.Context, userID uuid.UUID, timezone string) (service.UserProfile, error)
}

type DoodleServicer interface {
	TodayDate(ctx context.Context, userID uuid.UUID) (string, error)
	Get(ctx context.Context, userID uuid.UUID, dateStr string) (service.DoodleDTO, error)
	Upsert(ctx context.Context, userID uuid.UUID, dateStr string, data json.RawMessage) (service.DoodleDTO, bool, error)
	Delete(ctx context.Context, userID uuid.UUID, dateStr string) error
	ListInRange(ctx context.Context, userID uuid.UUID, startStr, endStr string) ([]service.DoodleDTO, error)
}
