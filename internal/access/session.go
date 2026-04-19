package access

import (
	"context"

	"github.com/alexedwards/scs/v2"
)

const (
	sessionUserIDKey             = "auth.user.id"
	sessionUserLoginKey          = "auth.user.login"
	sessionUserRoleKey           = "auth.user.role"
	sessionUserHeadquartersIDKey = "auth.user.headquarters_id"
)

func NewSessionManager() *scs.SessionManager {
	return scs.New()
}

func PutSessionUser(ctx context.Context, sessions *scs.SessionManager, user SessionUser) {
	sessions.Put(ctx, sessionUserIDKey, user.ID)
	sessions.Put(ctx, sessionUserLoginKey, user.Login)
	sessions.Put(ctx, sessionUserRoleKey, string(user.Role))
	sessions.Put(ctx, sessionUserHeadquartersIDKey, user.HeadquartersID)
}

func GetSessionUser(ctx context.Context, sessions *scs.SessionManager) (*SessionUser, bool) {
	userID := sessions.GetInt64(ctx, sessionUserIDKey)
	if userID == 0 {
		return nil, false
	}

	return &SessionUser{
		ID:             userID,
		Login:          sessions.GetString(ctx, sessionUserLoginKey),
		Role:           Role(sessions.GetString(ctx, sessionUserRoleKey)),
		HeadquartersID: sessions.GetInt64(ctx, sessionUserHeadquartersIDKey),
	}, true
}

func ClearSessionUser(ctx context.Context, sessions *scs.SessionManager) {
	sessions.Remove(ctx, sessionUserIDKey)
	sessions.Remove(ctx, sessionUserLoginKey)
	sessions.Remove(ctx, sessionUserRoleKey)
	sessions.Remove(ctx, sessionUserHeadquartersIDKey)
}
