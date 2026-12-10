package graal

import "testing"

// Str.lenBytes counts compact Strings by bytes and others by chars.
func TestStringUTF8LengthAcrossStorage(t *testing.T) {
	source := `extern java fn check()->bool {
 String[] samples={"","a","abcdefgh","abcdefghi","é","aé".repeat(9),"€","😀","x😀y"+"é".repeat(17),"ÿ".repeat(8)};
 for (String sample : samples) {
  if(StringStorage.utf8Length(sample)!=sample.getBytes(java.nio.charset.StandardCharsets.UTF_8).length) throw new AssertionError(sample);
 }
 // An unpaired surrogate counts as three bytes, like its replacement scalar.
 return StringStorage.utf8Length("a\ud800b")==5 && StringStorage.utf8Length("\udc00")==3;
}
fn main(){print(check());print("añ😀".len_bytes())}`
	if got := runJar(t, graalJava(t), compileJar(t, "string_utf8_length.able", source)); got != "true\n7\n" {
		t.Fatalf("UTF-8 lengths: %q", got)
	}
}
