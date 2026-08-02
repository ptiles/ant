package utils

import (
	"runtime"
)

func MemStatsMB() int {
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	return int(m.Sys-m.HeapReleased) / 1024 / 1024
}
