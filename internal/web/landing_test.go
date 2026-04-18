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
	if !strings.Contains(body, "Central stock") {
		t.Fatalf("central workspace body missing central nav item: %s", body)
	}
	if !strings.Contains(body, "Headquarters reference") {
		t.Fatalf("central workspace body missing headquarters nav item: %s", body)
	}
	if strings.Contains(body, "Replenishment request") {
		t.Fatalf("central workspace body contains regional nav item: %s", body)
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
	if !strings.Contains(text, "Regional stock") {
		t.Fatalf("regional workspace body missing regional nav item: %s", text)
	}
	if !strings.Contains(text, "Replenishment request") {
		t.Fatalf("regional workspace body missing replenishment nav item: %s", text)
	}
	if strings.Contains(text, "Central intake") {
		t.Fatalf("regional workspace body contains central nav item: %s", text)
	}
}
