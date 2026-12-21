//go:build linux

package main

import (
	"os"
	"syscall"
)

const mallocArenaReexecGuard = "SUPERSONIC_ARENA_REEXEC"

func shouldReexecMallocArena(getenv func(string) string) bool {
	return getenv("MALLOC_ARENA_MAX") == "" && getenv(mallocArenaReexecGuard) == ""
}

// ensureMallocArenaMax re-execs the current binary once in-place with
// MALLOC_ARENA_MAX=2 so glibc reads the tunable before any C/C++ shared library
// constructors (e.g. Mesa/LLVM/libmpv) initialize ptmalloc arenas.
// Any user-supplied MALLOC_ARENA_MAX is preserved, and SUPERSONIC_ARENA_REEXEC
// prevents re-exec loops.
func ensureMallocArenaMax() {
	if !shouldReexecMallocArena(os.Getenv) {
		return
	}
	exe, err := os.Executable()
	if err != nil || exe == "" {
		exe = "/proc/self/exe"
	}
	env := append(os.Environ(), "MALLOC_ARENA_MAX=2", mallocArenaReexecGuard+"=1")
	_ = syscall.Exec(exe, os.Args, env)
}
