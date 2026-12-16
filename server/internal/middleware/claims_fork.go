// Enterprise fork (CUinspace233/multica): JWT-claims context plumbing.
//
// This file is fork-owned. It lives apart from auth.go so an upstream sync
// never conflicts over it: both this fork and upstream append to the end of
// auth.go. The only anchor left in auth.go is the single WithContext line in
// Auth that stashes the claims. See docs/selfhost/sync-upstream.md.
//
// The Auth middleware in auth.go (re-)verifies the JWT signature, populates
// X-User-ID/X-User-Email headers, and also stashes the parsed jwt.MapClaims
// on the request context via claimsContextKey. The RequireSuperuser
// middleware (in package handler) and any other claim-aware middleware read
// from there — no second HMAC verify, no risk of trusting a client-asserted
// header.
package middleware

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
)

// claimsContextKey is the unexported context key for stashing JWT
// claims. Using an unexported empty struct avoids accidental collision
// with other packages' context keys.
type claimsContextKey struct{}

// ClaimsFromContext returns the JWT claims map Auth stashed on the
// context, or nil if Auth did not run (or did not authenticate via
// JWT — e.g. a PAT-only request, where the map would still be nil
// because only JWTs carry the is_admin claim).
func ClaimsFromContext(ctx context.Context) jwt.MapClaims {
	v, _ := ctx.Value(claimsContextKey{}).(jwt.MapClaims)
	return v
}

// IsAdminFromContext returns true iff the JWT-authenticated request
// has the is_admin claim set to true. For PAT-authenticated requests
// it returns false (PATs have no is_admin claim by design — a PAT is
// scoped to a single user and a single workspace, the global admin
// boundary only makes sense for browser cookies).
func IsAdminFromContext(ctx context.Context) bool {
	claims := ClaimsFromContext(ctx)
	if claims == nil {
		return false
	}
	isAdmin, _ := claims["is_admin"].(bool)
	return isAdmin
}

// UserIDFromContext returns the user UUID from the JWT subject claim,
// or "" if the request was not JWT-authenticated. Used by handlers that
// need to attribute an action (e.g. admin allowlist writes) without
// trusting client-supplied headers.
func UserIDFromContext(ctx context.Context) string {
	claims := ClaimsFromContext(ctx)
	if claims == nil {
		return ""
	}
	sub, _ := claims["sub"].(string)
	return sub
}
