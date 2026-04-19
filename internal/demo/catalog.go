package demo

import (
	"fmt"
	"net/url"
	"strings"
)

type Slice string

const (
	SliceS0 Slice = "s0"
	SliceS1 Slice = "s1"
	SliceS2 Slice = "s2"
)

type Account struct {
	Login    string
	Password string
	Role     string
}

type Category struct {
	Name          string
	UnitOfMeasure string
}

type StockSeed struct {
	CategoryName string
	Quantity     int64
}

type Package struct {
	Slice         Slice
	Summary       string
	ManualDocPath string
	Accounts      []Account
	Categories    []Category
	StockSeeds    []StockSeed
}

func (p Package) Runbook() string {
	lines := []string{
		p.Summary,
		"Run command: " + p.Command(),
		"App URL: http://localhost:8080",
		"Manual check: " + p.ManualDocPath,
		"Demo accounts:",
	}

	for _, account := range p.Accounts {
		lines = append(lines, fmt.Sprintf("- %s / %s (%s)", account.Login, account.Password, account.Role))
	}

	if len(p.Categories) > 0 {
		lines = append(lines, "Demo categories:")
		for _, category := range p.Categories {
			lines = append(lines, fmt.Sprintf("- %s (%s)", category.Name, category.UnitOfMeasure))
		}
	}
	if len(p.StockSeeds) > 0 {
		lines = append(lines, "Initial central stock:")
		for _, stock := range p.StockSeeds {
			lines = append(lines, fmt.Sprintf("- %s: %d", stock.CategoryName, stock.Quantity))
		}
	}

	return strings.Join(lines, "\n")
}

func (p Package) Command() string {
	return "make demo-" + string(p.Slice)
}

func PackageForSlice(raw string) (Package, error) {
	switch Slice(raw) {
	case SliceS0:
		return Package{
			Slice:         SliceS0,
			Summary:       "S0: вход в систему, role boundaries и доступ к central/regional маршрутам.",
			ManualDocPath: "tests/smoke/s0-role-routing.md",
			Accounts:      demoAccounts(),
		}, nil
	case SliceS1:
		return Package{
			Slice:         SliceS1,
			Summary:       "S1: central intake, запись в movement ledger и derived central stock.",
			ManualDocPath: "tests/smoke/s1-central-intake.md",
			Accounts:      demoAccounts(),
			Categories: []Category{
				{Name: "Rice", UnitOfMeasure: "kg"},
				{Name: "Water", UnitOfMeasure: "bottle"},
			},
		}, nil
	case SliceS2:
		return Package{
			Slice:         SliceS2,
			Summary:       "S2: создание отправки, pending shipment и защищенные фотографии отправки.",
			ManualDocPath: "tests/smoke/s2-shipment-creation.md",
			Accounts:      demoAccounts(),
			Categories: []Category{
				{Name: "Rice", UnitOfMeasure: "kg"},
				{Name: "Water", UnitOfMeasure: "bottle"},
			},
			StockSeeds: []StockSeed{
				{CategoryName: "Rice", Quantity: 40},
				{CategoryName: "Water", Quantity: 20},
			},
		}, nil
	default:
		return Package{}, fmt.Errorf("unsupported demo slice %q", raw)
	}
}

func demoAccounts() []Account {
	return []Account{
		{Login: "central_admin_demo", Password: "central-demo-pass", Role: "central_admin"},
		{Login: "regional_admin_demo", Password: "regional-demo-pass", Role: "regional_admin"},
	}
}

func HardResetDSNAllowed(dsn string) bool {
	parsed, err := url.Parse(dsn)
	if err != nil {
		return false
	}

	switch parsed.Hostname() {
	case "localhost", "127.0.0.1", "db":
		return true
	default:
		return false
	}
}
