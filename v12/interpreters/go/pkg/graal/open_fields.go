package graal

import (
	"fmt"
	"os"
)

// Access to a field by a name known only at run time ($field, $assignField of
// NominalFields) is for values whose struct the compiler does not know: those
// of runtime-defined code, and struct patterns on open values. The accessors
// convert every field of every struct to and from an open value, which takes a
// large part of the compile time and of the jar. A program without dynamic
// code gets them only when something it compiles names one of the methods
// below, through which every such access goes.
var openFieldEntries = map[string]bool{
	fieldValueClass + ".field":          true,
	fieldValueClass + ".dataField":      true,
	fieldValueClass + ".storedField":    true,
	fieldValueClass + ".memberReceiver": true,
	fieldValueClass + ".assignField":    true,
	nominalFieldsClass + ".$field":      true,
	"able/prog/OpenCalls.calledField":   true,
}

// openFieldUse is what a deadCodePlan knows of these accessors.
type openFieldUse struct {
	entry string // the first entry named; empty without
	left  bool   // a class was written without its accessors
}

// noteMethod records a method a class file names.
func (p *deadCodePlan) noteMethod(pool *constPool, class, name string) {
	if class == programClass {
		p.noteReference(pool, name)
		return
	}
	if p.late != nil || p.open.entry != "" || class != fieldValueClass && class != nominalFieldsClass && class != "able/prog/OpenCalls" {
		return
	}
	if entry := class + "." + name; openFieldEntries[entry] {
		p.open.entry = entry
		if deadCodeDebug() {
			fmt.Fprintf(os.Stderr, "ablegraal: fields by name: %s\n", entry)
		}
	}
}

// leavesOutOpenFields reports that nothing compiled so far reads or assigns
// fields by name.
func leavesOutOpenFields() bool {
	return activeDeadCode != nil && activeDeadCode.late == nil && activeDeadCode.open.entry == ""
}

// missedOpenFields names the entry that was compiled after a class had been
// written without its accessors.
func (p *deadCodePlan) missedOpenFields() []string {
	if p.open.left && p.open.entry != "" {
		return []string{p.open.entry}
	}
	return nil
}

// emitNominalMembers emits the NominalFields methods of a struct class.
func emitNominalMembers(pool *constPool, layout *structLayout) ([]methodInfo, error) {
	if len(layout.fields) == 0 || !leavesOutOpenFields() {
		return emitNominalFields(pool, layout)
	}
	activeDeadCode.open.left = true
	bare := *layout
	bare.fields = nil
	methods, err := emitNominalFields(pool, &bare)
	if err != nil {
		return nil, err
	}
	// Never an answer: an access the analysis did not see must not pass for a
	// struct without the field.
	for i, method := range methods {
		if method.name != "$field" && method.name != "$assignField" {
			continue
		}
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
		args, _ := mustParseDesc(method.desc)
		for slot, arg := range args {
			a.noteLocal(slot+1, arg)
		}
		emitStateThrow(a, "internal compiler error: "+layout.name+" was compiled without access to fields by name")
		if methods[i], err = a.finish(0x0001, method.name, method.desc); err != nil {
			return nil, err
		}
	}
	return methods, nil
}
