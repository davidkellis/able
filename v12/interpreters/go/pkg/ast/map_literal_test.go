package ast

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMapTypeArgumentsWalkAndJSONContract(t *testing.T) {
	lit := MapLit(nil, Ty("String"), Gen(Ty("Array"), Ty("u8")))
	var types []string
	Walk(lit, func(node Node) bool {
		if typ, ok := node.(*SimpleTypeExpression); ok {
			types = append(types, typ.Name.Name)
		}
		return true
	})
	if strings.Join(types, ",") != "String,Array,u8" {
		t.Fatalf("map type argument traversal: %v", types)
	}
	body, err := json.Marshal(lit)
	if err != nil || !strings.Contains(string(body), "\"typeArguments\"") {
		t.Fatalf("typed map JSON: %s, %v", body, err)
	}
	plain, err := json.Marshal(MapLit(nil))
	if err != nil || strings.Contains(string(plain), "typeArguments") {
		t.Fatalf("untyped map JSON compatibility: %s, %v", plain, err)
	}
}
