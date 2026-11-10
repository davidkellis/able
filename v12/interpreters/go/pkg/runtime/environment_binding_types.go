package runtime

import "able/interpreter-go/pkg/ast"

// BindingType follows binding ownership, including an unannotated shadow that
// hides an annotated parent. An annotation belongs to a binding, not its value.
func (e *Environment) BindingType(name string) ast.TypeExpression {
	for scope := e; scope != nil; scope = scope.parent {
		if scope.isSingleThread() {
			if _, found := scope.lookupCurrentValueNoLock(name); found {
				if meta := scope.metaNoLock(); meta != nil {
					return meta.bindingTypes[name]
				}
				return nil
			}
			continue
		}
		mu := scope.mutex()
		mu.RLock()
		_, found := scope.lookupCurrentValueNoLock(name)
		var annotation ast.TypeExpression
		if found {
			if meta := scope.metaNoLock(); meta != nil {
				annotation = meta.bindingTypes[name]
			}
		}
		mu.RUnlock()
		if found {
			return annotation
		}
	}
	return nil
}

// SetBindingType records the resolved declared type on the nearest binding.
// Existing declarations retain their type when a later assignment adds a guard.
func (e *Environment) SetBindingType(name string, annotation ast.TypeExpression) {
	if annotation == nil || name == "" || name == "_" {
		return
	}
	for scope := e; scope != nil; scope = scope.parent {
		if !scope.isSingleThread() {
			mu := scope.mutex()
			mu.Lock()
			_, found := scope.lookupCurrentValueNoLock(name)
			if found {
				scope.setBindingTypeNoLock(name, annotation)
			}
			mu.Unlock()
			if found {
				return
			}
			continue
		}
		if _, found := scope.lookupCurrentValueNoLock(name); found {
			scope.setBindingTypeNoLock(name, annotation)
			return
		}
	}
}

func (e *Environment) setBindingTypeNoLock(name string, annotation ast.TypeExpression) {
	meta := e.ensureMetaNoLock()
	if meta.bindingTypes == nil {
		meta.bindingTypes = make(map[string]ast.TypeExpression)
	}
	if meta.bindingTypes[name] == nil {
		meta.bindingTypes[name] = annotation
	}
}
