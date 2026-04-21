package central

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
)

func (h *Handlers) accountListPage(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.accountManager.ListAccounts(r.Context())
	if err != nil {
		http.Error(w, "Не удалось загрузить список аккаунтов.", http.StatusInternalServerError)
		return
	}

	rows := make([]AccountRowData, 0, len(accounts))
	for _, account := range accounts {
		rows = append(rows, AccountRowData{
			ID:              account.ID,
			Login:           account.Login,
			RoleLabel:       accountRoleLabel(account.Role),
			Headquarters:    account.HeadquartersName,
			VKPeerID:        formatVKPeerID(account.VKPeerID),
			StatusLabel:     accountStatusLabel(account.IsActive),
			StatusClassName: accountStatusClass(account.IsActive),
		})
	}

	data := AccountListPageData{
		Title:              "Управление аккаунтами",
		Heading:            "Управление аккаунтами",
		Intro:              "Здесь центральный администратор управляет служебными учетными записями. Первый служебный аккаунт создается вне интерфейса, а дальше можно создавать и обновлять только аккаунты центральных и региональных администраторов.",
		Rows:               rows,
		HasRows:            len(rows) > 0,
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
	switch {
	case r.URL.Query().Get("created") == "central":
		data.Success = "Аккаунт центрального администратора создан."
	case r.URL.Query().Get("created") == "regional":
		data.Success = "Аккаунт регионального администратора создан."
	case r.URL.Query().Get("updated") == "1":
		data.Success = "Аккаунт обновлен."
	}

	if err := h.renderer.Render(w, http.StatusOK, "central_accounts", data); err != nil {
		http.Error(w, "Не удалось отрисовать список аккаунтов.", http.StatusInternalServerError)
	}
}

func (h *Handlers) centralAccountCreatePage(w http.ResponseWriter, r *http.Request) {
	data, err := h.newCentralAccountFormData(r)
	if err != nil {
		http.Error(w, "Не удалось загрузить форму аккаунта.", http.StatusInternalServerError)
		return
	}

	h.renderAccountForm(w, http.StatusOK, data)
}

func (h *Handlers) centralAccountCreateSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректные данные формы.", http.StatusBadRequest)
		return
	}

	data, err := h.newCentralAccountFormData(r)
	if err != nil {
		http.Error(w, "Не удалось загрузить форму аккаунта.", http.StatusInternalServerError)
		return
	}
	data.Login = strings.TrimSpace(r.FormValue("login"))
	data.Password = strings.TrimSpace(r.FormValue("password"))
	data.VKPeerID = strings.TrimSpace(r.FormValue("vk_peer_id"))

	vkPeerID, err := parseOptionalVKPeerID(data.VKPeerID)
	if err != nil {
		data.Error = "Укажите корректный VK peer ID или оставьте поле пустым."
		h.renderAccountForm(w, http.StatusBadRequest, data)
		return
	}

	_, err = h.accountManager.CreateAccount(r.Context(), access.CreateAccountInput{
		Role:     access.RoleCentralAdmin,
		Login:    data.Login,
		Password: data.Password,
		VKPeerID: vkPeerID,
	})
	h.handleAccountCreateResult(w, r, data, err, "/central/accounts?created=central")
}

func (h *Handlers) regionalAccountCreatePage(w http.ResponseWriter, r *http.Request) {
	data, err := h.newRegionalAccountFormData(r)
	if err != nil {
		http.Error(w, "Не удалось загрузить форму аккаунта.", http.StatusInternalServerError)
		return
	}

	h.renderAccountForm(w, http.StatusOK, data)
}

func (h *Handlers) regionalAccountCreateSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректные данные формы.", http.StatusBadRequest)
		return
	}

	data, err := h.newRegionalAccountFormData(r)
	if err != nil {
		http.Error(w, "Не удалось загрузить форму аккаунта.", http.StatusInternalServerError)
		return
	}
	data.Login = strings.TrimSpace(r.FormValue("login"))
	data.Password = strings.TrimSpace(r.FormValue("password"))
	data.VKPeerID = strings.TrimSpace(r.FormValue("vk_peer_id"))
	if headquartersID, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("headquarters_id")), 10, 64); err == nil && headquartersID > 0 {
		data.SelectedRegionalHeadquarters = headquartersID
		for idx := range data.RegionalHeadquarters {
			data.RegionalHeadquarters[idx].Selected = data.RegionalHeadquarters[idx].ID == headquartersID
		}
	}
	if data.Blocked {
		h.renderAccountForm(w, http.StatusBadRequest, data)
		return
	}

	vkPeerID, err := parseOptionalVKPeerID(data.VKPeerID)
	if err != nil {
		data.Error = "Укажите корректный VK peer ID или оставьте поле пустым."
		h.renderAccountForm(w, http.StatusBadRequest, data)
		return
	}

	_, err = h.accountManager.CreateAccount(r.Context(), access.CreateAccountInput{
		Role:           access.RoleRegionalAdmin,
		Login:          data.Login,
		Password:       data.Password,
		HeadquartersID: data.SelectedRegionalHeadquarters,
		VKPeerID:       vkPeerID,
	})
	h.handleAccountCreateResult(w, r, data, err, "/central/accounts?created=regional")
}

