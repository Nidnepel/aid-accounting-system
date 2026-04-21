package regional

import (
	"net/http"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
)

func (h *Handlers) stockPage(w http.ResponseWriter, r *http.Request) {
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

	data := StockPageData{
		Title:              "Остатки регионального штаба",
		Heading:            "Остатки регионального штаба",
		Intro:              "Здесь показаны текущие остатки вашего штаба и контекст для оформления выдачи помощи.",
		Rows:               rows,
		HasRows:            len(rows) > 0,
		WorkspaceHomeLabel: "Вернуться в рабочую область",
		WorkspaceHomeHref:  "/regional/",
		LogoutVisible:      true,
	}
	if r.URL.Query().Get("distributed") == "1" {
		data.Success = "Выдача помощи сохранена, остаток регионального штаба обновлен."
	}
	if r.URL.Query().Get("low_stock") == "1" {
		data.Warning = "После выдачи зафиксирован низкий остаток. Проверьте помеченные строки."
	}
	if r.URL.Query().Get("alert") == "warning" {
		data.Warning = "Низкий остаток зафиксирован. Не всем получателям удалось отправить VK-уведомление, но остаток уже сохранен."
	}

	if err := h.renderer.Render(w, http.StatusOK, "regional_stock", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}
