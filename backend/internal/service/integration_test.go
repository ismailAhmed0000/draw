//go:build integration

// Integration tests exercise the service layer against a real, ephemeral
// Postgres container (via testcontainers-go), not a mock. The whole point
// of these tests is validating real SQL behavior — the (user_id,
// doodle_date) unique-constraint upsert path, cascade delete, JSONB
// round-tripping, and the refresh-token rotation transaction — none of
// which a mocked repository would actually exercise.
//
// Requires Docker. Run with: go test -tags=integration ./internal/service/...
package service_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/ismailahmed/daily-doodle-backend/internal/config"
	"github.com/ismailahmed/daily-doodle-backend/internal/db"
	"github.com/ismailahmed/daily-doodle-backend/internal/service"
	"github.com/ismailahmed/daily-doodle-backend/migrations"
)

func setupTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	pgContainer, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("doodle_test"),
		tcpostgres.WithUsername("doodle"),
		tcpostgres.WithPassword("doodle"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = pgContainer.Terminate(context.Background()) })

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	require.NoError(t, db.Migrate(connStr, migrations.FS))

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return pool
}

func testConfig() *config.Config {
	return &config.Config{
		JWTSecret:           "integration-test-secret",
		JWTAccessTTL:        15 * time.Minute,
		JWTRefreshTTL:       720 * time.Hour,
		BcryptCost:          4, // low cost, tests don't need real security margin
		DefaultUserTimezone: "UTC",
	}
}

func TestIntegration_SignUp_DuplicateEmail_ReturnsEmailTaken(t *testing.T) {
	pool := setupTestPool(t)
	authSvc := service.NewAuthService(pool, testConfig())
	ctx := context.Background()

	_, err := authSvc.SignUp(ctx, "dup@example.com", "supersecret123", "UTC")
	require.NoError(t, err)

	_, err = authSvc.SignUp(ctx, "dup@example.com", "anotherpassword", "UTC")
	assert.ErrorIs(t, err, service.ErrEmailTaken)
}

func TestIntegration_SignUp_CaseInsensitiveEmailCollision(t *testing.T) {
	pool := setupTestPool(t)
	authSvc := service.NewAuthService(pool, testConfig())
	ctx := context.Background()

	_, err := authSvc.SignUp(ctx, "Person@Example.com", "supersecret123", "UTC")
	require.NoError(t, err)

	_, err = authSvc.SignUp(ctx, "person@example.com", "anotherpassword", "UTC")
	assert.ErrorIs(t, err, service.ErrEmailTaken, "citext column should make email uniqueness case-insensitive")
}

func TestIntegration_UpsertDoodle_SameDayTwice_UpdatesInPlaceViaOnConflict(t *testing.T) {
	pool := setupTestPool(t)
	authSvc := service.NewAuthService(pool, testConfig())
	doodleSvc := service.NewDoodleService(pool, authSvc)
	ctx := context.Background()

	auth, err := authSvc.SignUp(ctx, "upsert@example.com", "supersecret123", "UTC")
	require.NoError(t, err)

	first, inserted, err := doodleSvc.Upsert(ctx, auth.User.ID, "2026-06-15", json.RawMessage(`{"strokes":[{"tool":"pen"}]}`))
	require.NoError(t, err)
	assert.True(t, inserted, "first save for a day should be an insert")

	second, insertedAgain, err := doodleSvc.Upsert(ctx, auth.User.ID, "2026-06-15", json.RawMessage(`{"strokes":[{"tool":"marker"}]}`))
	require.NoError(t, err)
	assert.False(t, insertedAgain, "re-saving the same day should hit ON CONFLICT DO UPDATE, not insert a second row")
	assert.Equal(t, first.ID, second.ID, "the row identity must be preserved across the upsert")
	assert.JSONEq(t, `{"strokes":[{"tool":"marker"}]}`, string(second.Data))

	all, err := doodleSvc.ListInRange(ctx, auth.User.ID, "2026-06-01", "2026-06-30")
	require.NoError(t, err)
	assert.Len(t, all, 1, "the unique (user_id, doodle_date) constraint must prevent a duplicate row for the same day")
}

