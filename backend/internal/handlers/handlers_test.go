package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ismailahmed/daily-doodle-backend/internal/auth"
	"github.com/ismailahmed/daily-doodle-backend/internal/config"
	"github.com/ismailahmed/daily-doodle-backend/internal/handlers"
	"github.com/ismailahmed/daily-doodle-backend/internal/httpserver"
	"github.com/ismailahmed/daily-doodle-backend/internal/service"
)

const testJWTSecret = "handler-test-secret"

// fakeAuthService is an in-memory stand-in for *service.AuthService, so
// these tests exercise routing, auth middleware, and request
// validation/response shaping without a real Postgres connection.
type fakeAuthService struct {
	signUpResult service.AuthResult
	signUpErr    error
	loginErr     error
	profile      service.UserProfile
	profileErr   error
}

func (f *fakeAuthService) SignUp(ctx context.Context, email, password, timezone string) (service.AuthResult, error) {
	return f.signUpResult, f.signUpErr
}
func (f *fakeAuthService) Login(ctx context.Context, email, password string) (service.AuthResult, error) {
	if f.loginErr != nil {
		return service.AuthResult{}, f.loginErr
	}
	return f.signUpResult, nil
}
func (f *fakeAuthService) Refresh(ctx context.Context, rawToken string) (service.AuthResult, error) {
	return f.signUpResult, nil
}
func (f *fakeAuthService) Logout(ctx context.Context, rawToken string) error { return nil }
func (f *fakeAuthService) LogoutAll(ctx context.Context, userID uuid.UUID) error { return nil }
func (f *fakeAuthService) GetProfile(ctx context.Context, userID uuid.UUID) (service.UserProfile, error) {
	return f.profile, f.profileErr
}
func (f *fakeAuthService) UpdateTimezone(ctx context.Context, userID uuid.UUID, timezone string) (service.UserProfile, error) {
	f.profile.Timezone = timezone
	return f.profile, nil
}

type fakeDoodleService struct {
	today      string
	doodle     service.DoodleDTO
	getErr     error
	lastUserID uuid.UUID
}

func (f *fakeDoodleService) TodayDate(ctx context.Context, userID uuid.UUID) (string, error) {
	f.lastUserID = userID
	return f.today, nil
}
func (f *fakeDoodleService) Get(ctx context.Context, userID uuid.UUID, dateStr string) (service.DoodleDTO, error) {
	f.lastUserID = userID
	return f.doodle, f.getErr
}
func (f *fakeDoodleService) Upsert(ctx context.Context, userID uuid.UUID, dateStr string, data json.RawMessage) (service.DoodleDTO, bool, error) {
	f.lastUserID = userID
	f.doodle.Data = data
	return f.doodle, true, nil
}
func (f *fakeDoodleService) Delete(ctx context.Context, userID uuid.UUID, dateStr string) error {
	return f.getErr
}
func (f *fakeDoodleService) ListInRange(ctx context.Context, userID uuid.UUID, startStr, endStr string) ([]service.DoodleDTO, error) {
	return []service.DoodleDTO{f.doodle}, nil
}

func newTestApp(t *testing.T, authSvc handlers.AuthServicer, doodleSvc handlers.DoodleServicer) *fiber.App {
	t.Helper()
	cfg := &config.Config{CORSAllowedOrigins: "*"}
	app := httpserver.New(cfg)
	httpserver.RegisterRoutes(app, &httpserver.Handlers{
		Auth:   handlers.NewAuthHandler(authSvc),
		Doodle: handlers.NewDoodleHandler(doodleSvc),
	}, testJWTSecret)
	return app
}

func doJSON(t *testing.T, app *fiber.App, method, path string, body any, token string) *http.Response {
	t.Helper()
	var reqBody bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&reqBody).Encode(body))
	}
	req := httptest.NewRequest(method, path, &reqBody)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	return resp
}

func decodeErrorCode(t *testing.T, resp *http.Response) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	return body.Error.Code
}

