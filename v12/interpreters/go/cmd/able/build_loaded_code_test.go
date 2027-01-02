package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A built program carries what code loaded at run time can import. It finds
// that where the sources are gone, and beside others of the same name.
func TestBuiltProgramLoadsCodeWithoutSources(t *testing.T) {
	requireJava(t)
	useJVMTestHome(t)
	dir := t.TempDir()
	project := filepath.Join(dir, "project")
	writeFile(t, filepath.Join(project, "package.yml"), "name: game\n")
	writeFile(t, filepath.Join(project, "api", "api.able"), `interface Plugin for T { fn update(self: Self, world: World) -> void }
struct World { gold: i32 }
`)
	// No source of the program imports this package.
	writeFile(t, filepath.Join(project, "tools", "tools.able"), "fn triple(n: i32) -> i32 { n * 3 }\n")
	writeFile(t, filepath.Join(project, "main.able"), `import game.api.{Plugin, World}

fn load(code: String) -> !Plugin {
  space := dyn.def_package("plugins.miner")!
  space.def(code)!
  dyn.as_interface(space.eval("Miner { speed: 5 }")!, Plugin)!!
}

fn main() -> !void {
  world := World { gold: 1 }
  load("import game.api.{Plugin, World}\nimport game.tools.{triple}\nimport able.collections.deque.{Deque}\nstruct Miner { speed: i32 }\nimpl Plugin for Miner {\n  fn update(self: Self, world: World) -> void { q := Deque.new(); q.push_back(triple(self.speed)); world.gold += q.len() as i32 + triple(self.speed) }\n}")!.update(world)
  print(world.gold)
  print(dyn.package("game.tools")!.eval("triple(4)")!)
  dyn.package("extra.more") match { case _: Error => print("no extra"), case p => print(p.eval("extra()")!) }
  dyn.package("game.missing") match { case e: Error => print(e.message()), case _ => print("found") }
  void
}
`)
	writeFile(t, filepath.Join(dir, "extra", "package.yml"), "name: extra\n")
	writeFile(t, filepath.Join(dir, "extra", "more", "more.able"), "fn extra() -> i32 { 9 }\n")
	launcher := filepath.Join(dir, "out", "game")
	runCLIExpectSuccessAllowingStderr(t, "build", "--bin", launcher, filepath.Join(project, "main.able"))

	// The same project with an interface of another shape.
	changed := filepath.Join(dir, "changed")
	writeFile(t, filepath.Join(changed, "package.yml"), "name: game\n")
	writeFile(t, filepath.Join(changed, "api", "api.able"), "interface Plugin for T { fn other(self: Self) -> void }\n")
	writeFile(t, filepath.Join(changed, "missing", "missing.able"), "fn found() {}\n")
	empty := filepath.Join(dir, "empty")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	compiler, err := os.Executable() // this binary compiles, see TestMain
	if err != nil {
		t.Fatal(err)
	}
	run := func(where, extra string, environment ...string) {
		t.Helper()
		command := exec.Command(launcher)
		command.Dir = where
		command.Env = append(append(os.Environ(), "ABLEGRAAL="+compiler, "ABLEGRAAL_MODE=able"), environment...)
		output, err := command.CombinedOutput()
		want := "17\n12\n" + extra + "\ndyn.package: package 'game.missing' not found"
		if err != nil || strings.TrimSpace(string(output)) != want {
			t.Errorf("in %s: %v\n%s", where, err, output)
		}
	}
	run(project, "no extra")
	run(changed, "no extra")
	// The original place now holds other sources, then none.
	if err := os.Rename(project, filepath.Join(dir, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(changed, project); err != nil {
		t.Fatal(err)
	}
	run(project, "no extra")
	run(empty, "no extra")
	// The environment can add packages, not replace the program's.
	run(empty, "9", "ABLE_PATH="+filepath.Join(dir, "extra")+string(os.PathListSeparator)+project)
}
