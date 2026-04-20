package regional

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

func (h *Handlers) thresholdsPage(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}

	data, err := h.loadThresholdPageData(r, user.HeadquartersID)
	if err != nil {
		http.Error(w, "failed to load thresholds", http.StatusInternalServerError)
		return
	}
	if r.URL.Query().Get("saved") == "1" {
		data.Success = "Пороговые остатки сохранены."
	}

	if err := h.renderer.Render(w, http.StatusOK, "regional_thresholds", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func (h *Handlers) thresholdsSubmit(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	data, err := h.loadThresholdPageData(r, user.HeadquartersID)
	if err != nil {
		http.Error(w, "failed to load thresholds", http.StatusInternalServerError)
		return
	}

	saveRows, err := parseThresholdInputs(r)
	if err != nil {
		data.Error = err.Error()
		if err := h.renderer.Render(w, http.StatusBadRequest, "regional_thresholds", data); err != nil {
			http.Error(w, "template rendering failed", http.StatusInternalServerError)
		}
		return
	}

	if err := h.thresholds.ReplaceThresholds(r.Context(), user.HeadquartersID, saveRows); err != nil {
		http.Error(w, "failed to save thresholds", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/regional/thresholds?saved=1", http.StatusSeeOther)
}

func (h *Handlers) loadThresholdPageData(r *http.Request, headquartersID int64) (ThresholdPageData, error) {
	rows, err := h.thresholds.ThresholdSettings(r.Context(), headquartersID)
	if err != nil {
		return ThresholdPageData{}, err
	}

	return ThresholdPageData{
		Title:              "Пороговые остатки",
		Heading:            "Пороговые остатки",
		Intro:              "Настройки применяются только к вашему региональному штабу.",
		Rows:               rows,
		HasRows:            len(rows) > 0,
		WorkspaceHomeLabel: "Вернуться в рабочую область",
		WorkspaceHomeHref:  "/regional/",
		LogoutVisible:      true,
	}, nil
}

func parseThresholdInputs(r *http.Request) ([]reference.SaveThresholdInput, error) {
	categoryValues := r.Form["category_id"]
	quantityValues := r.Form["threshold_quantity"]
	lineCount := len(categoryValues)
	if len(quantityValues) > lineCount {
		lineCount = len(quantityValues)
	}

	rows := make([]reference.SaveThresholdInput, 0, lineCount)
	for idx := 0; idx < lineCount; idx++ {
		if idx >= len(categoryValues) {
			return nil, errInvalidThresholdCategory
		}
		categoryID, err := strconv.ParseInt(strings.TrimSpace(categoryValues[idx]), 10, 64)
		if err != nil || categoryID <= 0 {
			return nil, errInvalidThresholdCategory
		}

		input := reference.SaveThresholdInput{CategoryID: categoryID}
		if idx < len(quantityValues) {
			value := strings.TrimSpace(quantityValues[idx])
			if value != "" {
				quantity, err := strconv.ParseInt(value, 10, 64)
				if err != nil || quantity < 0 {
					return nil, errInvalidThresholdQuantity
				}
				input.Quantity = &quantity
			}
		}

		rows = append(rows, input)
	}

	return rows, nil
}

var errInvalidThresholdCategory = &thresholdValidationError{message: "Не удалось определить категорию для порогового остатка."}
var errInvalidThresholdQuantity = &thresholdValidationError{message: "Порог остатка должен быть целым числом 0 или больше."}

type thresholdValidationError struct {
	message string
}

func (e *thresholdValidationError) Error() string {
	return e.message
}
