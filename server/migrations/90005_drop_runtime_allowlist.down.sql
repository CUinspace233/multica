-- Reverse 90005_drop_runtime_allowlist: recreate the table as its creating
-- migration last defined it (without a foreign key, as upstream's migration
-- lint requires). The application no longer reads it.

CREATE TABLE IF NOT EXISTS runtime_allowlist (
    kind        TEXT        NOT NULL CHECK (kind IN ('email', 'domain')),
    value       TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID,
    PRIMARY KEY (kind, value)
);
