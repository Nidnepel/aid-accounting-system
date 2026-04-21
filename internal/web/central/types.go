package central

import (
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type StockPageData struct {
	Title                string
	Heading              string
	Intro                string
	Success              string
	Rows                 []inventory.CentralStockRow
	HasRows              bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type IntakeFormData struct {
	Title                string
	Heading              string
	Intro                string
	Categories           []reference.Category
	Lines                []IntakeFormLine
	Error                string
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type IntakeConfirmData struct {
	Title                string
	Heading              string
	Lines                []IntakeConfirmLine
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type IntakeFormLine struct {
	CategoryID int64
	Quantity   int64
}

type IntakeConfirmLine struct {
	CategoryID    int64
	Category      string
	UnitOfMeasure string
	Quantity      int64
}