func TestIntegration_DeleteDoodle_RemovesRow(t *testing.T) {
	pool := setupTestPool(t)
	authSvc := service.NewAuthService(pool, testConfig())
	doodleSvc := service.NewDoodleService(pool, authSvc)
	ctx := context.Background()

	auth, err := authSvc.SignUp(ctx, "delete@example.com", "supersecret123", "UTC")
	require.NoError(t, err)

	_, _, err = doodleSvc.Upsert(ctx, auth.User.ID, "2026-06-15", json.RawMessage(`{"strokes":[]}`))
	require.NoError(t, err)

	require.NoError(t, doodleSvc.Delete(ctx, auth.User.ID, "2026-06-15"))

	_, err = doodleSvc.Get(ctx, auth.User.ID, "2026-06-15")
	assert.ErrorIs(t, err, service.ErrDoodleNotFound)

	err = doodleSvc.Delete(ctx, auth.User.ID, "2026-06-15")
	assert.ErrorIs(t, err, service.ErrDoodleNotFound, "deleting an already-deleted day should surface not-found, not silently no-op with a different error")
}

func TestIntegration_RefreshTokenRotation_ReuseIsDetectedAndRevokesAllSessions(t *testing.T) {
	pool := setupTestPool(t)
	authSvc := service.NewAuthService(pool, testConfig())
	ctx := context.Background()

	signUp, err := authSvc.SignUp(ctx, "rotate@example.com", "supersecret123", "UTC")
	require.NoError(t, err)
	originalRefresh := signUp.RefreshToken

	rotated, err := authSvc.Refresh(ctx, originalRefresh)
	require.NoError(t, err, "first use of a valid refresh token should succeed and rotate it")
	assert.NotEqual(t, originalRefresh, rotated.RefreshToken)

	// Reusing the now-revoked original token is treated as theft evidence:
	// it must fail AND revoke the rotated (currently valid) token too.
	_, err = authSvc.Refresh(ctx, originalRefresh)
	assert.ErrorIs(t, err, service.ErrInvalidRefreshToken)

	_, err = authSvc.Refresh(ctx, rotated.RefreshToken)
	assert.ErrorIs(t, err, service.ErrInvalidRefreshToken, "reuse detection must revoke every active session for the user, including the one just issued by rotation")
}

func TestIntegration_Logout_RevokesOnlyThatSession(t *testing.T) {
	pool := setupTestPool(t)
	authSvc := service.NewAuthService(pool, testConfig())
	ctx := context.Background()

	signUp, err := authSvc.SignUp(ctx, "logout@example.com", "supersecret123", "UTC")
	require.NoError(t, err)

	require.NoError(t, authSvc.Logout(ctx, signUp.RefreshToken))

	_, err = authSvc.Refresh(ctx, signUp.RefreshToken)
	assert.ErrorIs(t, err, service.ErrInvalidRefreshToken)
}

func TestIntegration_CascadeDelete_UserDeletionRemovesDoodlesAndRefreshTokens(t *testing.T) {
	pool := setupTestPool(t)
	authSvc := service.NewAuthService(pool, testConfig())
	doodleSvc := service.NewDoodleService(pool, authSvc)
	ctx := context.Background()

	auth, err := authSvc.SignUp(ctx, "cascade@example.com", "supersecret123", "UTC")
	require.NoError(t, err)
	_, _, err = doodleSvc.Upsert(ctx, auth.User.ID, "2026-06-15", json.RawMessage(`{"strokes":[]}`))
	require.NoError(t, err)

	_, err = pool.Exec(ctx, "DELETE FROM users WHERE id = $1", auth.User.ID)
	require.NoError(t, err)

	var doodleCount, tokenCount int
	require.NoError(t, pool.QueryRow(ctx, "SELECT count(*) FROM doodles WHERE user_id = $1", auth.User.ID).Scan(&doodleCount))
	require.NoError(t, pool.QueryRow(ctx, "SELECT count(*) FROM refresh_tokens WHERE user_id = $1", auth.User.ID).Scan(&tokenCount))

	assert.Zero(t, doodleCount, "ON DELETE CASCADE should remove doodles when the owning user is deleted")
	assert.Zero(t, tokenCount, "ON DELETE CASCADE should remove refresh tokens when the owning user is deleted")
}
