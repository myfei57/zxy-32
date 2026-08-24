package verifycase

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"vesselflow/internal/berth"
	"vesselflow/internal/clock"
	"vesselflow/internal/store"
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

func TestVesselCursorAfterAckDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	ws, err := window.New(root, clk)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ws.Publish("zone-1", 40, 1000, 20); err != nil {
		t.Fatal(err)
	}
	bs := berth.New(root, clk, ws)
	plan, err := bs.Schedule(berth.ScheduleRequest{
		PortID:    "port-a",
		BerthCode: "B1",
		VesselID:  "v-1",
		ZoneID:    "zone-1",
		Start:     clk.Now(),
		End:       clk.Now().Add(time.Hour),
		DraftM:    10,
		WindSpeed: 5,
		Cargo:     "ore",
	})
	if err != nil {
		t.Fatal(err)
	}
	blockDir(t, root.Join("berth", "acks"))
	if err := bs.ConfirmSegment(plan.ID); err == nil {
		t.Fatal("expected the ack write to fail")
	}
	ackCur, err := bs.AckCursor("port-a")
	if err != nil {
		t.Fatal(err)
	}
	if ackCur != 1 {
		t.Fatalf("ack cursor advanced without a durable ack: %d", ackCur)
	}
}
