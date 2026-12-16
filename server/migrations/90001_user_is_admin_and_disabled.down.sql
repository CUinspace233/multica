-- Reverse 90001_user_is_admin_and_disabled. The indexes for these columns
-- have their own down migrations (90004, 90003), which run first.

ALTER TABLE "user"
    DROP COLUMN IF EXISTS disabled_at,
    DROP COLUMN IF EXISTS is_admin;
