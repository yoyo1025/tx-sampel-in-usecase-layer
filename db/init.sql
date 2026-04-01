CREATE TABLE IF NOT EXISTS tasks (
    id         BIGSERIAL    PRIMARY KEY,
    title      TEXT         NOT NULL,
    status     TEXT         NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ  NOT NULL,
    updated_at TIMESTAMPTZ  NOT NULL
);

CREATE TABLE IF NOT EXISTS completion_logs (
    id           BIGSERIAL    PRIMARY KEY,
    task_id      BIGINT       NOT NULL REFERENCES tasks(id),
    completed_at TIMESTAMPTZ  NOT NULL,
    memo         TEXT         NOT NULL DEFAULT ''
);
