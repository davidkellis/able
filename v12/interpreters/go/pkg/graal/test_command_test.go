package graal

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func testCommandWorkspace(t *testing.T, body string) string {
	t.Helper()
	entry := testProfileEntry(t, map[string]string{
		"package.yml":     "name: test_cli_workspace\n",
		"main.able":       `private fn secret()->i64 {7_i64};fn main()->void {print("WRONG_MAIN")}`,
		"suite.spec.able": "import able.spec.*\n" + body,
	})
	return filepath.Dir(entry)
}
func executeTestCommand(t *testing.T, root string, args ...string) (string, string, int) {
	t.Helper()
	command := exec.Command(buildAblegraal(t), append(append([]string{"test"}, args...), root)...)
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	code := 0
	if err != nil {
		if failure, ok := err.(*exec.ExitError); ok {
			code = failure.ExitCode()
		} else {
			t.Fatal(err)
		}
	}
	return stdout.String(), stderr.String(), code
}
func requireTestCommand(t *testing.T, root string, args ...string) string {
	t.Helper()
	stdout, stderr, code := executeTestCommand(t, root, args...)
	if code != 0 {
		t.Fatalf("exit %d: %s\n%s", code, stdout, stderr)
	}
	return stdout
}

const testCommandPassingSuite = `describe("suite",{s=>s.it("passes",{context=>{expect(secret()).to(eq(7_i64))}})})`

