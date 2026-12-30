//go:build !(js && wasm)

package typechecker

import "strings"

// reexportedSymbols are the kernel names stdlib packages publish as their own.
var reexportedSymbols = map[string]string{
	"able.collections.array.Array":        "able.kernel.Array",
	"able.collections.range.Range":        "able.kernel.Range",
	"able.collections.range.RangeFactory": "able.kernel.RangeFactory",
	"able.core.numeric.Ratio":             "able.kernel.Ratio",
	"able.concurrency.Channel":            "able.kernel.Channel",
	"able.concurrency.Mutex":              "able.kernel.Mutex",
	"able.concurrency.Awaitable":          "able.kernel.Awaitable",
	"able.concurrency.AwaitWaker":         "able.kernel.AwaitWaker",
	"able.concurrency.AwaitRegistration":  "able.kernel.AwaitRegistration",
}

func (pc *ProgramChecker) resolveReexportTarget(target string) (Type, bool) {
	if target == "" {
		return nil, false
	}
	parts := strings.Split(target, ".")
	if len(parts) < 2 {
		return nil, false
	}
	pkg := strings.Join(parts[:len(parts)-1], ".")
	sym := parts[len(parts)-1]
	export, ok := pc.exports[pkg]
	if !ok || export == nil || len(export.symbols) == 0 {
		return nil, false
	}
	typ, ok := export.symbols[sym]
	if !ok || typ == nil {
		return nil, false
	}
	return typ, true
}

func (pc *ProgramChecker) resolveReexportedSymbol(pkgName, symbol string) (Type, bool) {
	target, ok := reexportedSymbols[pkgName+"."+symbol]
	if !ok {
		return nil, false
	}
	return pc.resolveReexportTarget(target)
}

func (pc *ProgramChecker) addReexportsToEnv(pkgName string, env *Environment, own map[string]bool) {
	if env == nil || pkgName == "" {
		return
	}
	prefix := pkgName + "."
	for fq, target := range reexportedSymbols {
		if !strings.HasPrefix(fq, prefix) {
			continue
		}
		name := strings.TrimPrefix(fq, prefix)
		if own[name] || env.HasInCurrentScope(name) {
			continue
		}
		if typ, ok := pc.resolveReexportTarget(target); ok {
			env.Define(name, typ)
			if pc.exportTypeNamespace(pkgName, name) {
				env.typeNamespaces[name] = true
			}
		}
	}
}

func (pc *ProgramChecker) addReexportsToSymbols(pkgName string, symbols map[string]Type) {
	if pkgName == "" || symbols == nil {
		return
	}
	prefix := pkgName + "."
	for fq, target := range reexportedSymbols {
		if !strings.HasPrefix(fq, prefix) {
			continue
		}
		name := strings.TrimPrefix(fq, prefix)
		if _, exists := symbols[name]; exists {
			continue
		}
		if typ, ok := pc.resolveReexportTarget(target); ok {
			symbols[name] = typ
		}
	}
}
