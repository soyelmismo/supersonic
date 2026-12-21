//go:build !linux || !cgo

package backend

func initPlatformMemoryTuning() {}

func trimPlatformMemory() {}
