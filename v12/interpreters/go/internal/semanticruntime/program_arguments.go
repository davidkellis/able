package semanticruntime

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

const programArgumentsVersion = 1

// ProgramArguments is an immutable copy of one launch's argument values. It
// belongs to an Instance, not its frozen ProgramImage, because launch values
// do not affect image identity or cacheability.
type ProgramArguments struct {
	version uint8
	values  []string
	digest  [32]byte
}

func NewProgramArguments(values []string) *ProgramArguments {
	copyValues := append([]string(nil), values...)
	return &ProgramArguments{
		version: programArgumentsVersion,
		values:  copyValues,
		digest:  digestProgramArguments(copyValues),
	}
}

func (arguments *ProgramArguments) cloneValidated() (*ProgramArguments, error) {
	if arguments == nil {
		return nil, fmt.Errorf("semanticruntime: program argument snapshot is missing")
	}
	if arguments.version != programArgumentsVersion {
		return nil, fmt.Errorf(
			"semanticruntime: program argument snapshot version %d is invalid",
			arguments.version,
		)
	}
	if digestProgramArguments(arguments.values) != arguments.digest {
		return nil, fmt.Errorf("semanticruntime: program argument snapshot was mutated")
	}
	return NewProgramArguments(arguments.values), nil
}

func digestProgramArguments(values []string) [32]byte {
	hash := sha256.New()
	var length [8]byte
	for _, value := range values {
		binary.LittleEndian.PutUint64(length[:], uint64(len(value)))
		_, _ = hash.Write(length[:])
		_, _ = hash.Write([]byte(value))
	}
	var digest [32]byte
	copy(digest[:], hash.Sum(nil))
	return digest
}

type attachedProgramArguments struct {
	heap    *Heap
	root    RootID
	strings []semanticabi.Cell
	closed  bool
}

func attachProgramArguments(heap *Heap, arguments *ProgramArguments) (*attachedProgramArguments, error) {
	if heap == nil {
		return nil, fmt.Errorf("semanticruntime: program argument heap is missing")
	}
	snapshot, err := arguments.cloneValidated()
	if err != nil {
		return nil, err
	}
	root, err := heap.Roots().Open(RootPinned)
	if err != nil {
		return nil, err
	}
	attached := &attachedProgramArguments{
		heap: heap, root: root,
		strings: make([]semanticabi.Cell, 0, len(snapshot.values)),
	}
	for _, value := range snapshot.values {
		cell, allocateErr := allocateProgramArgumentString(heap, value)
		if allocateErr != nil {
			_ = attached.close()
			return nil, allocateErr
		}
		attached.strings = append(attached.strings, cell)
		if replaceErr := heap.Roots().Replace(root, attached.strings...); replaceErr != nil {
			_ = attached.close()
			return nil, replaceErr
		}
	}
	return attached, nil
}

func allocateProgramArgumentString(heap *Heap, value string) (semanticabi.Cell, error) {
	fields, err := NewFields(semanticabi.LayoutString)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetBytes(semanticabi.LayoutString, fields, "utf8", []byte(value)); err != nil {
		return semanticabi.Cell{}, err
	}
	id, err := heap.AllocateLayout(semanticabi.LayoutString, fields)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return heap.Cell(semanticabi.TagKindString, id)
}

func (arguments *attachedProgramArguments) array(executor *Executor) (executionValue, error) {
	if arguments == nil || executor == nil || arguments.heap == nil || arguments.closed {
		return executionValue{}, fmt.Errorf("semanticruntime: program arguments are not attached")
	}
	entry, ok := arguments.heap.Roots().entries[arguments.root]
	if !ok || entry.category != RootPinned || len(entry.cells) != len(arguments.strings) {
		return executionValue{}, fmt.Errorf("semanticruntime: program argument root is invalid")
	}
	values := make([]executionValue, len(arguments.strings))
	for index, cell := range arguments.strings {
		if entry.cells[index] != cell || cell.Tag != semanticabi.TagKindString {
			return executionValue{}, fmt.Errorf("semanticruntime: program argument %d is not a rooted String", index)
		}
		object, actualLayout, err := arguments.heap.resolveImmutableLayout(
			semanticabi.ObjectID(cell.Payload),
			semanticabi.LayoutString,
		)
		if err != nil {
			return executionValue{}, err
		}
		if object == nil {
			return executionValue{}, fmt.Errorf(
				"semanticruntime: program argument %d has layout %d, want String",
				index, actualLayout,
			)
		}
		values[index] = executionCell(cell)
	}
	return executor.newArrayFrom(values, len(values))
}

func (arguments *attachedProgramArguments) close() error {
	if arguments == nil || arguments.heap == nil || arguments.closed {
		return fmt.Errorf("semanticruntime: program arguments are not attached")
	}
	if err := arguments.heap.Roots().Close(arguments.root); err != nil {
		return err
	}
	arguments.closed = true
	arguments.strings = nil
	return nil
}
