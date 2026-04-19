package regional

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
)

type PendingShipmentsPageData struct {
	Title                string
	Heading              string
	Intro                string
	Shipments            []logistics.InboundPendingShipment
	HasShipments         bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type ShipmentReceiveLineView struct {
	ShipmentLineID   int64
	CategoryName     string
	UnitOfMeasure    string
	ExpectedQuantity int64
	ActualQuantity   int64
}

type ShipmentReceivePageData struct {
	Title                string
	Heading              string
	Intro                string
	Error                string
	Success              string
	Warning              string
	ShipmentID           int64
	OriginHeadquarters   string
	StatusLabel          string
	Lines                []ShipmentReceiveLineView
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type receiveDraft struct {
	lines []logistics.ReceiveShipmentLine
}

func (h *Handlers) shipmentReceiveSubmit(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	shipmentID, err := parsePositiveInt64(r.PathValue("shipmentID"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	detail, err := h.shipments.InboundShipmentDetail(r.Context(), shipmentID, user.HeadquartersID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "failed to load inbound shipment", http.StatusInternalServerError)
		return
	}
	if detail.Status == logistics.ShipmentStatusReceived {
		http.Error(w, "Приемка уже была зафиксирована.", http.StatusConflict)
		return
	}

	draft, validationErr := parseReceiveDraft(r)
	if validationErr != nil {
		h.renderShipmentReceiveForm(w, detail, nil, validationErr.Error(), http.StatusBadRequest)
		return
	}

	if validationErr := validateReceiveDraft(detail, draft); validationErr != nil {
		h.renderShipmentReceiveForm(w, detail, draft.lines, validationErr.Error(), http.StatusBadRequest)
		return
	}

	if r.FormValue("confirm") != "yes" {
		h.renderShipmentReceiveConfirm(w, detail, draft.lines)
		return
	}

	result, err := h.shipments.ReceiveShipment(r.Context(), logistics.ReceiveShipmentCommand{
		ShipmentID:                shipmentID,
		DestinationHeadquartersID: user.HeadquartersID,
		ActorUserID:               user.ID,
		Lines:                     draft.lines,
	})
	if err != nil {
		switch {
		case errors.Is(err, logistics.ErrInvalidShipmentReception):
			h.renderShipmentReceiveForm(w, detail, draft.lines, mapReceiveValidationError(err), http.StatusBadRequest)
		case errors.Is(err, logistics.ErrShipmentAlreadyReceived):
			http.Error(w, "Приемка уже была зафиксирована.", http.StatusConflict)
		case errors.Is(err, sql.ErrNoRows):
			http.NotFound(w, r)
		default:
			http.Error(w, "failed to save shipment reception", http.StatusInternalServerError)
		}
		return
	}

	_ = result
	http.Redirect(w, r, fmt.Sprintf("/regional/shipments/%d/receive?received=1", shipmentID), http.StatusSeeOther)
}

func (h *Handlers) renderShipmentReceiveForm(
	w http.ResponseWriter,
	detail logistics.InboundShipmentDetail,
	draftLines []logistics.ReceiveShipmentLine,
	errText string,
	statusCode int,
) {
	data := ShipmentReceivePageData{
		Title:              fmt.Sprintf("Приемка поставки №%d", detail.ID),
		Heading:            fmt.Sprintf("Приемка поставки №%d", detail.ID),
		Intro:              "Сверьте ожидаемый состав поставки и укажите фактически принятое количество по каждой строке.",
		Error:              errText,
		ShipmentID:         detail.ID,
		OriginHeadquarters: detail.OriginHeadquartersName,
		StatusLabel:        "Ожидает приемки",
		Lines:              mergeReceiveLines(detail, draftLines, false),
		WorkspaceHomeLabel: "Вернуться в рабочую область",
		WorkspaceHomeHref:  "/regional/",
		LogoutVisible:      true,
	}

	if err := h.renderer.Render(w, statusCode, "regional_shipment_receive_form", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func (h *Handlers) renderShipmentReceiveConfirm(w http.ResponseWriter, detail logistics.InboundShipmentDetail, draftLines []logistics.ReceiveShipmentLine) {
	data := ShipmentReceivePageData{
		Title:              fmt.Sprintf("Подтверждение приемки поставки №%d", detail.ID),
		Heading:            fmt.Sprintf("Подтверждение приемки поставки №%d", detail.ID),
		Intro:              "Проверьте итоговые данные перед финальным подтверждением.",
		ShipmentID:         detail.ID,
		OriginHeadquarters: detail.OriginHeadquartersName,
		StatusLabel:        "Ожидает приемки",
		Lines:              mergeReceiveLines(detail, draftLines, true),
		WorkspaceHomeLabel: "Вернуться в рабочую область",
		WorkspaceHomeHref:  "/regional/",
		LogoutVisible:      true,
	}

	if err := h.renderer.Render(w, http.StatusOK, "regional_shipment_receive_confirm", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func (h *Handlers) renderShipmentReceiveResult(w http.ResponseWriter, detail logistics.InboundShipmentDetail, success string) {
	data := ShipmentReceivePageData{
		Title:              fmt.Sprintf("Результат приемки поставки №%d", detail.ID),
		Heading:            fmt.Sprintf("Результат приемки поставки №%d", detail.ID),
		ShipmentID:         detail.ID,
		OriginHeadquarters: detail.OriginHeadquartersName,
		StatusLabel:        "Принята",
		Lines:              mergeReceiveLines(detail, nil, true),
		WorkspaceHomeLabel: "Вернуться в рабочую область",
		WorkspaceHomeHref:  "/regional/",
		LogoutVisible:      true,
	}
	if detail.HasDiscrepancy {
		data.Warning = "Приемка зафиксирована с расхождением. В региональный остаток записаны только фактически принятые количества."
	} else {
		data.Success = "Приемка зафиксирована без расхождений. Региональный остаток обновлен."
	}
	if success != "" {
		data.Success = success
	}

	if err := h.renderer.Render(w, http.StatusOK, "regional_shipment_receive_result", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func mergeReceiveLines(detail logistics.InboundShipmentDetail, draftLines []logistics.ReceiveShipmentLine, preferDraft bool) []ShipmentReceiveLineView {
	draftByLine := make(map[int64]int64, len(draftLines))
	for _, line := range draftLines {
		draftByLine[line.ShipmentLineID] = line.ActualQuantity
	}

	lines := make([]ShipmentReceiveLineView, 0, len(detail.Lines))
	for _, line := range detail.Lines {
		actualQuantity := line.ExpectedQuantity
		if line.ActualQuantity != nil {
			actualQuantity = *line.ActualQuantity
		}
		if draftQuantity, ok := draftByLine[line.ShipmentLineID]; ok && preferDraft {
			actualQuantity = draftQuantity
		}
		if draftQuantity, ok := draftByLine[line.ShipmentLineID]; ok && !preferDraft {
			actualQuantity = draftQuantity
		}

		lines = append(lines, ShipmentReceiveLineView{
			ShipmentLineID:   line.ShipmentLineID,
			CategoryName:     line.CategoryName,
			UnitOfMeasure:    line.UnitOfMeasure,
			ExpectedQuantity: line.ExpectedQuantity,
			ActualQuantity:   actualQuantity,
		})
	}

	return lines
}

func parseReceiveDraft(r *http.Request) (receiveDraft, error) {
	shipmentLineIDs := r.Form["shipment_line_id"]
	actualQuantities := r.Form["actual_quantity"]
	if len(shipmentLineIDs) == 0 || len(shipmentLineIDs) != len(actualQuantities) {
		return receiveDraft{}, errors.New("Заполните фактически принятое количество по каждой строке поставки.")
	}

	lines := make([]logistics.ReceiveShipmentLine, 0, len(shipmentLineIDs))
	for idx := range shipmentLineIDs {
		shipmentLineID, err := strconv.ParseInt(shipmentLineIDs[idx], 10, 64)
		if err != nil || shipmentLineID <= 0 {
			return receiveDraft{}, errors.New("Не удалось распознать строку поставки.")
		}
		actualQuantity, err := strconv.ParseInt(actualQuantities[idx], 10, 64)
		if err != nil {
			return receiveDraft{}, errors.New("Введите целое фактически принятое количество по каждой строке.")
		}
		lines = append(lines, logistics.ReceiveShipmentLine{
			ShipmentLineID: shipmentLineID,
			ActualQuantity: actualQuantity,
		})
	}

	return receiveDraft{lines: lines}, nil
}

func validateReceiveDraft(detail logistics.InboundShipmentDetail, draft receiveDraft) error {
	expectedByLine := make(map[int64]int64, len(detail.Lines))
	for _, line := range detail.Lines {
		expectedByLine[line.ShipmentLineID] = line.ExpectedQuantity
	}
	if len(draft.lines) != len(expectedByLine) {
		return errors.New("Заполните фактически принятое количество по каждой строке поставки.")
	}

	for _, line := range draft.lines {
		expectedQuantity, ok := expectedByLine[line.ShipmentLineID]
		if !ok {
			return errors.New("Выбрана строка, которой нет в составе поставки.")
		}
		if line.ActualQuantity < 0 {
			return errors.New("Фактически принятое количество не может быть отрицательным.")
		}
		if line.ActualQuantity > expectedQuantity {
			return errors.New("Фактически принятое количество не может превышать отправленное.")
		}
	}

	return nil
}

func mapReceiveValidationError(err error) string {
	if errors.Is(err, logistics.ErrInvalidShipmentReception) {
		return "Проверьте заполненные количества и повторите подтверждение."
	}

	return err.Error()
}
