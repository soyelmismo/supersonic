//go:build linux && cgo

package backend

/*
#ifdef __GLIBC__
#include <malloc.h>
static void init_glibc_tuning(void) {
    // Limit per-thread malloc arenas to prevent multi-hundred-MiB C heap
    // fragmentation across Go/CGo/libmpv/OpenGL threads.
    mallopt(M_ARENA_MAX, 2);
    // Use mmap for allocations >= 128 KiB so large audio/image/GL staging
    // buffers are unmapped back to the OS immediately on free().
    mallopt(M_MMAP_THRESHOLD, 128 * 1024);
}
static void trim_glibc_heap(void) {
    malloc_trim(0);
}
#else
static void init_glibc_tuning(void) {}
static void trim_glibc_heap(void) {}
#endif
*/
import "C"

func initPlatformMemoryTuning() {
	C.init_glibc_tuning()
}

func trimPlatformMemory() {
	C.trim_glibc_heap()
}
