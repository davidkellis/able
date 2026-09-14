package semanticruntime

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

type globalLookupKey struct {
	packageName string
	name        string
}

func (executor *Executor) loadGlobal(name, packageName string) (executionValue, error) {
	key := globalLookupKey{packageName: packageName, name: name}
	if index, ok := executor.globalByKey[key]; ok && executor.globalSet[index] {
		return executionCell(executor.globals[index]), nil
	}
	found := semanticabi.NoIndex
	for index, global := range executor.program.Globals {
		if executor.symbol(global.Name) != name || !executor.globalSet[index] {
			continue
		}
		if found != semanticabi.NoIndex {
			return executionValue{}, fmt.Errorf("semanticruntime: global %s is ambiguous", name)
		}
		found = uint32(index)
	}
	if found != semanticabi.NoIndex {
		return executionCell(executor.globals[found]), nil
	}
	// Imported aliases are executable declarations in the current AST
	// pipeline. They receive a semantic TypeRef without consulting a legacy
	// environment; admitted program bodies use resolved IDs for actual calls.
	cell, err := executor.newTypeRef(name)
	return executionCell(cell), err
}

func (executor *Executor) newTypeRef(name string) (semanticabi.Cell, error) {
	fields, err := NewFields(semanticabi.LayoutTypeRef)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetBytes(semanticabi.LayoutTypeRef, fields, "name", []byte(name)); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetScalar(semanticabi.LayoutTypeRef, fields, "type_arguments", 0); err != nil {
		return semanticabi.Cell{}, err
	}
	id, err := executor.allocateLayout(semanticabi.LayoutTypeRef, fields)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return semanticabi.ReferenceCell(semanticabi.TagKindTypeRef, 0, id)
}
