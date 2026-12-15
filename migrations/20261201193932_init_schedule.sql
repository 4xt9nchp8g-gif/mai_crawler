-- +goose Up
CREATE TABLE groups (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE lessons (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    teacher TEXT,
    room TEXT,
    start_time TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX idx_lessons_group_time ON lessons(group_id, start_time);

-- +goose Down
DROP TABLE IF EXISTS lessons;
DROP TABLE IF EXISTS groups;
