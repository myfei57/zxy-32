package verifycase

import (
	"testing"
	"time"

	"vesselflow/internal/berth"
	"vesselflow/internal/clock"
	"vesselflow/internal/store"
	"vesselflow/internal/window"
)

func TestWeatherWindowCurrentVersion(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	ws, err := window.New(root, clk)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ws.Publish("zone-1", 30, 800, 13.5); err != nil {
		t.Fatal(err)
	}
	if err := ws.Refresh(); err != nil {
		t.Fatal(err)
	}
	bs := berth.New(root, clk, ws)
	if _, err := ws.Publish("zone-1", 20, 500, 13.0); err != nil {
		t.Fatal(err)
	}
	_, err = bs.Schedule(berth.ScheduleRequest{
		PortID:    "port-a",
		BerthCode: "B1",
		VesselID:  "v-1",
		ZoneID:    "zone-1",
		Start:     clk.Now(),
		End:       clk.Now().Add(time.Hour),
		DraftM:    11,
		WindSpeed: 25,
		Cargo:     "box",
	})
	if err == nil {
		t.Fatalf("berthing allowed under the stale weather window")
	}
}
