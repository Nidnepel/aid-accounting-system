package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCentralWorkspaceShowsCentralNavigationOnly(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if !strings.Contains(body, "Остатки центрального штаба") {
		t.Fatalf("central workspace body missing central nav item: %s", body)
	}
	if !strings.Contains(body, "Справочник штабов") {
		t.Fatalf("central workspace body missing headquarters nav item: %s", body)
	}
	if strings.Contains(body, "Запрос пополнения") {
		t.Fatalf("central workspace body contains regional nav item: %s", body)
	}
	if !strings.Contains(body, "Рабочая область центрального штаба") {
		t.Fatalf("central workspace body missing russian heading: %s", body)
	}
	if !strings.Contains(body, `<span class="shell-link shell-link-current">Рабочая область центрального штаба</span>`) {
		t.Fatalf("central workspace body missing current workspace shell label: %s", body)
	}
	if !strings.Contains(body, `action="/logout"`) {
		t.Fatalf("central workspace body missing logout form: %s", body)
	}
}

func TestRegionalWorkspaceShowsRegionalNavigationOnly(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body, _ := io.ReadAll(response.Result().Body)
	text := string(body)
	if !strings.Contains(text, "Остатки регионального штаба") {
		t.Fatalf("regional workspace body missing regional nav item: %s", text)
	}
	if !strings.Contains(text, "Запрос пополнения") {
		t.Fatalf("regional workspace body missing replenishment nav item: %s", text)
	}
	if strings.Contains(text, "Приемка центрального штаба") {
		t.Fatalf("regional workspace body contains central nav item: %s", text)
	}
	if !strings.Contains(text, "Рабочая область регионального штаба") {
		t.Fatalf("regional workspace body missing russian heading: %s", text)
	}
	if !strings.Contains(text, `<span class="shell-link shell-link-current">Рабочая область регионального штаба</span>`) {
		t.Fatalf("regional workspace body missing current workspace shell label: %s", text)
	}
	if !strings.Contains(text, `action="/logout"`) {
		t.Fatalf("regional workspace body missing logout form: %s", text)
	}
}
