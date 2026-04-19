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

func assertContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Fatalf("expected %q to contain %q", haystack, needle)
	}
}
