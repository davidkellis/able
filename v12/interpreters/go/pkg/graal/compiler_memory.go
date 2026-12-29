package graal

import (
	"os"
	"runtime/debug"
)

// TradeMemoryForTime makes a process that only compiles one program collect
// garbage less often, up to a heap size at which collection matters again.
// GOGC overrides it.
func TradeMemoryForTime() {
	if os.Getenv("GOGC") != "" {
		return
	}
	debug.SetGCPercent(400)
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(1 << 30)
	}
}
