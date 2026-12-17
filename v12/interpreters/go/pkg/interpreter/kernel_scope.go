package interpreter

// kernelScopeTypeNames are the kernel declarations, beyond the kernel-resident
// interfaces the interface registry already resolves, that are in scope in
// every package without an import (spec 6.12.0): the standard errors the
// language raises. A package's own declaration or import of the same name
// binds in its module environment and so shadows these.
var kernelScopeTypeNames = []string{
	"DivisionByZeroError", "OverflowError", "ShiftOutOfRangeError", "RangeError",
	"Span", "ParseError", "UnwrapError", "MatchError", "IndexError",
}

// publishKernelScope binds the kernel's scope names in the global environment,
// the parent of every module environment, once the kernel has been evaluated.
func (i *Interpreter) publishKernelScope() {
	if i.currentPackage != kernelPackageName {
		return
	}
	bucket := i.packageRegistry[kernelPackageName]
	if bucket == nil {
		return
	}
	for _, name := range kernelScopeTypeNames {
		if i.global.HasInCurrentScope(name) {
			continue
		}
		if value, ok := bucket[name]; ok && value != nil {
			i.global.Define(name, value)
		}
	}
}
