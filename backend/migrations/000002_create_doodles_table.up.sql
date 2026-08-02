CREATE TABLE doodles (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    doodle_date  DATE NOT NULL,
    data         JSONB NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT doodles_user_date_uniq UNIQUE (user_id, doodle_date)
);

CREATE INDEX idx_doodles_user_date_range ON doodles (user_id, doodle_date);