func TestGraalTestCommandCanonicalDoc(t *testing.T) {
	root := testCommandWorkspace(t, testCommandPassingSuite)
	out := requireTestCommand(t, root)
	if out != "suite passes … ok\n" {
		t.Fatalf("doc/private scope/main selection: %q", out)
	}
}
func TestGraalTestCommandListAndFilters(t *testing.T) {
	root := testCommandWorkspace(t, `describe("suite",{s=>{s.it_tags("pass",["fast"],{ctx=>{print("RAN")}});s.it_tags("slow",["slow"],{ctx=>void})}})`)
	out := requireTestCommand(t, root, "--list", "--format", "json", "--tag", "fast", "--path", filepath.Join(root, "suite.spec.able"), "--name", "ite pas", "--exclude-path", filepath.Join(root, "main.able"), "--exclude-name", "other", "--exclude-tag", "slow")
	var descriptors []struct {
		Display string   `json:"display_name"`
		Tags    []string `json:"tags"`
	}
	if err := json.Unmarshal([]byte(out), &descriptors); err != nil || len(descriptors) != 1 || descriptors[0].Display != "suite pass" || len(descriptors[0].Tags) != 1 {
		t.Fatalf("discovery: %s %v", out, err)
	}
}
func TestGraalTestCommandOptionsForwarding(t *testing.T) {
	root := testCommandWorkspace(t, testCommandFrameworkHeader+`
impl Framework for ContractFramework {
 fn id(self:Self)->String {"contract"}
 fn discover(self:Self,request:DiscoveryRequest,register:TestDescriptor->void)->?TestFailure {
  print(request.include_paths.get(0));print(request.exclude_paths.get(0));print(request.include_names.get(0));print(request.exclude_names.get(0));print(request.include_tags.get(0));print(request.exclude_tags.get(0));print(request.list_only)
  register(TestDescriptor{framework_id:"contract",module_path:"module",test_id:"id",display_name:"name",location:nil,tags:[],metadata:[]});nil
 }
 fn run(self:Self,plan:TestPlan,options:RunOptions,reporter:Reporter)->?TestFailure {
  print(options.repeat);print(options.parallelism);print(options.shuffle_seed);print(options.fail_fast);nil
 }
}
register_framework(ContractFramework{})
`)
	out := requireTestCommand(t, root, "--format", "json", "--path", root, "--exclude-path", filepath.Join(root, "main.able"), "--name", "n", "--exclude-name", "y", "--tag", "t", "--exclude-tag", "z", "--repeat", "2", "--shuffle", "42", "--parallel", "3", "--fail-fast")
	if out != filepath.ToSlash(root+"\n"+filepath.Join(root, "main.able"))+"\nn\ny\nt\nz\nfalse\n2\n3\n42\ntrue\n" {
		t.Fatalf("framework options: %q", out)
	}
}
func TestGraalTestCommandCanonicalRepeatAndShuffle(t *testing.T) {
	root := testCommandWorkspace(t, `describe("suite",{s=>{s.before_all({ctx=>print("SETUP")});s.it("a",{ctx=>void});s.it("b",{ctx=>void});s.it("c",{ctx=>void})}})`)
	out := requireTestCommand(t, root, "--format", "tap", "--repeat", "2", "--shuffle", "7")
	if strings.Count(out, "SETUP\n") != 2 || strings.Count(out, "\nok ") != 6 || !strings.Contains(out, "1..6") {
		t.Fatalf("repeat passes/before_all per pass: %q", out)
	}
	if !strings.Contains(out, "ok 1 - suite b\nok 2 - suite c\nok 3 - suite a\n") {
		t.Fatalf("seeded shuffle order: %q", out)
	}
	if again := requireTestCommand(t, root, "--format", "tap", "--repeat", "2", "--shuffle", "7"); again != out {
		t.Fatalf("shuffle is not deterministic:\n%s\n%s", out, again)
	}
}
func TestGraalTestCommandCanonicalParallelRunsConcurrently(t *testing.T) {
	// The receiver blocks until the sender runs; this only completes when
	// --parallel executes both examples concurrently.
	root := testCommandWorkspace(t, `import able.kernel.{Channel}
CH: Channel i64 := Channel.new(0)
describe("rendezvous",{s=>{s.it("receiver",{ctx=>{got:=CH.receive();expect(got==7_i64).to(eq(true))}});s.it("sender",{ctx=>CH.send(7_i64)})}})`)
	out := requireTestCommand(t, root, "--format", "tap", "--parallel", "2")
	if out != "TAP version 13\nok 1 - rendezvous receiver\nok 2 - rendezvous sender\n1..2\n" {
		t.Fatalf("parallel events/order: %q", out)
	}
}
func TestGraalTestCommandProgress(t *testing.T) {
	root := testCommandWorkspace(t, testCommandPassingSuite)
	out := requireTestCommand(t, root, "--format", "progress")
	if out != ".\n" {
		t.Fatalf("progress flush: %q", out)
	}
}
func TestGraalTestCommandTAPFailureAndSkip(t *testing.T) {
	root := testCommandWorkspace(t, `describe("suite",{s=>{s.it_skip("skip",{ctx=>void});s.it("bad",{ctx=>expect(1_i64).to(eq(2_i64))})}})`)
	out, err, code := executeTestCommand(t, root, "--format", "tap")
	if code != 1 || !strings.Contains(out, "# SKIP") || !strings.Contains(out, "not ok 2 - suite bad\n  ---\n  message: \"expected values to be equal\"\n  details: \"expected 2, got 1\"\n  ...\n") || !strings.Contains(out, "1..2") {
		t.Fatalf("TAP exit %d: %s %s", code, out, err)
	}
}
func TestGraalTestCommandFailFast(t *testing.T) {
	root := testCommandWorkspace(t, `describe("suite",{s=>{s.it("bad",{ctx=>expect(1_i64).to(eq(2_i64))});s.it("later",{ctx=>print("LATER")})}})`)
	out, err, code := executeTestCommand(t, root, "--fail-fast")
	if code != 1 || strings.Contains(out, "LATER") || !strings.Contains(out, "FAIL") {
		t.Fatalf("fail-fast exit %d: %s %s", code, out, err)
	}
}
func TestGraalTestCommandChecksAllSources(t *testing.T) {
	root := testCommandWorkspace(t, testCommandPassingSuite)
	if err := os.WriteFile(filepath.Join(root, "bad.test.able"), []byte("value:i32:=1_u64"), 0600); err != nil {
		t.Fatal(err)
	}
	out, err, code := executeTestCommand(t, root, "--list")
	if code != 2 || !strings.Contains(err, "bad.test.able:") || out != "" {
		t.Fatalf("checking exit %d: %s %s", code, out, err)
	}
}
func TestGraalTestCommandInitializesSelectedPackagesOnce(t *testing.T) {
	root := testCommandWorkspace(t, "print(\"INIT\");"+testCommandPassingSuite)
	out := requireTestCommand(t, root, "--list", root, filepath.Join(root, "suite.spec.able"))
	if strings.Count(out, "INIT\n") != 1 || strings.Contains(out, "WRONG_MAIN") {
		t.Fatalf("duplicate init/main: %q", out)
	}
}
func TestGraalTestCommandRuntimeAbortIsError(t *testing.T) {
	root := testCommandWorkspace(t, `import able.os;os.exit(1)`)
	_, err, code := executeTestCommand(t, root)
	if code != 2 || !strings.Contains(err, "completion status") {
		t.Fatalf("runtime abort exit %d: %s", code, err)
	}
}
func TestGraalTestCommandRestoresProfile(t *testing.T) {
	root := testCommandWorkspace(t, testCommandPassingSuite)
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	if code := Run([]string{"test", root}); code != 0 {
		t.Fatalf("run exit %d", code)
	}
	if compilerIncludeTests {
		t.Fatal("test profile leaked")
	}
	if err := os.WriteFile(filepath.Join(root, "bad.test.able"), []byte("fn invalid( {"), 0600); err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"test", root}); code != 2 {
		t.Fatalf("parse exit %d", code)
	}
	if compilerIncludeTests {
		t.Fatal("failed test profile leaked")
	}
}
func TestGraalTestCommandEmptyAndInvalidOptions(t *testing.T) {
	root := t.TempDir()
	none := "able test: no test files found; their names end in .test.able or .spec.able"
	for _, args := range [][]string{nil, {"--list"}} {
		if out, stderr, code := executeTestCommand(t, root, args...); code != 3 || out != "" || stderr != none+" (--allow-empty accepts that)\n" {
			t.Fatalf("%v: exit %d, %q, %q", args, code, out, stderr)
		}
		if out, stderr, code := executeTestCommand(t, root, append(args, "--allow-empty")...); code != 0 || out != "" || stderr != none+"\n" {
			t.Fatalf("%v --allow-empty: exit %d, %q, %q", args, code, out, stderr)
		}
	}
	hollow := testSelectionWorkspace(t, map[string]string{"a.test.able": "import able.spec.*\nfn helper() -> i32 { 1 }\n"})
	if out, stderr, code := executeTestCommand(t, hollow); code != 3 || out != "" || stderr != "able test: the test files hold no tests (--allow-empty accepts that)\n" {
		t.Fatalf("files without tests: exit %d, %q, %q", code, out, stderr)
	}
	for _, args := range [][]string{{"--repeat", "0"}, {"--format", "bad"}, {"--unknown"}} {
		_, _, code := executeTestCommand(t, root, args...)
		if code != 2 {
			t.Fatalf("options %v exit %d", args, code)
		}
	}
}

