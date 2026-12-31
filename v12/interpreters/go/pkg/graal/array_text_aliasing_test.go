package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestArrayFormattingAliasingAndFutureViews(t *testing.T) {
	for _, row := range []struct{ name, source, want string }{
		{"union_future", "union Choice = Array i64 | String\nfn choose(flag:bool)->Choice {if flag {[1_i64,2_i64]}else{\"text\"}}\nfn main()->void {\n print(choose(true));print(choose(false))\n future:Future i64:=spawn {7_i64}\n handles:Array (Future i64):=[future]\n print(handles)\n print(future.value() or {err=>raise err})\n}\n", "[1, 2]\ntext\n[[future]]\n7\n"},
		{"alias_effects", "import able.collections.array.*\nstruct Item {value:i64}\nitems:Array Item:=[]\ngrow:=false\nimpl Display for Item {\n fn to_string(self:Self)->String {\n  if self.value==1_i64 {\n   if grow {index:=0_i64;while index<32_i64 {items.push(Item{value:3_i64});index+=1_i64}}\n   items[1]=Item{value:9_i64}\n  }\n  `${self.value}`\n }\n}\nfn main()->void {\n items=[Item{value:1_i64},Item{value:2_i64}]\n print(items)\n items=[Item{value:1_i64},Item{value:2_i64}];grow=true\n print(items);print(items.len())\n}\n", "[1, 9]\n[1, 2]\n34\n"},
	} {
		t.Run(row.name, func(t *testing.T) {
			entry := filepath.Join(t.TempDir(), "main.able")
			if err := os.WriteFile(entry, []byte(row.source), 0600); err != nil {
				t.Fatal(err)
			}
			jar := filepath.Join(t.TempDir(), "array_views.jar")
			if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
				t.Fatalf("array view checking failed: %d", code)
			}
			runSingleCarrierJar(t, row.name, jar, row.want)
		})
	}
}
