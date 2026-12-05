package runtime

// SetTypeParameterImplementations installs the bindings for a new generic
// call frame. An empty entry masks an outer parameter with the same name.
// The caller owns the map until installation and treats it as immutable after.
func (e *Environment) SetTypeParameterImplementations(bindings map[string][]ImplementationNamespaceValue) {
	if len(bindings) == 0 {
		return
	}
	if !e.isSingleThread() {
		mu := e.mutex()
		mu.Lock()
		defer mu.Unlock()
	}
	e.ensureMetaNoLock().parameterImpls = bindings
}

func (e *Environment) TypeParameterImplementations(name string) []ImplementationNamespaceValue {
	for scope := e; scope != nil; scope = scope.parent {
		// An environment without metadata has no implementation bindings.
		state := scope.state.Load()
		if state == nil {
			continue
		}
		threaded := !scope.isSingleThread()
		if threaded {
			state.mu.RLock()
		}
		bindings, found := state.meta.parameterImpls[name]
		if threaded {
			state.mu.RUnlock()
		}
		if found {
			return bindings
		}
	}
	return nil
}
