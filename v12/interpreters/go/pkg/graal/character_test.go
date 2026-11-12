package graal

import "testing"

func TestCharacterLiteralsAreStatementAndTailValues(t *testing.T) {
	source := `fn value()->char {'😀'}
fn inferred() {'π'}
fn main() {
 'x';print(value());print(inferred());print(do {'𐐀'})
 callback:()->char:=fn()->char {'é'};print(callback())
 task:=spawn {'💡'};print(task.value())
 print(if true {'ß'}else{'x'})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "literal_character_values.able", source)); got != "😀\nπ\n𐐀\né\n💡\nß\n" {
		t.Fatalf("literal character values: %q", got)
	}
}

func TestCharacterIdentityArraysCapturesAndTaskPayload(t *testing.T) {
	source := `interface Scalar for T {fn label(self:Self)->String}
impl Scalar for char {fn label(self:Self)->String {"character"}}
fn tag<T>(value:T)->String {"generic"}
fn show(value:Scalar)->String {value.label()}
fn main() {
  c:char:='💡'
  chars:=['a',c,'\u{1F604}']
  print(chars[1]);print(chars[2]);print(c=='💡');print(c>'π')
  print(c match {case '💡'=>"matched",case _=>"wrong"})
  print(show(c));print(tag(c))
  task:=spawn {c}
  print(task.value())
  c='π'
  reader:()->char:=fn()->char {c}
  print(reader())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "native_character.able", source)); got != "💡\n😄\ntrue\ntrue\nmatched\ncharacter\ngeneric\n💡\nπ\n" {
		t.Fatalf("character values: %q", got)
	}
}

func TestCharacterDoesNotImplicitlyBecomeInteger(t *testing.T) {
	for _, source := range []string{
		`fn take(a:u32) {} fn main() {take('a')}`,
		`fn take(a:char) {} fn main() {take(65)}`,
		`fn main() {print('a'+1)}`,
		`fn main() {print('a'==97)}`,
		`fn main() {print(-'a')}`,
		`fn main() {print('a'.wrapping_add('b'))}`,
		`fn main() {print(97 as char)}`,
		`fn main() {print('a' as u32)}`,
	} {
		if _, err := compileSource("char_integer_boundary.able", []byte(source)); err == nil {
			t.Fatalf("accepted invalid char operation: %s", source)
		}
	}
}
