package access

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Role is the approved MVP authorization role.
type Role string

const (
	RoleCentralAdmin  Role = "central_admin"
	RoleRegionalAdmin Role = "regional_admin"
)

// UserAccount is the persisted local-account record used for authentication.
type UserAccount struct {
	ID             int64
	Login          string
	PasswordHash   string
	Role           Role
	HeadquartersID int64
	VKPeerID       *int64
	IsActive       bool
}

// SessionUser is the authenticated browser identity stored in the session.
type SessionUser struct {
	ID             int64
	Login          string
	Role           Role
	HeadquartersID int64
}

// AccessDecision captures the route-level access outcome before HTTP rendering.
type AccessDecision struct {
	Allowed    bool
	StatusCode int
	RedirectTo string
}

// CheckRouteAccess evaluates the approved route-family and headquarters-scope rules.
func CheckRouteAccess(user *SessionUser, path string, query url.Values) AccessDecision {
	if isProtectedPath(path) && user == nil {
		return AccessDecision{StatusCode: http.StatusSeeOther, RedirectTo: "/login"}
	}

	if user == nil {
		return AccessDecision{Allowed: true}
	}

	if strings.HasPrefix(path, "/central/") && user.Role != RoleCentralAdmin {
		return AccessDecision{StatusCode: http.StatusForbidden}
	}

	if strings.HasPrefix(path, "/regional/") {
		if user.Role != RoleRegionalAdmin {
			return AccessDecision{StatusCode: http.StatusForbidden}
		}

		if requested := query.Get("headquarters_id"); requested != "" {
			headquartersID, err := strconv.ParseInt(requested, 10, 64)
			if err != nil || headquartersID != user.HeadquartersID {
				return AccessDecision{StatusCode: http.StatusNotFound}
			}
		}
	}

	return AccessDecision{Allowed: true}
}

func isProtectedPath(path string) bool {
	return strings.HasPrefix(path, "/central/") ||
		strings.HasPrefix(path, "/regional/") ||
		strings.HasPrefix(path, "/photos/")
}
