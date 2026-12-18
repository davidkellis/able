package graal

func compileRunCases1() []compileRunCase {
	return []compileRunCase{
		{
			name: "fib",
			src: `
fn fib(n: i64) -> i64 {
  if n <= 2 {
    1
  } else {
    fib(n - 1) + fib(n - 2)
  }
}

fn main() {
  print(fib(10))
}
`,
			want: "55\n",
		},
		{
			name: "shorthandassign",
			src:  shorthandAssignParitySource,
			want: "2\n2\n",
		},
		{
			name: "shorthandcompound",
			src:  shorthandCompoundParitySource,
			want: "2\n2\n",
		},
		{
			name: "shorthandcall",
			src:  shorthandCallParitySource,
			want: "2\n1\n",
		},
		{
			name: "blanketgenericifaceoverride",
			src:  blanketGenericIfaceOverrideSource,
			want: "override\n",
		},
		{
			name: "uniongenericstatic",
			src:  unionGenericStaticSource,
			want: "Ada\nBea\nnone\n",
		},
		{
			name: "nestedplaceholder",
			src:  nestedPlaceholderParitySource,
			want: "16\n16\n16\n",
		},
		{
			name: "strfor",
			src: `
fn zero() -> i64 { 0 }
fn neg() -> i64 { 0 - 1 }
fn main() {
  chars := "adé".chars()
  n := zero()
  for ch in chars {
    n = n + 1
    print(ch)
  }
  print(n)
  print(chars.size())
  bytes := "adé".bytes()
  m := zero()
  for b in bytes {
    m = m + 1
    print(b)
  }
  print(m)
  gs := "adé".graphemes()
  for g in gs {
    print(g.as_string())
  }
  rest := "abcd".chars()
  k := zero()
  for ch in rest {
    if ch == 98 { continue }
    if ch == 100 { break }
    k = k + 1
  }
  print(k)
  left := rest.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  print(left)
  empty := "".chars()
  for _ in empty {
    print(1)
  }
  print(empty.size())
}
`,
			want: "97\n100\n233\n3\n0\n97\n100\n195\n169\n4\na\nd\né\n2\n-1\n0\n",
		},
		{
			name: "sum",
			src: `
fn sum(n: i64) -> i64 {
  total: i64 := 0
  i := 1
  while i <= n {
    total = total + i
    i = i + 1
  }
  total
}

fn main() {
  print(sum(10))
}
`,
			want: "55\n",
		},
		{
			name: "bool",
			src: `
fn main() {
  flag := true
  if flag && false {
    print(0)
  } else {
    print(1)
  }
}
`,
			want: "1\n",
		},
		{
			name: "text",
			src: `
fn main() {
  print("hello " + "graal")
}
`,
			want: "hello graal\n",
		},
		{
			name: "struct",
			src: `
struct Point {
  x: i64,
  y: i64,
}

fn main() {
  p := Point { x: 3, y: 4 }
  print(p.x + p.y)
}
`,
			want: "7\n",
		},
		{
			name: "sign",
			src: `
fn sign(n: i64) -> i64 {
  if n < 0 {
    0 - 1
  } elsif n == 0 {
    0
  } else {
    1
  }
}

fn main() {
  print(sign(0 - 3))
}
`,
			want: "-1\n",
		},
		{
			name: "result",
			src: `
struct Boom {
  message: String,
}

impl Error for Boom {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}

fn parse(n: i64) -> !i64 {
  if n < 0 {
    return Boom { message: "neg" }
  }
  n
}

fn double(n: i64) -> !i64 {
  v := parse(n)!
  v * 2
}

fn maybe(n: i64) -> ?i64 {
  if n == 0 {
    return nil
  }
  n
}

fn nested(n: i64) -> ?i64 {
  maybe(n)!
}

fn main() {
  print(parse(3) or { 0 })
  print(parse(0 - 1) or { 0 })
  print(double(4) or { 0 })
  print(double(0 - 3) or { err => 9 })
  e := Boom { message: "neg" }
  print(e.message())
  print(maybe(2) or { 7 })
  print(maybe(0) or { 7 })
  print(nested(0) or { 4 })
}
`,
			want: "3\n0\n8\n9\nneg\n2\n7\n4\n",
		},
		{
			name: "errors",
			src: `
struct Boom {
  message: String,
}

impl Error for Boom {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}

fn risky(n: i64) -> f64 {
  if n == 0 {
    raise Boom { message: "zero" }
  }
  100 / n
}

fn main() {
  print(risky(0) rescue {
    case Boom { message::m } => 7.0,
    case _ => 0.0
  })
  print(risky(4) rescue {
    case _ => 0.0
  })
  caught := (100 // 0 rescue {
    case DivisionByZeroError {} => 5,
    case _ => 0
  }) ensure {
    print(1)
  }
  print(caught)
}
`,
			want: "7.0\n25.0\n1\n5\n",
		},
		{
			name: "sync",
			src:  syncParitySource,
			want: "full\na\nb\nclosed\ndrained\nempty\nunlocked\n",
		},
		{
			name: "iface",
			src:  ifaceParitySource,
			want: "hi Ada / hi Ada\nHEY ABLE / HEY ABLE\n2\n1\nplain\nhi Ada\nhi Ada\nHEY ABLE\nHEY ABLE\nHEY ABLE\nAda\n",
		},
		{
			name: "error",
			src:  errorParitySource,
			want: "outer\nroot\nnone\ndivision by zero\n",
		},
		{
			name: "raised",
			src: `
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn two() -> i64 { 2 }
fn sample() -> Array i64 { [one()] }
fn main() {
  idxText := ""
  ;(sample()[two()] or {err=>raise err}) rescue {
    case e: IndexError => { idxText = e.message(); zero() },
    case _ => zero()
  }
  print(idxText)
  matchText := ""
  ;("no" match {
    case "go" => one()
  }) rescue {
    case e: MatchError => { matchText = e.message(); zero() },
    case _ => zero()
  }
  print(matchText)
}
`,
			want: "index 2 out of bounds for length 1\nNon-exhaustive match\n",
		},
		{
			name: "match",
			src: `
fn classify(n: i64) -> i64 {
  n match {
    case 0 => 10,
    case 1 => 20,
    case x if x < 0 => 0 - x,
    case x => x
  }
}

struct Point {
  x: i64,
  y: i64,
}

fn quadrant(p: Point) -> i64 {
  p match {
    case Point { x, y } if x == 0 && y == 0 => 0,
    case Point { x::a, y::b } if a > 0 => a + b,
    case _ => 0 - 1
  }
}

fn pair(xs: Array i64) -> i64 {
  xs match {
    case [a, b] => a + b,
    case _ => 0
  }
}

fn main() {
  word := "go"
  print(classify(0 - 4))
  print(quadrant(Point { x: 3, y: 4 }))
  print(word match {
    case "go" => "yes",
    case _ => "no"
  })
  print(pair([8, 9]))
}
`,
			want: "4\n7\nyes\n17\n",
		},
		{
			name: "array",
			src: `
fn sum(xs: Array i64) -> i64 {
  total: i64 := 0
  i := 0
  while i < xs.size() {
    total = total + (xs[i] or {err=>raise err})
    i = i + 1
  }
  total
}

fn main() {
  xs: Array i64 := [1, 2, 3, 4]
  xs[0] = 10
  xs.push(5)
  print(sum(xs))
}
`,
			want: "24\n",
		},
		{
			name: "spawn",
			src: `
fn double(n: i64) -> i64 {
  n + n
}

fn main() {
  value := spawn double(21)
  print(value.value())
}
`,
			want: "42\n",
		},
		{
			name: "arrayslice",
			src: `
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn two() -> i64 { 2 }
fn four() -> i64 { 4 }
fn ten() -> i64 { 10 }
fn twenty() -> i64 { 20 }
fn thirty() -> i64 { 30 }
fn forty() -> i64 { 40 }
fn main() {
  data := [ten(), twenty(), thirty(), forty()]
  mid := data.slice(one(), two() + one())
  print((mid[zero()] or {err=>raise err}))
  print((mid[one()] or {err=>raise err}))
  mid.set(zero(), ten())
  print((mid[zero()] or {err=>raise err}))
  print((data[one()] or {err=>raise err}))
  empty := data.slice(two(), two())
  print(empty.is_empty())
  text := ""
  data.slice(four(), four() + one()) rescue {
    case e: IndexError => { text = e.message(); data },
    case _ => data
  }
  print(text)
  words := ["ada", "grace", "lin"]
  tail := words.slice(one(), two() + one())
  print((tail[zero()] or {err=>raise err}))
  print((tail[one()] or {err=>raise err}))
}
`,
			want: "20\n30\n10\n20\ntrue\nindex 5 out of bounds for length 4\ngrace\nlin\n",
		},
		{
			name: "safearray",
			src: `
fn zero() -> i64 { 0 }
fn ten() -> i64 { 10 }
fn data() -> ?(Array i64) { [ten()] }
fn show_len(value: ?i32) -> i64 {
  value match { case n: i32 => n as i64, case nil => 0 }
}
fn show(value: ?i64) -> i64 {
  value match {
    case n: i64 => n,
    case nil => 0
  }
}
fn main() {
  print(show_len(data()?.len()))
  print(show(data()?.get(zero())))
}
`,
			want: "1\n10\n",
		},
		{
			name: "strlenops",
			src: `
fn main() {
  print("ada".len_bytes())
  print("ada".len_chars())
  print("ada".starts_with("ad"))
  print("ada".starts_with("gr"))
  print("ada".ends_with("da"))
  print("ada".ends_with("ad"))
  print("ada".contains("d"))
  print("ada".contains("x"))
  print("".is_empty())
  print("ada".is_empty())
  print("é".len_bytes())
  print("é".len_chars())
  print("😀".len_bytes())
  print("😀".len_chars())
}
`,
			want: "3\n3\ntrue\nfalse\ntrue\nfalse\ntrue\nfalse\ntrue\nfalse\n2\n1\n4\n1\n",
		},
		{
			name: "strsplit",
			src: `
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn two() -> i64 { 2 }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn main() {
  ascii := "|a||b|".split("|")
  print(ascii.size())
  print((ascii[zero()] or {err=>raise err}) + ":" + (ascii[one()] or {err=>raise err}) + ":" + (ascii[two()] or {err=>raise err}) + ":" + (ascii[three()] or {err=>raise err}) + ":" + (ascii[four()] or {err=>raise err}))
  unicode := "é🙂".split("")
  print(unicode.size())
  print((unicode[zero()] or {err=>raise err}) + "|" + (unicode[one()] or {err=>raise err}))
  multibyte := "βéββé".split("β")
  print(multibyte.size())
  print((multibyte[zero()] or {err=>raise err}) + ":" + (multibyte[one()] or {err=>raise err}) + ":" + (multibyte[two()] or {err=>raise err}) + ":" + (multibyte[three()] or {err=>raise err}))
  first := "a|b".split("|")
  second := "a|b".split("|")
  first[zero()] = "changed"
  print((first[zero()] or {err=>raise err}) + ":" + (second[zero()] or {err=>raise err}))
  print("".split("").size())
  print("a|b".replace("|", ":"))
  print("aaa".replace("aa", "x"))
  print("abc".replace("", "-"))
  print("βéβ".replace("β", "x"))
  print("aaa".replace("a", ""))
  print("😀".replace("", "|"))
}
`,
			want: "5\n:a::b:\n2\né|🙂\n4\n:é::é\nchanged:a\n0\na:b\nxa\n-a-b-c-\nxéx\n\n|😀|\n",
		},
		{
			name: "substr",
			src: `
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn two() -> i64 { 2 }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn neg() -> i64 { 0 - 1 }
fn maybe(n: i64) -> ?i64 {
  if n < 0 { return nil }
  n
}
fn show(value: !String) -> String {
  value match {
    case s: String => s,
    case e: Error => e.message()
  }
}
fn main() {
  print(show("adé".substring_chars(one())))
  print(show("adé".substring_chars(one(), one())))
  print(show("adé".substring_chars(zero(), three())))
  print(show("adé".substring_chars(three())))
  print(show("😀a".substring_chars(zero(), one())))
  print(show("ada".substring_chars(neg())))
  print(show("ada".substring_chars(four())))
  print(show("ada".substring_chars(one(), neg())))
  print(show("ada".substring_chars(two(), three())))
  print(show("ada".substring_chars(one(), nil)))
  print(show("ada".substring_chars(one(), maybe(one()))))
  print(show("ada".substring_chars(one(), maybe(neg()))))
}
`,
			want: "dé\nd\nadé\n\n😀\nsubstring_chars start must be non-negative\nsubstring_chars start out of range\nsubstring_chars length must be non-negative\nsubstring_chars range out of bounds\nda\nd\nda\n",
		},
		{
			name: "safeprim",
			src: `
fn two() -> i64 { 2 }
fn three() -> i64 { 3 }
fn one() -> i64 { 1 }
fn neg() -> i64 { 0 - 1 }
fn present() -> ?i64 { two() }
fn absent() -> ?i64 { nil }
fn word() -> ?String { "ada" }
fn missing() -> ?String { nil }
fn plain() -> String { "ada" }
fn boom() -> i64 { print("boom"); three() }
fn needle() -> String { print("boom"); "a" }
fn show(value: ?i64) -> i64 {
  value match {
    case n: i64 => n,
    case nil => 0
  }
}
fn flag(value: ?bool) -> i64 {
  value match {
    case b: bool => if b { 1 } else { 0 },
    case nil => 0
  }
}
fn text(value: !String) -> String {
  value match {
    case s: String => s,
    case e: Error => e.message()
  }
}
fn main() {
  print(show(word()?.len_bytes))
  print(plain()?.len_bytes)
  print(show(absent()?.wrapping_add(boom())))
  print(show(present()?.checked_add(three())))
  print(flag(missing()?.starts_with(needle())))
  print(text(word()?.substring_chars(one(), one()) match {case nil => "missing", case value: String => value, case err: Error => err}))
  print(show(absent()?.checked_add(boom())))
}
`,
			want: "3\n3\n0\n5\n0\nd\n0\n",
		},
		{
			name: "striter",
			src: `
fn zero() -> i64 { 0 }
fn main() {
  n := zero()
  for ch in "adé".chars() {
    n = n + 1
    print(ch)
  }
  print(n)
  m := zero()
  for b in "adé".bytes() {
    m = m + 1
    print(b)
  }
  print(m)
  for ch in "😀".chars() {
    print(ch)
  }
  for b in "😀".bytes() {
    print(b)
  }
  k := zero()
  for ch in "abcd".chars() {
    if ch == 98 { continue }
    if ch == 100 { break }
    k = k + 1
  }
  print(k)
  for _ in "".chars() {
    print(1)
  }
  for _ in "".bytes() {
    print(1)
  }
}
`,
			want: "97\n100\n233\n3\n97\n100\n195\n169\n4\n128512\n240\n159\n152\n128\n2\n",
		},
		{
			name: "strnext",
			src: `
fn neg() -> i64 { 0 - 1 }
fn main() {
  chars := "adé".chars()
  print(chars.size())
  first := chars.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  print(first)
  print(chars.size())
  second := chars.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  print(second)
  third := chars.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  print(third)
  done := chars.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  print(done)
  print(chars.size())
  bytes := "😀".bytes()
  print(bytes.size())
  b0 := bytes.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  b1 := bytes.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  b2 := bytes.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  b3 := bytes.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  b4 := bytes.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  print(b0)
  print(b1)
  print(b2)
  print(b3)
  print(b4)
  print(bytes.size())
  empty := "".chars()
  print(empty.size())
  emptyEnd := empty.next() match {
    case n: i64 => n,
    case IteratorEnd => neg()
  }
  print(emptyEnd)
}
`,
			want: "3\n97\n2\n100\n233\n-1\n0\n4\n240\n159\n152\n128\n-1\n0\n0\n-1\n",
		},
		{
			name: "grapheme",
			src: `
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn main() {
  print("adé".len_graphemes())
  print("😀".len_graphemes())
  print("e\u0301".len_graphemes())
  print("e\u0301".len_chars())
  n := zero()
  for g in "adé".graphemes() {
    print(g.as_string())
    print(g.len_bytes())
    n = n + one()
  }
  print(n)
  it := "é".graphemes()
  print(it.size())
  text := it.next() match {
    case g: Grapheme => g.as_string(),
    case IteratorEnd => ""
  }
  print(text)
  print(it.size())
  done := it.next() match {
    case g: Grapheme => g.as_string(),
    case IteratorEnd => "end"
  }
  print(done)
}
`,
			want: "3\n1\n1\n2\na\n1\nd\n1\né\n2\n3\n1\né\n0\nend\n",
		},
		{
			name: "fieldnarrowmiss",
			src: `
struct Red {}
struct Green {}
struct Wrap { color: Red | Green }
fn green() -> Red | Green { Green }
fn main() {
  item := Wrap { color: green() }
  if Wrap { color::bad: Red } := item {
    print("bad")
  } else {
    print("error")
  }
}
`,
			want: "error\n",
		},
	}
}
