package graal

func compileRunCases2() []compileRunCase {
	return []compileRunCase{
		{
			name: "fieldmore",
			src: `
interface Named for Self {
  fn name(self: Self) -> String
}
struct Person { name: String }
struct Town { name: String }
impl Named for Person {
  fn name(self: Self) -> String { self.name }
}
impl Named for Town {
  fn name(self: Self) -> String { self.name }
}
struct Num { value: ?i64 }
struct Tried { value: !i64 }
struct Hold { item: Named }
fn ten() -> i64 { 10 }
fn present() -> ?i64 { ten() }
fn missing() -> ?i64 { nil }
fn ok() -> !i64 { ten() }
fn bad() -> !i64 { IndexError {index:1,length:0} }
fn person() -> Named { Person { name: "ada" } }
fn main() {
  Num { value::n: i64 } := Num { value: present() }
  print(n)
  if Num { value::gone: i64 } := Num { value: missing() } {
    print(gone)
  } else {
    print("none")
  }
  Tried { value::got: i64 } := Tried { value: ok() }
  print(got)
  if Tried { value::miss: i64 } := Tried { value: bad() } {
    print(miss)
  } else {
    print("err")
  }
  Hold { item::who: Person } := Hold { item: person() }
  print(who.name())
  if Hold { item::place: Town } := Hold { item: person() } {
    print(place.name())
  } else {
    print("miss")
  }
}
`,
			want: "10\nnone\n10\nerr\nada\nmiss\n",
		},
		{
			name: "safearraymiss",
			src: `
fn zero() -> i64 { 0 }
fn boom() -> i64 { print("boom"); zero() }
fn none() -> ?(Array i64) { nil }
fn show(value: ?i64) -> i64 {
  value match {
    case n: i64 => n,
    case nil => 0
  }
}
fn main() {
  print(show(none()?.get(boom())))
}
`,
			want: "0\n",
		},
		{
			name: "safecallmiss",
			src: `
struct Person { name: String }
methods Person {
  fn greet(self: Self, title: String) -> String { title + " " + self.name }
}
fn absent() -> ?Person { nil }
fn boom() -> String { print("boom"); "hi" }
fn label(value: ?String) -> String {
  value match {
    case text: String => text,
    case nil => "none"
  }
}
fn main() {
  print(label(absent()?.greet(boom())))
}
`,
			want: "none\n",
		},
		{
			name: "safemissing",
			src: `
struct Person { name: String }
fn absent() -> ?Person { nil }
fn label(value: ?String) -> String {
  value match {
    case text: String => text,
    case nil => "none"
  }
}
fn main() {
  print(label(absent()?.name))
}
`,
			want: "none\n",
		},
		{
			name: "castiface",
			src: `
interface Named for Self {
  fn name(self: Self) -> String
}
struct Person { name: String }
impl Named for Person {
  fn name(self: Self) -> String { self.name }
}
fn main() {
  who := (Person { name: "ada" }) as Named
  print(who.name())
}
`,
			want: "ada\n",
		},
		{
			name: "optionassign",
			src: `
fn ten() -> i64 { 10 }
fn num() -> ?i64 { ten() }
fn blank() -> ?i64 { nil }
fn word() -> ?String { "ada" }
fn main() {
  [n: i64] := [num()]
  print(n)
  [text: String] := [word()]
  print(text)
  if [missing: i64] := [blank()] {
    print(missing)
  } else {
    print("none")
  }
}
`,
			want: "10\nada\nnone\n",
		},
		{
			name: "narrowiface",
			src: `
interface Named for Self {
  fn name(self: Self) -> String
}
struct Person { name: String }
struct Town { name: String }
impl Named for Person {
  fn name(self: Self) -> String { self.name }
}
impl Named for Town {
  fn name(self: Self) -> String { self.name }
}
fn person() -> Named { Person { name: "ada" } }
fn main() {
  [who: Person] := [person()]
  print(who.name())
  if [place: Town] := [person()] {
    print(place.name())
  } else {
    print("miss")
  }
}
`,
			want: "ada\nmiss\n",
		},
		{
			name: "typedassignmiss",
			src: `
fn ten() -> i64 { 10 }
fn main() {
  data := [ten()]
  if [flag: bool] := data {
    print("bad")
  } else {
    print("error")
  }
}
`,
			want: "error\n",
		},
		{
			name: "arrayrefresh",
			src: `
fn ten() -> i64 { 10 }
fn main() {
  values: Array i64 = Array.with_capacity(8)
  values.push(ten())
  values.refresh_metadata()
  print(values.len())
  print(values.capacity())
  fresh: Array i64 = Array.new()
  fresh.refresh_metadata()
  print(fresh.len())
  print(fresh.capacity())
  words: Array String = Array.with_capacity(4)
  words.push("ada")
  words.refresh_metadata()
  print(words.len())
  print(words.capacity())
}
`,
			want: "1\n8\n0\n0\n1\n4\n",
		},
		{
			name: "arrayassignrest",
			src: `
fn main() {
  data := [10, 20, 30]
  [picked, ..._] := data
  print(picked)
  [only, ...] := data
  print(only)
}
`,
			want: "10\n10\n",
		},
		{
			name: "sleep_elapsed",
			src: `
import able.concurrency.{Await}

fn seven() -> i64 { 7 }
fn twenty() -> i64 { 20 }

fn sleep_brief() -> i64 {
  await([Await.sleep_ms(twenty(), fn() -> i64 { seven() })])
}

fn sleep_same() -> i64 {
  await([Await.sleep(twenty(), fn() -> i64 { seven() })])
}

fn main() {
  first := spawn sleep_brief()
  print(first.value())
  second := spawn sleep_same()
  print(second.value())
}
`,
			want: "7\n7\n",
		},
		{
			name: "for_wildcard",
			src: `
fn main() {
  visits := 0
  for _ in [1, 2, 3] {
    visits = visits + 1
  }
  for _ in 1...1 {
    visits = visits + 1
  }
  print(visits)
}
`,
			want: "3\n",
		},
		{
			name: "display_interp",
			src:  displayParitySource,
			want: "hello L:Ada\nitem L:Ada\ncount n=4\nitem n=4\n",
		},
	}
}
