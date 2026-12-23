package graal

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
)

// DynReferences binds receivers whose methods the calling code never named.
// Its receiver description must stay the one the compiler writes.
func TestOpenReceiverDescriptionMatchesRuntime(t *testing.T) {
	wire, err := json.Marshal(describeDynamicGlobalType(fieldValueType()))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("dynruntime/DynReferences.java")
	if err != nil {
		t.Fatal(err)
	}
	if want := "OPEN_RECEIVER=" + strconv.Quote(string(wire)) + ";"; !strings.Contains(string(source), want) {
		t.Fatalf("runtime receiver description is stale; want %s", want)
	}
}
