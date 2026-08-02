package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ismailahmed/daily-doodle-backend/internal/auth"
	"github.com/ismailahmed/daily-doodle-backend/internal/config"
	"github.com/ismailahmed/daily-doodle-backend/internal/repository"
	"github.com/ismailahmed/daily-doodle-backend/internal/repository/sqlcgen"
)

const pgUniqueViolation = "23505"

type UserProfile struct {
	ID        uuid.UUID
	Email     string
	Timezone  string
	CreatedAt time.Time
}

type AuthResult struct {
	User         UserProfile
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64 // seconds, access token TTL
}

type AuthService struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
	cfg  *config.Config
}

func NewAuthService(pool *pgxpool.Pool, cfg *config.Config) *AuthService {
	return &AuthService{pool: pool, q: sqlcgen.New(pool), cfg: cfg}
}

func validateTimezone(tz string) error {
	if tz == "" {
		return nil
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return ErrInvalidTimezone
	}
	return nil
}

func toProfile(u sqlcgen.User) UserProfile {
	return UserProfile{
		ID:        repository.UUID(u.ID),
		Email:     u.Email,
		Timezone:  u.Timezone,
		CreatedAt: repository.Timestamptz(u.CreatedAt),
	}
}

func (s *AuthService) SignUp(ctx context.Context, email, password, timezone string) (AuthResult, error) {
	if timezone == "" {
		timezone = s.cfg.DefaultUserTimezone
	}
	if err := validateTimezone(timezone); err != nil {
		return AuthResult{}, err
	}

	hash, err := auth.HashPassword(password, s.cfg.BcryptCost)
	if err != nil {
		return AuthResult{}, err
	}

	user, err := s.q.CreateUser(ctx, sqlcgen.CreateUserParams{
		Email:        email,
		PasswordHash: hash,
		Timezone:     timezone,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return AuthResult{}, ErrEmailTaken
		}
		return AuthResult{}, err
	}

	return s.issueTokenPair(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (AuthResult, error) {
	user, err := s.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthResult{}, ErrInvalidCredentials
		}
		return AuthResult{}, err
	}

	if !auth.VerifyPassword(user.PasswordHash, password) {
		return AuthResult{}, ErrInvalidCredentials
	}

	return s.issueTokenPair(ctx, user)
}

// Refresh rotates a refresh token: the presented token is revoked and
// chained via replaced_by to a freshly issued one, inside a single
// transaction. If the presented token was already revoked (i.e. reused
// after rotation), that's treated as evidence of token theft and every
// active session for the user is revoked.
func (s *AuthService) Refresh(ctx context.Context, rawToken string) (AuthResult, error) {
	hash := auth.HashRefreshToken(rawToken)

	existing, err := s.q.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthResult{}, ErrInvalidRefreshToken
		}
		return AuthResult{}, err
	}

	if existing.RevokedAt.Valid {
		_ = s.q.RevokeAllUserRefreshTokens(ctx, existing.UserID)
		return AuthResult{}, ErrInvalidRefreshToken
	}
	if time.Now().After(repository.Timestamptz(existing.ExpiresAt)) {
		return AuthResult{}, ErrInvalidRefreshToken
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AuthResult{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	qtx := s.q.WithTx(tx)

	user, err := qtx.GetUserByID(ctx, existing.UserID)
	if err != nil {
		return AuthResult{}, err
	}

	rawNew, hashNew, err := auth.GenerateRefreshToken()
	if err != nil {
		return AuthResult{}, err
	}
	newRow, err := qtx.CreateRefreshToken(ctx, sqlcgen.CreateRefreshTokenParams{
		UserID:    existing.UserID,
		TokenHash: hashNew,
		ExpiresAt: repository.PgTimestamptz(time.Now().Add(s.cfg.JWTRefreshTTL)),
	})
	if err != nil {
		return AuthResult{}, err
	}

	if err := qtx.RevokeRefreshToken(ctx, sqlcgen.RevokeRefreshTokenParams{
		ID:         existing.ID,
		ReplacedBy: newRow.ID,
	}); err != nil {
		return AuthResult{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return AuthResult{}, err
	}

	accessToken, err := auth.IssueAccessToken(s.cfg.JWTSecret, repository.UUID(user.ID), s.cfg.JWTAccessTTL)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:         toProfile(user),
		AccessToken:  accessToken,
		RefreshToken: rawNew,
		ExpiresIn:    int64(s.cfg.JWTAccessTTL.Seconds()),
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	hash := auth.HashRefreshToken(rawToken)
	existing, err := s.q.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // logout is idempotent
		}
		return err
	}
	return s.q.RevokeRefreshToken(ctx, sqlcgen.RevokeRefreshTokenParams{
		ID:         existing.ID,
		ReplacedBy: pgtype.UUID{Valid: false},
	})
}

func (s *AuthService) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	return s.q.RevokeAllUserRefreshTokens(ctx, repository.PgUUID(userID))
}

func (s *AuthService) GetProfile(ctx context.Context, userID uuid.UUID) (UserProfile, error) {
	user, err := s.q.GetUserByID(ctx, repository.PgUUID(userID))
	if err != nil {
		return UserProfile{}, err
	}
	return toProfile(user), nil
}

func (s *AuthService) UpdateTimezone(ctx context.Context, userID uuid.UUID, timezone string) (UserProfile, error) {
	if err := validateTimezone(timezone); err != nil {
		return UserProfile{}, err
	}
	user, err := s.q.UpdateUserTimezone(ctx, sqlcgen.UpdateUserTimezoneParams{
		ID:       repository.PgUUID(userID),
		Timezone: timezone,
	})
	if err != nil {
		return UserProfile{}, err
	}
	return toProfile(user), nil
}

func (s *AuthService) issueTokenPair(ctx context.Context, user sqlcgen.User) (AuthResult, error) {
	accessToken, err := auth.IssueAccessToken(s.cfg.JWTSecret, repository.UUID(user.ID), s.cfg.JWTAccessTTL)
	if err != nil {
		return AuthResult{}, err
	}

	rawRefresh, hashRefresh, err := auth.GenerateRefreshToken()
	if err != nil {
		return AuthResult{}, err
	}
	_, err = s.q.CreateRefreshToken(ctx, sqlcgen.CreateRefreshTokenParams{
		UserID:    user.ID,
		TokenHash: hashRefresh,
		ExpiresAt: repository.PgTimestamptz(time.Now().Add(s.cfg.JWTRefreshTTL)),
	})
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:         toProfile(user),
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		ExpiresIn:    int64(s.cfg.JWTAccessTTL.Seconds()),
	}, nil
}
