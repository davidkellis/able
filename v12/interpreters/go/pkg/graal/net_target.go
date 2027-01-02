package graal

import (
	"bytes"
	"fmt"
	"strings"
)

// A compilation for .NET (`able build --target clr`) lowers the program as for
// the JVM, with neutral operations in the code (neutral_results.go) and a table
// of types beside it: class files know an i32 only as a long. pkg/clr makes the
// .NET program from both. Nothing in the result is run by a JVM.

// NetTypes is the name of the table in the jar. Its lines are
//
//	array CLASS ELEMENT
//	field CLASS NAME TYPE
//	method NAME DESCRIPTOR RESULT PARAMETER...
//	host CLASS.METHOD PACKAGE FUNCTION
//
// with types as neutralName writes them.
const NetTypes = "META-INF/able-net-types"

var netTypes map[string]bool

func noteNetType(kind string, words ...string) {
	if !netTarget {
		return
	}
	if netTypes == nil {
		netTypes = map[string]bool{}
	}
	netTypes[kind+" "+strings.Join(words, " ")] = true
}

func noteNetFunction(fn *fnSig, name string) {
	if !netTarget {
		return
	}
	words := []string{strings.ReplaceAll(name, " ", "_"), fn.desc, neutralName(fn.ret)}
	for _, param := range fn.params {
		words = append(words, neutralName(param))
	}
	noteNetType("method", words...)
}

func noteNetFields(layout *structLayout) {
	for _, field := range layout.fields {
		noteNetType("field", layout.className, field.name, neutralName(field.typ))
	}
}

func noteNetHost(external *javaExtern) {
	home := ""
	if external.sig.home != nil {
		home = external.sig.home.full
	}
	noteNetType("host", external.owner+".$invoke_"+external.sig.jvm, home, external.sig.name)
}

func netTypeTable() []byte {
	var table bytes.Buffer
	for _, line := range sortedKeys(netTypes) {
		fmt.Fprintln(&table, line)
	}
	return table.Bytes()
}
