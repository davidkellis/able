package interpreter

// Implementations follow the package import closure, while an existing
// interface value retains the dictionary captured by its producer.
func (i *Interpreter) recordImplementationImport(from, imported string) {
	i.implementationScopeMu.Lock()
	if i.implementationImports == nil {
		i.implementationImports = make(map[string]map[string]bool)
	}
	imports := i.implementationImports[from]
	if imports == nil {
		imports = make(map[string]bool)
		i.implementationImports[from] = imports
	}
	changed := !imports[imported]
	imports[imported] = true
	i.implementationScopeMu.Unlock()
	if changed {
		i.invalidateMethodCache()
	}
}

func (i *Interpreter) implementationVisibleFrom(entry *implEntry, packageName string) bool {
	// The kernel's implementations are in scope in every package (spec
	// 6.12.0), as the checker's prelude has them.
	if entry.isBuiltin || entry.packageName == "" || entry.packageName == packageName {
		return true
	}
	if entry.packageName == kernelPackageName {
		return !i.kernelImplementationTargetShadowed(entry, packageName)
	}
	if entry.definition != nil && entry.definition.IsPrivate {
		return false
	}
	// Host-created VMs have no Able package/import site. Their explicitly
	// loaded public implementations form the host's global environment.
	if packageName == "" {
		return true
	}
	i.implementationScopeMu.RLock()
	defer i.implementationScopeMu.RUnlock()
	seen := make(map[string]bool)
	var imported func(string) bool
	imported = func(from string) bool {
		if from == entry.packageName {
			return true
		}
		if seen[from] {
			return false
		}
		seen[from] = true
		for dependency := range i.implementationImports[from] {
			if imported(dependency) {
				return true
			}
		}
		return false
	}
	return imported(packageName)
}
