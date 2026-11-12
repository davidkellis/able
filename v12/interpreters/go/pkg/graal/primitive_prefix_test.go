package graal

import "testing"

func TestCheckedIntegerInterpolationPrefix(t *testing.T) {
	source := `fn main() {
  max := 9223372036854775807_i64
  min := -9223372036854775808_i64
  one := 1_i64
  two := 2_i64
  print(` + "`values ${max.saturating_add(one)} ${min.saturating_sub(one)} ${max.saturating_mul(two)} | ${max.checked_add(one)} ${min.checked_sub(one)} ${max.checked_mul(two)} | ${one.checked_add(one)} ${two.checked_sub(one)} ${two.checked_mul(two)}`" + `)
}`
	want := "values 9223372036854775807 -9223372036854775808 9223372036854775807 | nil nil nil | 2 1 4\n"
	if got := runJar(t, graalJava(t), compileJar(t, "integer_prefix.able", source)); got != want {
		t.Fatalf("output %q", got)
	}
}

func TestCapturedFutureInitialization(t *testing.T) {
	source := `fn main() {
  worker := spawn { 21 }
  consumer := spawn { worker.value() }
  print(consumer.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "captured_future.able", source)); got != "21\n" {
		t.Fatalf("output %q", got)
	}
}
