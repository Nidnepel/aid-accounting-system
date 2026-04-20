package regional

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/distribution"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
)

func (h *Handlers) distributionForm(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}

	rows, err := h.stock.RegionalStock(r.Context(), user.HeadquartersID)
	if err != nil {
		http.Error(w, "failed to load regional stock", http.StatusInternalServerError)
		return
	}

	h.renderDistributionForm(w, newDistributionFormData(rows), http.StatusOK)
}

func (h *Handlers) distributionSubmit(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	rows, err := h.stock.RegionalStock(r.Context(), user.HeadquartersID)
	if err != nil {
		http.Error(w, "failed to load regional stock", http.StatusInternalServerError)
		return
	}

	formData, command, confirmData, err := parseDistributionForm(rows, user.HeadquartersID, user.ID, r)
	if err != nil {
		formData.Error = err.Error()
		h.renderDistributionForm(w, formData, http.StatusBadRequest)
		return
	}

	if r.FormValue("confirm") != "yes" {
		if err := h.renderer.Render(w, http.StatusOK, "regional_distribution_confirm", confirmData); err != nil {
			http.Error(w, "template rendering failed", http.StatusInternalServerError)
		}
		return
	}

	result, err := h.distributions.CreateDistribution(r.Context(), command)
	if err != nil {
		formData.Error = distributionErrorMessage(err)
		statusCode := http.StatusInternalServerError
		switch {
		case errors.Is(err, distribution.ErrInvalidDistribution):
			statusCode = http.StatusBadRequest
		case errors.Is(err, distribution.ErrInsufficientStock):
			statusCode = http.StatusConflict
		}
		h.renderDistributionForm(w, formData, statusCode)
		return
	}

	redirectURL := "/regional/stock?distributed=1"
	if result.LowStockTriggered {
		redirectURL += "&low_stock=1"
		if result.NotificationReport.FailedDelivery > 0 || result.NotificationReport.SkippedMissingBinding > 0 {
			redirectURL += "&alert=warning"
		}
	}

	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func parseDistributionForm(
	stockRows []inventory.RegionalStockRow,
	headquartersID int64,
	actorUserID int64,
	r *http.Request,
) (DistributionFormData, distribution.CreateDistributionCommand, DistributionConfirmData, error) {
	data := newDistributionFormData(stockRows)
	data.Rows = make([]DistributionFormRow, 0, len(stockRows))
	if len(stockRows) == 0 {
		return data, distribution.CreateDistributionCommand{}, DistributionConfirmData{}, errors.New("Сейчас нет остатков, доступных для выдачи.")
	}

	stockIndex := make(map[int64]inventory.RegionalStockRow, len(stockRows))
	formRows := make(map[int64]*DistributionFormRow, len(stockRows))
	for _, row := range stockRows {
		stockIndex[row.CategoryID] = row
		data.Rows = append(data.Rows, DistributionFormRow{
			CategoryID:        row.CategoryID,
			CategoryName:      row.CategoryName,
			UnitOfMeasure:     row.UnitOfMeasure,
			AvailableQuantity: row.Quantity,
		})
		formRows[row.CategoryID] = &data.Rows[len(data.Rows)-1]
	}

	categoryValues := r.Form["category_id"]
	quantityValues := r.Form["quantity"]
	lineCount := len(categoryValues)
	if len(quantityValues) > lineCount {
		lineCount = len(quantityValues)
	}

	commandLines := make([]distribution.CreateDistributionLine, 0, lineCount)
	confirmRows := make([]DistributionFormRow, 0, lineCount)
	hasAnyLine := false

	for idx := 0; idx < lineCount; idx++ {
		if idx >= len(categoryValues) {
			return data, distribution.CreateDistributionCommand{}, DistributionConfirmData{}, errors.New("Не удалось распознать строку выдачи помощи.")
		}

		categoryID, err := strconv.ParseInt(strings.TrimSpace(categoryValues[idx]), 10, 64)
		if err != nil || categoryID <= 0 {
			return data, distribution.CreateDistributionCommand{}, DistributionConfirmData{}, errors.New("Не удалось распознать строку выдачи помощи.")
		}

		row, ok := stockIndex[categoryID]
		if !ok {
			return data, distribution.CreateDistributionCommand{}, DistributionConfirmData{}, errors.New("Выберите категорию из доступного остатка вашего штаба.")
		}

		quantityValue := ""
		if idx < len(quantityValues) {
			quantityValue = strings.TrimSpace(quantityValues[idx])
		}
		if quantityValue == "" {
			quantityValue = "0"
		}
		quantity, err := strconv.ParseInt(quantityValue, 10, 64)
		if err != nil || quantity < 0 {
			return data, distribution.CreateDistributionCommand{}, DistributionConfirmData{}, errors.New("Введите положительное целое количество по каждой выбранной категории.")
		}

		if formRow := formRows[categoryID]; formRow != nil {
			formRow.RequestedQuantity = quantity
		}

		if quantity == 0 {
			continue
		}

		hasAnyLine = true
		commandLines = append(commandLines, distribution.CreateDistributionLine{
			CategoryID: categoryID,
			Quantity:   quantity,
		})
		confirmRows = append(confirmRows, DistributionFormRow{
			CategoryID:        categoryID,
			CategoryName:      row.CategoryName,
			UnitOfMeasure:     row.UnitOfMeasure,
			AvailableQuantity: row.Quantity,
			RequestedQuantity: quantity,
		})
	}

	if !hasAnyLine {
		return data, distribution.CreateDistributionCommand{}, DistributionConfirmData{}, errors.New("Выберите хотя бы одну категорию и укажите положительное количество.")
	}

	command := distribution.CreateDistributionCommand{
		ActorUserID:            actorUserID,
		RegionalHeadquartersID: headquartersID,
		Lines:                  commandLines,
	}

	return data, command, DistributionConfirmData{
		Title:              "Подтверждение выдачи помощи",
		Heading:            "Подтверждение выдачи помощи",
		Intro:              "Проверьте состав выдачи перед финальным подтверждением.",
		Rows:               confirmRows,
		WorkspaceHomeLabel: "Вернуться в рабочую область",
		WorkspaceHomeHref:  "/regional/",
		LogoutVisible:      true,
	}, nil
}

func newDistributionFormData(stockRows []inventory.RegionalStockRow) DistributionFormData {
	rows := make([]DistributionFormRow, 0, len(stockRows))
	for _, row := range stockRows {
		rows = append(rows, DistributionFormRow{
			CategoryID:        row.CategoryID,
			CategoryName:      row.CategoryName,
			UnitOfMeasure:     row.UnitOfMeasure,
			AvailableQuantity: row.Quantity,
		})
	}

	return DistributionFormData{
		Title:              "Выдача помощи",
		Heading:            "Выдача помощи",
		Intro:              "Выберите категории из доступного остатка вашего штаба и укажите количество для выдачи.",
		Rows:               rows,
		HasRows:            len(rows) > 0,
		WorkspaceHomeLabel: "Вернуться в рабочую область",
		WorkspaceHomeHref:  "/regional/",
		LogoutVisible:      true,
	}
}

func (h *Handlers) renderDistributionForm(w http.ResponseWriter, data DistributionFormData, statusCode int) {
	if err := h.renderer.Render(w, statusCode, "regional_distribution_form", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func distributionErrorMessage(err error) string {
	switch {
	case errors.Is(err, distribution.ErrInvalidDistribution):
		return "Проверьте состав выдачи помощи и повторите попытку."
	case errors.Is(err, distribution.ErrInsufficientStock):
		return "Запрошенное количество превышает доступный остаток."
	default:
		return "Не удалось сохранить выдачу помощи."
	}
}
