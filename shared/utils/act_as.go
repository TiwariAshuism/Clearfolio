package utils

import (
	"errors"
	"strconv"
	"strings"
)

// ErrInvalidActAsUser means X-Act-As-User was present for an admin but not a
// positive decimal user id.
var ErrInvalidActAsUser = errors.New("invalid X-Act-As-User header")

// ResolveEffectiveUserID returns the authenticated subject's user id, or the
// user id from actAsHeader when the bearer is an admin. Non-admin callers
// ignore actAsHeader (header spoofing does not escalate privileges).
func ResolveEffectiveUserID(claims *UserClaims, actAsHeader string) (uint64, error) {
	if claims == nil {
		return 0, ErrInvalidToken
	}
	trimmed := strings.TrimSpace(actAsHeader)
	if trimmed == "" {
		return claims.UserID, nil
	}
	if !IsAdminRole(claims.Role) {
		return claims.UserID, nil
	}
	id, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil || id == 0 {
		return 0, ErrInvalidActAsUser
	}
	return id, nil
}
