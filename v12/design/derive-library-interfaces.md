# Proposal: `derive` for library interfaces

Status: approved 2026-12-30, being implemented (branch lang-l9). Spec 10.2.6
allows `derive` for seven kernel interfaces only.

## Why

Every struct that is read from or written to JSON or TOML needs this today:

```able
struct User { id: i64, name: String, email: ?String, tags: Array String }

impl ToJson for User {
  fn to_json(self: Self) -> JsonValue {
    JsonObject.new().with("id", #id).with("name", #name).with("email", #email).with("tags", #tags)
  }
}
impl FromJson for User {
  fn from_json(json: JsonValue) -> !User {
    User {
      id: json.integer("id")!,
      name: json.string("name")!,
      email: json.optional<String>("email")!.value,
      tags: json.read<Array String>("tags")!
    }
  }
}
```

Each field is named three times, and forgetting one in `to_json` is no error.
Wanted: `derive ToJson, FromJson for User`. The same holds for TOML, database
rows, command-line options and form data, so the interfaces cannot all be in
the compiler: the library that owns an interface must say how it is derived.

## Proposal

The package that declares an interface may declare one *rule* for structs. A
rule is an implementation in which `each field` stands for the fields:

```able
derive rule ToJson for struct T {
  fn to_json(self: Self) -> JsonValue {
    object := JsonObject.new()
    each field in T { object.set(field.name, field.value) }
    object
  }
}

derive rule FromJson for struct T {
  fn from_json(json: JsonValue) -> !T {
    T { each field => json.read<field.Type>(field.name)! }
  }
}
```

- `derive ToJson for User` writes the implementation that the rule gives when
  `each` is repeated for every field in order. The result is ordinary code: it
  is type-checked where the `derive` stands, costs nothing at run time, and is
  subject to every rule of 10.2.6 (naming, `private`, inferred constraints).
- `field.name` is a String literal, `field.value` is `self.<field>`,
  `field.Type` is the declared type. Nothing else is offered: no reflection, no
  code that runs in the compiler.
- An error names the field, as today: `cannot derive ToJson for User: field
  'socket' of type Socket does not implement ToJson`.
- (Since 2027-01-01 unions have rules of their own, §10.2.7.)
- Unions stay out at first: how JSON should mark the member (`"type": ...`) is
  a decision of its own.

## Open points

1. A field `email: ?String` must accept a missing key. Either `read<?String>`
   treats a missing key as nil (a change to able.json, no language change), or
   rules may distinguish optional fields. Recommended: the former.
2. Other names in the text (`user_name` as `"userName"`). Recommended: not in
   the rule; write the implementation by hand, or a later `derive` argument.
3. The words `rule` and `each` would be reserved only in these positions.

## Alternatives

- **Only the compiler knows ToJson and FromJson.** Little work, but the compiler
  then depends on one library, and TOML, SQL and forms are left out.
- **A run-time description of structs** (reflection). Needs no new syntax, but is
  slower, loses the static types of fields, and keeps metadata in every program.