const testCommandFrameworkHeader = `
import able.test.protocol.{Framework,DiscoveryRequest,RunOptions,Reporter,TestPlan,TestDescriptor,MetadataEntry,SourceLocation,TestFailure,case_failed}
import able.test.registry.{register_framework}
struct ContractFramework {}
`

func TestGraalTestCommandFrameworkFailureAndJSONPayload(t *testing.T) {
	root := testCommandWorkspace(t, testCommandFrameworkHeader+`
impl Framework for ContractFramework {
 fn id(self:Self)->String {"contract"}
 fn discover(self:Self,request:DiscoveryRequest,register:TestDescriptor->void)->?TestFailure {
  register(TestDescriptor{framework_id:"contract",module_path:"module",test_id:"id",display_name:"quote\" \n💡",location:SourceLocation{module_path:"file",line:3,column:4},tags:["tag"],metadata:[MetadataEntry{key:"key",value:"value"}]});nil
 }
 fn run(self:Self,plan:TestPlan,options:RunOptions,reporter:Reporter)->?TestFailure {
  for descriptor in plan.descriptors {reporter.emit(case_failed{descriptor,duration_ms:7, failure:TestFailure{message:"bad\tvalue",details:"details",location:nil}})}
  TestFailure{message:"framework problem",details:nil,location:nil}
 }
}
register_framework(ContractFramework{})
`)
	out, err, code := executeTestCommand(t, root, "--format", "json")
	if code != 2 {
		t.Fatalf("framework failure exit %d: %s %s", code, out, err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatal(out)
	}
	var event struct {
		Kind       string `json:"event"`
		Descriptor struct {
			Display  string `json:"display_name"`
			Location struct {
				Line int `json:"line"`
			} `json:"location"`
		} `json:"descriptor"`
		TestFailure struct {
			Message string `json:"message"`
		} `json:"failure"`
	}
	if e := json.Unmarshal([]byte(lines[0]), &event); e != nil || event.Kind != "case_failed" || event.Descriptor.Display != "quote\" \n💡" || event.Descriptor.Location.Line != 3 || event.TestFailure.Message != "bad\tvalue" {
		t.Fatalf("payload %s: %+v %v", out, event, e)
	}
	if !strings.Contains(lines[1], "framework_error") {
		t.Fatal(out)
	}
}
func TestGraalTestCommandDiscoveryFailure(t *testing.T) {
	root := testCommandWorkspace(t, testCommandFrameworkHeader+`
impl Framework for ContractFramework {
 fn id(self:Self)->String {"contract"}
 fn discover(self:Self,request:DiscoveryRequest,register:TestDescriptor->void)->?TestFailure {TestFailure{message:"cannot discover",details:nil,location:nil}}
 fn run(self:Self,plan:TestPlan,options:RunOptions,reporter:Reporter)->?TestFailure {print("WRONG_RUN");nil}
}
register_framework(ContractFramework{})
`)
	out, err, code := executeTestCommand(t, root, "--list", "--format", "json")
	if code != 2 || !strings.Contains(out, "cannot discover") || strings.Contains(out, "WRONG_RUN") {
		t.Fatalf("discovery exit %d: %s %s", code, out, err)
	}
}
func TestGraalTestCommandIndependentRoots(t *testing.T) {
	a := testCommandWorkspace(t, testCommandPassingSuite)
	b := testCommandWorkspace(t, `describe("second",{s=>s.it("test",{ctx=>expect(secret()).to(eq(7_i64))})})`)
	if err := os.WriteFile(filepath.Join(b, "package.yml"), []byte("name: independent\n"), 0600); err != nil {
		t.Fatal(err)
	}
	out := requireTestCommand(t, a, b)
	if strings.Count(out, "… ok") != 2 {
		t.Fatalf("independent roots: %s", out)
	}
}

// A test file that resets the registry while it loads drops the tests of the
// files loaded before it; the run fails as `able test` does.
func TestGraalTestCommandFailsWhenATestFileDropsEarlierTests(t *testing.T) {
	spec := func(name string, reset bool) string {
		source := "import able.spec.*\n"
		if reset {
			source += "import able.test.registry.{clear_registry}\nclear_registry()\n"
		}
		return source + `describe("` + name + `",{s=>s.it("works",{ctx=>void})})`
	}
	for _, reset := range []bool{false, true} {
		root := filepath.Dir(testProfileEntry(t, map[string]string{
			"package.yml":       "name: audit_workspace\n",
			"main.able":         "fn main()->void {}",
			"alpha/a.spec.able": spec("alpha", false),
			"beta/b.spec.able":  spec("beta", reset),
		}))
		for _, args := range [][]string{{"--list"}, nil} {
			out, err, code := executeTestCommand(t, root, args...)
			if !reset {
				if code != 0 || !strings.Contains(out, "alpha") || !strings.Contains(out, "beta") {
					t.Fatalf("%v without reset: exit %d: %s %s", args, code, out, err)
				}
				continue
			}
			if code != 2 || !strings.Contains(err, "loading b.spec.able (package audit_workspace.beta) dropped 1 tests") || !strings.Contains(err, "alpha::works") || strings.Contains(out, "beta") {
				t.Fatalf("%v with reset: exit %d: %s %s", args, code, out, err)
			}
		}
	}
}
