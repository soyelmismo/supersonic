package backend

import (
	"context"
	"os"
	"runtime/debug"
	"time"
)

const (
	// DefaultGCPercent keeps Go heap growth tighter than the default 100%
	// for a long-running desktop GUI application.
	DefaultGCPercent = 35

	// DefaultGoMemLimitBytes sets a soft Go heap limit so the runtime
	// proactively runs GC and scavenges spans before RSS balloons.
	DefaultGoMemLimitBytes = 64 << 20 // 64 MiB

	// DefaultMemoryReclaimInterval is how often unused Go and C heap pages
	// are returned to the OS during long-running sessions.
	DefaultMemoryReclaimInterval = 60 * time.Second
)

// InitMemoryTuning configures Go GC/memory limits and platform allocator
// settings (such as glibc arena limits on Linux). Explicit GOGC and
// GOMEMLIMIT environment variables always take precedence.
func InitMemoryTuning() {
	initPlatformMemoryTuning()

	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(DefaultGCPercent)
	}
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(DefaultGoMemLimitBytes)
	}
}

// ReclaimMemory returns unused Go heap spans and free C heap pages to the OS.
func ReclaimMemory() {
	debug.FreeOSMemory()
	trimPlatformMemory()
}

// StartMemoryReclaimer periodically calls ReclaimMemory until ctx is cancelled.
func StartMemoryReclaimer(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = DefaultMemoryReclaimInterval
	}
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				ReclaimMemory()
			}
		}
	}()
}
