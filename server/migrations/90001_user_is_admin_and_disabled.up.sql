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
-- FORK MIGRATION NUMBERING RULE: fork-owned migrations use five-digit numbers
-- in the 90000 range (90001 onward). Both the migration runner and sqlc order
-- files as strings, not as integers. A number starting with 9 therefore sorts
-- after every upstream migration until upstream itself reaches 90001. The old
-- fork range did not have that property: "2001_..." sorts between 200 and 201,
-- and upstream's sequence went 572 (2026-10-14) → 762 (2026-12-02) → 832
-- (2026-12-15), about four per day, so it would also have collided with 2001
-- within a year. The one exception is a migration whose number is a digit
-- prefix of a fork number (900, 9000, ...): it sorts after the fork's files.
-- Do not renumber these again: upstream lint tests reject duplicate numeric
-- prefixes, and every renumber re-runs the migration under its new name.
--
-- This migration was previously numbered 134 → 163 → 225 → 273 → 433 → 2001.
-- Each renumber moves the schema_migrations key, so the runner applies this
-- again on a database that already ran an older number. ADD COLUMN IF NOT
-- EXISTS keeps that a no-op (the same self-heal pattern upstream's
-- 164_attachment_task_id uses).
--
-- Upstream lint rules this file follows: no foreign keys (from 114 on), and
-- every index is built CONCURRENTLY in its own single-statement file — the two
-- indexes for these columns live in 90003 and 90004.

ALTER TABLE "user"
    ADD COLUMN IF NOT EXISTS is_admin BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ;
