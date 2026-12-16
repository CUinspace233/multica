-- Enterprise fork (CUinspace233/multica), fork migration 90004.
-- Partial index for finding disabled accounts. Built CONCURRENTLY in a
-- single-statement file, as upstream's migration lint requires; the runner's
-- invalid-index cleanup hook for this version is registered in
-- server/cmd/migrate/main.go (concurrentIndexCleanups).

CREATE INDEX CONCURRENTLY IF NOT EXISTS user_disabled_at_idx
    ON "user" (disabled_at)
    WHERE disabled_at IS NOT NULL;
