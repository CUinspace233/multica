// Package handler — enterprise fork (CUinspace233/multica): global admin
// endpoints. Multica upstream only has per-workspace admin roles; this
// file adds /api/admin/* surface for a single global superuser (the
// self-host operator) to manage users, workspaces and daemon runtimes
// across the entire instance.
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/multica-ai/multica/server/internal/middleware"
	"github.com/multica-ai/multica/server/internal/util"
	db "github.com/multica-ai/multica/server/pkg/db/generated"
)

// RequireSuperuser is the middleware mounted on the /api/admin/* route
// group. It MUST be ordered AFTER middleware.Auth: it reads the JWT
// claims that Auth stashed on the request context and asserts the
// is_admin claim is true. Single HMAC verify (in Auth); no parallel
// auth path here.
//
// Disabled users are already rejected by middleware.Auth before they
// reach this function, so RequireSuperuser only needs to gate on the
// is_admin claim.
func RequireSuperuser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !middleware.IsAdminFromContext(r.Context()) {
			writeError(w, http.StatusForbidden, "superuser required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// =============================================================================
// HTTP handlers
// =============================================================================

// AdminUsersHandler implements /api/admin/users endpoints. *db.Queries
// is goroutine-safe so a single instance handles every request.
type AdminUsersHandler struct {
	Queries *db.Queries
}

// adminUserResponse is the JSON shape sent to the admin UI.
type adminUserResponse struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	AvatarURL  *string `json:"avatar_url"`
	IsAdmin    bool    `json:"is_admin"`
	Disabled   bool    `json:"disabled"`
	DisabledAt *string `json:"disabled_at,omitempty"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
}

func toAdminUser(u db.User) adminUserResponse {
	return adminUserResponse{
		ID:         util.UUIDToString(u.ID),
		Name:       u.Name,
		Email:      u.Email,
		AvatarURL:  textToPtr(u.AvatarUrl),
		IsAdmin:    u.IsAdmin,
		Disabled:   u.DisabledAt.Valid,
		DisabledAt: timestampToPtr(u.DisabledAt),
		CreatedAt:  timestampToString(u.CreatedAt),
		UpdatedAt:  timestampToString(u.UpdatedAt),
	}
}

// List returns every user in the database paginated. Query params:
//
//	?limit=N   (default 50, capped at 200)
//	?offset=N  (default 0)
//	?q=term    (optional, case-insensitive name/email substring)
func (h *AdminUsersHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	limit, offset := adminPagination(r, 50, 200)

	if q != "" {
		users, err := h.Queries.AdminSearchUsers(r.Context(), db.AdminSearchUsersParams{
			Column1: pgtype.Text{String: q, Valid: true},
			Limit:   int32(limit),
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "search failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"users": mapUsersToAdmin(users),
			"total": int64(len(users)),
		})
		return
	}

	users, err := h.Queries.ListAllUsersAdmin(r.Context(), db.ListAllUsersAdminParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list users failed")
		return
	}
	count, err := h.Queries.CountAllUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "count users failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"users": mapUsersToAdmin(users),
		"total": count,
	})
}

// Get returns a single user by UUID.
func (h *AdminUsersHandler) Get(w http.ResponseWriter, r *http.Request) {
	uid, err := util.ParseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	u, err := h.Queries.GetUserByIDAdmin(r.Context(), uid)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, toAdminUser(u))
}

// SetAdmin flips a user's is_admin flag.
func (h *AdminUsersHandler) SetAdmin(w http.ResponseWriter, r *http.Request) {
	uid, err := util.ParseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	var body struct {
		IsAdmin bool `json:"is_admin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	u, err := h.Queries.SetUserAdmin(r.Context(), db.SetUserAdminParams{
		ID:      uid,
		IsAdmin: body.IsAdmin,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "update failed")
		return
	}
	writeJSON(w, http.StatusOK, toAdminUser(u))
}

