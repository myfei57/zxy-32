package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"vesselflow/internal/audit"
	"vesselflow/internal/berth"
	"vesselflow/internal/clock"
	"vesselflow/internal/console"
	"vesselflow/internal/ns"
	"vesselflow/internal/pilot"
	"vesselflow/internal/quota"
	"vesselflow/internal/store"
	"vesselflow/internal/tug"
	"vesselflow/internal/vessel"
	"vesselflow/internal/window"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dataDir := flag.String("data", "data", "data directory")
	seed := flag.Bool("seed", false, "seed demo data when the store is empty")
	flag.Parse()

	root := store.NewRoot(*dataDir)
	clk := clock.SystemClock{}
	quotas := quota.New(root, clk)
	audits := audit.New(root, clk)
	windows, err := window.New(root, clk)
	if err != nil {
		log.Fatalf("window service: %v", err)
	}
	registry := ns.NewRegistry(root)
	vessels, err := vessel.New(root, clk, quotas, audits)
	if err != nil {
		log.Fatalf("vessel service: %v", err)
	}
	berths := berth.New(root, clk, windows)
	pilots := pilot.New(root, clk)
	tugs := tug.New(root, clk)
	server := console.New(root, clk, registry, vessels, berths, pilots, tugs, windows, quotas, audits)

	if *seed {
		empty, err := storeEmpty(root)
		if err != nil {
			log.Fatalf("inspect data dir: %v", err)
		}
		if empty {
			if err := server.SeedDemo(); err != nil {
				log.Fatalf("seed demo data: %v", err)
			}
			log.Printf("seeded demo data into %s", *dataDir)
		}
	}

	handler := server.NewRouter()
	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("vesselflow listening on %s (data=%s)", *addr, *dataDir)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func storeEmpty(root *store.Root) (bool, error) {
	entries, err := os.ReadDir(root.Base())
	if err != nil {
		if os.IsNotExist(err) {
			return true, nil
		}
		return false, err
	}
	return len(entries) == 0, nil
}
