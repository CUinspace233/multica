-- Enterprise fork (CUinspace233/multica), fork migration 90003.
-- Partial index for finding superusers. Built CONCURRENTLY in a
-- single-statement file, as upstream's migration lint requires; the runner's
-- invalid-index cleanup hook for this version is registered in
-- server/cmd/migrate/main.go (concurrentIndexCleanups).

CREATE INDEX CONCURRENTLY IF NOT EXISTS user_is_admin_idx
    ON "user" (is_admin)
    WHERE is_admin = true;
