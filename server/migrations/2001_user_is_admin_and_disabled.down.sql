-- Reverse 2001_user_is_admin_and_disabled (previously renumbered
-- 134 → 163 → 225 → 273 → 433 → 2001 across upstream syncs; see
-- 2001_user_is_admin_and_disabled.up.sql)

DROP INDEX IF EXISTS user_disabled_at_idx;
DROP INDEX IF EXISTS user_is_admin_idx;

ALTER TABLE "user"
    DROP COLUMN IF EXISTS disabled_at,
    DROP COLUMN IF EXISTS is_admin;
