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
	if !strings.Contains(body, "СИСТЕМА УЧЕТА ГУМАНИТАРНОЙ ПОМОЩИ") {
		t.Fatalf("central workspace body missing corrected main heading: %s", body)
	}
	if strings.Contains(body, "Центральный администратор работает только с остатками центрального штаба") {
		t.Fatalf("central workspace body still contains redundant intro copy: %s", body)
	}
	if strings.Contains(body, "Вернуться на главную") {
		t.Fatalf("central workspace body should not show return-home button on the main page: %s", body)
	}
	if !strings.Contains(body, `class="app-header-bar app-header-bar-logout-only"`) {
		t.Fatalf("central workspace body missing logout-only header alignment class: %s", body)
	}
	if strings.Contains(body, `<p class="eyebrow">`) {
		t.Fatalf("central workspace body still contains duplicated global heading: %s", body)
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
	if !strings.Contains(text, "Входящие поставки") {
		t.Fatalf("regional workspace body missing inbound shipments nav item with updated wording: %s", text)
	}
	if !strings.Contains(text, "Запрос пополнения") {
		t.Fatalf("regional workspace body missing replenishment nav item: %s", text)
	}
	if strings.Contains(text, "Приемка центрального штаба") {
		t.Fatalf("regional workspace body contains central nav item: %s", text)
	}
	if !strings.Contains(text, "СИСТЕМА УЧЕТА ГУМАНИТАРНОЙ ПОМОЩИ") {
		t.Fatalf("regional workspace body missing shared main heading: %s", text)
	}
	if strings.Contains(text, "Рабочая область регионального штаба") {
		t.Fatalf("regional workspace body still contains old regional-only heading: %s", text)
	}
	if strings.Contains(text, "Региональный администратор работает только в пределах назначенного штаба") {
		t.Fatalf("regional workspace body still contains redundant intro copy: %s", text)
	}
	if strings.Contains(text, "Вернуться на главную") {
		t.Fatalf("regional workspace body should not show return-home button on the main page: %s", text)
	}
	if !strings.Contains(text, `class="app-header-bar app-header-bar-logout-only"`) {
		t.Fatalf("regional workspace body missing logout-only header alignment class: %s", text)
	}
	if strings.Contains(text, `<p class="eyebrow">`) {
		t.Fatalf("regional workspace body still contains duplicated global heading: %s", text)
	}
	if !strings.Contains(text, `action="/logout"`) {
		t.Fatalf("regional workspace body missing logout form: %s", text)
	}
}