// SetDisabled toggles disabled_at (true => now(), false => NULL).
// Note: revoking active PATs is not done here — that's the operator's
// job. Disabling stops new sessions at JWT re-issue time (cookie
// expiry), and middleware.Auth rejects in-flight JWT-cookied requests
// the next time they re-authenticate.
func (h *AdminUsersHandler) SetDisabled(w http.ResponseWriter, r *http.Request) {
	uid, err := util.ParseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	var body struct {
		Disabled bool `json:"disabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	var disabledAt pgtype.Timestamptz
	if body.Disabled {
		disabledAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	} // else disabledAt stays zero-valued (Valid:false → SQL NULL)
	u, err := h.Queries.SetUserDisabled(r.Context(), db.SetUserDisabledParams{
		ID:         uid,
		DisabledAt: disabledAt,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "update failed")
		return
	}
	writeJSON(w, http.StatusOK, toAdminUser(u))
}

// =============================================================================
// Workspaces + runtimes
// =============================================================================

type AdminWorkspacesHandler struct {
	Queries *db.Queries
}

type adminWorkspaceResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Description  string `json:"description"`
	MemberCount  int64  `json:"member_count"`
	IssuePrefix  string `json:"issue_prefix"`
	IssueCounter int32  `json:"issue_counter"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

func (h *AdminWorkspacesHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := adminPagination(r, 50, 200)
	rows, err := h.Queries.ListAllWorkspacesAdmin(r.Context(), db.ListAllWorkspacesAdminParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list workspaces failed")
		return
	}
	total, err := h.Queries.CountAllWorkspaces(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "count workspaces failed")
		return
	}
	out := make([]adminWorkspaceResponse, 0, len(rows))
	for _, w := range rows {
		out = append(out, adminWorkspaceResponse{
			ID:           util.UUIDToString(w.ID),
			Name:         w.Name,
			Slug:         w.Slug,
			Description:  pgtypeTextToString(w.Description),
			MemberCount:  w.MemberCount,
			IssuePrefix:  w.IssuePrefix,
			IssueCounter: w.IssueCounter,
			CreatedAt:    timestampToString(w.CreatedAt),
			UpdatedAt:    timestampToString(w.UpdatedAt),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"workspaces": out, "total": total})
}

type AdminRuntimesHandler struct {
	Queries *db.Queries
}

type adminRuntimeResponse struct {
	ID          string  `json:"id"`
	WorkspaceID string  `json:"workspace_id"`
	OwnerID     *string `json:"owner_id"`
	OwnerEmail  *string `json:"owner_email"`
	DaemonID    string  `json:"daemon_id"`
	Name        string  `json:"name"`
	Provider    string  `json:"provider"`
	Status      string  `json:"status"`
	LastSeenAt  *string `json:"last_seen_at"`
	CreatedAt   string  `json:"created_at"`
}

func (h *AdminRuntimesHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := adminPagination(r, 50, 200)
	rows, err := h.Queries.ListAllRuntimesAdmin(r.Context(), db.ListAllRuntimesAdminParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list runtimes failed")
		return
	}
	total, err := h.Queries.CountAllRuntimes(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "count runtimes failed")
		return
	}
	out := make([]adminRuntimeResponse, 0, len(rows))
	for _, rt := range rows {
		var ownerID, ownerEmail *string
		if rt.OwnerID.Valid {
			s := util.UUIDToString(rt.OwnerID)
			ownerID = &s
		}
		if rt.OwnerEmail.Valid && rt.OwnerEmail.String != "" {
			s := rt.OwnerEmail.String
			ownerEmail = &s
		}
		out = append(out, adminRuntimeResponse{
			ID:          util.UUIDToString(rt.ID),
			WorkspaceID: util.UUIDToString(rt.WorkspaceID),
			OwnerID:     ownerID,
			OwnerEmail:  ownerEmail,
			DaemonID:    pgtypeTextToString(rt.DaemonID),
			Name:        rt.Name,
			Provider:    rt.Provider,
			Status:      rt.Status,
			LastSeenAt:  timestampToPtr(rt.LastSeenAt),
			CreatedAt:   timestampToString(rt.CreatedAt),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"runtimes": out, "total": total})
}

// =============================================================================
// Helpers
// =============================================================================

func adminPagination(r *http.Request, def, max int) (int, int) {
	limit := def
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > max {
		limit = max
	}
	offset := 0
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	return limit, offset
}

func mapUsersToAdmin(users []db.User) []adminUserResponse {
	out := make([]adminUserResponse, 0, len(users))
	for _, u := range users {
		out = append(out, toAdminUser(u))
	}
	return out
}

func pgtypeTextToString(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

// AdminInstanceHandler backs GET /api/admin/instance. The data is small
// (counts and a couple of timestamps) so it does NOT use sqlc — it composes
// a handful of CountXxx calls and reads the process start time off the
// handler's startTime field. The frontend polls it at status-strip mount.
type AdminInstanceHandler struct {
	Queries   *db.Queries
	StartTime time.Time
	// InstanceName is the public hostname the operator self-identifies with
	// (e.g. "cuinspace.com"). Surfaced verbatim in the status strip.
	InstanceName string
	// SignupOpen mirrors h.cfg.AllowSignup at startup. The signup gate itself
	// is the runtime source of truth; this is the operator-visible summary.
	SignupOpen bool
}

type adminInstanceResponse struct {
	InstanceName      string  `json:"instance_name"`
	UptimeSeconds     int64   `json:"uptime_seconds"`
	SignupOpen        bool    `json:"signup_open"`
	RuntimesOnline    int64   `json:"runtimes_online"`
	RuntimesTotal     int64   `json:"runtimes_total"`
	LastAdminActionAt *string `json:"last_admin_action_at"`
}

func (h *AdminInstanceHandler) Get(w http.ResponseWriter, r *http.Request) {
	// runtimes_online: count where status='online'. We don't have a dedicated
	// sqlc query for that yet, so reuse ListAllRuntimesAdmin with a small
	// limit and filter in Go. Bounded: a self-hosted instance has tens, not
	// thousands, of runtimes.
	runtimes, err := h.Queries.ListAllRuntimesAdmin(r.Context(), db.ListAllRuntimesAdminParams{
		Limit:  500,
		Offset: 0,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list runtimes failed")
		return
	}
	var online int64
	for _, rt := range runtimes {
		if rt.Status == "online" {
			online++
		}
	}
	writeJSON(w, http.StatusOK, adminInstanceResponse{
		InstanceName:   h.InstanceName,
		UptimeSeconds:  int64(time.Since(h.StartTime).Seconds()),
		SignupOpen:     h.SignupOpen,
		RuntimesOnline: online,
		RuntimesTotal:  int64(len(runtimes)),
		// LastAdminActionAt: nil until the audit log ships (Phase 4).
		LastAdminActionAt: nil,
	})
}
