package graal

import (
	"able/interpreter-go/pkg/driver"
	"strings"
)

// This is an input profile, independent of the lowerer's resettable state.
// CLI invocations restore it even when checking or lowering fails.
var compilerIncludeTests bool

func compilerTestModule(path string) bool {
	return strings.HasSuffix(path, ".test.able") || strings.HasSuffix(path, ".spec.able")
}

func compilerLoadOptions() driver.LoadOptions {
	// The kernel package is always loaded: its interfaces are in scope in
	// every package (spec 6.12.0); its capabilities stay compiler-provided.
	return driver.LoadOptions{IncludeTests: compilerIncludeTests, KernelProvided: true, ResolveDynamicAtUse: true, IncludePackages: []string{"able.kernel"}}
}
