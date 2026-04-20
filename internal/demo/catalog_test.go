package demo

import (
	"strings"
	"testing"
)

func TestPackageForSliceReturnsS0Package(t *testing.T) {
	pkg, err := PackageForSlice("s0")
	if err != nil {
		t.Fatalf("PackageForSlice(s0) error = %v, want nil", err)
	}

	if pkg.Slice != SliceS0 {
		t.Fatalf("PackageForSlice(s0) slice = %q, want %q", pkg.Slice, SliceS0)
	}
	if pkg.ManualDocPath != "tests/smoke/s0-role-routing.md" {
		t.Fatalf("PackageForSlice(s0) manual_doc_path = %q, want %q", pkg.ManualDocPath, "tests/smoke/s0-role-routing.md")
	}
	if len(pkg.Accounts) != 2 {
		t.Fatalf("PackageForSlice(s0) accounts = %d, want 2", len(pkg.Accounts))
	}
	if len(pkg.Categories) != 0 {
		t.Fatalf("PackageForSlice(s0) categories = %d, want 0", len(pkg.Categories))
	}
}

func TestPackageForSliceReturnsS1PackageWithCategories(t *testing.T) {
	pkg, err := PackageForSlice("s1")
	if err != nil {
		t.Fatalf("PackageForSlice(s1) error = %v, want nil", err)
	}

	if pkg.Slice != SliceS1 {
		t.Fatalf("PackageForSlice(s1) slice = %q, want %q", pkg.Slice, SliceS1)
	}
	if pkg.ManualDocPath != "tests/smoke/s1-central-intake.md" {
		t.Fatalf("PackageForSlice(s1) manual_doc_path = %q, want %q", pkg.ManualDocPath, "tests/smoke/s1-central-intake.md")
	}
	if len(pkg.Accounts) != 2 {
		t.Fatalf("PackageForSlice(s1) accounts = %d, want 2", len(pkg.Accounts))
	}
	if len(pkg.Categories) < 2 {
		t.Fatalf("PackageForSlice(s1) categories = %d, want at least 2", len(pkg.Categories))
	}
}

func TestPackageForSliceRejectsUnknownSlice(t *testing.T) {
	_, err := PackageForSlice("s9")
	if err == nil {
		t.Fatal("PackageForSlice(s9) error = nil, want unsupported slice error")
	}
}

func TestPackageForSliceReturnsS2PackageWithSeededStock(t *testing.T) {
	pkg, err := PackageForSlice("s2")
	if err != nil {
		t.Fatalf("PackageForSlice(s2) error = %v, want nil", err)
	}

	if pkg.Slice != SliceS2 {
		t.Fatalf("PackageForSlice(s2) slice = %q, want %q", pkg.Slice, SliceS2)
	}
	if pkg.ManualDocPath != "tests/smoke/s2-shipment-creation.md" {
		t.Fatalf("PackageForSlice(s2) manual_doc_path = %q, want %q", pkg.ManualDocPath, "tests/smoke/s2-shipment-creation.md")
	}
	if len(pkg.StockSeeds) < 2 {
		t.Fatalf("PackageForSlice(s2) stock_seeds = %d, want at least 2", len(pkg.StockSeeds))
	}
}

func TestPackageForSliceReturnsS3PackageWithReceptionNotes(t *testing.T) {
	pkg, err := PackageForSlice("s3")
	if err != nil {
		t.Fatalf("PackageForSlice(s3) error = %v, want nil", err)
	}

	if pkg.Slice != SliceS3 {
		t.Fatalf("PackageForSlice(s3) slice = %q, want %q", pkg.Slice, SliceS3)
	}
	if pkg.ManualDocPath != "tests/smoke/s3-shipment-reception.md" {
		t.Fatalf("PackageForSlice(s3) manual_doc_path = %q, want %q", pkg.ManualDocPath, "tests/smoke/s3-shipment-reception.md")
	}
	if len(pkg.StockSeeds) < 2 {
		t.Fatalf("PackageForSlice(s3) stock_seeds = %d, want at least 2", len(pkg.StockSeeds))
	}
	if len(pkg.Notes) < 2 {
		t.Fatalf("PackageForSlice(s3) notes = %d, want at least 2", len(pkg.Notes))
	}
}

func TestPackageForSliceReturnsS4PackageWithRegionalStockAndNotes(t *testing.T) {
	pkg, err := PackageForSlice("s4")
	if err != nil {
		t.Fatalf("PackageForSlice(s4) error = %v, want nil", err)
	}

	if pkg.Slice != SliceS4 {
		t.Fatalf("PackageForSlice(s4) slice = %q, want %q", pkg.Slice, SliceS4)
	}
	if pkg.ManualDocPath != "tests/smoke/s4-regional-distribution-and-alerts.md" {
		t.Fatalf("PackageForSlice(s4) manual_doc_path = %q, want %q", pkg.ManualDocPath, "tests/smoke/s4-regional-distribution-and-alerts.md")
	}
	if len(pkg.RegionalStockSeeds) < 2 {
		t.Fatalf("PackageForSlice(s4) regional_stock_seeds = %d, want at least 2", len(pkg.RegionalStockSeeds))
	}
	if len(pkg.Notes) < 3 {
		t.Fatalf("PackageForSlice(s4) notes = %d, want at least 3", len(pkg.Notes))
	}
}

