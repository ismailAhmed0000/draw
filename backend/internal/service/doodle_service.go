package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ismailahmed/daily-doodle-backend/internal/repository"
	"github.com/ismailahmed/daily-doodle-backend/internal/repository/sqlcgen"
)

type DoodleDTO struct {
	ID        uuid.UUID
	Date      string // YYYY-MM-DD
	Data      json.RawMessage
	CreatedAt time.Time
	UpdatedAt time.Time
}

type DoodleService struct {
	q       *sqlcgen.Queries
	authSvc *AuthService
}

func NewDoodleService(pool *pgxpool.Pool, authSvc *AuthService) *DoodleService {
	return &DoodleService{q: sqlcgen.New(pool), authSvc: authSvc}
}

func toDoodleDTO(d sqlcgen.Doodle) DoodleDTO {
	return DoodleDTO{
		ID:        repository.UUID(d.ID),
		Date:      repository.Date(d.DoodleDate).Format(dateLayout),
		Data:      d.Data,
		CreatedAt: repository.Timestamptz(d.CreatedAt),
		UpdatedAt: repository.Timestamptz(d.UpdatedAt),
	}
}

// userTimezone looks up the user's stored IANA timezone, used to resolve
// "today" and validate that a requested date isn't in the user's future.
func (s *DoodleService) userTimezone(ctx context.Context, userID uuid.UUID) (string, error) {
	profile, err := s.authSvc.GetProfile(ctx, userID)
	if err != nil {
		return "", err
	}
	return profile.Timezone, nil
}

func (s *DoodleService) TodayDate(ctx context.Context, userID uuid.UUID) (string, error) {
	tz, err := s.userTimezone(ctx, userID)
	if err != nil {
		return "", err
	}
	return ResolveLocalDate(tz), nil
}

func (s *DoodleService) Get(ctx context.Context, userID uuid.UUID, dateStr string) (DoodleDTO, error) {
	tz, err := s.userTimezone(ctx, userID)
	if err != nil {
		return DoodleDTO{}, err
	}
	date, err := ParseDoodleDate(dateStr, tz)
	if err != nil {
		return DoodleDTO{}, err
	}

	row, err := s.q.GetDoodleByDate(ctx, sqlcgen.GetDoodleByDateParams{
		UserID:     repository.PgUUID(userID),
		DoodleDate: repository.PgDate(date),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DoodleDTO{}, ErrDoodleNotFound
		}
		return DoodleDTO{}, err
	}
	return toDoodleDTO(row), nil
}

// Upsert saves (creates or replaces) the doodle for dateStr, returning the
// saved doodle and whether it was newly created (for 201 vs 200).
func (s *DoodleService) Upsert(ctx context.Context, userID uuid.UUID, dateStr string, data json.RawMessage) (DoodleDTO, bool, error) {
	tz, err := s.userTimezone(ctx, userID)
	if err != nil {
		return DoodleDTO{}, false, err
	}
	date, err := ParseDoodleDate(dateStr, tz)
	if err != nil {
		return DoodleDTO{}, false, err
	}

	row, err := s.q.UpsertDoodle(ctx, sqlcgen.UpsertDoodleParams{
		UserID:     repository.PgUUID(userID),
		DoodleDate: repository.PgDate(date),
		Data:       data,
	})
	if err != nil {
		return DoodleDTO{}, false, err
	}

	return toDoodleDTO(sqlcgen.Doodle{
		ID:         row.ID,
		UserID:     row.UserID,
		DoodleDate: row.DoodleDate,
		Data:       row.Data,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}), row.Inserted, nil
}

func (s *DoodleService) Delete(ctx context.Context, userID uuid.UUID, dateStr string) error {
	tz, err := s.userTimezone(ctx, userID)
	if err != nil {
		return err
	}
	date, err := ParseDoodleDate(dateStr, tz)
	if err != nil {
		return err
	}

	affected, err := s.q.DeleteDoodle(ctx, sqlcgen.DeleteDoodleParams{
		UserID:     repository.PgUUID(userID),
		DoodleDate: repository.PgDate(date),
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrDoodleNotFound
	}
	return nil
}

func (s *DoodleService) ListInRange(ctx context.Context, userID uuid.UUID, startStr, endStr string) ([]DoodleDTO, error) {
	start, end, err := ParseDateRange(startStr, endStr)
	if err != nil {
		return nil, err
	}

	rows, err := s.q.ListDoodlesInRange(ctx, sqlcgen.ListDoodlesInRangeParams{
		UserID:       repository.PgUUID(userID),
		DoodleDate:   repository.PgDate(start),
		DoodleDate_2: repository.PgDate(end),
	})
	if err != nil {
		return nil, err
	}

	dtos := make([]DoodleDTO, 0, len(rows))
	for _, row := range rows {
		dtos = append(dtos, toDoodleDTO(row))
	}
	return dtos, nil
}
