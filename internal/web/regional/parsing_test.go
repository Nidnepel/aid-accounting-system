package regional

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
)

func TestParseDistributionForm(t *testing.T) {
	stockRows := []inventory.RegionalStockRow{
		{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 9},
	}

	t.Run("builds command and confirm rows for valid line", func(t *testing.T) {
		request := httptest.NewRequest("POST", "/regional/distributions/new", nil)
		request.Form = url.Values{
			"category_id": {"10"},
			"quantity":    {"2"},
		}

		formData, command, confirmData, err := parseDistributionForm(stockRows, 7, 2, request)
		if err != nil {
			t.Fatalf("parseDistributionForm() error = %v, want nil", err)
		}
		if formData.HasRows != true {
			t.Fatalf("parseDistributionForm() formData.HasRows = %t, want true", formData.HasRows)
		}
		if command.RegionalHeadquartersID != 7 || command.ActorUserID != 2 {
			t.Fatalf("parseDistributionForm() command = %+v, want headquarters 7 actor 2", command)
		}
		if len(command.Lines) != 1 || command.Lines[0].CategoryID != 10 || command.Lines[0].Quantity != 2 {
			t.Fatalf("parseDistributionForm() lines = %+v, want Rice x2", command.Lines)
		}
		if len(confirmData.Rows) != 1 || confirmData.Rows[0].RequestedQuantity != 2 {
			t.Fatalf("parseDistributionForm() confirm rows = %+v, want requested quantity 2", confirmData.Rows)
		}
	})

	t.Run("rejects empty selection with russian validation", func(t *testing.T) {
		request := httptest.NewRequest("POST", "/regional/distributions/new", nil)
		request.Form = url.Values{
			"category_id": {"10"},
			"quantity":    {"0"},
		}

		_, _, _, err := parseDistributionForm(stockRows, 7, 2, request)
		if err == nil || err.Error() != "Выберите хотя бы одну категорию и укажите положительное количество." {
			t.Fatalf("parseDistributionForm() error = %v, want russian empty-selection message", err)
		}
	})
}

func TestParseThresholdInputs(t *testing.T) {
	t.Run("parses configured and blank thresholds", func(t *testing.T) {
		request := httptest.NewRequest("POST", "/regional/thresholds", nil)
		request.Form = url.Values{
			"category_id":        {"10", "11"},
			"threshold_quantity": {"8", ""},
		}

		rows, err := parseThresholdInputs(request)
		if err != nil {
			t.Fatalf("parseThresholdInputs() error = %v, want nil", err)
		}
		if len(rows) != 2 {
			t.Fatalf("parseThresholdInputs() rows = %d, want 2", len(rows))
		}
		if rows[0].Quantity == nil || *rows[0].Quantity != 8 {
			t.Fatalf("parseThresholdInputs() first row = %+v, want threshold 8", rows[0])
		}
		if rows[1].Quantity != nil {
			t.Fatalf("parseThresholdInputs() second row = %+v, want nil threshold", rows[1])
		}
	})

	t.Run("returns russian category validation for malformed category", func(t *testing.T) {
		request := httptest.NewRequest("POST", "/regional/thresholds", nil)
		request.Form = url.Values{
			"category_id":        {"bad"},
			"threshold_quantity": {"8"},
		}

		_, err := parseThresholdInputs(request)
		if err == nil || err.Error() != "Не удалось определить категорию для порогового остатка." {
			t.Fatalf("parseThresholdInputs() error = %v, want russian category validation", err)
		}
	})
}
