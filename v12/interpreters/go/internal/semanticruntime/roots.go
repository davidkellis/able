package semanticruntime

import (
	"fmt"
	"sort"

	"able/interpreter-go/internal/semanticabi"
)

type RootID uint64

type RootSnapshot struct {
	ID       RootID
	Category RootCategory
	Cells    []semanticabi.Cell
}

type rootEntry struct {
	category RootCategory
	cells    []semanticabi.Cell
}

type RootRegistry struct {
	entries map[RootID]rootEntry
	next    RootID
}

func newRootRegistry() RootRegistry {
	return RootRegistry{entries: make(map[RootID]rootEntry)}
}

func (r *RootRegistry) Open(category RootCategory, cells ...semanticabi.Cell) (RootID, error) {
	if err := validateExplicitRootCategory(category); err != nil {
		return 0, err
	}
	if r.entries == nil {
		r.entries = make(map[RootID]rootEntry)
	}
	if r.next == ^RootID(0) {
		return 0, fmt.Errorf("semanticruntime: root id exhausted")
	}
	r.next++
	r.entries[r.next] = rootEntry{
		category: category,
		cells:    append([]semanticabi.Cell(nil), cells...),
	}
	return r.next, nil
}

func (r *RootRegistry) Replace(id RootID, cells ...semanticabi.Cell) error {
	entry, ok := r.entries[id]
	if !ok {
		return fmt.Errorf("semanticruntime: unknown root %d", id)
	}
	entry.cells = append([]semanticabi.Cell(nil), cells...)
	r.entries[id] = entry
	return nil
}

func (r *RootRegistry) Close(id RootID) error {
	if _, ok := r.entries[id]; !ok {
		return fmt.Errorf("semanticruntime: unknown root %d", id)
	}
	delete(r.entries, id)
	return nil
}

func (r *RootRegistry) Snapshot() []RootSnapshot {
	result := make([]RootSnapshot, 0, len(r.entries))
	for id, entry := range r.entries {
		result = append(result, RootSnapshot{
			ID:       id,
			Category: entry.category,
			Cells:    append([]semanticabi.Cell(nil), entry.cells...),
		})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Category != result[j].Category {
			return result[i].Category < result[j].Category
		}
		return result[i].ID < result[j].ID
	})
	return result
}

func (h *Heap) EnumerateRoots() []RootSnapshot {
	result := h.roots.Snapshot()
	result = append(result, h.hosts.rootSnapshots()...)
	sort.Slice(result, func(i, j int) bool {
		if result[i].Category != result[j].Category {
			return result[i].Category < result[j].Category
		}
		return result[i].ID < result[j].ID
	})
	return result
}

func validateExplicitRootCategory(category RootCategory) error {
	switch category {
	case RootGlobals, RootFrames, RootContinuations, RootPinned:
		return nil
	case RootHostRetained:
		return fmt.Errorf("semanticruntime: host-retained roots are owned by the host registry")
	default:
		return fmt.Errorf("semanticruntime: invalid root category %d", category)
	}
}
