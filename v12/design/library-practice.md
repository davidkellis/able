# Choices in the library that a reader could doubt

Programs of some size were written with the library to see what is missing. This
note holds the decisions behind what was added, with their reasons. The rules
for the library are in `stdlib-style-guide.md`.

**`Failure { message }`** is in the kernel because only the kernel's names need
no import, and an error with a text is wanted everywhere. It is for programs. A
library defines its own error type, so that callers can tell one from another.

**A process ends with the task that waits for it.** `Command.run` cut short by
`cancel` or a timeout sends SIGTERM to the program and everything it started,
and SIGKILL after two seconds (`with_grace` changes that). The same happens when
the Able program ends. `process.spawn` is the low level: `process.wait` can be
cancelled there without harm to the process, and `process.stop` ends it.
Programs that made themselves daemons are left alone.

**A connection reads like a file.** `read(into, max)` adds to an array of the
caller, as every `Reader` does; `read_chunk(max)` gives a new array. The old
`stream.read(max)` is gone, since two meanings of `read` on one value cannot be
told apart.

**In place and copying.** The verb changes the value, the participle copies:
`reverse`/`reversed`, `shuffle`/`shuffled`, `sort`/`sorted`. Where the language
of the trade has two words, they are kept: `retain`/`filter`, `push_all`/`concat`,
`truncate`/`take`. Edits at one place (`insert`, `remove_at`) have no copying
form. Persistent collections keep the plain verb, as they can only copy.

**`client.put(url, body, content_type)`** is `post` with another
word, so it asks for the type as `post` does. `put_json` takes any value with
`ToJson`. `patch` without JSON is missing on purpose: every patch format has a
content type of its own, which `Request` lets one set.

**`Url.join` takes a `String` or a `Url`** and follows RFC 3986, section 5, in
its strict form. It is tested with the table of section 5.4.

**`Date - Date` is a number of days, not a `Duration`.** A duration has hours,
and a day in a time zone may have 23 or 25. For the same reason `date + 7` takes
a number and not a duration. Ruby and PostgreSQL do the same. `DateTime` keeps
`Duration`.

**`Regex.replace` has one name for both replacements**, a text with `$1` or a
function. Only the text can be wrong (`$9` without such a group), so only that
form returns `!String`. `match[0]` is the whole match, as everywhere;
`match.groups` holds the groups alone.

**`parallel_map` takes every `Iterable` and gives an array.** It reads the
elements to the end before it starts, since the tasks share them out by number.
An endless iterator therefore needs a `take` first.

**`modified` is a `SystemTime`**, no longer milliseconds and nanoseconds side by
side: `SystemTime.now() - info.modified` is an age.

**`io.eprint` and `io.eprintln` return nothing.** Who cannot write to the
standard error has nowhere to report it. `io.puts` and `write_line` still do.

**`pow` is a method of every number** and multiplies exactly. A negative
exponent raises, since most types have no exact answer; `math.pow` is there for
floats.

**`io.with_open(resource) { ... }`** is the general form of `fs.with_file` and
its relatives. `using` would be the name in C#, but in Able it chooses an
implementation. An error of `close` is returned, because the last bytes may be
lost then. After a failure `discard` is called in place of `close`: most types
do the same in both, but half an archive must not pass for a whole one.

## Not built: `map` and `filter` for types of one's own

A type that implements `Iterable` has `fold`, `sum`, `sorted` and the rest, but
not `map`, `filter`, `filter_map` and `flat_map`. These belong to `Enumerable`,
which gives the same kind of collection back (a set from a set) and so can only
be implemented by type constructors that start empty and can grow. A
`Countdown` or a tree is none. Today one writes
`countdown.lazy().map { ... }.to_array()`.

The cleanest way is four default methods in `Iterable` that give an `Array`.
`Iterator` (lazy) and `Enumerable` (same kind) derive from `Iterable` and declare
the four again with another result. That needs a sentence in the specification,
for §10.1.5 or §10.2.2, which says nothing about it today:

> An interface may declare a method of a base interface again, with the same
> parameters and another result type. The new declaration takes its place for
> types that implement the interface and for values of its type.
> `Base.method(value, ...)` still calls that of the base.

The JVM compiler already behaves so. With the four methods added, the whole test
suite of the library passed, sets still gave sets, and iterators stayed lazy.
What changes for users: `map.map { entry => ... }` of a `HashMap` then works and
gives an array; the special methods of ranges (`collections/ranges.able`) become
unnecessary.
