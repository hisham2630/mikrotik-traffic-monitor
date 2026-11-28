package poller

import "testing"

func TestRAMUsedPercent(t *testing.T) {
	if got := ramUsedPercent(25, 100); got != 75 {
		t.Fatalf("ramUsedPercent(25, 100) = %d, want 75", got)
	}
	if got := ramUsedPercent(0, 0); got != 0 {
		t.Fatalf("ramUsedPercent(0, 0) = %d, want 0", got)
	}
	if got := ramUsedPercent(200, 100); got != 0 {
		t.Fatalf("ramUsedPercent(200, 100) = %d, want 0", got)
	}
}
