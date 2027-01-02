/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

const { PREC, sep1, lineKeyword, renameOperator } = require("./helpers");

const SLASH_COMMENTS = [/\/\/[^\n]*/, /\/\*[^*]*\*+([^\/*][^*]*\*+)*\//];
const TRIPLE_DOUBLE = /"""([^"\\]|\\(.|\n)|"[^"\\]|""[^"\\]|""?\\(.|\n))*"""/;
const TRIPLE_SINGLE = /'''([^'\\]|\\(.|\n)|'[^'\\]|''[^'\\]|''?\\(.|\n))*'''/;

const hostLanguages = $ => [
  [alias($._host_language_go, $.host_language), $.host_code_block],
  [alias($._host_language_slash, $.host_language), alias($._host_slash_block, $.host_code_block)],
  [alias($._host_language_hash, $.host_language), alias($._host_hash_block, $.host_code_block)],
];

const hostBlock = ($, nested, chunk) => seq("{", repeat(choice(nested, alias(chunk, $.host_code_chunk))), "}");

const hostChunk = (...forms) => token(prec(-1, choice(
  ...forms, /"([^"\\\n]|\\(.|\n))*"/, /'([^'\\\n]|\\(.|\n))*'/,
)));

module.exports = {
  source_file: $ => seq(
    optional(seq(
      repeat($._statement_sep),
      field("package", $.package_statement),
    )),
    repeat($._statement_sep),
    repeat(seq($._top_level_statement, repeat1($._statement_sep))),
    optional($._top_level_statement),
  ),

  _top_level_statement: $ => choice($.statement, $.derive_definition, $.named_derive_definition, $.derive_rule_definition, $.private_binding),

  // `private baz = "qux"`: a package-level binding visible only inside its
  // package (spec 13.5).
  private_binding: $ => seq(
    "private",
    field("binding", $.expression_statement),
  ),

  // Hidden: a comment may stand between any two parts of an expression and is no part of it.
  _comment: _ => token(seq("##", /[^\n]*/)),

  _line_breaks: $ => prec(1, repeat1($._newline)),
  _comma_sep: _ => token(/,(\r?\n)*/),
  _comma_or_newline_sep: $ => choice($._comma_sep, $._newline),
  _statement_sep: $ => choice($._newline, ";"),

  package_statement: $ => seq(
    "package",
    reserved("callable_names", $.identifier),
  ),

  import_statement: $ => seq(
    field("kind", choice("import", "dynimport")),
    field("path", $.import_path),
    optional(choice(
      seq(renameOperator, field("alias", $.identifier)),
      field("clause", $.import_clause),
    )),
  ),

  export_statement: $ => choice(
    seq("export", field("name", $.identifier)),
    seq("export", "*", "from", field("path", $.import_path)),
  ),

  import_clause: $ => choice(
    alias(token(".*"), $.import_wildcard_clause),
    seq(
      alias(token(seq(".", "{")), "{"),
      optional($._line_breaks),
      sep1($, $.import_selector, $._comma_sep),
      optional($._comma_sep),
      optional($._line_breaks),
      "}"
    ),
  ),

  import_path: $ => seq(
    reserved("callable_names", $.identifier),
    repeat(seq(".", reserved("callable_names", $.identifier))),
  ),

  // `Type.fn` selects a type-qualified function (spec 9.3).
  import_selector: $ => seq(
    field("name", reserved("callable_names", $.identifier)),
    optional(seq(".", field("member", reserved("callable_names", $.identifier)))),
    optional(seq(renameOperator, field("alias", reserved("callable_names", $.identifier)))),
  ),

  using_declaration: $ => seq("using", $._implementation_references),

  _implementation_references: $ => seq(
    $.qualified_identifier,
    repeat(prec.dynamic(1, seq($._comma_sep, optional($._line_breaks), $.qualified_identifier))),
  ),

  statement: $ => seq(
    choice(
      $.import_statement,
      $.using_declaration,
      $.export_statement,
      $.prelude_statement,
      $.extern_function,
      $.function_definition,
      $.struct_definition,
      $.union_definition,
      $.type_alias_definition,
      $.interface_definition,
      $.named_implementation_definition,
      $.implementation_definition,
      $.methods_definition,
      $.elsif_clause_statement,
      $.else_clause_statement,
      $.continue_statement,
      $.return_statement,
      $.raise_statement,
      $.break_statement,
      $.while_statement,
      $.for_statement,
      $.each_statement,
      $.replace_statement,
      $.rethrow_statement,
      $.ellipsis_statement,
      $.expression_statement,
    ),
  ),

  function_definition: $ => seq(
    optional("private"),
    "fn",
    field("method_shorthand", optional("#")),
    field("name", reserved("callable_names", $.identifier)),
    field("type_parameters", optional($.type_parameter_list)),
    field("parameters", $.parameter_list),
    field("return_type", optional($.return_type)),
    field("where_clause", optional($.where_clause)),
    field("body", $.block),
  ),

  type_parameter_list: $ => seq(
    "<",
    repeat($._statement_sep),
    sep1($, $.type_parameter, $._comma_sep),
    repeat($._statement_sep),
    ">",
  ),

  // `F _`: a parameter that stands for a type with open places (spec 7.1.6).
  type_parameter: $ => seq(
    $.identifier,
    repeat($.wildcard_type),
    optional(seq(":", $.type_bound_list)),
    optional(seq(token.immediate("="), $.type_expression)),
  ),

  generic_parameter_list: $ => repeat1($.generic_parameter),

  generic_parameter: $ => seq(
    $.identifier,
    repeat($.wildcard_type),
    optional(seq(":", $.type_bound_list)),
    optional(seq(token.immediate("="), $.type_expression)),
  ),

  type_bound_list: $ => seq(
    $.type_expression,
    repeat(seq(
      "+",
      optional($._line_breaks),
      $.type_expression,
    )),
  ),

  declaration_type_parameters: $ => choice(
    $.type_parameter_list,
    $.generic_parameter_list,
  ),

  interface_argument_clause: $ => repeat1($.interface_type_expression),

  parameter_list: $ => seq(
    "(",
    choice(
      seq(
        optional($._line_breaks),
        ")",
      ),
      seq(
        optional($._line_breaks),
        sep1($, $.parameter, $._comma_sep),
        optional($._line_breaks),
        ")",
      ),
    ),
  ),

  parameter: $ => seq(
    optional("mut"),
    field("pattern", $.pattern),
    optional(seq(":", field("type", $.type_expression))),
  ),

  return_type: $ => seq("->", $.type_expression),

  where_clause: $ => seq(
    choice("where", lineKeyword("where")),
    repeat($._statement_sep),
    sep1($, $.where_constraint, $._comma_sep),
  ),

  where_constraint: $ => seq(
    field("subject", $.type_expression),
    ":",
    $.type_bound_list,
  ),

  // Only the source block of `p.def { package Foo; ... }` (spec 6.10) may
  // start with a package statement; the AST mapping rejects it elsewhere.
  block: $ => seq(
    "{",
    repeat($._statement_sep),
    optional(seq($.package_statement, repeat1($._statement_sep))),
    repeat(seq($.statement, repeat1($._statement_sep))),
    optional($.statement),
    "}",
  ),

  expression_statement: $ => seq(
    field("expression", $.expression),
  ),

  struct_definition: $ => seq(
    optional("private"),
    "struct",
    field("name", $.identifier),
    field("type_parameters", optional($.declaration_type_parameters)),
    field("where_clause", optional($.where_clause)),
    optional(choice(
      field("record", $.struct_record),
      field("tuple", $.struct_tuple),
    )),
  ),

  struct_record: $ => seq(
    "{",
    optional($._line_breaks),
    choice(
      "}",
      seq(
        sep1($, $.struct_field, $._comma_or_newline_sep),
        optional($._comma_or_newline_sep),
        optional($._line_breaks),
        "}",
      ),
    ),
  ),

  struct_field: $ => seq(
    optional("private"),
    $.identifier,
    ":",
    $.type_expression,
  ),

  struct_tuple: $ => seq(
    "{",
    optional($._line_breaks),
    choice(
      "}",
      seq(
        sep1($, $.type_expression, $._comma_or_newline_sep),
        optional($._comma_or_newline_sep),
        optional($._line_breaks),
        "}",
      ),
    ),
  ),

  union_definition: $ => seq(
    optional("private"),
    "union",
    field("name", $.identifier),
    field("type_parameters", optional($.declaration_type_parameters)),
    "=",
    optional($._line_breaks),
    sep1($, $.type_expression, $._comma_sep),
  ),

  type_alias_definition: $ => seq(
    optional("private"),
    "type",
    field("name", $.identifier),
    field("type_parameters", optional($.generic_parameter_list)),
    field("where_clause", optional($.where_clause)),
    "=",
    optional($._line_breaks),
    field("target", $.type_expression),
  ),

  interface_definition: $ => seq(
    optional("private"),
    "interface",
    field("name", $.identifier),
    field("type_parameters", optional($.declaration_type_parameters)),
    optional(seq(
      "for",
      field("self_type", $.type_expression),
      optional(seq(choice(":", "="), field("base_interfaces", $.interface_composition))),
    )),
    field("where_clause", optional($.where_clause)),
    repeat($._statement_sep),
    choice(
      seq(
        "{",
        repeat($._statement_sep),
        repeat(seq($.interface_member, repeat($._statement_sep))),
        "}",
      ),
      seq(
        "=",
        optional($._line_breaks),
        field("composite", $.interface_composition),
      ),
    ),
  ),

  interface_member: $ => choice(
    seq(
      field("signature", $.function_signature),
      field("default_body", $.block),
    ),
    seq(
      field("signature", $.function_signature),
    ),
  ),

  interface_composition: $ => $.type_bound_list,

  function_signature: $ => seq(
    "fn",
    field("method_shorthand", optional("#")),
    field("name", reserved("callable_names", $.identifier)),
    field("type_parameters", optional($.type_parameter_list)),
    field("parameters", $.parameter_list),
    field("return_type", optional($.return_type)),
    field("where_clause", optional($.where_clause)),
  ),

  methods_definition: $ => seq(
    "methods",
    field("type_parameters", optional($.type_parameter_list)),
    field("target", $.type_expression),
    field("where_clause", optional($.where_clause)),
    repeat($._statement_sep),
    "{",
    repeat($._statement_sep),
    repeat(seq($.method_member, repeat($._statement_sep))),
    "}",
  ),

  implementation_definition: $ => seq(
    optional("private"),
    "impl",
    field("type_parameters", optional($.type_parameter_list)),
    field("interface", $.qualified_identifier),
    field("interface_args", optional($.interface_argument_clause)),
    "for",
    field("target", $.type_expression),
    field("where_clause", optional($.where_clause)),
    repeat($._statement_sep),
    "{",
    repeat($._statement_sep),
    repeat(seq($.method_member, repeat($._statement_sep))),
    "}",
  ),

  method_member: $ => choice(
    $.function_definition,
  ),

  // Prefer the declaration when an empty implementation body could otherwise
  // be parsed as the right side of an assignment expression with a struct
  // literal. `impl` is declaration syntax in this position.
  named_implementation_definition: $ => prec.dynamic(1, seq(
    field("name", $.identifier),
    "=",
    field("implementation", $.implementation_definition),
  )),

  derive_definition: $ => seq(
    optional("private"),
    "derive",
    sep1($, seq(
      field("interface", $.qualified_identifier),
      field("interface_args", optional($.interface_argument_clause)),
    ), $._comma_sep),
    "for",
    field("target", $.type_expression),
    // How a union is written: `with field "type" { Circle: "circle" }`.
    optional(seq("with", field("option", $.identifier), field("kind_field", $.string_literal))),
    field("where_clause", optional($.where_clause)),
    optional(field("names", $.derive_names)),
  ),

  derive_names: $ => seq(
    "{",
    repeat($._statement_sep),
    sep1($, $.derive_name, $._comma_sep),
    optional($._comma_sep),
    repeat($._statement_sep),
    "}",
  ),

  derive_name: $ => seq(field("member", $.qualified_identifier), ":", field("name", $.string_literal)),

  // `rule` here and `each` below are ordinary identifiers that the AST
  // mapping checks, so that both words stay free for other uses (§10.2.7).
  derive_rule_definition: $ => seq(
    "derive",
    field("keyword", $.identifier),
    field("interface", $.qualified_identifier),
    field("interface_args", optional($.interface_argument_clause)),
    "for",
    field("kind", choice("struct", "union")),
    field("parameter", $.identifier),
    optional(seq("with", field("option", $.identifier), field("kind_field", $.identifier))),
    field("where_clause", optional($.where_clause)),
    repeat($._statement_sep),
    "{",
    repeat($._statement_sep),
    repeat(seq($.method_member, repeat($._statement_sep))),
    "}",
  ),

  each_statement: $ => seq(
    field("keyword", $.identifier),
    optional(field("modifier", $.identifier)),
    field("binding", $.identifier),
    "in",
    field("target", $.identifier),
    field("body", $.block),
  ),

  // `replace` is an ordinary identifier that the AST mapping checks (§17.4).
  replace_statement: $ => seq(
    field("keyword", $.identifier),
    field("target", choice($.replaced_function, $.replaced_implementation)),
    "with",
    field("replacement", choice($.replaced_function, $.lambda_expression)),
  ),

  replaced_function: $ => seq(
    $.identifier,
    repeat(seq(".", reserved("callable_names", $.identifier))),
  ),

  replaced_implementation: $ => seq(
    "impl",
    field("interface", $.qualified_identifier),
    field("interface_args", optional($.interface_argument_clause)),
    "for",
    field("target", $.type_expression),
  ),

  named_derive_definition: $ => prec.dynamic(1, seq(
    field("name", $.identifier),
    "=",
    field("derivation", $.derive_definition),
  )),

  prelude_statement: $ => seq(
    "prelude",
    choice(...hostLanguages($).map(([target, body]) => seq(
      field("target", target),
      field("body", body),
    ))),
  ),

  extern_function: $ => seq(
    optional("private"),
    "extern",
    choice(...hostLanguages($).map(([target, body]) => seq(
      field("target", target),
      field("signature", $.function_signature),
      field("body", body),
    ))),
  ),

  // A brace in a string or comment of the host language does not count, so
  // a block is read with the strings and comments of its language. A quote or
  // slash that starts neither is a character like any other.
  _host_language_go: _ => "go",
  _host_language_slash: _ => choice("typescript", "java"),
  _host_language_hash: _ => choice("crystal", "python", "ruby"),

  host_code_block: $ => hostBlock($, $.host_code_block, $._host_go_chunk),
  _host_slash_block: $ => hostBlock($, alias($._host_slash_block, $.host_code_block), $._host_slash_chunk),
  _host_hash_block: $ => hostBlock($, alias($._host_hash_block, $.host_code_block), $._host_hash_chunk),

  _host_go_chunk: _ => hostChunk(/[^{}"'`\/]+/, /["'`\/]/, ...SLASH_COMMENTS, /`[^`]*`/),
  _host_slash_chunk: _ => hostChunk(/[^{}"'`\/]+/, /["'`\/]/, ...SLASH_COMMENTS, /`([^`\\]|\\(.|\n))*`/, TRIPLE_DOUBLE),
  _host_hash_chunk: _ => hostChunk(/[^{}"'#]+/, /["'#]/, /#[^\n]*/, TRIPLE_DOUBLE, TRIPLE_SINGLE),

  return_statement: $ => choice(
    prec.left(PREC.return_stmt, seq(
      "return",
      field("argument", $.expression),
    )),
    seq("return"),
  ),

  raise_statement: $ => seq(
    "raise",
    $.expression,
  ),

  break_statement: $ => prec.left(seq(
    "break",
    optional(choice(
      seq(field("label", $.label), optional(field("value", $.expression))),
      field("value", $.expression),
    )),
  )),

  continue_statement: $ => seq(
    "continue",
  ),

  rethrow_statement: $ => seq("rethrow"),

  ellipsis_statement: _ => "...",

  while_statement: $ => seq(
    "while",
    $.expression,
    $.block,
  ),

  loop_expression: $ => prec.left(1, seq(
    "loop",
    $.block,
  )),

  for_statement: $ => seq(
    "for",
    $.pattern,
    "in",
    $.expression,
    $.block,
  ),

  // `while`/`for` in value position (spec 8.2): `v := for x in xs { ... }`
  // evaluates to the `break` value, or void on normal completion. In
  // statement position the statement forms win.
  while_expression: $ => prec(-1, seq(
    "while",
    $.expression,
    $.block,
  )),

  for_expression: $ => prec(-1, seq(
    "for",
    $.pattern,
    "in",
    $.expression,
    $.block,
  )),

};
