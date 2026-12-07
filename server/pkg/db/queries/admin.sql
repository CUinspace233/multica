-- =============================================================================
-- Multica self-host enterprise fork (CUinspace233/multica): global admin
-- queries.
--
-- Fork-owned queries live in this single fork-owned file so upstream edits to
-- runtime.sql / user.sql / workspace.sql never collide with them during
-- syncs. Run `make sqlc` (CI pins sqlc v1.31.1) to regenerate
-- pkg/db/generated/admin.sql.go.
--
-- Schema prerequisites come from the fork migrations 2001 (user.is_admin /
-- user.disabled_at) and 2002 (runtime_allowlist).
-- =============================================================================

-- -----------------------------------------------------------------------------
-- Users
-- -----------------------------------------------------------------------------

-- name: ListAllUsersAdmin :many
-- Lists every user in the database, newest first, paginated. The admin
-- UI uses this to render the users table. Caller passes an inclusive
-- LIMIT (defaults applied in the handler) and OFFSET (clamped to the
-- count).
SELECT * FROM "user"
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountAllUsers :one
SELECT count(*)::bigint FROM "user";

-- name: SetUserAdmin :one
-- Promotes or demotes a user to/from the global superuser role. Used by
-- the admin UI "Make admin" / "Remove admin" buttons. The handler
-- additionally enforces that the *caller* is already an admin
-- (RequireSuperuser middleware) before reaching this query.
UPDATE "user" SET
    is_admin = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: SetUserDisabled :one
-- Soft-disables a user account. When $2 is true, sets disabled_at to
-- the current time; when false, clears it. The middleware reads
-- disabled_at and rejects requests with 403 if it's set, but disabling
-- does NOT delete the row — the user's workspaces, issues, comments,
-- and chat history stay intact.
UPDATE "user" SET
    disabled_at = CASE WHEN $2 THEN now() ELSE NULL END,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: GetUserByIDAdmin :one
-- Single-row lookup, identical to GetUser but scoped to the admin
-- handler path so the call site signals intent. Same row shape.
SELECT * FROM "user"
WHERE id = $1;

-- name: AdminSearchUsers :many
-- Case-insensitive substring search across name and email. The admin
-- UI search box hits this with LIMIT 50 hard-capped.
SELECT * FROM "user"
WHERE name ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%'
ORDER BY created_at DESC
LIMIT $2;

-- -----------------------------------------------------------------------------
-- Workspaces
-- -----------------------------------------------------------------------------

-- name: ListAllWorkspacesAdmin :many
-- Lists every workspace across all users for the admin dashboard,
-- newest first, plus the member count for each. Pagination handled in
-- the handler.
SELECT
    w.id, w.name, w.slug, w.description, w.created_at, w.updated_at,
    w.issue_prefix, w.issue_counter, w.avatar_url,
    (SELECT count(*)::bigint FROM member m WHERE m.workspace_id = w.id) AS member_count
FROM workspace w
ORDER BY w.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountAllWorkspaces :one
SELECT count(*)::bigint FROM workspace;

-- -----------------------------------------------------------------------------
-- Runtimes
-- -----------------------------------------------------------------------------

-- name: ListAllRuntimesAdmin :many
-- Lists every daemon-registered runtime across all workspaces for the
-- admin dashboard. Includes the owning user email (LEFT JOIN since a
-- runtime can outlive its owner's deleted account via ON DELETE SET
-- NULL on agent_runtime.owner_id). Pagination in the handler.
SELECT
    r.id, r.workspace_id, r.owner_id, r.daemon_id, r.name,
    r.provider, r.status, r.last_seen_at, r.created_at, r.updated_at,
    u.email AS owner_email
FROM agent_runtime r
LEFT JOIN "user" u ON u.id = r.owner_id
ORDER BY r.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountAllRuntimes :one
SELECT count(*)::bigint FROM agent_runtime;

-- -----------------------------------------------------------------------------
-- Signup allowlist (runtime-mutable; mirrors AdminAllowlistHandler cache)
-- -----------------------------------------------------------------------------

-- name: ListAllowlistEntries :many
SELECT kind, value, created_at, created_by
FROM runtime_allowlist
ORDER BY kind, value;

-- name: UpsertAllowlistEntry :one
INSERT INTO runtime_allowlist (kind, value, created_by)
VALUES ($1, $2, $3)
ON CONFLICT (kind, value) DO NOTHING
RETURNING kind, value, created_at, created_by;

-- name: DeleteAllowlistEntry :one
DELETE FROM runtime_allowlist
WHERE kind = $1 AND value = $2
RETURNING kind, value;

-- name: SeedAllowlistFromEnv :exec
-- Idempotent: inserts each (kind, value) pair, skipping on conflict.
-- Used at process startup if the runtime_allowlist table is empty so the
-- previous env-driven behavior carries forward across the upgrade.
INSERT INTO runtime_allowlist (kind, value, created_by)
VALUES ($1, $2, NULL)
ON CONFLICT (kind, value) DO NOTHING;

-- name: CountAllowlistByKind :many
SELECT kind, count(*) AS n
FROM runtime_allowlist
GROUP BY kind;
