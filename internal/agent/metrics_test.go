package agent

import "testing"

func TestParseCPUTimes(t *testing.T) {
	// user nice system idle iowait irq softirq steal
	stat := "cpu  100 0 100 700 100 0 0 0 0 0\ncpu0 1 2 3 4"
	total, idle := parseCPUTimes(stat)
	if total != 1000 {
		t.Fatalf("total = %v, want 1000", total)
	}
	if idle != 800 {
		t.Fatalf("idle = %v, want 800", idle)
	}
	if total, idle := parseCPUTimes("garbage"); total != 0 || idle != 0 {
		t.Fatalf("garbage = %v,%v, want 0,0", total, idle)
	}
}
