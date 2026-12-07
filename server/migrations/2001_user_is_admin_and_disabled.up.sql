-- Multica self-host enterprise fork (CUinspace233/multica)
-- Adds a global superuser flag and a soft-disable timestamp on the user row.
--
-- Multica's `user` table previously had no global admin column — admin powers
-- were scoped per-workspace via the `member` table's role enum (Admin / Member
-- / Owner). For a self-hosted instance managed by a single operator we need a
-- global "is superuser" bit and a way to revoke a user's access without
-- destroying their account (which would cascade-delete their workspace
-- memberships, issues, comments, and chat history).
--
-- Migration conventions follow the upstream pattern in this directory:
--   - up / down are paired and named identically except for the suffix
--   - ALTER TABLE ... ADD COLUMN ... NOT NULL DEFAULT false is safe because
--     the default applies to existing rows on the fly
--   - Partial indexes (WHERE ...) keep the indexes small
--
-- FORK MIGRATION NUMBERING RULE: fork-owned migrations live in the 2000+
-- range, far above upstream's sequence (762 as of v0.14.0, growing ~100/year),
-- so upstream landing new migrations never collides with them again. This
-- migration was previously renumbered 134 → 163 → 225 → 273 → 433 → 2001
-- across the 2026-07-12 through 2026-12-03 syncs; upstream's steady growth
-- into the 400s is exactly why the fork range moved out of upstream's way.
--
-- The prefix change makes the schema_migrations key move, so the runner
-- re-applies this on databases that already applied it under an older number;
-- ADD COLUMN IF NOT EXISTS makes that idempotent (mirrors upstream's
-- 164_attachment_task_id IF NOT EXISTS pattern used for the same self-heal
-- reason — see comment in that file).

ALTER TABLE "user"
    ADD COLUMN IF NOT EXISTS is_admin BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ;

-- Lookups of admin accounts and disabled accounts are rare but need to be
-- fast (the JWT middleware reads is_admin on every authenticated request,
-- the admin UI filters disabled users). Partial indexes keep these cheap.
CREATE INDEX IF NOT EXISTS user_is_admin_idx
    ON "user" (is_admin)
    WHERE is_admin = true;

CREATE INDEX IF NOT EXISTS user_disabled_at_idx
    ON "user" (disabled_at)
    WHERE disabled_at IS NOT NULL;
