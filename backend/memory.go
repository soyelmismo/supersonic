package backend

import (
	"context"
	"os"
	"runtime/debug"
	"time"
)

const (
	// DefaultGCPercent keeps Go heap growth modestly tighter than the default 100%
	// without causing excessive GC CPU overhead during normal playback and UI updates.
	DefaultGCPercent = 80

	// DefaultGoMemLimitBytes sets a soft Go heap limit with generous headroom above
	// the typical Fyne + Supersonic live heap (~85 MiB) so the runtime avoids GC
	// thrashing while still capping runaway heap growth.
	DefaultGoMemLimitBytes = 160 << 20 // 160 MiB

	// DefaultMemoryReclaimInterval is how often free C heap pages are returned
	// to the OS during long-running sessions. Go's own background scavenger
	// handles idle Go spans without forcing periodic stop-the-world GC cycles.
	DefaultMemoryReclaimInterval = 3 * time.Minute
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
// Intended for explicit low-frequency cleanup points such as clearing caches.
func ReclaimMemory() {
	debug.FreeOSMemory()
	trimPlatformMemory()
}

// StartMemoryReclaimer periodically trims free platform C heap pages (e.g.
// glibc arenas) until ctx is cancelled, without forcing Go GC cycles.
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
				trimPlatformMemory()
			}
		}
	}()
}
