package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestCentralStockShowsWorkspaceReturnAndPrimaryAction(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/stock", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, `<a class="shell-link" href="/central/">Вернуться на главную</a>`) {
		t.Fatalf("central stock page missing workspace return link: %s", body)
	}
	if !strings.Contains(body, "Зарегистрировать поступление") {
		t.Fatalf("central stock page missing primary action: %s", body)
	}
}

func TestCentralIntakeFormShowsCompositionTable(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/intake", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "<th>№ строки</th>") || !strings.Contains(body, "<th>Категория</th>") || !strings.Contains(body, "<th>Количество</th>") {
		t.Fatalf("intake form missing composition table headers: %s", body)
	}
	if strings.Contains(body, "<fieldset") {
		t.Fatalf("intake form still renders composition as fieldsets instead of a table: %s", body)
	}
}

func TestCentralIntakeRejectsEmptyMultiLineSubmission(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/central/intake",
		strings.NewReader(url.Values{
			"category_id": {""},
			"quantity":    {""},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		body, _ := io.ReadAll(response.Result().Body)
		t.Fatalf("ServeHTTP() status = %d, want %d, body = %s", response.Code, http.StatusBadRequest, string(body))
	}
	if !strings.Contains(response.Body.String(), "Добавьте хотя бы одну строку поступления.") {
		t.Fatalf("ServeHTTP() body missing empty-lines validation: %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `<a class="shell-link" href="/central/">Вернуться на главную</a>`) {
		t.Fatalf("ServeHTTP() body missing workspace return link after validation failure: %s", response.Body.String())
	}
}

func TestCentralIntakeRejectsPartiallyFilledLine(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/central/intake",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"25", ""},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		body, _ := io.ReadAll(response.Result().Body)
		t.Fatalf("ServeHTTP() status = %d, want %d, body = %s", response.Code, http.StatusBadRequest, string(body))
	}
	if !strings.Contains(response.Body.String(), "Заполните категорию и количество в каждой непустой строке.") {
		t.Fatalf("ServeHTTP() body missing partial-line validation: %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `<a class="shell-link" href="/central/">Вернуться на главную</a>`) {
		t.Fatalf("ServeHTTP() body missing workspace return link after partial validation failure: %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `option value="10" selected`) {
		t.Fatalf("ServeHTTP() body did not preserve selected category after validation failure: %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `value="25"`) {
		t.Fatalf("ServeHTTP() body did not preserve entered quantity after validation failure: %s", response.Body.String())
	}
}

func TestCentralIntakeConfirmShowsWorkspaceReturnAndPrimaryAction(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/central/intake",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"25", "8"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, `<a class="shell-link" href="/central/">Вернуться на главную</a>`) {
		t.Fatalf("confirm page missing workspace return link: %s", body)
	}
	if !strings.Contains(body, "Подтвердить поступление") {
		t.Fatalf("confirm page missing primary action: %s", body)
	}
	if !strings.Contains(body, "<th>№ строки</th>") || !strings.Contains(body, "<th>Категория</th>") || !strings.Contains(body, "<th>Количество</th>") || !strings.Contains(body, "<th>Единица измерения</th>") {
		t.Fatalf("confirm page missing composition table headers: %s", body)
	}
	if strings.Contains(body, "<dl") {
		t.Fatalf("confirm page still renders composition as definition lists instead of a table: %s", body)
	}
}
