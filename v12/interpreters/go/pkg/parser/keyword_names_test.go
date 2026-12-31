package parser

import (
	"strings"
	"testing"
)

func TestKeywordAsNameDiagnostics(t *testing.T) {
	for _, test := range []struct{ source, word string }{
		{"struct A { match: i64 }\n", "match"},
		{"struct A {\n  name: String,\n  type: String,\n  size: i64\n}\n", "type"},
		{"struct A { name: String, type: String }\n", "type"},
		{"fn f(end: i64, type: i64) -> i64 { end }\n", "type"},
		{"fn main() {\n  a := A { x: 1, type: 2 }\n}\n", "type"},
		{"fn main() {\n  a := A { x: 1, y: \"type: \" 2 }\n}\n", ""},
		{"fn main() {\n  for := 3\n}\n", "for"},
		{"fn main() {\n  match = 3\n}\n", "match"},
		{"fn main() {\n  x := 1\n  in: i64 := 3\n}\n", "in"},
		{"fn main() {\n  f := { import => import }\n}\n", ""},
		{"fn main() {\n  c := 'ab'\n}\n", ""},
		{"fn main() {\n  x := (1 + type)\n  y: i64 := 2\n}\n", ""},
	} {
		parser, err := NewModuleParser()
		if err != nil {
			t.Fatal(err)
		}
		_, err = parser.ParseModule([]byte(test.source))
		parser.Close()
		want := "`" + test.word + "` is a keyword and cannot be used as a name"
		if err == nil {
			t.Errorf("%q parsed", test.source)
		} else if strings.Contains(err.Error(), "is a keyword") != (test.word != "") || test.word != "" && !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", test.source, err)
		}
	}
}
