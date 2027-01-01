/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

const { ASSIGN_OPERATORS, PREC, sep1, lineOp, lineKeyword } = require("./helpers");

// `else` and `elsif` may start a line, inside brackets as elsewhere.
const elseWord = () => choice("else", lineKeyword("else"));
const elsifWord = () => choice("elsif", lineKeyword("elsif"));

// What may follow the first part of a postfix expression.
const postfixSuffix = $ => choice(
  $.type_arguments,
  $.call_suffix,
  $.index_suffix,
  $.unwrap_suffix,
  $.propagate_suffix,
  $.member_access,
  // A trailing lambda completes its call, which may be chained further:
  // `xs.map { x => x * 2 }.filter { x => x > 2 }`.
  $.lambda_expression,
  // `p.def { ... }` passes the block's source to `p.def` (spec 6.10).
  // Any other reading of a following block wins.
  prec.dynamic(-1, alias($.block, $.source_block)),
);

module.exports = {
  expression: $ => $.low_precedence_pipe_expression,

  low_precedence_pipe_expression: $ => prec.left(
    PREC.low_pipe,
    seq(
      $.assignment_expression,
      repeat(seq(
        choice("|>>", lineOp("|>>")),
        optional($._line_breaks),
        $.assignment_expression,
      )),
    ),
  ),

  pipe_expression: $ => prec.left(
    PREC.pipe,
    seq(
      $.matchable_expression,
      repeat(seq(
        choice("|>", lineOp("|>")),
        optional($._line_breaks),
        $.matchable_expression,
      )),
    ),
  ),

  matchable_expression: $ => choice(
    $.ensure_expression,
    $.rescue_expression,
    $.handling_expression,
    $.pipe_operand_base,
  ),

  pipe_operand_base: $ => choice(
    prec(1, $.spawn_expression),
    $.breakpoint_expression,
    $.match_expression,
    $.range_expression,
  ),

  ensure_expression: $ => seq(
    choice($.rescue_expression, $.handling_expression, $.pipe_operand_base),
    choice("ensure", lineKeyword("ensure")),
    optional($._line_breaks),
    field("ensure", $.block),
  ),

  rescue_expression: $ => seq(
    choice($.handling_expression, $.pipe_operand_base),
    choice("rescue", lineKeyword("rescue")),
    optional($._line_breaks),
    field("rescue", $.rescue_block),
  ),

  handling_expression: $ => prec.left(seq(
    choice($.rescue_postfix_expression, $.pipe_operand_base),
    repeat1($.or_handler_clause),
  )),

  or_handler_clause: $ => seq(
    choice("or", lineKeyword("or")),
    optional($._line_breaks),
    field("handler", $.handling_block),
  ),

  handling_block: $ => seq(
    "{",
    repeat($._statement_sep),
    optional(seq(
      field("binding", choice($.identifier, alias("_", $.identifier))),
      "=>",
      repeat($._statement_sep),
    )),
    repeat(seq($.statement, repeat1($._statement_sep))),
    optional($.statement),
    "}",
  ),

  match_expression: $ => seq(
    field("subject", alias($._postfix_expression_without_match, $.postfix_expression)),
    "match",
    // `match?` (spec 8.1.2) need not be exhaustive and yields nil on no match.
    optional(alias(token.immediate(prec(1, "?")), $.optional_match)),
    optional($._line_breaks),
    "{",
    repeat($._statement_sep),
    repeat1(seq(choice($.match_clause, $.match_each), repeat($._statement_sep))),
    "}",
  ),

  // `case each member => e` in a derive rule for unions (§10.2.7).
  match_each: $ => seq(
    "case",
    field("keyword", $.identifier),
    optional(field("modifier", $.identifier)),
    field("binding", $.identifier),
    "=>",
    optional($._line_breaks),
    field("body", choice($.block, $.expression_list)),
    optional($._comma_sep),
  ),

  match_clause: $ => seq(
    "case",
    field("pattern", $.pattern),
    optional(field("guard", $.match_guard)),
    "=>",
    optional($._line_breaks),
    // An unbraced body is an expression list (spec 8.1.2, 11.3.2) that ends at
    // the next `case`, a comma or the closing brace.
    field("body", choice($.block, $.expression_list)),
    optional($._comma_sep),
  ),

  match_guard: $ => seq("if", $.expression),

  rescue_block: $ => seq(
    "{",
    repeat($._statement_sep),
    repeat1(seq($.match_clause, repeat($._statement_sep))),
    "}",
  ),

  spawn_expression: $ => prec.right(PREC.unary, seq(
    "spawn",
    choice(
      $.block,
      $.do_expression,
      $.call_target,
    ),
  )),

  breakpoint_expression: $ => seq(
    "breakpoint",
    optional(field("label", $.label)),
    $.block,
  ),

  label: _ => token(prec(-1, seq("'", /[A-Za-z_][A-Za-z0-9_]*/))),

  assignment_expression: $ => choice(
    prec.right(
      PREC.assignment,
      seq(
        field("left", $.assignment_target),
        field("operator", $.assignment_operator),
        optional($._line_breaks),
        field("right", $.assignment_expression),
        // Declaration `else` (spec 5.4): runs when the pattern does not match.
        optional(seq(elseWord(), optional($._line_breaks), field("else", $.block))),
      ),
    ),
    $.pipe_expression,
  ),

  assignment_target: $ => choice(
    $.pattern,
    alias($._target_expression, $.postfix_expression),
  ),

  // An `if`, a loop or a block is a target only with a suffix (`do { xs }[0]`):
  // the text `while N { v } := next() { ... }` holds no assignment to
  // `while N { v }`.
  _target_expression: $ => choice(
    seq($.primary_expression, repeat(postfixSuffix($))),
    seq(alias($._block_primary, $.primary_expression), repeat1(postfixSuffix($))),
  ),

  assignment_operator: _ => choice(...ASSIGN_OPERATORS),

  range_expression: $ => choice(
    prec.left(
      PREC.range,
      seq(
        $.logical_or_expression,
        field("operator", choice("..", "...", lineOp(".."), lineOp("..."))),
        optional($._line_breaks),
        $.logical_or_expression,
      ),
    ),
    $.logical_or_expression,
  ),

  logical_or_expression: $ => prec.left(
    PREC.logical_or,
    seq(
      $.logical_and_expression,
      repeat(seq(
        choice("||", lineOp("||")),
        optional($._line_breaks),
        $.logical_and_expression,
      )),
    ),
  ),

  logical_and_expression: $ => prec.left(
    PREC.logical_and,
    seq(
      $.equality_expression,
      repeat(seq(
        choice("&&", lineOp("&&")),
        optional($._line_breaks),
        $.equality_expression,
      )),
    ),
  ),

  equality_expression: $ => prec.left(
    PREC.equality,
    seq(
      $.comparison_expression,
      repeat(seq(
        choice(
          "==",
          "!=",
          lineOp("=="),
          lineOp("!="),
        ),
        optional($._line_breaks),
        $.comparison_expression,
      )),
    ),
  ),

  comparison_expression: $ => prec.left(
    PREC.comparison,
    seq(
      $.bitwise_or_expression,
      repeat(seq(
        choice(
          ">",
          "<",
          ">=",
          "<=",
          lineOp(">"),
          lineOp("<"),
          lineOp(">="),
          lineOp("<="),
        ),
        optional($._line_breaks),
        $.bitwise_or_expression,
      )),
    ),
  ),

  bitwise_or_expression: $ => prec.left(
    PREC.bit_or,
    seq(
      $.bitwise_xor_expression,
      repeat(seq(
        choice(".|", lineOp(".|")),
        optional($._line_breaks),
        $.bitwise_xor_expression,
      )),
    ),
  ),

  bitwise_xor_expression: $ => prec.left(
    PREC.bit_xor,
    seq(
      $.bitwise_and_expression,
      repeat(seq(
        choice(".^", lineOp(".^")),
        optional($._line_breaks),
        $.bitwise_and_expression,
      )),
    ),
  ),

  bitwise_and_expression: $ => prec.left(
    PREC.bit_and,
    seq(
      $.shift_expression,
      repeat(seq(
        choice(".&", lineOp(".&")),
        optional($._line_breaks),
        $.shift_expression,
      )),
    ),
  ),

  shift_expression: $ => prec.left(
    PREC.shift,
    seq(
      $.additive_expression,
      repeat(seq(
        choice(
          ".<<",
          ".>>",
          lineOp(".<<"),
          lineOp(".>>"),
        ),
        optional($._line_breaks),
        $.additive_expression,
      )),
    ),
  ),

  additive_expression: $ => prec.left(
    PREC.additive,
    seq(
      $.multiplicative_expression,
      repeat(seq(
        choice(
          "+",
          "-",
          lineOp("+"),
          lineOp("-"),
        ),
        optional($._line_breaks),
        $.multiplicative_expression,
      )),
    ),
  ),

  multiplicative_expression: $ => prec.left(
    PREC.multiplicative,
    seq(
      choice($.cast_expression, $.unary_expression),
      repeat(seq(
        choice(
          "//",
          "%",
          "/%",
          "*",
          "/",
          lineOp("//"),
          lineOp("%"),
          lineOp("/%"),
          lineOp("*"),
          lineOp("/"),
        ),
        optional($._line_breaks),
        choice($.cast_expression, $.unary_expression),
      )),
    ),
  ),

  unary_expression: $ => choice(
    $.spawn_expression,
    prec.right(
      PREC.unary,
      seq(
        choice("-", "!", ".~"),
        optional($._line_breaks),
        $.unary_expression,
      ),
    ),
    $.exponent_expression,
  ),

  cast_expression: $ => prec.left(
    PREC.cast,
    seq(
      $.unary_expression,
      // `as?` (spec 6.3.5.1) yields nil instead of raising: a `?` directly
      // after `as` (`as ?T` casts to a nullable type). The named leaf tells
      // the parser which operator precedes each target type.
      repeat1(seq("as", optional(alias(token.immediate(prec(1, "?")), $.optional_cast)), optional($._line_breaks), $.type_expression)),
    ),
  ),

  exponent_expression: $ => choice(
    prec.right(
      PREC.exponent,
      seq(
        $.postfix_expression,
        choice("^", lineOp("^")),
        optional($._line_breaks),
        // The exponent may start with a prefix operator: `2 ^ -1` is
        // `2 ^ (-1)`, while `-x ^ 2` stays `-(x ^ 2)`.
        $.unary_expression,
      ),
    ),
    $.postfix_expression,
  ),

  // Leave angle-token alternatives open until complete suffix context selects them.
  postfix_expression: $ => prec.dynamic(0,
      seq(
        choice(
          $.primary_expression,
          alias($._block_primary, $.primary_expression),
          prec.dynamic(1, $.breakpoint_expression),
          prec.dynamic(1, $.match_expression),
        ),
      repeat(postfixSuffix($)),
      optional($.using_clause),
    ),
  ),

  _postfix_expression_without_match: $ => prec.dynamic(0,
    seq(
      choice(
        $.primary_expression,
        alias($._block_primary, $.primary_expression),
        prec.dynamic(1, $.breakpoint_expression),
      ),
      repeat(choice(
        $.type_arguments,
        $.call_suffix,
        $.index_suffix,
        $.unwrap_suffix,
        $.propagate_suffix,
        $.member_access,
        // A trailing lambda completes its call, which may be chained further:
        // `xs.map { x => x * 2 }.filter { x => x > 2 }`.
        $.lambda_expression,
      )),
      optional($.using_clause),
    ),
  ),

  rescue_postfix_expression: $ => prec.dynamic(0,
    seq(
      $.rescue_expression,
      repeat(choice(
        $.type_arguments,
        $.call_suffix,
        $.index_suffix,
        $.unwrap_suffix,
        $.propagate_suffix,
        $.member_access,
        // A trailing lambda completes its call, which may be chained further:
        // `xs.map { x => x * 2 }.filter { x => x > 2 }`.
        $.lambda_expression,
      )),
      optional($.using_clause),
    ),
  ),

  call_target: $ => prec.dynamic(0,
    seq(
      choice(
        $.primary_expression,
        alias($._block_primary, $.primary_expression),
        prec.dynamic(1, $.breakpoint_expression),
      ),
      repeat(choice(
        $.type_arguments,
        $.member_access,
        $.index_suffix,
        $.unwrap_suffix,
        $.propagate_suffix,
      )),
      $.call_suffix,
      repeat(choice(
        $.type_arguments,
        $.call_suffix,
        $.index_suffix,
        $.unwrap_suffix,
        $.propagate_suffix,
        $.member_access,
        // A trailing lambda completes its call, which may be chained further:
        // `xs.map { x => x * 2 }.filter { x => x > 2 }`.
        $.lambda_expression,
      )),
      optional($.using_clause),
    ),
  ),

  using_clause: $ => seq("using", $._implementation_references),

  call_suffix: $ => prec.dynamic(-1, seq(
    token.immediate("("),
    choice(
      seq(
        optional($._line_breaks),
        ")",
      ),
      seq(
        optional($._line_breaks),
        sep1($, $.expression, $._comma_sep),
        optional($._line_breaks),
        ")",
      ),
    ),
  )),

  // A complete generic call must outweigh call_suffix's dynamic penalty.
  type_arguments: $ => prec.dynamic(2, seq(
    "<",
    optional($._line_breaks),
    sep1($, $.type_expression, $._comma_sep),
    optional($._line_breaks),
    choice(">", lineOp(">")),
  )),

  index_suffix: $ => seq(
    token.immediate("["),
    optional($._line_breaks),
    $.expression,
    optional($._line_breaks),
    optional(seq(
      ":",
      optional($._line_breaks),
      $.expression,
      optional($._line_breaks),
    )),
    "]",
  ),

  propagate_suffix: $ => token.immediate("!"),

  // `x!!` yields the value or raises (spec §11.2.3); one token, so `x!!` is
  // never two propagations.
  unwrap_suffix: $ => token.immediate("!!"),

  member_access: $ => prec.left(
    PREC.member,
    seq(
      field("operator", choice(".", "?.", lineOp("."), lineOp("?."))),
      field("member", choice(reserved("callable_names", $.identifier), $.keyword_identifier, $.numeric_member)),
    ),
  ),

  primary_expression: $ => choice(
    $.literal,
    $.identifier,
    $.placeholder_expression,
    $.implicit_member_expression,
    $.type_receiver,
    $.iterator_literal,
    $.verbose_lambda_expression,
    $.lambda_expression,
    $.parenthesized_expression,
  ),

  _block_primary: $ => choice(
    $.if_expression,
    $.loop_expression,
    $.while_expression,
    $.for_expression,
    $.do_expression,
  ),

  // A type that qualifies a call: `(Array f64).zero()` (spec 10.3.2) and
  // `Self.make()`. The AST mapping requires a member access after it. A
  // parenthesized name reads as an expression.
  type_receiver: $ => prec.dynamic(-10, choice("Self", $.parenthesized_type)),

  verbose_lambda_expression: $ => seq(
    "fn",
    field("type_parameters", optional($.type_parameter_list)),
    field("parameters", $.parameter_list),
    field("return_type", optional($.return_type)),
    field("where_clause", optional($.where_clause)),
    field("body", $.block),
  ),

  lambda_expression: $ => prec.right(
    PREC.lambda,
    choice(
      seq(
        "{",
        optional(field("parameters", $.lambda_parameter_list)),
        optional(seq(
          "->",
          field("return_type", $.type_expression),
        )),
        "=>",
        repeat1($._line_breaks),
        field("body", $.expression_list),
        repeat($._statement_sep),
        "}",
      ),
      seq(
        "{",
        optional(field("parameters", $.lambda_parameter_list)),
        optional(seq(
          "->",
          field("return_type", $.type_expression),
        )),
        "=>",
        repeat1($._line_breaks),
        field("body", $.block),
        optional($._line_breaks),
        "}",
      ),
      seq(
        "{",
        optional(field("parameters", $.lambda_parameter_list)),
        optional(seq(
          "->",
          field("return_type", $.type_expression),
        )),
        "=>",
        field("body", choice($.block, $.expression_list)),
        optional($._line_breaks),
        "}",
      ),
    ),
  ),

  // A lambda body holds the same statements as a block, so loops, `raise` and
  // `return` work inline: `{ x => for y in x { total += y } }`.
  expression_list: $ => prec.right(seq(
    $.statement,
    repeat(seq(
      repeat1($._statement_sep),
      $.statement,
    )),
    optional(repeat1($._statement_sep)),
  )),

  lambda_parameter_list: $ => seq(
    sep1($, $.lambda_parameter, $._comma_sep),
  ),

  // `{ x: i32, y => ... }`: the type stops before a top-level `->`, which
  // starts the lambda's return type; a function-typed parameter is written
  // `f: (i32 -> i32)`.
  lambda_parameter: $ => seq(
    // `_` names an ignored parameter; listing it keeps `{ _ => ... }` a
    // lambda where a block could also start (a trailing `p.def { ... }`).
    field("name", choice($.identifier, alias("_", $.identifier))),
    optional(seq(":", field("type", alias($.lambda_parameter_type, $.type_union)))),
  ),

  lambda_parameter_type: $ => choice(
    prec.left(seq(
      $.type_suffix,
      repeat1(seq("|", optional($._line_breaks), $.type_suffix)),
    )),
    $.type_suffix,
  ),

  if_expression: $ => choice(
    $.if_expression_with_else,
    $.if_expression_without_else,
  ),

  if_expression_with_else: $ => prec.right(
    PREC.logical_or,
    seq(
      "if",
      optional($._line_breaks),
      field("condition", $.expression),
      optional($._line_breaks),
      field("consequence", $.block),
      repeat(field("elsif_clause", $.elsif_clause)),
      field("else_clause", $.else_clause),
    ),
  ),

  if_expression_without_else: $ => prec.right(
    PREC.logical_or - 1,
    seq(
      "if",
      optional($._line_breaks),
      field("condition", $.expression),
      optional($._line_breaks),
      field("consequence", $.block),
      repeat(field("elsif_clause", $.elsif_clause)),
    ),
  ),

  elsif_clause: $ => seq(
    elsifWord(),
    optional($._line_breaks),
    field("condition", $.expression),
    optional($._line_breaks),
    field("consequence", $.block),
  ),

  else_clause: $ => seq(
    elseWord(),
    optional($._line_breaks),
    field("alternative", $.block),
  ),

  elsif_clause_statement: $ => seq(
    "elsif",
    field("condition", $.expression),
    field("consequence", $.block),
    optional(field("else_clause", $.else_clause)),
  ),

  else_clause_statement: $ => seq(
    "else",
    field("alternative", $.block),
  ),


  do_expression: $ => seq(
    "do",
    $.block,
  ),

  parenthesized_expression: $ => seq(
    "(",
    optional($._line_breaks),
    $.expression,
    optional($._line_breaks),
    ")",
  ),

  iterator_literal: $ => seq(
    "Iterator",
    optional(field("element_type", $.type_expression)),
    field("body", $.iterator_block),
  ),

  iterator_block: $ => seq(
    "{",
    repeat($._statement_sep),
    optional(seq(
      field("binding", choice($.identifier, alias("_", $.identifier))),
      "=>",
      repeat($._statement_sep),
    )),
    repeat(seq($.statement, repeat1($._statement_sep))),
    optional($.statement),
    "}",
  ),

};
