package graal

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The examples of testdata/replace cover what §17.4 says; they also pass when
// they run at the same time, as each keeps its own replacements.
func TestReplaceInTests(t *testing.T) {
	root, err := filepath.Abs("testdata/replace")
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {"--parallel", "4"}} {
		stdout, stderr, code := executeTestCommand(t, root, args...)
		if passed := strings.Count(stdout, " … ok\n"); code != 0 || passed != 15 || strings.Contains(stdout, "FAIL") {
			t.Fatalf("%v: exit %d, %d examples passed\n%s\n%s", args, code, passed, stdout, stderr)
		}
	}
}

func TestReplaceErrors(t *testing.T) {
	root, err := filepath.Abs("testdata/replace_errors")
	if err != nil {
		t.Fatal(err)
	}
	_, stderr, code := executeTestCommand(t, root)
	found := regexp.MustCompile(`errors\.test\.able:(\d+):\d+ \S+ typechecker: (.*)`).FindAllStringSubmatch(stderr, -1)
	want := map[string]string{
		"7":  "cannot stand at the top level of a file",
		"20": "f is a variable; `replace` takes a declared function",
		"21": "print is provided by the compiler and cannot be replaced",
		"22": "Array.push is provided by the compiler and cannot be replaced",
		"23": "package 'demo.shop' has no symbol 'nothing'",
		"24": "the replacement of shop.price has type",
		"25": "lambda body returns String, expected i64",
		"26": "wrong has type (String) -> i64; the replacement of shop.price needs (i64) -> i64",
		"27": "my_pick has type <T: Clone>(T, T) -> T; the replacement of shop.pick needs <T: Display>(T, T) -> T",
		"28": "shop.pick is generic",
		"29": "shop.add is overloaded; give the lambda's parameters types to choose one",
		"30": "both fits 2 overloads of shop.add",
		"31": "the lambda has the parameters of no overload of shop.add",
		"32": "the lambda has the parameters of no overload of shop.add",
		"33": "no unnamed implementation of Noise for Dog is visible here",
		"34": "ForBox implements Noise for Box i64, not Noise for Cat",
		"35": "Shown implements Display for Cat, not Noise for Cat",
		"36": "is the name of a named implementation",
		"37": "the implementation of Ord for i64 is provided by the language and cannot be replaced",
		"38": "Cat is not an interface",
		"39": "unknown type 'Dogg'",
		"40": "Noise.noise belongs to an interface",
		"41": "shop.price cannot replace itself",
		"42": "undefined identifier 'secret'",
	}
	if code == 0 || len(found) != len(want) {
		t.Fatalf("exit %d, %d diagnostics:\n%s", code, len(found), stderr)
	}
	for _, match := range found {
		if text := want[match[1]]; text == "" || !strings.Contains(match[2], text) {
			t.Errorf("line %s: %s; want %q", match[1], match[2], text)
		}
	}
}

// Code loaded at run time has its own copy of a package's functions.
func TestReplaceWarnsOfLoadedCode(t *testing.T) {
	root, err := filepath.Abs("testdata/replace_loaded")
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := executeTestCommand(t, root)
	want := "warning: `replace shop.send_mail` does not reach code loaded at run time, which calls its own copy (spec 17.4)\n" +
		"warning: `replace impl Display for shop.Cat` does not reach code loaded at run time, which calls its own copy (spec 17.4)\n"
	if code != 0 || stderr != want || !strings.Contains(stdout, "mail a\n") || !strings.Contains(stdout, "cat\n") {
		t.Fatalf("exit %d\n%s\n%s", code, stdout, stderr)
	}
}
