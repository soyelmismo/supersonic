package backend

import (
	"context"
	"runtime/debug"
	"testing"
	"time"
)

func TestInitMemoryTuningDefaultsAndEnvPrecedence(t *testing.T) {
	prevGC := debug.SetGCPercent(100)
	prevLimit := debug.SetMemoryLimit(-1)
	t.Cleanup(func() {
		debug.SetGCPercent(prevGC)
		debug.SetMemoryLimit(prevLimit)
	})

	// When env vars are unset, defaults must be applied.
	t.Setenv("GOGC", "")
	t.Setenv("GOMEMLIMIT", "")
	InitMemoryTuning()

	if got := debug.SetGCPercent(100); got != DefaultGCPercent {
		t.Errorf("GCPercent = %d, want %d", got, DefaultGCPercent)
	}
	if got := debug.SetMemoryLimit(-1); got != DefaultGoMemLimitBytes {
		t.Errorf("MemoryLimit = %d, want %d", got, DefaultGoMemLimitBytes)
	}

	// When env vars are set, InitMemoryTuning must not override caller values.
	debug.SetGCPercent(80)
	debug.SetMemoryLimit(128 << 20)
	t.Setenv("GOGC", "80")
	t.Setenv("GOMEMLIMIT", "128MiB")
	InitMemoryTuning()

	if got := debug.SetGCPercent(100); got != 80 {
		t.Errorf("GCPercent overridden despite GOGC env: got %d, want 80", got)
	}
	if got := debug.SetMemoryLimit(-1); got != 128<<20 {
		t.Errorf("MemoryLimit overridden despite GOMEMLIMIT env: got %d, want %d", got, 128<<20)
	}
}

func TestReclaimMemoryAndReclaimerLifecycle(t *testing.T) {
	ReclaimMemory()

	ctx, cancel := context.WithCancel(context.Background())
	StartMemoryReclaimer(ctx, 10*time.Millisecond)
	time.Sleep(25 * time.Millisecond)
	cancel()
}
