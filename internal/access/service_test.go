package access

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

type stubUserStore struct {
	user UserAccount
	err  error
}

func (s stubUserStore) FindByLogin(_ context.Context, _ string) (UserAccount, error) {
	if s.err != nil {
		return UserAccount{}, s.err
	}

	return s.user, nil
}

func TestServiceAuthenticateReturnsSessionUserForValidCredentials(t *testing.T) {
	passwordHash := mustHashPassword(t, "secret123")
	service := NewService(stubUserStore{
		user: UserAccount{
			ID:             11,
			Login:          "central-admin",
			PasswordHash:   passwordHash,
			Role:           RoleCentralAdmin,
			HeadquartersID: 1,
			IsActive:       true,
		},
	})

	user, err := service.Authenticate(context.Background(), "central-admin", "secret123")
	require.NoError(t, err)
	require.Equal(t, int64(11), user.ID)
	require.Equal(t, RoleCentralAdmin, user.Role)
	require.Equal(t, int64(1), user.HeadquartersID)
}

func TestServiceAuthenticateRejectsInvalidPassword(t *testing.T) {
	passwordHash := mustHashPassword(t, "secret123")
	service := NewService(stubUserStore{
		user: UserAccount{
			ID:             22,
			Login:          "regional-admin",
			PasswordHash:   passwordHash,
			Role:           RoleRegionalAdmin,
			HeadquartersID: 7,
			IsActive:       true,
		},
	})

	_, err := service.Authenticate(context.Background(), "regional-admin", "wrong-password")
	require.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestServiceAuthenticateRejectsInactiveAccount(t *testing.T) {
	passwordHash := mustHashPassword(t, "secret123")
	service := NewService(stubUserStore{
		user: UserAccount{
			ID:             22,
			Login:          "inactive-admin",
			PasswordHash:   passwordHash,
			Role:           RoleCentralAdmin,
			HeadquartersID: 1,
			IsActive:       false,
		},
	})

	_, err := service.Authenticate(context.Background(), "inactive-admin", "secret123")

	require.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestCheckRouteAccessRedirectsAnonymousUserToLogin(t *testing.T) {
	decision := CheckRouteAccess(nil, "/central/stock", url.Values{})

	if decision.StatusCode != http.StatusSeeOther {
		t.Fatalf("CheckRouteAccess() status = %d, want %d", decision.StatusCode, http.StatusSeeOther)
	}
	if decision.RedirectTo != "/login" {
		t.Fatalf("CheckRouteAccess() redirect = %q, want %q", decision.RedirectTo, "/login")
	}
}

func TestCheckRouteAccessAllowsCentralRoutesForCentralAdmin(t *testing.T) {
	decision := CheckRouteAccess(&SessionUser{
		ID:             1,
		Role:           RoleCentralAdmin,
		HeadquartersID: 1,
	}, "/central/stock", url.Values{})

	if !decision.Allowed {
		t.Fatal("CheckRouteAccess() allowed = false, want true")
	}
}

func TestCheckRouteAccessForbidsCentralRoutesForRegionalAdmin(t *testing.T) {
	decision := CheckRouteAccess(&SessionUser{
		ID:             2,
		Role:           RoleRegionalAdmin,
		HeadquartersID: 9,
	}, "/central/stock", url.Values{})

	if decision.StatusCode != http.StatusForbidden {
		t.Fatalf("CheckRouteAccess() status = %d, want %d", decision.StatusCode, http.StatusForbidden)
	}
}

func TestCheckRouteAccessRejectsCrossHeadquartersQueryForRegionalAdmin(t *testing.T) {
	decision := CheckRouteAccess(&SessionUser{
		ID:             3,
		Role:           RoleRegionalAdmin,
		HeadquartersID: 7,
	}, "/regional/stock", url.Values{"headquarters_id": {"8"}})

	if decision.StatusCode != http.StatusNotFound {
		t.Fatalf("CheckRouteAccess() status = %d, want %d", decision.StatusCode, http.StatusNotFound)
	}
}

type managedUserStoreStub struct {
	user UserAccount
	err  error

	accounts              []UserAccount
	accountByID           map[int64]UserAccount
	headquartersNames     map[int64]string
	centralHeadquartersID int64
	regionalHeadquarters  map[int64]bool
	activeCentralAdmins   int

	createdAccount          UserAccount
	updatedAccount          UserAccount
	createCalled            bool
	updateCalled            bool
	lastCreatedPasswordHash string
	lastUpdatedPasswordHash *string
	lastUpdatedVKPeerID     *int64
}

func (s *managedUserStoreStub) FindByLogin(_ context.Context, _ string) (UserAccount, error) {
	if s.err != nil {
		return UserAccount{}, s.err
	}

	return s.user, nil
}

func (s *managedUserStoreStub) ListAccounts(_ context.Context) ([]UserAccount, error) {
	rows := make([]UserAccount, 0, len(s.accounts))
	rows = append(rows, s.accounts...)
	return rows, nil
}

func (s *managedUserStoreStub) GetAccount(_ context.Context, id int64) (UserAccount, error) {
	account, ok := s.accountByID[id]
	if !ok {
		return UserAccount{}, errors.New("account not found")
	}

	return account, nil
}

func (s *managedUserStoreStub) CreateAccount(_ context.Context, login, passwordHash string, role Role, headquartersID int64, vkPeerID *int64) (UserAccount, error) {
	s.createCalled = true
	s.lastCreatedPasswordHash = passwordHash
	s.createdAccount = UserAccount{
		ID:             100,
		Login:          login,
		PasswordHash:   passwordHash,
		Role:           role,
		HeadquartersID: headquartersID,
		VKPeerID:       vkPeerID,
		IsActive:       true,
	}
	return s.createdAccount, nil
}

func (s *managedUserStoreStub) UpdateAccount(_ context.Context, id int64, login string, passwordHash *string, vkPeerID *int64, isActive bool) (UserAccount, error) {
	s.updateCalled = true
	s.lastUpdatedPasswordHash = passwordHash
	s.lastUpdatedVKPeerID = vkPeerID

	account := s.accountByID[id]
	account.Login = login
	account.VKPeerID = vkPeerID
	account.IsActive = isActive
	if passwordHash != nil {
		account.PasswordHash = *passwordHash
	}
	s.updatedAccount = account
	return account, nil
}

func (s *managedUserStoreStub) CountActiveCentralAdmins(_ context.Context) (int, error) {
	return s.activeCentralAdmins, nil
}

func (s *managedUserStoreStub) FindCentralHeadquartersID(_ context.Context) (int64, error) {
	if s.centralHeadquartersID == 0 {
		return 0, errors.New("central headquarters not found")
	}

	return s.centralHeadquartersID, nil
}

func (s *managedUserStoreStub) RegionalHeadquartersExists(_ context.Context, headquartersID int64) (bool, error) {
	return s.regionalHeadquarters[headquartersID], nil
}

func (s *managedUserStoreStub) GetHeadquartersName(_ context.Context, headquartersID int64) (string, error) {
	name, ok := s.headquartersNames[headquartersID]
	if !ok {
		return "", errors.New("headquarters not found")
	}

	return name, nil
}

func TestServiceCreateAccountBindsCentralAdminToCentralHeadquarters(t *testing.T) {
	store := &managedUserStoreStub{
		centralHeadquartersID: 1,
		headquartersNames:     map[int64]string{1: "Центральный штаб"},
	}

	result, err := invokeManagedAccountMethod(
		t,
		NewService(store),
		"CreateAccount",
		map[string]any{
			"Role":           RoleCentralAdmin,
			"Login":          "central-admin-2",
			"Password":       "secret123",
			"HeadquartersID": int64(77),
		},
	)

	require.NoError(t, err)
	require.True(t, store.createCalled)
	require.Equal(t, RoleCentralAdmin, fieldAsRole(t, result, "Role"))
	require.Equal(t, int64(1), fieldAsInt64(t, result, "HeadquartersID"))
	require.Equal(t, int64(1), store.createdAccount.HeadquartersID)
	require.NotEqual(t, "secret123", store.lastCreatedPasswordHash)
}

func TestServiceCreateAccountRequiresRegionalHeadquartersForRegionalAdmin(t *testing.T) {
	store := &managedUserStoreStub{
		centralHeadquartersID: 1,
		regionalHeadquarters:  map[int64]bool{},
	}

	_, err := invokeManagedAccountMethod(
		t,
		NewService(store),
		"CreateAccount",
		map[string]any{
			"Role":           RoleRegionalAdmin,
			"Login":          "regional-admin-2",
			"Password":       "secret123",
			"HeadquartersID": int64(99),
		},
	)

	require.Error(t, err)
	require.False(t, store.createCalled)
}

func TestServiceUpdateAccountKeepsRoleAndHeadquartersImmutableAndAllowsManualVKPeerClear(t *testing.T) {
	existing := UserAccount{
		ID:             5,
		Login:          "central-admin-old",
		PasswordHash:   mustHashPassword(t, "old-secret"),
		Role:           RoleCentralAdmin,
		HeadquartersID: 1,
		VKPeerID:       int64Ptr(4815162342),
		IsActive:       true,
	}
	store := &managedUserStoreStub{
		accountByID: map[int64]UserAccount{5: existing},
		headquartersNames: map[int64]string{
			1: "Центральный штаб",
		},
		activeCentralAdmins: 2,
	}

	result, err := invokeManagedAccountMethod(
		t,
		NewService(store),
		"UpdateAccount",
		map[string]any{
			"ID":       int64(5),
			"Login":    "central-admin-new",
			"Password": "new-secret",
			"IsActive": true,
			"VKPeerID": nil,
		},
	)

	require.NoError(t, err)
	require.True(t, store.updateCalled)
	require.Equal(t, RoleCentralAdmin, fieldAsRole(t, result, "Role"))
	require.Equal(t, int64(1), fieldAsInt64(t, result, "HeadquartersID"))
	require.Nil(t, store.lastUpdatedVKPeerID)
	require.NotNil(t, store.lastUpdatedPasswordHash)
	require.NotEqual(t, "new-secret", *store.lastUpdatedPasswordHash)
}

func TestServiceUpdateAccountRejectsDisablingLastActiveCentralAdmin(t *testing.T) {
	existing := UserAccount{
		ID:             5,
		Login:          "central-admin-old",
		PasswordHash:   mustHashPassword(t, "old-secret"),
		Role:           RoleCentralAdmin,
		HeadquartersID: 1,
		IsActive:       true,
	}
	store := &managedUserStoreStub{
		accountByID:         map[int64]UserAccount{5: existing},
		headquartersNames:   map[int64]string{1: "Центральный штаб"},
		activeCentralAdmins: 1,
	}

	_, err := invokeManagedAccountMethod(
		t,
		NewService(store),
		"UpdateAccount",
		map[string]any{
			"ID":       int64(5),
			"Login":    "central-admin-old",
			"Password": "",
			"IsActive": false,
			"VKPeerID": nil,
		},
	)

	require.Error(t, err)
	require.False(t, store.updateCalled)
}

func invokeManagedAccountMethod(t *testing.T, service any, methodName string, fields map[string]any) (any, error) {
	t.Helper()

	method := reflectValueMethod(t, service, methodName)
	methodType := method.Type()
	require.Equal(t, 2, methodType.NumIn(), "%s must accept context and one input struct", methodName)
	require.Equal(t, 2, methodType.NumOut(), "%s must return value and error", methodName)

	inputType := methodType.In(1)
	require.Equal(t, reflect.Struct, inputType.Kind(), "%s input must be a struct", methodName)

	input := reflect.New(inputType).Elem()
	for fieldName, value := range fields {
		field := input.FieldByName(fieldName)
		if !field.IsValid() {
			t.Fatalf("%s input is missing field %q", methodName, fieldName)
		}
		if value == nil {
			field.Set(reflect.Zero(field.Type()))
			continue
		}

		valueOf := reflect.ValueOf(value)
		if valueOf.Type().AssignableTo(field.Type()) {
			field.Set(valueOf)
			continue
		}
		if valueOf.Type().ConvertibleTo(field.Type()) {
			field.Set(valueOf.Convert(field.Type()))
			continue
		}

		t.Fatalf("%s field %q cannot accept %T", methodName, fieldName, value)
	}

	results := method.Call([]reflect.Value{
		reflect.ValueOf(context.Background()),
		input,
	})
	if !results[1].IsNil() {
		return nil, results[1].Interface().(error)
	}

	return results[0].Interface(), nil
}

func reflectValueMethod(t *testing.T, target any, methodName string) reflect.Value {
	t.Helper()

	method := reflect.ValueOf(target).MethodByName(methodName)
	if !method.IsValid() {
		t.Fatalf("%T must implement %s", target, methodName)
	}

	return method
}

func fieldAsRole(t *testing.T, value any, fieldName string) Role {
	t.Helper()

	field := reflect.ValueOf(value).FieldByName(fieldName)
	if !field.IsValid() {
		t.Fatalf("result is missing field %q", fieldName)
	}

	return field.Interface().(Role)
}

func fieldAsInt64(t *testing.T, value any, fieldName string) int64 {
	t.Helper()

	field := reflect.ValueOf(value).FieldByName(fieldName)
	if !field.IsValid() {
		t.Fatalf("result is missing field %q", fieldName)
	}

	return field.Int()
}

func int64Ptr(value int64) *int64 {
	return &value
}

func mustHashPassword(t *testing.T, password string) string {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword() error = %v", err)
	}

	return string(hash)
}
