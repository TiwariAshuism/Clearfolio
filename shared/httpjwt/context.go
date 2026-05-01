// Package httpjwt stores authenticated subject identity on request contexts.
package httpjwt

import "context"

type ctxKey string

const (
	userIDKey ctxKey = "httpjwt_uid"
	roleKey   ctxKey = "httpjwt_bearer_role"
)

// WithAuth attaches effective user id (after optional admin act-as) and the
// JWT bearer role (before act-as) for privilege checks.
func WithAuth(parent context.Context, userID uint64, bearerRole string) context.Context {
	ctx := context.WithValue(parent, userIDKey, userID)
	return context.WithValue(ctx, roleKey, bearerRole)
}

// UserID returns the effective user id from ctx.
func UserID(ctx context.Context) (uint64, bool) {
	v := ctx.Value(userIDKey)
	if v == nil {
		return 0, false
	}
	id, ok := v.(uint64)
	return id, ok
}

// BearerRole returns the role claim from the JWT (never derived from act-as).
func BearerRole(ctx context.Context) (string, bool) {
	v := ctx.Value(roleKey)
	if v == nil {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}
