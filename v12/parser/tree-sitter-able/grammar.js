/**
 * @file Able language parser (v12 spec)
 * @author David Ellis <david@conquerthelawn.com>
 * @license epl-2.0
 */

/// <reference types="tree-sitter-cli/dsl" />
// @ts-check
const declarationRules = require("./grammar/declarations");
const expressionRules = require("./grammar/expressions");
const literalPatternTypeRules = require("./grammar/literals-patterns-types");
const { KEYWORDS, RESERVED_WORDS } = require("./grammar/helpers");

module.exports = grammar({
  name: "able",

  extras: $ => [
    /[ \t\f\v\u2060\u200B]/,
    $._comment,
    $._commented_line_break,
  ],

  externals: $ => [
    $._newline,
    $._type_application_sep,
    "with", // only asked for by the scanner: ends the type of `replace impl`
    $._commented_line_break, // before a comment that stands above a continued line
  ],

  word: $ => $.identifier,

  reserved: {
    global: _ => RESERVED_WORDS,
    // Function, member and package names may still be keywords: the stdlib
    // defines `match`, `union`, `or` and `spawn` and calls them as members.
    callable_names: _ => ["derive", "using"],
    type_words: _ => KEYWORDS.filter(word => word !== "fn" && word !== "Iterator"),
  },

  supertypes: $ => [
    $.statement,
    $.expression,
    $.type_expression,
    $.pattern,
    $.literal,
  ],

  conflicts: $ => [
    [$.call_target],
    [$._implementation_references],
    [$.pipe_operand_base, $.postfix_expression, $._postfix_expression_without_match],
    [$.matchable_expression, $.rescue_postfix_expression],
    [$._target_expression, $.postfix_expression, $._postfix_expression_without_match],
    [$.postfix_expression, $._postfix_expression_without_match],
    [$.postfix_expression],
    [$.pipe_operand_base, $.postfix_expression],
    [$.primary_expression, $.qualified_identifier],
    [$.each_statement, $.replace_statement, $.qualified_identifier],
    [$.replaced_function, $.qualified_identifier],
    [$.derive_rule_definition, $.qualified_identifier],
    [$.each_statement, $.replace_statement, $.struct_pattern_field, $.qualified_identifier],
    [$.struct_literal_each, $.qualified_identifier],
    [$.primary_expression, $.pattern_base],
    [$.named_implementation_definition, $.primary_expression, $.pattern_base],
    [$.named_derive_definition, $.named_implementation_definition, $.primary_expression, $.pattern_base],
    [$.literal, $.literal_pattern],
    [$.pattern_base, $.struct_pattern_field],
    [$.struct_pattern_field, $.qualified_identifier],
    [$.primary_expression, $.pattern_base, $.struct_pattern_field],
    [$.primary_expression, $.pattern_base, $.qualified_identifier],
    [$.lambda_parameter, $.pattern_base, $.struct_pattern_field],
    [$.lambda_parameter, $.pattern_base],
    [$.lambda_parameter_type, $.type_arrow],
    [$.spawn_expression, $.primary_expression],
    [$.array_literal, $.array_pattern],
    [$.expression_statement, $.lambda_expression],
    [$.assignment_target, $.array_pattern],
    [$.assignment_target, $.struct_pattern_element],
    [$.matchable_expression, $.ensure_expression, $.rescue_expression, $.handling_expression],
    [$.matchable_expression, $.ensure_expression, $.rescue_expression],
    [$.pattern, $.typed_pattern],
    [$.struct_literal, $.struct_pattern],
    [$.assignment_target, $.exponent_expression],
    [$.primary_expression, $.struct_literal_shorthand_field, $.pattern_base, $.struct_pattern_field],
    [$.primary_expression, $.struct_literal_shorthand_field, $.pattern_base],
    [$.struct_literal_field, $.pattern_base, $.struct_pattern_field],
    [$.primary_expression, $.struct_literal_shorthand_field],
    [$.struct_literal_field, $.pattern_base],
    [$.block, $.struct_pattern],
    [$.struct_record, $.struct_tuple],
    [$.type_identifier, $.nil_literal],
    [$.type_identifier, $.void_literal],
    [$.type_receiver, $.type_identifier],
    [$.type_receiver, $.type_atom],
    [$.pattern_base, $.wildcard_type],
    [$.struct_pattern, $.type_identifier],
    [$.type_suffix, $.type_prefix],
    [$.struct_type_suffix, $.type_prefix],
    [$.type_suffix, $.struct_type_suffix],
    [$._line_breaks, $._statement_sep],
    [$._line_breaks, $._comma_or_newline_sep],
    [$.struct_definition],
    [$.function_signature],
    [$.interface_definition],
    [$.source_file],
    [$.block],
    [$.iterator_block],
    [$.handling_block],
    // A comma after a declaration in a match clause may continue the
    // declaration's list or end the clause.
    [$.where_clause],
    [$.union_definition],
    [$.if_expression],
    [$.if_expression_with_else, $.if_expression_without_else],
  ],

  rules: {
    ...declarationRules,
    ...expressionRules,
    ...literalPatternTypeRules,
  },
});
