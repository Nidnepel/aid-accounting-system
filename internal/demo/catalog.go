package demo

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Slice string

const (
	SliceS0 Slice = "s0"
	SliceS1 Slice = "s1"
	SliceS2 Slice = "s2"
	SliceS3 Slice = "s3"
	SliceS4 Slice = "s4"
	SliceS5 Slice = "s5"
	SliceS6 Slice = "s6"
	SliceS7 Slice = "s7"
)

type Account struct {
	Login    string
	Password string
	Role     string
	VKPeerID *int64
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
	Slice              Slice
	Summary            string
	ManualDocPath      string
	Accounts           []Account
	Categories         []Category
	StockSeeds         []StockSeed
	RegionalStockSeeds []StockSeed
	Notes              []string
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
	if len(p.RegionalStockSeeds) > 0 {
		lines = append(lines, "Initial regional stock:")
		for _, stock := range p.RegionalStockSeeds {
			lines = append(lines, fmt.Sprintf("- %s: %d", stock.CategoryName, stock.Quantity))
		}
	}
	if len(p.Notes) > 0 {
		lines = append(lines, "Demo notes:")
		for _, note := range p.Notes {
			lines = append(lines, "- "+note)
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
	case SliceS3:
		return Package{
			Slice:         SliceS3,
			Summary:       "S3: приемка входящей поставки региональным штабом, рост регионального остатка по факту и уведомление о расхождении через VK.",
			ManualDocPath: "tests/smoke/s3-shipment-reception.md",
			Accounts:      demoAccounts(),
			Categories: []Category{
				{Name: "Rice", UnitOfMeasure: "kg"},
				{Name: "Water", UnitOfMeasure: "bottle"},
			},
			StockSeeds: []StockSeed{
				{CategoryName: "Rice", Quantity: 40},
				{CategoryName: "Water", Quantity: 20},
			},
			Notes: []string{
				"Подготовлены две ожидающие приемки поставки: одна для приемки без расхождения, одна для приемки с расхождением.",
				"Если локально задан `DEMO_VK_PEER_ID`, он автоматически записывается в `central_admin_demo` при demo reset.",
			},
		}, nil
	case SliceS4:
		return Package{
			Slice:         SliceS4,
			Summary:       "S4: остатки регионального штаба, выдача помощи, пороговые остатки и low-stock alert через VK.",
			ManualDocPath: "tests/smoke/s4-regional-distribution-and-alerts.md",
			Accounts:      demoAccounts(),
			Categories: []Category{
				{Name: "Rice", UnitOfMeasure: "kg"},
				{Name: "Water", UnitOfMeasure: "bottle"},
			},
			StockSeeds: []StockSeed{
				{CategoryName: "Rice", Quantity: 40},
				{CategoryName: "Water", Quantity: 20},
			},
			RegionalStockSeeds: []StockSeed{
				{CategoryName: "Rice", Quantity: 9},
				{CategoryName: "Water", Quantity: 5},
			},
			Notes: []string{
				"Региональный штаб уже имеет остатки для проверки страницы `/regional/stock`, выдачи помощи и пороговых остатков.",
				"Пороговые остатки не заданы заранее: настройте их через `/regional/thresholds`.",
				"Если локально задан `DEMO_VK_PEER_ID`, он автоматически записывается в demo admin accounts, а low-stock alert использует привязку `regional_admin_demo`.",
			},
		}, nil
	case SliceS5:
		return Package{
			Slice:         SliceS5,
			Summary:       "S5: запрос пополнения из регионального штаба, разовая отправка VK-сообщения и явные успешные/неуспешные состояния без сохраненного документа.",
			ManualDocPath: "tests/smoke/s5-replenishment-request.md",
			Accounts:      demoAccounts(),
			Categories: []Category{
				{Name: "Rice", UnitOfMeasure: "kg"},
				{Name: "Water", UnitOfMeasure: "bottle"},
			},
			StockSeeds: []StockSeed{
				{CategoryName: "Rice", Quantity: 40},
				{CategoryName: "Water", Quantity: 20},
			},
			RegionalStockSeeds: []StockSeed{
				{CategoryName: "Rice", Quantity: 9},
				{CategoryName: "Water", Quantity: 5},
			},
			Notes: []string{
				"Региональный штаб уже имеет остатки для проверки, что запрос пополнения не меняет остаток.",
				"Для успешной реальной VK-проверки задайте `DEMO_VK_PEER_ID`: при `make demo-s5` он автоматически записывается в `central_admin_demo` как привязка получателя.",
				"После отправки запроса в UI не появляется сохраненный документ: маршрут остается `/regional/replenishment`.",
			},
		}, nil
	case SliceS6:
		return Package{
			Slice:         SliceS6,
			Summary:       "S6: управление справочниками категорий и штабов через UI с доказательством downstream-использования в intake и shipment flow.",
			ManualDocPath: "tests/smoke/s6-reference-data-management.md",
			Accounts:      demoAccounts(),
			Notes: []string{
				"Категории помощи намеренно не предзагружены: создайте новую категорию через `/central/reference/categories`, затем используйте ее в `/central/intake`.",
				"Базовый центральный штаб уже существует, а новый региональный штаб нужно создать через `/central/reference/headquarters` и затем проверить в `/central/shipments/new`.",
				"После `make demo-s6` можно пройти весь сценарий без ручного редактирования базы данных.",
			},
		}, nil
	case SliceS7:
		return Package{
			Slice:         SliceS7,
			Summary:       "S7: управление аккаунтами администраторов через central-admin UI, включая create, password replace, manual vk_peer_id fallback и soft-disable.",
			ManualDocPath: "tests/smoke/s7-admin-account-management.md",
			Accounts:      demoAccounts(),
			Notes: []string{
				"Первый central_admin уже существует как demo bootstrap account; дальнейшее создание аккаунтов проверяется через `/central/accounts`.",
				"Региональный штаб уже предзагружен, поэтому после `make demo-s7` можно сразу создавать `regional_admin` через UI без ручного редактирования базы данных.",
				"Ручной `vk_peer_id` set/replace/clear остается доступным fallback path на account edit flow.",
			},
		}, nil
	default:
		return Package{}, fmt.Errorf("unsupported demo slice %q", raw)
	}
}

func demoAccounts() []Account {
	centralVKPeerID := optionalVKPeerIDFromEnv("AAS_DEMO_CENTRAL_VK_PEER_ID")
	regionalVKPeerID := optionalVKPeerIDFromEnv("AAS_DEMO_REGIONAL_VK_PEER_ID")

	return []Account{
		{Login: "central_admin_demo", Password: "central-demo-pass", Role: "central_admin", VKPeerID: centralVKPeerID},
		{Login: "regional_admin_demo", Password: "regional-demo-pass", Role: "regional_admin", VKPeerID: regionalVKPeerID},
	}
}

func optionalVKPeerIDFromEnv(name string) *int64 {
	raw := os.Getenv(name)
	if raw == "" {
		return nil
	}

	parsed, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || parsed <= 0 {
		return nil
	}

	return &parsed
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
