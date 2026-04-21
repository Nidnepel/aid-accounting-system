package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Nidnepel/aid-accounting-system/internal/demo"
)

func main() {
	var (
		slice   = flag.String("slice", "", "demo slice to prepare: s0, s1, s2, s3, s4, s5 or s6")
		reset   = flag.Bool("reset", false, "drop and recreate the public schema before seeding")
		migrate = flag.Bool("migrate", false, "run goose migrations before seeding")
		info    = flag.Bool("info", false, "print the demo runbook without touching the database")
	)
	flag.Parse()

	if *slice == "" {
		log.Fatal("--slice is required")
	}

	pkg, err := demo.PackageForSlice(*slice)
	if err != nil {
		log.Fatal(err)
	}

	if *info {
		fmt.Println(pkg.Runbook())
		return
	}

	dsn := os.Getenv("AAS_DATABASE_DSN")
	if dsn == "" {
		dsn = demo.DefaultDatabaseDSN()
	}

	if *reset && !demo.HardResetDSNAllowed(dsn) {
		log.Fatalf("refusing destructive demo reset for non-local database dsn %q", dsn)
	}

	ctx, cancel := demo.SeedContext()
	defer cancel()

	db, err := demo.OpenDatabase(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("close demo database: %v", err)
		}
	}()

	if *reset {
		if err := demo.ResetSchema(ctx, db); err != nil {
			log.Fatal(err)
		}
	}

	if *migrate {
		if err := demo.RunMigrations(ctx, db); err != nil {
			log.Fatal(err)
		}
	}

	result, err := demo.SeedPackage(ctx, db, pkg)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result.Package.Runbook())
}