func TestPackageForSliceReturnsS5PackageWithRegionalStockAndNotes(t *testing.T) {
	pkg, err := PackageForSlice("s5")
	if err != nil {
		t.Fatalf("PackageForSlice(s5) error = %v, want nil", err)
	}

	if pkg.Slice != SliceS5 {
		t.Fatalf("PackageForSlice(s5) slice = %q, want %q", pkg.Slice, SliceS5)
	}
	if pkg.ManualDocPath != "tests/smoke/s5-replenishment-request.md" {
		t.Fatalf("PackageForSlice(s5) manual_doc_path = %q, want %q", pkg.ManualDocPath, "tests/smoke/s5-replenishment-request.md")
	}
	if len(pkg.RegionalStockSeeds) < 2 {
		t.Fatalf("PackageForSlice(s5) regional_stock_seeds = %d, want at least 2", len(pkg.RegionalStockSeeds))
	}
	if len(pkg.Notes) < 3 {
		t.Fatalf("PackageForSlice(s5) notes = %d, want at least 3", len(pkg.Notes))
	}
}

func TestPackageForSliceReturnsS6PackageWithManualDocAndNotes(t *testing.T) {
	pkg, err := PackageForSlice("s6")
	if err != nil {
		t.Fatalf("PackageForSlice(s6) error = %v, want nil", err)
	}

	if pkg.Slice != SliceS6 {
		t.Fatalf("PackageForSlice(s6) slice = %q, want %q", pkg.Slice, SliceS6)
	}
	if pkg.ManualDocPath != "tests/smoke/s6-reference-data-management.md" {
		t.Fatalf("PackageForSlice(s6) manual_doc_path = %q, want %q", pkg.ManualDocPath, "tests/smoke/s6-reference-data-management.md")
	}
	if len(pkg.Categories) != 0 {
		t.Fatalf("PackageForSlice(s6) categories = %d, want 0 because S6 creates them through UI", len(pkg.Categories))
	}
	if len(pkg.Notes) < 3 {
		t.Fatalf("PackageForSlice(s6) notes = %d, want at least 3", len(pkg.Notes))
	}
}

func TestHardResetDSNAllowedAcceptsOnlyLocalDemoHosts(t *testing.T) {
	cases := []struct {
		name string
		dsn  string
		want bool
	}{
		{name: "localhost", dsn: "postgres://user:pass@localhost:5432/aid_accounting?sslmode=disable", want: true},
		{name: "loopback", dsn: "postgres://user:pass@127.0.0.1:5432/aid_accounting?sslmode=disable", want: true},
		{name: "compose db", dsn: "postgres://user:pass@db:5432/aid_accounting?sslmode=disable", want: true},
		{name: "remote host", dsn: "postgres://user:pass@prod-db.example.com:5432/aid_accounting?sslmode=disable", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := HardResetDSNAllowed(tc.dsn)
			if got != tc.want {
				t.Fatalf("HardResetDSNAllowed(%q) = %t, want %t", tc.dsn, got, tc.want)
			}
		})
	}
}

func TestPackageRunbookContainsSummaryAccountsAndManualDoc(t *testing.T) {
	pkg, err := PackageForSlice("s1")
	if err != nil {
		t.Fatalf("PackageForSlice(s1) error = %v, want nil", err)
	}

	runbook := pkg.Runbook()

	assertContains(t, runbook, "S1: central intake")
	assertContains(t, runbook, "Run command: make demo-s1")
	assertContains(t, runbook, "App URL: http://localhost:8080")
	assertContains(t, runbook, "central_admin_demo / central-demo-pass")
	assertContains(t, runbook, "regional_admin_demo / regional-demo-pass")
	assertContains(t, runbook, "tests/smoke/s1-central-intake.md")
}

func TestS2PackageRunbookContainsStockAndManualDoc(t *testing.T) {
	pkg, err := PackageForSlice("s2")
	if err != nil {
		t.Fatalf("PackageForSlice(s2) error = %v, want nil", err)
	}

	runbook := pkg.Runbook()

	assertContains(t, runbook, "S2: создание отправки")
	assertContains(t, runbook, "Run command: make demo-s2")
	assertContains(t, runbook, "tests/smoke/s2-shipment-creation.md")
	assertContains(t, runbook, "Initial central stock:")
	assertContains(t, runbook, "Rice: 40")
}