func (h *Handlers) accountEditPage(w http.ResponseWriter, r *http.Request) {
	data, err := h.loadAccountEditFormData(r)
	if err != nil {
		h.handleAccountEditLoadError(w, r, err)
		return
	}

	h.renderAccountForm(w, http.StatusOK, data)
}

func (h *Handlers) accountEditSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректные данные формы.", http.StatusBadRequest)
		return
	}

	data, err := h.loadAccountEditFormData(r)
	if err != nil {
		h.handleAccountEditLoadError(w, r, err)
		return
	}

	data.Login = strings.TrimSpace(r.FormValue("login"))
	data.Password = strings.TrimSpace(r.FormValue("password"))
	data.VKPeerID = strings.TrimSpace(r.FormValue("vk_peer_id"))
	if data.CanDeactivate {
		data.IsActive = r.FormValue("is_active") == "1"
	}

	vkPeerID, err := parseOptionalVKPeerID(data.VKPeerID)
	if err != nil {
		data.Error = "Укажите корректный VK peer ID или оставьте поле пустым."
		h.renderAccountForm(w, http.StatusBadRequest, data)
		return
	}

	_, err = h.accountManager.UpdateAccount(r.Context(), access.UpdateAccountInput{
		ID:       accountIDFromRequest(r),
		Login:    data.Login,
		Password: data.Password,
		VKPeerID: vkPeerID,
		IsActive: data.IsActive,
	})
	switch {
	case err == nil:
		http.Redirect(w, r, "/central/accounts?updated=1", http.StatusSeeOther)
	case errors.Is(err, access.ErrAccountLoginExists):
		data.Error = "Аккаунт с таким логином уже существует."
		h.renderAccountForm(w, http.StatusConflict, data)
	case errors.Is(err, access.ErrLastActiveCentralAdmin):
		data.Error = "Нельзя отключить последнего активного центрального администратора."
		data.IsActive = true
		h.renderAccountForm(w, http.StatusConflict, data)
	case errors.Is(err, access.ErrInvalidAccount):
		data.Error = "Проверьте логин, пароль и VK peer ID."
		h.renderAccountForm(w, http.StatusBadRequest, data)
	case errors.Is(err, access.ErrAccountNotFound):
		http.NotFound(w, r)
	default:
		data.Error = "Не удалось сохранить изменения аккаунта. Повторите попытку."
		h.renderAccountForm(w, http.StatusInternalServerError, data)
	}
}

func (h *Handlers) handleAccountCreateResult(w http.ResponseWriter, r *http.Request, data AccountFormData, err error, successLocation string) {
	switch {
	case err == nil:
		http.Redirect(w, r, successLocation, http.StatusSeeOther)
	case errors.Is(err, access.ErrAccountLoginExists):
		data.Error = "Аккаунт с таким логином уже существует."
		h.renderAccountForm(w, http.StatusConflict, data)
	case errors.Is(err, access.ErrInvalidAccount):
		data.Error = "Проверьте логин, пароль, штаб и VK peer ID."
		h.renderAccountForm(w, http.StatusBadRequest, data)
	default:
		data.Error = "Не удалось сохранить аккаунт. Повторите попытку."
		h.renderAccountForm(w, http.StatusInternalServerError, data)
	}
}

func (h *Handlers) loadAccountEditFormData(r *http.Request) (AccountFormData, error) {
	accountID := accountIDFromRequest(r)
	if accountID <= 0 {
		return AccountFormData{}, access.ErrAccountNotFound
	}

	account, err := h.accountManager.GetAccount(r.Context(), accountID)
	if err != nil {
		return AccountFormData{}, err
	}

	softDisableHint := "Аккаунт не удаляется: при отключении он сохраняется в истории, не может войти в систему и не используется в маршрутизации сообщений."
	if !account.CanDeactivate {
		softDisableHint = "Аккаунт не удаляется. Последний активный центральный администратор должен оставаться активным, поэтому отключение для этой учетной записи недоступно."
	}

	return AccountFormData{
		Title:              "Редактирование аккаунта",
		Heading:            "Редактирование аккаунта",
		Intro:              "Роль и штаб уже участвуют в правилах доступа и остаются неизменяемыми. Если сотруднику нужен другой штаб или роль, создайте новый аккаунт и отключите старый.",
		FormAction:         "/central/accounts/" + strconv.FormatInt(account.ID, 10) + "/edit",
		SubmitLabel:        "Сохранить изменения",
		Login:              account.Login,
		PasswordLabel:      "Новый пароль",
		PasswordHint:       "Оставьте поле пустым, если пароль менять не нужно.",
		VKPeerID:           formatVKPeerIDInput(account.VKPeerID),
		RoleLabel:          accountRoleLabel(account.Role),
		HeadquartersLabel:  account.HeadquartersName,
		IsEdit:             true,
		IsActive:           account.IsActive,
		CanDeactivate:      account.CanDeactivate,
		SoftDisableHint:    softDisableHint,
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}, nil
}

