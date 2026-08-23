package verifycase

import (
	"os"
	"testing"
	"time"

	"vesselflow/internal/audit"
	"vesselflow/internal/clock"
	"vesselflow/internal/quota"
	"vesselflow/internal/store"
	"vesselflow/internal/vessel"
)

func TestVesselQuotaRejectsBeforeWrite(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	q := quota.New(root, clk)
	a := audit.New(root, clk)
	vs, err := vessel.New(root, clk, q, a)
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Configure("port-a", 0); err != nil {
		t.Fatal(err)
	}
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
		t.Fatal("expected the over-quota application to be rejected")
	}
	entries, err := os.ReadDir(root.Join("applications"))
	if err == nil && len(entries) > 0 {
		t.Fatalf("over-quota application persisted: %d file(s)", len(entries))
	}
}
