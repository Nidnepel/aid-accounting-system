package central

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

func (h *Handlers) headquartersListPage(w http.ResponseWriter, r *http.Request) {
	rows, err := h.headquartersManager.ListHeadquarters(r.Context())
	if err != nil {
		http.Error(w, "Не удалось загрузить справочник штабов.", http.StatusInternalServerError)
		return
	}

	data := HeadquartersListPageData{
		Title:              "Справочник штабов",
		Heading:            "Справочник штабов",
		Intro:              "Центральный штаб уже зафиксирован. Здесь можно добавлять и редактировать региональные штабы для дальнейших логистических операций.",
		Rows:               rows,
		HasRows:            len(rows) > 0,
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
	switch {
	case r.URL.Query().Get("created") == "1":
		data.Success = "Штаб добавлен."
	case r.URL.Query().Get("updated") == "1":
		data.Success = "Штаб обновлён."
	}

	if err := h.renderer.Render(w, http.StatusOK, "central_reference_headquarters", data); err != nil {
		http.Error(w, "Не удалось отрисовать страницу справочника штабов.", http.StatusInternalServerError)
	}
}

func (h *Handlers) headquartersCreatePage(w http.ResponseWriter, r *http.Request) {
	h.renderHeadquartersForm(w, http.StatusOK, newHeadquartersCreateFormData())
}

func (h *Handlers) headquartersCreateSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректные данные формы.", http.StatusBadRequest)
		return
	}

	data := newHeadquartersCreateFormData()
	data.Name = strings.TrimSpace(r.FormValue("name"))
	data.Code = strings.TrimSpace(r.FormValue("code"))

	if data.Name == "" {
		data.Error = "Укажите название штаба."
		h.renderHeadquartersForm(w, http.StatusBadRequest, data)
		return
	}
	if data.Code == "" {
		data.Error = "Укажите код штаба."
		h.renderHeadquartersForm(w, http.StatusBadRequest, data)
		return
	}

	_, err := h.headquartersManager.CreateHeadquarters(r.Context(), reference.CreateHeadquartersInput{
		Name: data.Name,
		Code: data.Code,
	})
	switch {
	case err == nil:
		http.Redirect(w, r, "/central/reference/headquarters?created=1", http.StatusSeeOther)
	case errors.Is(err, reference.ErrHeadquartersCodeExists):
		data.Error = "Штаб с таким кодом уже существует."
		h.renderHeadquartersForm(w, http.StatusConflict, data)
	case errors.Is(err, reference.ErrInvalidHeadquarters):
		data.Error = "Проверьте название и код штаба."
		h.renderHeadquartersForm(w, http.StatusBadRequest, data)
	default:
		data.Error = "Не удалось сохранить штаб. Повторите попытку."
		h.renderHeadquartersForm(w, http.StatusInternalServerError, data)
	}
}

func (h *Handlers) headquartersEditPage(w http.ResponseWriter, r *http.Request) {
	data, err := h.loadHeadquartersEditFormData(r)
	if err != nil {
		h.handleHeadquartersEditLoadError(w, r, err)
		return
	}

	h.renderHeadquartersForm(w, http.StatusOK, data)
}

func (h *Handlers) headquartersEditSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректные данные формы.", http.StatusBadRequest)
		return
	}

	data, err := h.loadHeadquartersEditFormData(r)
	if err != nil {
		h.handleHeadquartersEditLoadError(w, r, err)
		return
	}

	data.Name = strings.TrimSpace(r.FormValue("name"))
	data.Code = strings.TrimSpace(r.FormValue("code"))
	if data.Name == "" {
		data.Error = "Укажите название штаба."
		h.renderHeadquartersForm(w, http.StatusBadRequest, data)
		return
	}
	if data.Code == "" {
		data.Error = "Укажите код штаба."
		h.renderHeadquartersForm(w, http.StatusBadRequest, data)
		return
	}

	_, err = h.headquartersManager.UpdateHeadquarters(r.Context(), reference.UpdateHeadquartersInput{
		ID:   data.HeadquartersID,
		Name: data.Name,
		Code: data.Code,
	})
	switch {
	case err == nil:
		http.Redirect(w, r, "/central/reference/headquarters?updated=1", http.StatusSeeOther)
	case errors.Is(err, reference.ErrHeadquartersCodeExists):
		data.Error = "Штаб с таким кодом уже существует."
		h.renderHeadquartersForm(w, http.StatusConflict, data)
	case errors.Is(err, reference.ErrHeadquartersNotFound):
		http.NotFound(w, r)
	default:
		data.Error = "Не удалось сохранить изменения штаба. Повторите попытку."
		h.renderHeadquartersForm(w, http.StatusInternalServerError, data)
	}
}

func (h *Handlers) loadHeadquartersEditFormData(r *http.Request) (HeadquartersFormData, error) {
	headquartersID, err := strconv.ParseInt(r.PathValue("headquartersID"), 10, 64)
	if err != nil || headquartersID <= 0 {
		return HeadquartersFormData{}, reference.ErrHeadquartersNotFound
	}

	headquarters, err := h.headquartersManager.GetHeadquarters(r.Context(), headquartersID)
	if err != nil {
		return HeadquartersFormData{}, err
	}

	return newHeadquartersEditFormData(headquarters), nil
}

func (h *Handlers) handleHeadquartersEditLoadError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, reference.ErrHeadquartersNotFound):
		http.NotFound(w, r)
	default:
		http.Error(w, "Не удалось загрузить штаб.", http.StatusInternalServerError)
	}
}

func (h *Handlers) renderHeadquartersForm(w http.ResponseWriter, statusCode int, data HeadquartersFormData) {
	if err := h.renderer.Render(w, statusCode, "central_reference_headquarters_form", data); err != nil {
		http.Error(w, "Не удалось отрисовать форму штаба.", http.StatusInternalServerError)
	}
}

func newHeadquartersCreateFormData() HeadquartersFormData {
	return HeadquartersFormData{
		Title:              "Новый штаб",
		Heading:            "Новый штаб",
		Intro:              "Добавьте новый региональный штаб. После сохранения он станет доступен в следующих центральных логистических сценариях.",
		KindLabel:          "Региональный",
		SubmitLabel:        "Сохранить штаб",
		FormAction:         "/central/reference/headquarters/new",
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
}

func newHeadquartersEditFormData(headquarters reference.Headquarters) HeadquartersFormData {
	return HeadquartersFormData{
		Title:              "Редактирование штаба",
		Heading:            "Редактирование штаба",
		Intro:              "Измените название и код штаба. Тип штаба уже используется в правилах доступа и остаётся неизменяемым.",
		HeadquartersID:     headquarters.ID,
		Name:               headquarters.Name,
		Code:               headquarters.Code,
		KindLabel:          headquartersKindLabel(headquarters.Kind),
		SubmitLabel:        "Сохранить изменения",
		FormAction:         "/central/reference/headquarters/" + strconv.FormatInt(headquarters.ID, 10) + "/edit",
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
}

func headquartersKindLabel(kind string) string {
	switch kind {
	case "central":
		return "Центральный"
	default:
		return "Региональный"
	}
}
