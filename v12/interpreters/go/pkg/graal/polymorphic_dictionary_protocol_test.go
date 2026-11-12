package graal

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestCapturedDictionaryProtocolAdmission(t *testing.T) {
	for _, tc := range []struct {
		name    string
		version int
		proof   bool
		allowed bool
	}{
		{"ordinary", 1, false, true}, {"current", 5, true, true}, {"old-ordinary-proof", 1, true, false},
		{"old-flat", 2, true, false}, {"old-path", 3, true, false}, {"old-graph", 4, true, false},
		{"missing-proof", 5, false, false}, {"future", 6, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			proof := ""
			if tc.proof {
				proof = `,"polymorphic":{}`
			}
			path := filepath.Join(t.TempDir(), "request.json")
			if err := os.WriteFile(path, []byte(fmt.Sprintf(`{"version":%d,"name":"identity","args":[]%s}`, tc.version, proof)), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := readDynamicGenericRequest(path)
			if (err == nil) != tc.allowed {
				t.Fatalf("allowed=%v, error=%v", tc.allowed, err)
			}
		})
	}
}

func TestCapturedDictionaryGraphConsumption(t *testing.T) {
	for _, record := range []*polymorphicSource{
		{Dictionaries: map[string][]string{"capture:99": {"unavailable"}}},
		{Proofs: map[string]polymorphicDictionaryNode{"unused": {}}},
	} {
		if err := validatePolymorphicDictionaries(record); err == nil {
			t.Fatal("unconsumed proof metadata was accepted")
		}
	}
}

func TestCapturedDictionaryDefinitionTargetGuard(t *testing.T) {
	previous := definitionTypes
	defer func() { definitionTypes = previous }()
	definitionTypes = map[string]valType{"test-definition": {kind: kindStruct, dictionaries: []*ifaceLayout{{className: "test-interface", isOpaqueProof: true}}}}
	if recordPolymorphicDictionaries(valType{kind: kindDefinition, class: "test-definition"}, "capture:0", &polymorphicSource{}) {
		t.Fatal("definition target proofs were silently discarded")
	}
}
