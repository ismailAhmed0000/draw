package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// PgUUID/UUID and PgDate/Date convert between the app's native Go types
// (google/uuid, time.Time) and the pgx wire types sqlc generates columns
// as. Kept centralized so the service layer never touches pgtype directly.

func PgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func UUID(id pgtype.UUID) uuid.UUID {
	return uuid.UUID(id.Bytes)
}

func PgTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func Timestamptz(t pgtype.Timestamptz) time.Time {
	return t.Time
}

func PgDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}

func Date(d pgtype.Date) time.Time {
	return d.Time
}
