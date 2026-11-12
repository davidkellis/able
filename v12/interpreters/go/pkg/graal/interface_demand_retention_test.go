package graal

import (
	"fmt"
	"testing"
)

func TestDynamicConsumerRequestsSurviveDifferentUpdaterArtifact(t *testing.T) {
	definition := `import sourced.defs.{Lens,Item};fn make()->Lens {Item {text:"new"}}`
	updater := fmt.Sprintf(`fn update()->i64 {p:=dyn.package("sourced.api")!;p.def(%q)!;0_i64}`, definition)
	consumer := `import sourced.defs.{Lens};dynimport sourced.api.{make};fn read()->String {value:Lens:=make();value.label(1_i64)}`
	// The coordinator and updater have no generic slot requests. The consumer
	// introduces its request before the producer loads; each update must retain it.
	main := fmt.Sprintf(`dynimport sourced.consumer.{read}
dynimport sourced.updater.{update}
fn main(){
 u:=dyn.def_package("sourced.updater")!;u.def(%q)!
 c:=dyn.def_package("sourced.consumer")!;c.def(%q)!
 a:String:=read();print(a);print(update());b:String:=read();print(b)
 print(update());last:String:=read();print(last)
}`, updater, consumer)
	entry := sourcePackageEntry(t, main, map[string]string{
		"defs.able": `package defs
interface Lens {fn render(self:Self)->String;fn label<U>(self:Self,value:U)->String {self.render()}}
struct Item {text:String}`,
		"api.able": `package api
import sourced.defs.{Lens,Item}
private impl Lens for Item {fn render(self:Self)->String {"private:"+self.text}}
original:=Item {text:"old"};fn make()->Lens {original}`,
	})
	runImplementationEntry(t, entry, "private:old\n0\nprivate:new\n0\nprivate:new\n")
}
