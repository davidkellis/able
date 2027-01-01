package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// kernelScopeTypeNames are the kernel declarations, beyond the kernel-resident
// interfaces the interface registry already resolves, that are in scope in
// every package without an import (spec 6.12.0): the standard errors the
// language raises and the iteration types. A package's own declaration or
// import of the same name binds in its module environment and so shadows
// these.
var kernelScopeTypeNames = []string{
	"DivisionByZeroError", "OverflowError", "ShiftOutOfRangeError", "RangeError",
	"Span", "ParseError", "UnwrapError", "MatchError", "IndexError",
	"Failure",
	"IteratorEnd", "Indexed", "Pair", "Partition", "MapEntry", "ArrayIterator",
	"I32RangeIterator", "MapAdapter", "FilterAdapter", "FilterMapAdapter",
	"TakeAdapter", "DropAdapter", "TakeWhileAdapter", "DropWhileAdapter",
	"ZipAdapter", "EnumerateAdapter", "ChainAdapter", "StepByAdapter",
	"ScanAdapter", "InspectAdapter",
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

// kernelImplementationTargetShadowed reports a kernel implementation whose
// target is a struct or union that packageName declares itself. Impl entries
// are keyed by type name, but the package's own declaration shadows the
// kernel's type (its `struct IndexError` is not the kernel's), so the kernel
// implementation is for a different type there.
func (i *Interpreter) kernelImplementationTargetShadowed(entry *implEntry, packageName string) bool {
	if entry.definition == nil || packageName == "" {
		return false
	}
	name := implementationTargetBaseName(entry.definition.TargetType)
	if name == "" {
		return false
	}
	own, ok := i.packageRegistry[packageName][name]
	if !ok {
		return false
	}
	kernel := i.packageRegistry[kernelPackageName][name]
	switch value := own.(type) {
	case *runtime.StructDefinitionValue:
		declared, _ := kernel.(*runtime.StructDefinitionValue)
		return declared == nil || declared.Node != value.Node
	case runtime.UnionDefinitionValue:
		declared, _ := kernel.(runtime.UnionDefinitionValue)
		return declared.Node != value.Node
	}
	return false
}

func implementationTargetBaseName(target ast.TypeExpression) string {
	switch t := target.(type) {
	case *ast.SimpleTypeExpression:
		if t.Name != nil {
			return t.Name.Name
		}
	case *ast.GenericTypeExpression:
		return implementationTargetBaseName(t.Base)
	}
	return ""
}
