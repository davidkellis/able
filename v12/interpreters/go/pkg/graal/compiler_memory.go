package graal

import (
	"os"
	"runtime"
	"runtime/debug"
)

// TradeMemoryForTime makes a process that only compiles one program collect
// garbage less often, up to a heap size at which collection matters again.
// GOGC overrides it. A compilation is mostly sequential, and the collector
// would mark on every idle core, so it gets a few.
func TradeMemoryForTime() {
	if os.Getenv("GOMAXPROCS") == "" {
		runtime.GOMAXPROCS(min(4, runtime.GOMAXPROCS(0)))
	}
	if os.Getenv("GOGC") != "" {
		return
	}
	debug.SetGCPercent(400)
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(1 << 30)
	}
}
