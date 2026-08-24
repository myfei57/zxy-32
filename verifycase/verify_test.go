package verifycase

import (
	"testing"

	"vesselflow/internal/clock"
	"vesselflow/internal/store"
	"vesselflow/internal/tug"
)

func TestTugRetrySkipsConfirmed(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := clock.SystemClock{}
	ts := tug.New(root, clk)
	task, err := ts.CreateTask("v-1", "B1", "assist")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ts.Dispatch(task.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.Confirm(task.ID, "tug company"); err != nil {
		t.Fatal(err)
	}
	_, _ = ts.Retry(task.ID)
	count, err := ts.DispatchCount(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("confirmed task dispatched %d times", count)
	}
}
