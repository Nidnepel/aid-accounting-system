package access

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidAccount         = errors.New("invalid account")
	ErrAccountNotFound        = errors.New("account not found")
	ErrAccountLoginExists     = errors.New("account login already exists")
	ErrLastActiveCentralAdmin = errors.New("last active central admin")
)

type ManagedAccount struct {
	ID               int64
	Login            string
	Role             Role
	HeadquartersID   int64
	HeadquartersName string
	VKPeerID         *int64
	IsActive         bool
	CanDeactivate    bool
}

type CreateAccountInput struct {
	Role           Role
	Login          string
	Password       string
	HeadquartersID int64
	VKPeerID       *int64
}

type UpdateAccountInput struct {
	ID       int64
	Login    string
	Password string
	VKPeerID *int64
	IsActive bool
}

type AccountStore interface {
	ListAccounts(ctx context.Context) ([]UserAccount, error)
	GetAccount(ctx context.Context, id int64) (UserAccount, error)
	CreateAccount(ctx context.Context, login, passwordHash string, role Role, headquartersID int64, vkPeerID *int64) (UserAccount, error)
	UpdateAccount(ctx context.Context, id int64, login string, passwordHash *string, vkPeerID *int64, isActive bool) (UserAccount, error)
	CountActiveCentralAdmins(ctx context.Context) (int, error)
	FindCentralHeadquartersID(ctx context.Context) (int64, error)
	RegionalHeadquartersExists(ctx context.Context, headquartersID int64) (bool, error)
	GetHeadquartersName(ctx context.Context, headquartersID int64) (string, error)
}

func (s *Service) ListAccounts(ctx context.Context) ([]ManagedAccount, error) {
	if s.accounts == nil {
		return nil, ErrInvalidAccount
	}

	rows, err := s.accounts.ListAccounts(ctx)
	if err != nil {
		return nil, err
	}

	activeCentralAdmins, err := s.accounts.CountActiveCentralAdmins(ctx)
	if err != nil {
		return nil, err
	}

	accounts := make([]ManagedAccount, 0, len(rows))
	for _, row := range rows {
		account, err := s.managedAccount(ctx, row, activeCentralAdmins)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}

func (s *Service) GetAccount(ctx context.Context, id int64) (ManagedAccount, error) {
	if s.accounts == nil || id <= 0 {
		return ManagedAccount{}, ErrAccountNotFound
	}

	row, err := s.accounts.GetAccount(ctx, id)
	if err != nil {
		return ManagedAccount{}, err
	}

	activeCentralAdmins, err := s.accounts.CountActiveCentralAdmins(ctx)
	if err != nil {
		return ManagedAccount{}, err
	}

	return s.managedAccount(ctx, row, activeCentralAdmins)
}

func (s *Service) CreateAccount(ctx context.Context, input CreateAccountInput) (ManagedAccount, error) {
	if s.accounts == nil {
		return ManagedAccount{}, ErrInvalidAccount
	}

	login := strings.TrimSpace(input.Login)
	password := strings.TrimSpace(input.Password)
	if login == "" || password == "" || !validRole(input.Role) || !validVKPeerID(input.VKPeerID) {
		return ManagedAccount{}, ErrInvalidAccount
	}

	headquartersID, err := s.resolveCreateHeadquartersID(ctx, input)
	if err != nil {
		return ManagedAccount{}, err
	}

	passwordHash, err := hashPassword(password)
	if err != nil {
		return ManagedAccount{}, err
	}

	row, err := s.accounts.CreateAccount(ctx, login, passwordHash, input.Role, headquartersID, input.VKPeerID)
	if err != nil {
		return ManagedAccount{}, err
	}

	activeCentralAdmins, err := s.accounts.CountActiveCentralAdmins(ctx)
	if err != nil {
		return ManagedAccount{}, err
	}

	return s.managedAccount(ctx, row, activeCentralAdmins)
}

func (s *Service) UpdateAccount(ctx context.Context, input UpdateAccountInput) (ManagedAccount, error) {
	if s.accounts == nil || input.ID <= 0 {
		return ManagedAccount{}, ErrInvalidAccount
	}

	login := strings.TrimSpace(input.Login)
	if login == "" || !validVKPeerID(input.VKPeerID) {
		return ManagedAccount{}, ErrInvalidAccount
	}

	existing, err := s.accounts.GetAccount(ctx, input.ID)
	if err != nil {
		return ManagedAccount{}, err
	}

	if existing.Role == RoleCentralAdmin && existing.IsActive && !input.IsActive {
		activeCentralAdmins, err := s.accounts.CountActiveCentralAdmins(ctx)
		if err != nil {
			return ManagedAccount{}, err
		}
		if activeCentralAdmins <= 1 {
			return ManagedAccount{}, ErrLastActiveCentralAdmin
		}
	}

	var passwordHash *string
	if password := strings.TrimSpace(input.Password); password != "" {
		hashed, err := hashPassword(password)
		if err != nil {
			return ManagedAccount{}, err
		}
		passwordHash = &hashed
	}

	row, err := s.accounts.UpdateAccount(ctx, input.ID, login, passwordHash, input.VKPeerID, input.IsActive)
	if err != nil {
		return ManagedAccount{}, err
	}

	activeCentralAdmins, err := s.accounts.CountActiveCentralAdmins(ctx)
	if err != nil {
		return ManagedAccount{}, err
	}

	return s.managedAccount(ctx, row, activeCentralAdmins)
}

func (s *Service) resolveCreateHeadquartersID(ctx context.Context, input CreateAccountInput) (int64, error) {
	switch input.Role {
	case RoleCentralAdmin:
		return s.accounts.FindCentralHeadquartersID(ctx)
	case RoleRegionalAdmin:
		if input.HeadquartersID <= 0 {
			return 0, ErrInvalidAccount
		}
		exists, err := s.accounts.RegionalHeadquartersExists(ctx, input.HeadquartersID)
		if err != nil {
			return 0, err
		}
		if !exists {
			return 0, ErrInvalidAccount
		}
		return input.HeadquartersID, nil
	default:
		return 0, ErrInvalidAccount
	}
}

func (s *Service) managedAccount(ctx context.Context, account UserAccount, activeCentralAdmins int) (ManagedAccount, error) {
	headquartersName, err := s.accounts.GetHeadquartersName(ctx, account.HeadquartersID)
	if err != nil {
		return ManagedAccount{}, err
	}

	return ManagedAccount{
		ID:               account.ID,
		Login:            account.Login,
		Role:             account.Role,
		HeadquartersID:   account.HeadquartersID,
		HeadquartersName: headquartersName,
		VKPeerID:         account.VKPeerID,
		IsActive:         account.IsActive,
		CanDeactivate:    !(account.Role == RoleCentralAdmin && account.IsActive && activeCentralAdmins <= 1),
	}, nil
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func validRole(role Role) bool {
	return role == RoleCentralAdmin || role == RoleRegionalAdmin
}

func validVKPeerID(vkPeerID *int64) bool {
	return vkPeerID == nil || *vkPeerID > 0
}
