package verifycase

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"vesselflow/internal/audit"
	"vesselflow/internal/clock"
	"vesselflow/internal/quota"
	"vesselflow/internal/store"
	"vesselflow/internal/vessel"
)

func blockDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("blocked"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAuditAfterVesselDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	q := quota.New(root, clk)
	a := audit.New(root, clk)
	vs, err := vessel.New(root, clk, q, a)
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Configure("port-a", 10); err != nil {
		t.Fatal(err)
	}
	blockDir(t, root.Join("applications"))
	_, err = vs.Apply(vessel.ApplyRequest{
		VesselID:  "v-1",
		PortID:    "port-a",
		BerthCode: "B1",
		ETA:       clk.Now(),
		ETD:       clk.Now().Add(time.Hour),
		Cargo:     "box",
		DraftM:    10,
	})
	if err == nil {
		t.Fatal("expected the application write to fail")
	}
	events, err := a.List("port-a", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range events {
		if ev.Type == "application_accepted" && ev.Success {
			t.Fatalf("audit recorded success before the application was durable")
		}
	}
}
