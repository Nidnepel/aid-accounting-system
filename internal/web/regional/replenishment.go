package regional

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/messaging"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

func (h *Handlers) replenishmentPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := access.GetSessionUser(r.Context(), h.sessions); !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}

	data, err := h.loadReplenishmentPageData(r)
	if err != nil {
		http.Error(w, "failed to load replenishment form", http.StatusInternalServerError)
		return
	}
	if r.URL.Query().Get("sent") == "1" {
		data.Success = "VK-сообщение с запросом пополнения отправлено."
	}

	if err := h.renderer.Render(w, http.StatusOK, "regional_replenishment", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func (h *Handlers) replenishmentSubmit(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	categories, err := h.categories.ListCategories(r.Context())
	if err != nil {
		http.Error(w, "failed to load replenishment form", http.StatusInternalServerError)
		return
	}

	data, command, err := parseReplenishmentForm(categories, user.HeadquartersID, r)
	if err != nil {
		data.Error = err.Error()
		if err := h.renderer.Render(w, http.StatusBadRequest, "regional_replenishment", data); err != nil {
			http.Error(w, "template rendering failed", http.StatusInternalServerError)
		}
		return
	}

	result, err := h.replenishment.SendReplenishment(r.Context(), command)
	if err != nil {
		data.Error = replenishmentErrorMessage(err, result)
		if err := h.renderer.Render(w, replenishmentStatusCode(err), "regional_replenishment", data); err != nil {
			http.Error(w, "template rendering failed", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/regional/replenishment?sent=1", http.StatusSeeOther)
}

func (h *Handlers) loadReplenishmentPageData(r *http.Request) (ReplenishmentPageData, error) {
	categories, err := h.categories.ListCategories(r.Context())
	if err != nil {
		return ReplenishmentPageData{}, err
	}

	rows := make([]ReplenishmentFormRow, 0, len(categories))
	for _, category := range categories {
		rows = append(rows, ReplenishmentFormRow{
			CategoryID:    category.ID,
			CategoryName:  category.Name,
			UnitOfMeasure: category.UnitOfMeasure,
		})
	}

	return replenishmentPageData(rows), nil
}

func parseReplenishmentForm(
	categories []reference.Category,
	headquartersID int64,
	r *http.Request,
) (ReplenishmentPageData, messaging.SendReplenishmentCommand, error) {
	categoryByID := make(map[int64]reference.Category, len(categories))
	for _, category := range categories {
		categoryByID[category.ID] = category
	}

	categoryValues := r.Form["category_id"]
	quantityValues := r.Form["quantity"]
	lineCount := len(categoryValues)
	if len(quantityValues) > lineCount {
		lineCount = len(quantityValues)
	}

	rows := make([]ReplenishmentFormRow, 0, lineCount)
	command := messaging.SendReplenishmentCommand{
		RegionalHeadquartersID: headquartersID,
		Lines:                  make([]messaging.ReplenishmentLine, 0, lineCount),
	}

	for idx := 0; idx < lineCount; idx++ {
		if idx >= len(categoryValues) {
			return replenishmentPageData(rows), messaging.SendReplenishmentCommand{}, errInvalidReplenishmentCategory
		}

		categoryID, err := strconv.ParseInt(strings.TrimSpace(categoryValues[idx]), 10, 64)
		if err != nil || categoryID <= 0 {
			return replenishmentPageData(rows), messaging.SendReplenishmentCommand{}, errInvalidReplenishmentCategory
		}

		category, ok := categoryByID[categoryID]
		if !ok {
			return replenishmentPageData(rows), messaging.SendReplenishmentCommand{}, errInvalidReplenishmentCategory
		}

		requestedQuantity := ""
		if idx < len(quantityValues) {
			requestedQuantity = strings.TrimSpace(quantityValues[idx])
		}

		rows = append(rows, ReplenishmentFormRow{
			CategoryID:        category.ID,
			CategoryName:      category.Name,
			UnitOfMeasure:     category.UnitOfMeasure,
			RequestedQuantity: requestedQuantity,
		})

		if requestedQuantity == "" {
			continue
		}

		quantity, err := strconv.ParseInt(requestedQuantity, 10, 64)
		if err != nil || quantity < 0 {
			return replenishmentPageData(rows), messaging.SendReplenishmentCommand{}, errInvalidReplenishmentQuantity
		}
		if quantity == 0 {
			continue
		}

		command.Lines = append(command.Lines, messaging.ReplenishmentLine{
			CategoryID:    category.ID,
			CategoryName:  category.Name,
			UnitOfMeasure: category.UnitOfMeasure,
			Quantity:      quantity,
		})
	}

	data := replenishmentPageData(rows)
	if len(command.Lines) == 0 {
		return data, messaging.SendReplenishmentCommand{}, errInvalidReplenishmentSelection
	}

	return data, command, nil
}

func replenishmentPageData(rows []ReplenishmentFormRow) ReplenishmentPageData {
	return ReplenishmentPageData{
		Title:              "Запрос пополнения",
		Heading:            "Запрос пополнения",
		Intro:              "Сформируйте запрос пополнения для центрального штаба по нужным категориям и количествам.",
		Rows:               rows,
		HasRows:            len(rows) > 0,
		WorkspaceHomeLabel: "Вернуться в рабочую область",
		WorkspaceHomeHref:  "/regional/",
		LogoutVisible:      true,
	}
}

func replenishmentErrorMessage(err error, result messaging.SendReplenishmentResult) string {
	switch {
	case errors.Is(err, messaging.ErrNoReachableReplenishmentRecipients):
		return "Не найден ни один настроенный VK-получатель центрального штаба. Запрос не отправлен. Повторите попытку после настройки привязки VK."
	case errors.Is(err, messaging.ErrReplenishmentDeliveryFailed):
		if result.DeliveredRecipients > 0 {
			return "Не удалось доставить VK-сообщение всем получателям центрального штаба. Запрос не считается успешно отправленным. Повторите попытку."
		}
		return "Не удалось отправить VK-сообщение центральному штабу. Запрос не считается отправленным. Повторите попытку."
	default:
		return "Не удалось обработать запрос пополнения. Повторите попытку."
	}
}

func replenishmentStatusCode(err error) int {
	switch {
	case errors.Is(err, messaging.ErrNoReachableReplenishmentRecipients):
		return http.StatusConflict
	case errors.Is(err, messaging.ErrReplenishmentDeliveryFailed):
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

var errInvalidReplenishmentCategory = errors.New("Не удалось определить категорию для запроса пополнения.")
var errInvalidReplenishmentQuantity = errors.New("Количество для запроса пополнения должно быть целым числом 0 или больше.")
var errInvalidReplenishmentSelection = errors.New("Выберите хотя бы одну категорию и укажите положительное количество.")
