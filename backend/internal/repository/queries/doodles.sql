-- name: UpsertDoodle :one
INSERT INTO doodles (user_id, doodle_date, data)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, doodle_date)
DO UPDATE SET data = EXCLUDED.data, updated_at = now()
RETURNING *, (xmax = 0) AS inserted;

-- name: GetDoodleByDate :one
SELECT * FROM doodles WHERE user_id = $1 AND doodle_date = $2;

-- name: ListDoodlesInRange :many
SELECT * FROM doodles
WHERE user_id = $1 AND doodle_date BETWEEN $2 AND $3
ORDER BY doodle_date ASC;

-- name: DeleteDoodle :execrows
DELETE FROM doodles WHERE user_id = $1 AND doodle_date = $2;
