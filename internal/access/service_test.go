package access

import (
	"context"
	"net/http"
	"net/url"
	"testing"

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
		},
	})

	user, err := service.Authenticate(context.Background(), "central-admin", "secret123")
	if err != nil {
		t.Fatalf("Authenticate() error = %v, want nil", err)
	}

	if user.ID != 11 {
		t.Fatalf("Authenticate() ID = %d, want 11", user.ID)
	}
	if user.Role != RoleCentralAdmin {
		t.Fatalf("Authenticate() role = %q, want %q", user.Role, RoleCentralAdmin)
	}
	if user.HeadquartersID != 1 {
		t.Fatalf("Authenticate() headquarters_id = %d, want 1", user.HeadquartersID)
	}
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
		},
	})

	_, err := service.Authenticate(context.Background(), "regional-admin", "wrong-password")
	if err == nil {
		t.Fatal("Authenticate() error = nil, want invalid credentials error")
	}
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

func mustHashPassword(t *testing.T, password string) string {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword() error = %v", err)
	}

	return string(hash)
}
