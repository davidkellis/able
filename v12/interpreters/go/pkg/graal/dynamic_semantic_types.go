package graal

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

const dynamicSemanticTypesPath = "META-INF/able-jvm-semantic-types"

type dynamicSemanticType struct {
	Type     dynamicGlobalType               `json:"type"`
	Nominals map[string]dynamicNominalLayout `json:"nominals,omitempty"`
}

type semanticTypeRecord struct {
	body   string
	label  string
	origin string
}

var dynamicSemanticTypes map[string]semanticTypeRecord

// Reification describes the value's actual language type, never FieldValue's
// transport class. The same nominal graph machinery handles every nominal.
func recordDynamicSemanticType(typ valType) {
	if typ.kind == kindFieldValue || typ.kind == kindNever || typ.kind == kindVoid {
		return
	}
	value := describeDynamicGlobalType(typ)
	record := dynamicSemanticType{Type: value,
		Nominals: saveDynamicNominals(map[string]dynamicGlobal{"value": {Type: value}})}
	body, _ := json.Marshal(record)
	if dynamicSemanticTypes == nil {
		dynamicSemanticTypes = map[string]semanticTypeRecord{}
	}
	dynamicSemanticTypes[typeIdentity(typ)] = semanticTypeRecord{body: string(body), label: patternTypeLabel(typ), origin: typeOrigin(typ)}
}

func dynamicSemanticTypeMetadata(images ...map[string][]byte) []byte {
	var keys []string
	for key := range dynamicSemanticTypes {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out strings.Builder
	out.WriteString("ABLE-JVM-SEMANTIC-TYPES-1\n")
	for _, key := range keys {
		record := dynamicSemanticTypes[key]
		body := record.body
		if len(images) != 0 {
			body = dynamicSemanticImages(body, images[0])
		}
		fmt.Fprintf(&out, "%s\t%s\t%s\t%s\n", key, base64.RawStdEncoding.EncodeToString([]byte(body)), record.label, record.origin)
	}
	return []byte(out.String())
}

func applyDynamicGenericArguments(request *dynamicGenericRequest, path string) error {
	if path == "" {
		return nil
	}
	if request == nil {
		return fmt.Errorf("dynamic generic argument types need a request")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(body), "\n")
	if lines[0] != "ABLE-JVM-GENERIC-ARGUMENTS-1" {
		return fmt.Errorf("invalid dynamic generic argument header")
	}
	seen := map[int]bool{}
	for _, line := range lines[1:] {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) != 2 {
			return fmt.Errorf("invalid dynamic generic argument record")
		}
		index, err := strconv.Atoi(parts[0])
		if err != nil || index < 0 || index >= len(request.Args) || seen[index] {
			return fmt.Errorf("invalid dynamic generic argument index")
		}
		seen[index] = true
		decoded, err := base64.RawStdEncoding.DecodeString(parts[1])
		if err != nil {
			return err
		}
		var record dynamicSemanticType
		if err := json.Unmarshal(decoded, &record); err != nil {
			return err
		}
		if record.Type.Kind == kindFieldValue || record.Type.Identity == "" {
			return fmt.Errorf("dynamic generic argument has no reified type")
		}
		request.Args[index] = record.Type
		if request.Nominals == nil {
			request.Nominals = map[string]dynamicNominalLayout{}
		}
		for name, layout := range record.Nominals {
			if previous, found := request.Nominals[name]; found {
				left, _ := json.Marshal(previous)
				right, _ := json.Marshal(layout)
				if string(left) != string(right) {
					return fmt.Errorf("dynamic generic argument nominal generation collides for %s", layout.Name)
				}
			}
			request.Nominals[name] = layout
		}
	}
	return nil
}
