package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"vesselflow/internal/audit"
	"vesselflow/internal/berth"
	"vesselflow/internal/clock"
	"vesselflow/internal/quota"
	"vesselflow/internal/store"
	"vesselflow/internal/vessel"
	"vesselflow/internal/window"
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

func TestVesselStateAfterRecordDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	q := quota.New(root, clk)
	a := audit.New(root, clk)
	vs, err := vessel.New(root, clk, q, a)
	if err != nil {
		t.Fatal(err)
	}
	ws, err := window.New(root, clk)
	if err != nil {
		t.Fatal(err)
	}
	bs := berth.New(root, clk, ws)
	v, err := vs.Register("试航轮", "IMO90001", "TEST", "port-a", "B1", 10.0, 12000)
	if err != nil {
		t.Fatal(err)
	}
	if err := vs.SetState(v.ID, vessel.StateInPort, nil); err != nil {
		t.Fatal(err)
	}
	blockDir(t, root.Join("berth", "records"))
	err = vs.SetState(v.ID, vessel.StateDeparted, func() error {
		return bs.AppendRecord(berth.BerthingRecord{
			ID:        "rec-1",
			PlanID:    "plan-1",
			PortID:    v.PortID,
			BerthCode: v.BerthCode,
			VesselID:  v.ID,
			DWT:       v.DWT,
			InAt:      clk.Now(),
			OutAt:     clk.Now(),
			CreatedAt: clk.Now(),
		})
	})
	if err == nil {
		t.Fatal("expected the berthing record write to fail")
	}
	cur, err := vs.Current(v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cur.State == vessel.StateDeparted {
		t.Fatalf("vessel marked departed without a durable record: %s", cur.State)
	}
}
