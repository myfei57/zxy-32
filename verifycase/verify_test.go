package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"vesselflow/internal/clock"
	"vesselflow/internal/pilot"
	"vesselflow/internal/store"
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

func TestPilotAfterFileDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	ps := pilot.New(root, clk)
	job, err := ps.CreateJob("v-1", "试航轮", "B1")
	if err != nil {
		t.Fatal(err)
	}
	blockDir(t, root.Join("pilot", "files"))
	if _, err := ps.Finalize(job.ID, []byte("report content")); err == nil {
		t.Fatal("expected the report file write to fail")
	}
	rp, err := ps.Report(job.ID)
	if err == nil && rp.Done {
		t.Fatalf("report marked done without a durable file")
	}
}
