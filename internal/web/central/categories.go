package central

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

func (h *Handlers) categoryListPage(w http.ResponseWriter, r *http.Request) {
	rows, err := h.categoryManager.ListCategories(r.Context())
	if err != nil {
		http.Error(w, "Не удалось загрузить справочник категорий.", http.StatusInternalServerError)
		return
	}

	data := CategoryListPageData{
		Title:              "Справочник категорий",
		Heading:            "Справочник категорий",
		Intro:              "Здесь можно добавлять категории помощи и менять их названия без ручного редактирования базы данных.",
		Rows:               rows,
		HasRows:            len(rows) > 0,
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
	switch {
	case r.URL.Query().Get("created") == "1":
		data.Success = "Категория добавлена."
	case r.URL.Query().Get("updated") == "1":
		data.Success = "Категория обновлена."
	}

	if err := h.renderer.Render(w, http.StatusOK, "central_reference_categories", data); err != nil {
		http.Error(w, "Не удалось отрисовать страницу справочника категорий.", http.StatusInternalServerError)
	}
}

func (h *Handlers) categoryCreatePage(w http.ResponseWriter, r *http.Request) {
	h.renderCategoryForm(w, http.StatusOK, newCategoryCreateFormData())
}

func (h *Handlers) categoryCreateSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректные данные формы.", http.StatusBadRequest)
		return
	}

	data := newCategoryCreateFormData()
	data.Name = strings.TrimSpace(r.FormValue("name"))
	data.UnitOfMeasure = strings.TrimSpace(r.FormValue("unit_of_measure"))

	if data.Name == "" {
		data.Error = "Укажите название категории."
		h.renderCategoryForm(w, http.StatusBadRequest, data)
		return
	}
	if data.UnitOfMeasure == "" {
		data.Error = "Укажите единицу измерения."
		h.renderCategoryForm(w, http.StatusBadRequest, data)
		return
	}

	_, err := h.categoryManager.CreateCategory(r.Context(), reference.CreateCategoryInput{
		Name:          data.Name,
		UnitOfMeasure: data.UnitOfMeasure,
	})
	switch {
	case err == nil:
		http.Redirect(w, r, "/central/reference/categories?created=1", http.StatusSeeOther)
	case errors.Is(err, reference.ErrCategoryNameExists):
		data.Error = "Категория с таким названием уже существует."
		h.renderCategoryForm(w, http.StatusConflict, data)
	case errors.Is(err, reference.ErrInvalidCategory):
		data.Error = "Проверьте название категории и единицу измерения."
		h.renderCategoryForm(w, http.StatusBadRequest, data)
	default:
		data.Error = "Не удалось сохранить категорию. Повторите попытку."
		h.renderCategoryForm(w, http.StatusInternalServerError, data)
	}
}

func (h *Handlers) categoryEditPage(w http.ResponseWriter, r *http.Request) {
	data, err := h.loadCategoryEditFormData(r)
	if err != nil {
		h.handleCategoryEditLoadError(w, r, err)
		return
	}

	h.renderCategoryForm(w, http.StatusOK, data)
}

func (h *Handlers) categoryEditSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректные данные формы.", http.StatusBadRequest)
		return
	}

	data, err := h.loadCategoryEditFormData(r)
	if err != nil {
		h.handleCategoryEditLoadError(w, r, err)
		return
	}

	data.Name = strings.TrimSpace(r.FormValue("name"))
	if data.Name == "" {
		data.Error = "Укажите название категории."
		h.renderCategoryForm(w, http.StatusBadRequest, data)
		return
	}

	_, err = h.categoryManager.UpdateCategory(r.Context(), reference.UpdateCategoryInput{
		ID:   data.CategoryID,
		Name: data.Name,
	})
	switch {
	case err == nil:
		http.Redirect(w, r, "/central/reference/categories?updated=1", http.StatusSeeOther)
	case errors.Is(err, reference.ErrCategoryNameExists):
		data.Error = "Категория с таким названием уже существует."
		h.renderCategoryForm(w, http.StatusConflict, data)
	case errors.Is(err, reference.ErrCategoryNotFound):
		http.NotFound(w, r)
	default:
		data.Error = "Не удалось сохранить изменения категории. Повторите попытку."
		h.renderCategoryForm(w, http.StatusInternalServerError, data)
	}
}

func (h *Handlers) loadCategoryEditFormData(r *http.Request) (CategoryFormData, error) {
	categoryID, err := strconv.ParseInt(r.PathValue("categoryID"), 10, 64)
	if err != nil || categoryID <= 0 {
		return CategoryFormData{}, reference.ErrCategoryNotFound
	}

	category, err := h.categoryManager.GetCategory(r.Context(), categoryID)
	if err != nil {
		return CategoryFormData{}, err
	}

	data := newCategoryEditFormData(category)
	return data, nil
}

func (h *Handlers) renderCategoryForm(w http.ResponseWriter, statusCode int, data CategoryFormData) {
	if err := h.renderer.Render(w, statusCode, "central_reference_category_form", data); err != nil {
		http.Error(w, "Не удалось отрисовать форму категории.", http.StatusInternalServerError)
	}
}

func (h *Handlers) handleCategoryEditLoadError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, reference.ErrCategoryNotFound):
		http.NotFound(w, r)
	default:
		http.Error(w, "Не удалось загрузить категорию.", http.StatusInternalServerError)
	}
}

func newCategoryCreateFormData() CategoryFormData {
	return CategoryFormData{
		Title:              "Новая категория",
		Heading:            "Новая категория",
		Intro:              "Добавьте категорию помощи и единицу измерения. После сохранения категория станет доступна в следующих рабочих сценариях.",
		SubmitLabel:        "Сохранить категорию",
		FormAction:         "/central/reference/categories/new",
		UnitInputVisible:   true,
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
}

func newCategoryEditFormData(category reference.Category) CategoryFormData {
	return CategoryFormData{
		Title:              "Редактирование категории",
		Heading:            "Редактирование категории",
		Intro:              "Измените название категории. Единица измерения уже используется в учёте и остаётся неизменяемой.",
		CategoryID:         category.ID,
		Name:               category.Name,
		UnitOfMeasure:      category.UnitOfMeasure,
		SubmitLabel:        "Сохранить изменения",
		FormAction:         "/central/reference/categories/" + strconv.FormatInt(category.ID, 10) + "/edit",
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
}