func TestSignUp_ValidBody_Returns201(t *testing.T) {
	fake := &fakeAuthService{signUpResult: service.AuthResult{
		User:        service.UserProfile{ID: uuid.New(), Email: "a@example.com", Timezone: "UTC", CreatedAt: time.Now()},
		AccessToken: "access-token",
		ExpiresIn:   900,
	}}
	app := newTestApp(t, fake, &fakeDoodleService{})

	resp := doJSON(t, app, http.MethodPost, "/api/v1/auth/signup", map[string]string{
		"email": "a@example.com", "password": "supersecret123",
	}, "")

	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestSignUp_InvalidEmail_Returns400ValidationError(t *testing.T) {
	app := newTestApp(t, &fakeAuthService{}, &fakeDoodleService{})

	resp := doJSON(t, app, http.MethodPost, "/api/v1/auth/signup", map[string]string{
		"email": "not-an-email", "password": "supersecret123",
	}, "")

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, "validation_error", decodeErrorCode(t, resp))
}

func TestSignUp_ShortPassword_Returns400ValidationError(t *testing.T) {
	app := newTestApp(t, &fakeAuthService{}, &fakeDoodleService{})

	resp := doJSON(t, app, http.MethodPost, "/api/v1/auth/signup", map[string]string{
		"email": "a@example.com", "password": "short",
	}, "")

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestLogin_ServiceReturnsInvalidCredentials_Returns401(t *testing.T) {
	fake := &fakeAuthService{loginErr: service.ErrInvalidCredentials}
	app := newTestApp(t, fake, &fakeDoodleService{})

	resp := doJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "a@example.com", "password": "wrongpassword",
	}, "")

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	assert.Equal(t, "invalid_credentials", decodeErrorCode(t, resp))
}

func TestDoodleRoutes_NoAuthHeader_Returns401(t *testing.T) {
	app := newTestApp(t, &fakeAuthService{}, &fakeDoodleService{})

	resp := doJSON(t, app, http.MethodGet, "/api/v1/doodles/today", nil, "")

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	assert.Equal(t, "unauthorized", decodeErrorCode(t, resp))
}

func TestDoodleRoutes_MalformedToken_Returns401(t *testing.T) {
	app := newTestApp(t, &fakeAuthService{}, &fakeDoodleService{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/doodles/today", nil)
	req.Header.Set("Authorization", "Bearer not-a-valid-jwt")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestGetToday_ValidToken_ReachesHandlerWithUserIDFromToken(t *testing.T) {
	userID := uuid.New()
	token, err := auth.IssueAccessToken(testJWTSecret, userID, time.Hour)
	require.NoError(t, err)

	fakeDoodle := &fakeDoodleService{
		today: "2026-06-15",
		doodle: service.DoodleDTO{
			ID: uuid.New(), Date: "2026-06-15", Data: json.RawMessage(`{"strokes":[]}`),
			CreatedAt: time.Now(), UpdatedAt: time.Now(),
		},
	}
	app := newTestApp(t, &fakeAuthService{}, fakeDoodle)

	resp := doJSON(t, app, http.MethodGet, "/api/v1/doodles/today", nil, token)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, userID, fakeDoodle.lastUserID, "auth middleware must pass the token's subject through as the user id")
}

func TestUpsertDoodle_MalformedJSONBody_Returns400(t *testing.T) {
	token, err := auth.IssueAccessToken(testJWTSecret, uuid.New(), time.Hour)
	require.NoError(t, err)
	app := newTestApp(t, &fakeAuthService{}, &fakeDoodleService{})

	req := httptest.NewRequest(http.MethodPut, "/api/v1/doodles/2026-06-15", bytes.NewBufferString("{not valid json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, "invalid_body", decodeErrorCode(t, resp))
}

func TestGetDoodle_ServiceReturnsNotFound_Returns404(t *testing.T) {
	token, err := auth.IssueAccessToken(testJWTSecret, uuid.New(), time.Hour)
	require.NoError(t, err)
	app := newTestApp(t, &fakeAuthService{}, &fakeDoodleService{getErr: service.ErrDoodleNotFound})

	resp := doJSON(t, app, http.MethodGet, "/api/v1/doodles/2020-01-01", nil, token)

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Equal(t, "doodle_not_found", decodeErrorCode(t, resp))
}
