package access

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

// UserStore is the lookup boundary for local-account authentication.
type UserStore interface {
	FindByLogin(ctx context.Context, login string) (UserAccount, error)
}

// Service authenticates local users and returns the session identity.
type Service struct {
	users    UserStore
	accounts AccountStore
}

func NewService(users UserStore) *Service {
	service := &Service{users: users}
	if accounts, ok := users.(AccountStore); ok {
		service.accounts = accounts
	}

	return service
}

func (s *Service) Authenticate(ctx context.Context, login, password string) (SessionUser, error) {
	account, err := s.users.FindByLogin(ctx, login)
	if err != nil {
		return SessionUser{}, ErrInvalidCredentials
	}
	if !account.IsActive {
		return SessionUser{}, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(password)); err != nil {
		return SessionUser{}, ErrInvalidCredentials
	}

	return SessionUser{
		ID:             account.ID,
		Login:          account.Login,
		Role:           account.Role,
		HeadquartersID: account.HeadquartersID,
	}, nil
}
