package verifycase

import (
	"os"
	"path/filepath"
	"testing"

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

func TestBerthWindowAfterSummaryDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	ws, err := window.New(root, clk)
	if err != nil {
		t.Fatal(err)
	}
	bs := berth.New(root, clk, ws)
	win, err := bs.NewStatsWindow("port-a", "2026-W34")
	if err != nil {
		t.Fatal(err)
	}
	blockDir(t, root.Join("berth", "summaries"))
	if _, err := bs.CloseWindow(win.ID); err == nil {
		t.Fatal("expected the summary write to fail")
	}
	w, err := bs.LoadStatsWindow(win.ID)
	if err != nil {
		t.Fatal(err)
	}
	if w.Closed {
		t.Fatalf("statistics window closed without a durable summary")
	}
}