func (h *Handlers) handleAccountEditLoadError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, access.ErrAccountNotFound):
		http.NotFound(w, r)
	default:
		http.Error(w, "Не удалось загрузить аккаунт.", http.StatusInternalServerError)
	}
}

func (h *Handlers) newCentralAccountFormData(r *http.Request) (AccountFormData, error) {
	headquartersLabel, err := h.centralHeadquartersLabel(r.Context())
	if err != nil {
		return AccountFormData{}, err
	}

	return AccountFormData{
		Title:              "Новый центральный администратор",
		Heading:            "Новый центральный администратор",
		Intro:              "Дополнительный центральный администратор всегда относится к центральному штабу. Здесь задаются логин, начальный пароль и опциональная ручная привязка VK peer ID.",
		FormAction:         "/central/accounts/new/central",
		SubmitLabel:        "Создать аккаунт",
		PasswordLabel:      "Начальный пароль",
		PasswordHint:       "Пароль задается вручную. Самостоятельное восстановление пароля в MVP не поддерживается.",
		RoleLabel:          "Центральный администратор",
		HeadquartersLabel:  headquartersLabel,
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}, nil
}

func (h *Handlers) newRegionalAccountFormData(r *http.Request) (AccountFormData, error) {
	regionalHQs, err := h.regionalHQs.ListRegionalHeadquarters(r.Context())
	if err != nil {
		return AccountFormData{}, err
	}

	data := AccountFormData{
		Title:                       "Новый региональный администратор",
		Heading:                     "Новый региональный администратор",
		Intro:                       "Региональный администратор должен быть привязан ровно к одному региональному штабу. Здесь задаются логин, начальный пароль и опциональный VK peer ID.",
		FormAction:                  "/central/accounts/new/regional",
		SubmitLabel:                 "Создать аккаунт",
		PasswordLabel:               "Начальный пароль",
		PasswordHint:                "Самостоятельное восстановление пароля в MVP не поддерживается.",
		RoleLabel:                   "Региональный администратор",
		RegionalHeadquartersVisible: true,
		WorkspaceHomeLabel:          "Вернуться на главную",
		WorkspaceHomeHref:           "/central/",
		LogoutVisible:               true,
	}
	if len(regionalHQs) == 0 {
		data.Blocked = true
		data.BlockedMessage = "Сначала добавьте хотя бы один региональный штаб. Пока его нет, создать учетную запись регионального администратора через интерфейс нельзя."
		return data, nil
	}

	data.RegionalHeadquarters = make([]RegionalHeadquartersOption, 0, len(regionalHQs))
	for _, headquarters := range regionalHQs {
		data.RegionalHeadquarters = append(data.RegionalHeadquarters, RegionalHeadquartersOption{
			ID:   headquarters.ID,
			Name: headquarters.Name,
		})
	}
	return data, nil
}

func (h *Handlers) centralHeadquartersLabel(ctx context.Context) (string, error) {
	rows, err := h.headquartersManager.ListHeadquarters(ctx)
	if err != nil {
		return "", err
	}

	for _, headquarters := range rows {
		if headquarters.Kind == "central" {
			return headquarters.Name, nil
		}
	}

	return "Центральный штаб", nil
}

func (h *Handlers) renderAccountForm(w http.ResponseWriter, statusCode int, data AccountFormData) {
	if err := h.renderer.Render(w, statusCode, "central_account_form", data); err != nil {
		http.Error(w, "Не удалось отрисовать форму аккаунта.", http.StatusInternalServerError)
	}
}

func parseOptionalVKPeerID(raw string) (*int64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, nil
	}

	peerID, err := strconv.ParseInt(value, 10, 64)
	if err != nil || peerID <= 0 {
		return nil, access.ErrInvalidAccount
	}

	return &peerID, nil
}

func formatVKPeerID(vkPeerID *int64) string {
	if vkPeerID == nil {
		return "Не привязан"
	}

	return strconv.FormatInt(*vkPeerID, 10)
}

func formatVKPeerIDInput(vkPeerID *int64) string {
	if vkPeerID == nil {
		return ""
	}

	return strconv.FormatInt(*vkPeerID, 10)
}

func accountStatusLabel(isActive bool) string {
	if isActive {
		return "Активен"
	}

	return "Отключен"
}

func accountStatusClass(isActive bool) string {
	if isActive {
		return "status-active"
	}

	return "status-inactive"
}

func accountRoleLabel(role access.Role) string {
	switch role {
	case access.RoleCentralAdmin:
		return "Центральный администратор"
	default:
		return "Региональный администратор"
	}
}

func accountIDFromRequest(r *http.Request) int64 {
	accountID, err := strconv.ParseInt(r.PathValue("accountID"), 10, 64)
	if err != nil {
		return 0
	}

	return accountID
}
