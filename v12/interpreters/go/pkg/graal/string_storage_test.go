package graal

import "testing"

// Str.lenBytes counts compact Strings by bytes and others by chars.
func TestStringUTF8LengthAcrossStorage(t *testing.T) {
	source := `extern java fn check()->bool {
 String[] samples={"","a","abcdefgh","abcdefghi","é","aé".repeat(9),"€","😀","x😀y"+"é".repeat(17),"ÿ".repeat(8)};
 for (String sample : samples) {
  if(StringStorage.utf8Length(sample)!=sample.getBytes(java.nio.charset.StandardCharsets.UTF_8).length) throw new AssertionError(sample);
 }
 for (int length=0;length<=40;length++) for (int high=0;high<length;high++) {
  String sample="a".repeat(high)+"é"+"b".repeat(length-high-1);
  if(StringStorage.utf8Length(sample)!=length+1) throw new AssertionError(sample);
 }
 // An unpaired surrogate counts as three bytes, like its replacement scalar.
 return StringStorage.utf8Length("a\ud800b")==5 && StringStorage.utf8Length("\udc00")==3;
}
fn main(){print(check());print("añ😀".len_bytes())}`
	if got := runJar(t, graalJava(t), compileJar(t, "string_utf8_length.able", source)); got != "true\n7\n" {
		t.Fatalf("UTF-8 lengths: %q", got)
	}
}

// StringStorage.split finds one-byte delimiters by words and others by search.
func TestStringSplitAcrossStorage(t *testing.T) {
	source := `extern java fn check()->bool {
 java.util.Random random=new java.util.Random(7);
 for (String delimiter : new String[]{" ","é","€","ab","aa"}) for (int round=0;round<3000;round++) {
  StringBuilder text=new StringBuilder();
  String[] pieces={"a","b"," ","é","\u00a0","!",round%2==0?"€":"c",delimiter};
  for (int left=random.nextInt(40);left>0;left--) text.append(pieces[random.nextInt(pieces.length)]);
  String value=text.toString();
  String[] want=value.split(java.util.regex.Pattern.quote(delimiter),-1);
  if(!java.util.Arrays.equals(StringStorage.split(value,delimiter),want)) throw new AssertionError(value+"|"+delimiter);
 }
 return true;
}
fn main(){print(check())}`
	if got := runJar(t, graalJava(t), compileJar(t, "string_split_storage.able", source)); got != "true\n" {
		t.Fatalf("split: %q", got)
	}
}

// StringStorage.putUtf8 copies ASCII Strings and encodes others whole, or
// writes nothing when the bytes do not fit.
func TestStringPutUTF8(t *testing.T) {
	source := `extern java fn check()->bool {
 String[] samples={"","a","plain ascii text","é","aé€😀","ÿ".repeat(9)};
 for (String sample : samples) {
  byte[] want=sample.getBytes(java.nio.charset.StandardCharsets.UTF_8);
  byte[] room=new byte[want.length+3];
  if(StringStorage.putUtf8(sample,room,2)!=want.length+2) throw new AssertionError(sample);
  if(!java.util.Arrays.equals(java.util.Arrays.copyOfRange(room,2,2+want.length),want)) throw new AssertionError(sample);
  if(want.length>0){
   byte[] tight=new byte[want.length+1];
   if(StringStorage.putUtf8(sample,tight,2)!=-1||tight[0]!=0||tight[want.length]!=0) throw new AssertionError("overflow "+sample);
  }
 }
 return true;
}
fn main(){print(check())}`
	if got := runJar(t, graalJava(t), compileJar(t, "string_put_utf8.able", source)); got != "true\n" {
		t.Fatalf("putUtf8: %q", got)
	}
}
