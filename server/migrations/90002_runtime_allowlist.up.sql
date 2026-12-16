-- Multica self-host enterprise fork (CUinspace233/multica)
-- Runtime-mutable email / domain allowlist for the signup gate.
-- Fork migration numbering: see 90001_user_is_admin_and_disabled.up.sql.
--
-- Multica's signup gate (server/internal/handler/auth.go:checkSignupAllowed)
-- previously read ALLOWED_EMAILS / ALLOWED_EMAIL_DOMAINS only at process
-- start from os.Getenv. Operators had to edit /opt/multica/.env and restart
-- the backend container to admit a new email. That's fine for a private
-- instance with one admin; it's intolerable once you're shipping the
-- enterprise fork and want to let the on-call admin hand out access without
-- a deploy.
--
-- We keep the env vars as the seed: on first boot the backend reads the
-- table; if it's empty, it copies the env entries into the table so the
-- current env-driven behavior is preserved across the upgrade. Operators
-- can then add / remove entries via the /admin Access tab.
--
-- Model: one row per (kind, value). `kind` is a CHECK enum so emails and
-- domains can't collide in the primary key, and so a future 'pattern' or
-- 'group' kind can extend the gate without a schema change. `value` is
-- stored lowercased; the admin handler normalizes before insert so case
-- differences never produce duplicate rows.
--
-- This migration was previously numbered 166 → 227 → 275 → 435 → 2002. CREATE
-- TABLE IF NOT EXISTS keeps the re-run a no-op on databases that already
-- applied an older number.
--
-- created_by has no foreign key. Upstream migrations carry no foreign keys
-- from 114 on (TestMigrationsNoForeignKeysOrCascades): relationships are
-- enforced in application code. No code path hard-deletes a user — account
-- deletion is soft (user.deleted_at) — so the column cannot dangle. Earlier
-- versions of this migration did create a foreign key with ON DELETE SET
-- NULL, so the constraint is dropped here to make existing databases match
-- fresh installs.

CREATE TABLE IF NOT EXISTS runtime_allowlist (
    kind        TEXT        NOT NULL CHECK (kind IN ('email', 'domain')),
    value       TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID,
    PRIMARY KEY (kind, value)
);

ALTER TABLE runtime_allowlist
    DROP CONSTRAINT IF EXISTS runtime_allowlist_created_by_fkey;

-- `created_by` is nullable so seed-from-env rows (which have no human
-- attribution) fit. Add an index on it only if profiling justifies it.

COMMENT ON TABLE runtime_allowlist IS
    'Runtime-mutable signup allowlist. Cache-warmed into AdminAllowlistHandler on startup; mirrored back here on Add/Remove.';