func TestS3PackageRunbookContainsManualDocAndNotes(t *testing.T) {
	pkg, err := PackageForSlice("s3")
	if err != nil {
		t.Fatalf("PackageForSlice(s3) error = %v, want nil", err)
	}

	runbook := pkg.Runbook()

	assertContains(t, runbook, "S3: приемка входящей поставки")
	assertContains(t, runbook, "Run command: make demo-s3")
	assertContains(t, runbook, "tests/smoke/s3-shipment-reception.md")
	assertContains(t, runbook, "Demo notes:")
	assertContains(t, runbook, "две ожидающие приемки поставки")
	assertContains(t, runbook, "DEMO_VK_PEER_ID")
}

func TestS4PackageRunbookContainsRegionalStockAndManualDoc(t *testing.T) {
	pkg, err := PackageForSlice("s4")
	if err != nil {
		t.Fatalf("PackageForSlice(s4) error = %v, want nil", err)
	}

	runbook := pkg.Runbook()

	assertContains(t, runbook, "S4: остатки регионального штаба")
	assertContains(t, runbook, "Run command: make demo-s4")
	assertContains(t, runbook, "tests/smoke/s4-regional-distribution-and-alerts.md")
	assertContains(t, runbook, "Initial regional stock:")
	assertContains(t, runbook, "Rice: 9")
	assertContains(t, runbook, "DEMO_VK_PEER_ID")
}

func TestS5PackageRunbookContainsManualDocAndTransientNotes(t *testing.T) {
	pkg, err := PackageForSlice("s5")
	if err != nil {
		t.Fatalf("PackageForSlice(s5) error = %v, want nil", err)
	}

	runbook := pkg.Runbook()

	assertContains(t, runbook, "S5: запрос пополнения")
	assertContains(t, runbook, "Run command: make demo-s5")
	assertContains(t, runbook, "tests/smoke/s5-replenishment-request.md")
	assertContains(t, runbook, "Initial regional stock:")
	assertContains(t, runbook, "Rice: 9")
	assertContains(t, runbook, "не появляется сохраненный документ")
}

func TestS6PackageRunbookContainsManualDocAndReferenceDataNotes(t *testing.T) {
	pkg, err := PackageForSlice("s6")
	if err != nil {
		t.Fatalf("PackageForSlice(s6) error = %v, want nil", err)
	}

	runbook := pkg.Runbook()

	assertContains(t, runbook, "S6: управление справочниками")
	assertContains(t, runbook, "Run command: make demo-s6")
	assertContains(t, runbook, "tests/smoke/s6-reference-data-management.md")
	assertContains(t, runbook, "Категории помощи намеренно не предзагружены")
	assertContains(t, runbook, "ручного редактирования базы данных")
}

func TestS7PackageRunbookContainsManualDocAndAccountManagementNotes(t *testing.T) {
	pkg, err := PackageForSlice("s7")
	if err != nil {
		t.Fatalf("PackageForSlice(s7) error = %v, want nil", err)
	}

	runbook := pkg.Runbook()

	assertContains(t, runbook, "S7: управление аккаунтами администраторов")
	assertContains(t, runbook, "Run command: make demo-s7")
	assertContains(t, runbook, "tests/smoke/s7-admin-account-management.md")
	assertContains(t, runbook, "/central/accounts")
	assertContains(t, runbook, "regional_admin")
	assertContains(t, runbook, "vk_peer_id")
}

func TestDemoAccountsUseOptionalPeerIDFromEnvironment(t *testing.T) {
	t.Setenv("AAS_DEMO_CENTRAL_VK_PEER_ID", "481853242")
	t.Setenv("AAS_DEMO_REGIONAL_VK_PEER_ID", "481853243")

	accounts := demoAccounts()

	if len(accounts) != 2 {
		t.Fatalf("demoAccounts() accounts = %d, want 2", len(accounts))
	}
	if accounts[0].VKPeerID == nil || *accounts[0].VKPeerID != 481853242 {
		t.Fatalf("demoAccounts() central VKPeerID = %v, want 481853242", accounts[0].VKPeerID)
	}
	if accounts[1].VKPeerID == nil || *accounts[1].VKPeerID != 481853243 {
		t.Fatalf("demoAccounts() regional VKPeerID = %v, want 481853243", accounts[1].VKPeerID)
	}
}

func TestDemoAccountsIgnoreInvalidPeerIDFromEnvironment(t *testing.T) {
	t.Setenv("AAS_DEMO_CENTRAL_VK_PEER_ID", "not-a-number")
	t.Setenv("AAS_DEMO_REGIONAL_VK_PEER_ID", "still-not-a-number")

	accounts := demoAccounts()

	if accounts[0].VKPeerID != nil {
		t.Fatalf("demoAccounts() central VKPeerID = %v, want nil for invalid env", accounts[0].VKPeerID)
	}
	if accounts[1].VKPeerID != nil {
		t.Fatalf("demoAccounts() regional VKPeerID = %v, want nil for invalid env", accounts[1].VKPeerID)
	}
}

func assertContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Fatalf("expected %q to contain %q", haystack, needle)
	}
}
