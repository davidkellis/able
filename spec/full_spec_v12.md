# Able Language Specification (Draft)

**Version:** 2026-01-29
**Status:** Draft

## Table of Contents

1.  [Introduction](#1-introduction)
    *   [1.1. Core Philosophy & Goals](#11-core-philosophy--goals)
    *   [1.2. Document Scope](#12-document-scope)
2.  [Lexical Structure](#2-lexical-structure)
3.  [Syntax Style & Blocks](#3-syntax-style--blocks)
4.  [Types](#4-types)
    *   [4.1. Type System Fundamentals](#41-type-system-fundamentals)
    *   [4.2. Primitive Types](#42-primitive-types)
    *   [4.3. Type Expression Syntax Details](#43-type-expression-syntax-details)
    *   [4.4. Reserved Identifier (`_`) in Types](#44-reserved-identifier-_-in-types)
    *   [4.5. Structs](#45-structs)
        *   [4.5.1. Singleton Structs](#451-singleton-structs)
        *   [4.5.2. Structs with Named Fields](#452-structs-with-named-fields)
    *   [4.5.3. Structs with Positional Fields (Named Tuples)](#453-structs-with-positional-fields-named-tuples)
    *   [4.6. Union Types (Sum Types / ADTs)](#46-union-types-sum-types--adts)
        *   [4.6.1. Union Declaration](#461-union-declaration)
        *   [4.6.2. Nullable Type Shorthand (`?`)](#462-nullable-type-shorthand-)
        *   [4.6.3. Constructing Union Values](#463-constructing-union-values)
        *   [4.6.4. Using Union Values](#464-using-union-values)
    *   [4.7. Type Aliases](#47-type-aliases)
5.  [Bindings, Assignment, and Destructuring](#5-bindings-assignment-and-destructuring)
    *   [5.1. Operators (`:=`, `=`)](#51-operators---)
    *   [5.2. Patterns](#52-patterns)
        *   [5.2.1. Identifier Pattern](#521-identifier-pattern)
        *   [5.2.2. Wildcard Pattern (`_`)](#522-wildcard-pattern-_)
        *   [5.2.3. Struct Pattern (Named Fields)](#523-struct-pattern-named-fields)
        *   [5.2.4. Struct Pattern (Positional Fields / Named Tuples)](#524-struct-pattern-positional-fields--named-tuples)
        *   [5.2.5. Array Pattern](#525-array-pattern)
        *   [5.2.6. Nested Patterns](#526-nested-patterns)
    *   [5.3. Semantics of Assignment/Declaration](#53-semantics-of-assignmentdeclaration)
6.  [Expressions](#6-expressions)
    *   [6.1. Literals](#61-literals)
    *   [6.2. Block Expressions (`do`)](#62-block-expressions-do)
    *   [6.3. Operators](#63-operators)
        *   [6.3.1. Operator Precedence and Associativity](#631-operator-precedence-and-associativity)
        *   [6.3.2. Operator Semantics](#632-operator-semantics)
        *   [6.3.3. Overloading (Via Interfaces)](#633-overloading-via-interfaces)
        *   [6.3.4. Safe Navigation Operator (`?.`)](#634-safe-navigation-operator-)
        *   [6.3.5. Type Cast Operator (`as`)](#635-type-cast-operator-as)
    *   [6.4. Function Calls](#64-function-calls)
    *   [6.5. Control Flow Expressions](#65-control-flow-expressions)
    *   [6.6. String Interpolation](#66-string-interpolation)
    *   [6.7. Generator Literal (`Iterator { ... }`)](#67-generator-literal-iterator)
    *   [6.8. Arrays (`Array T`)](#68-arrays-array-t)
    *   [6.9. Lexical Details (Comments, Identifiers, Literals)](#69-lexical-details-comments-identifiers-literals)
    *   [6.10. Dynamic Metaprogramming (Interpreted)](#610-dynamic-metaprogramming-interpreted)
    *   [6.11. Truthiness and Boolean Contexts](#611-truthiness-and-boolean-contexts)
    *   [6.12. Standard Library API (Required)](#612-standard-library-api-required)
7.  [Functions](#7-functions)
    *   [7.1. Named Function Definition](#71-named-function-definition)
    *   [7.2. Anonymous Functions and Closures](#72-anonymous-functions-and-closures)
        *   [7.2.1. Verbose Anonymous Function Syntax](#721-verbose-anonymous-function-syntax)
        *   [7.2.2. Lambda Expression Syntax](#722-lambda-expression-syntax)
        *   [7.2.3. Closures](#723-closures)
        *   [7.2.4. Function Values of Another Type](#724-function-values-of-another-type)
    *   [7.3. Explicit `return` Statement](#73-explicit-return-statement)
    *   [7.4. Function Invocation](#74-function-invocation)
        *   [7.4.1. Standard Call](#741-standard-call)
        *   [7.4.2. Trailing Lambda Syntax](#742-trailing-lambda-syntax)
        *   [7.4.3. Method Call Syntax](#743-method-call-syntax)
        *   [7.4.4. Calling a Value (`apply`)](#744-calling-a-value-apply)
    *   [7.5. Partial Function Application](#75-partial-function-application)
    *   [7.6. Shorthand Notations](#76-shorthand-notations)
        *   [7.6.1. Implicit First Argument Access (`#member`)](#761-implicit-first-argument-access-member)
        *   [7.6.2. Implicit Self Parameter Definition (`fn #method`)](#762-implicit-self-parameter-definition-fn-method)
        *   [7.6.3. Placeholder Lambdas (`@`, `@n`)](#763-placeholder-lambdas--n)
    *   [7.7. Function Overloading](#77-function-overloading)
8.  [Control Flow](#8-control-flow)
    *   [8.1. Branching Constructs](#81-branching-constructs)
        *   [8.1.1. Conditional Chain (`if`/`elsif`/`else`)](#811-conditional-chain-ifelsifelse)
        *   [8.1.2. Pattern Matching Expression (`match`)](#812-pattern-matching-expression-match)
    *   [8.2. Looping Constructs](#82-looping-constructs)
        *   [8.2.1. While Loop (`while`)](#821-while-loop-while)
        *   [8.2.2. For Loop (`for`)](#822-for-loop-for)
        *   [8.2.3. Loop Expression (`loop`)](#823-loop-expression-loop)
        *   [8.2.4. Continue Statement (`continue`)](#824-continue-statement-continue)
        *   [8.2.5. Range Expressions](#825-range-expressions)
    *   [8.3. Non-Local Jumps (`breakpoint` / `break`)](#83-non-local-jumps-breakpoint--break)
        *   [8.3.1. Defining an Exit Point (`breakpoint`)](#831-defining-an-exit-point-breakpoint)
        *   [8.3.2. Performing the Jump (`break`)](#832-performing-the-jump-break)
        *   [8.3.3. Semantics](#833-semantics)
        *   [8.3.4. Example](#834-example)
        *   [8.3.5. Loop Break Result](#835-loop-break-result)
9.  [Inherent Methods (`methods`)](#9-inherent-methods-methods)
    *   [9.1. Syntax](#91-syntax)
    *   [9.2. Method Definitions](#92-method-definitions)
    *   [9.3. Example: `methods` block for `Address`](#93-example-methods-block-for-address)
    *   [9.4. Method Call Syntax Resolution](#94-method-call-syntax-resolution)
10. [Interfaces and Implementations](#10-interfaces-and-implementations)
    *   [10.1. Interfaces](#101-interfaces)
        *   [10.1.1. Interface Usage Models](#1011-interface-usage-models)
        *   [10.1.2. Interface Definition](#1012-interface-definition)
        *   [10.1.3. `Self` Keyword Interpretation](#1013-self-keyword-interpretation)
        *   [10.1.4. Examples of Interface Definitions](#1014-examples-of-interface-definitions)
        *   [10.1.5. Composite Interfaces (Interface Aliases)](#1015-composite-interfaces-interface-aliases)
    *   [10.2. Implementations (`impl`)](#102-implementations-impl)
        *   [10.2.1. Implementation Declaration](#1021-implementation-declaration)
        *   [10.2.2. Semantic Effect of `impl`](#1022-semantic-effect-of-impl)
        *   [10.2.3. HKT Implementation Syntax (Refined)](#1023-hkt-implementation-syntax-refined)
        *   [10.2.4. Examples of Implementations](#1024-examples-of-implementations)
        *   [10.2.5. Overlapping Implementations and Specificity](#1025-overlapping-implementations-and-specificity)
        *   [10.2.6. Derived Implementations](#1026-derived-implementations)
        *   [10.2.7. Derive Rules](#1027-derive-rules)
        *   [10.2.8. Interfaces and Methods Common to Union Members](#1028-interfaces-and-methods-common-to-union-members)
    *   [10.3. Usage](#103-usage)
        *   [10.3.1. Instance Method Calls and Dispatch](#1031-instance-method-calls-and-dispatch)
        *   [10.3.2. Static Method Calls](#1032-static-method-calls)
        *   [10.3.3. Disambiguation (Named Impls and Explicit Paths)](#1033-disambiguation-named-impls-and-explicit-paths)
        *   [10.3.4. Interface Types (Dynamic Dispatch)](#1034-interface-types-dynamic-dispatch)
        *   [10.3.5. Selecting Implementations (`using`)](#1035-selecting-implementations-using)
        *   [10.3.6. Implementations Captured by Values](#1036-implementations-captured-by-values)
11. [Error Handling](#11-error-handling)
    *   [11.1. Explicit `return` Statement](#111-explicit-return-statement)
    *   [11.2. Option/Result Types and Operators (`?Type`, `!Type`, `!`, `else`)](#112-optionresult-types-and-operators-type-type--else)
        *   [11.2.1. Core Types (`?Type`, `!Type`)](#1121-core-types-type-type)
        *   [11.2.2. Propagation (`!`)](#1122-propagation-)
        *   [11.2.3. Unwrap or Raise (`!!`)](#1123-unwrap-or-raise-)
        *   [11.2.4. Handling (`or {}`)](#1124-handling-or-)
    *   [11.3. Exceptions (`raise` / `rescue`)](#113-exceptions-raise--rescue)
        *   [11.3.1. Raising Exceptions (`raise`)](#1131-raising-exceptions-raise)
        *   [11.3.2. Rescuing Exceptions (`rescue`)](#1132-rescuing-exceptions-rescue)
        *   [11.3.3. Runtime Exceptions (no panic abstraction)](#1133-runtime-exceptions-no-panic-abstraction)
12. [Concurrency](#12-concurrency)
    *   [12.1. Concurrency Model Overview](#121-concurrency-model-overview)
    *   [12.2. Asynchronous Execution (`spawn`)](#122-asynchronous-execution-spawn)
        *   [12.2.1. Syntax](#1221-syntax)
        *   [12.2.2. Semantics](#1222-semantics)
        *   [12.2.3. The `Future T` Interface](#1223-the-future-t-interface)
        *   [12.2.4. Runtime Helpers](#1224-runtime-helpers)
    *   [12.3. Tasks Are Ordinary Values](#123-tasks-are-ordinary-values)
    *   [12.4. Scheduling and Blocking](#124-scheduling-and-blocking)
    *   [12.5. Synchronization Primitives (Crystal-style APIs, Go semantics)](#125-synchronization-primitives-crystal-style-apis-go-semantics)
    *   [12.6. `await` and the `Awaitable` Protocol](#126-await-and-the-awaitable-protocol)
    *   [12.7. Channel and Mutex Error Types](#127-channel-and-mutex-error-types)
13. [Packages and Modules](#13-packages-and-modules)
    *   [13.1. Package Naming and Structure](#131-package-naming-and-structure)
    *   [13.2. Package Configuration (`package.yml`)](#132-package-configuration-packageyml)
    *   [13.3. Package Declaration in Source Files](#133-package-declaration-in-source-files)
    *   [13.4. Importing Packages (`import`)](#134-importing-packages-import)
    *   [13.5. Visibility and Exports (`private`)](#135-visibility-and-exports-private)
14. [Standard Library Protocols](#14-standard-library-protocols)
15. [Program Entry Point](#15-program-entry-point)
16. [Host Interop (Target-Language Inline Code)](#16-host-interop-target-language-inline-code)
17. [Tooling: Testing Framework](#17-tooling-testing-framework)

## 1. Introduction

### 1.1. Core Philosophy & Goals
Able is a **hybrid functional and imperative** programming language designed with the following goals:
*   **Minimal & Expressive Syntax:** Strive for clarity and low syntactic noise while providing powerful features.
*   **Static & Strong Typing:** Ensure type safety at compile time with extensive **type inference**.
*   **Functional Features:** Support first-class functions, closures, algebraic data types (unions), pattern matching, and encourage immutability where practical.
*   **Imperative Flexibility:** Allow mutable state, side effects, looping constructs, and exception handling when needed.
*   **Memory Management:** Utilize **garbage collection**.
*   **Concurrency:** Provide lightweight, Go-inspired concurrency primitives.
*   **Pragmatism:** Blend theoretical concepts with practical usability.

### 1.2. Document Scope
This document specifies the syntax and semantics of the Able language core features as defined to date. It does not yet include a full standard library specification, detailed tooling requirements, or finalized definitions for all TBD items.

**Reading the examples.** Blocks with placeholders such as `Identifier [GenericArgs]` or `ExpressionList` show syntax, not programs; square brackets there mark optional parts. The other examples are Able code, mostly fragments: they use names that the text around them introduces, leave out imports of the standard library, write `...` for what does not matter, and show statements that belong in a function without the function. Lines marked `error` are refused on purpose.

## 2. Lexical Structure

Defines how raw text is converted into tokens.

*   **Character Set:** UTF-8 source files are recommended.
*   **Identifiers:** Start with a letter (`a-z`, `A-Z`) or underscore (`_`), followed by letters, digits (`0-9`), or underscores. Typically `[a-zA-Z_][a-zA-Z0-9_]*`. Identifiers are case-sensitive. Package/directory names mapping to identifiers treat hyphens (`-`) as underscores. The identifier `_` is reserved as the wildcard pattern (see Section [5.2.2](#522-wildcard-pattern-_)) and for unbound type parameters (see Section [4.4](#44-reserved-identifier-_-in-types)). The tokens `@` and `@n` (e.g., `@1`, `@2`, ...) are reserved for expression placeholders and cannot be used as identifiers.
*   **Keywords:** Reserved words that cannot be used as identifiers: `fn`, `struct`, `union`, `interface`, `impl`, `derive`, `methods`, `type`, `package`, `import`, `dynimport`, `using`, `extern`, `prelude`, `private`, `Self`, `do`, `return`, `if`, `elsif`, `else`, `or`, `while`, `for`, `in`, `match`, `case`, `as`, `breakpoint`, `break`, `raise`, `rescue`, `ensure`, `rethrow`, `spawn`, `nil`, `void`, `true`, `false`. `rule` and `each` are not reserved: they have a meaning only in a derive rule (§10.2.7). The name of a function, method or package may be a keyword, because after a dot nothing else can be meant: `regex.match(text)`, `a.union(b)`. Variables, parameters, fields and types may not (`match := 3` is a syntax error), and without the dot the word keeps its own meaning.
*   **Reserved Tokens (non-identifiers):** `@` and numbered placeholders `@n` (e.g., `@1`, `@2`, ...), used for expression placeholder lambdas.
*   **Operators:** Symbols with specific meanings (See Section [6.3](#63-operators)). Includes assignment/declaration operators `:=` and `=`.
*   **Literals:** Source code representations of fixed values (See Section [4.2](#42-primitive-types) and Section [6.1](#61-literals)).
*   **Comments:** Line comments start with `##` and continue to the end of the line. Block comments are not supported (see §6.9).
    ```able
    x := 1 ## Assign 1 to x (line comment)
    ```
*   **Whitespace:** Spaces, tabs, and form feeds are generally insignificant except for separating tokens.
*   **Newlines:** Significant as expression separators within blocks (See Section [3](#3-syntax-style--blocks)).
*   **Delimiters:** `()`, `{}`, `[]`, `<>`, `,`, `;`, `:`, `->`, `|`, `=`, `:=`, `.`, `...`, `..`, `_`, `` ` ``, `#`, `?`, `!`, `~`, `=>`, `|>`.

## 3. Syntax Style & Blocks

*   **General Feel:** A blend of ML-family (OCaml, F#) and Rust syntax influences.
*   **Code Blocks `{}`:** Curly braces group sequences of expressions in specific syntactic contexts:
    *   Function bodies (`fn ... { ... }`)
    *   Struct literals (`Point { ... }`)
    *   Lambda literals (`{ ... => ... }`)
    *   Control flow branches (`if ... { ... }`, `match ... { case => ... }`, `else { ... }` etc.)
    *   `methods`/`impl` bodies (`methods Type { ... }`)
    *   `do` blocks (`do { ... }`) (See Section [6.2](#62-block-expressions-do))
*   **Expression Separation:** Within blocks, expressions are evaluated sequentially. They are separated by **newlines** or optionally by **semicolons** (`;`). The last expression in a block determines its value unless otherwise specified (e.g., loops).
*   **Expression-Oriented:** Most constructs are expressions evaluating to a value (e.g., `if/elsif/else`, `match`, `breakpoint`, `rescue`, `do` blocks, assignment/declaration (`=`, `:=`)). Loops (`while`, `for`) evaluate to `void` on normal completion; a `break` can supply the loop's value.

## 4. Types

Able is statically and strongly typed.

### 4.1. Type System Fundamentals

A type is a name given to a set of values, and every value has an associated type. For example, `bool` is the name given to the set `{true, false}`, and since the value `true` is a member of the set `{true, false}`, it is of type `bool`. `TwoBitUnsignedInt` might be the type name we give to the set `{0, 1, 2, 3}`, such that `3` would be a value of type `TwoBitUnsignedInt`.

A type is denoted by a type expression. A type expression is a string. All types are parametric types, in that all types have zero or more type parameters.

Type parameters may be bound or unbound. A bound type parameter is a type parameter for which either a named type variable or a preexisting type name has been substituted. An unbound type parameter is a type parameter that is either unspecified or substituted by the placeholder type variable, denoted by `_`.

A type that has all its type parameters bound is called a concrete type. A type that has any of its type parameters unbound is called a polymorphic type, and a type expression that represents a polymorphic type is called a type constructor.

#### 4.1.1. Types and Values

*   **Value:** Any piece of data that can be computed and manipulated within the Able language (e.g., the number `42`, the string `"hello"`, the boolean `true`, an instance of a `struct`).
*   **Type:** A type is a named classification representing a set of possible values. Every value in Able has a specific, well-defined type.
    *   Example: The type `bool` represents the set of values `{true, false}`. The value `true` has type `bool`.
    *   Example: If `struct Point { x: f64, y: f64 }` is defined, then `Point` is a type representing the set of all possible point structures with `f64` fields `x` and `y`. An instance `Point { x: 1.0, y: 0.0 }` has type `Point`.

#### 4.1.2. Type Expressions

A type expression is the syntactic representation used in the Able source code to denote a type.

*   **Syntax:** Type expressions are composed of:
*   **Type Names:** Identifiers that name a type (e.g., `i32`, `String`, `bool`, `Array`, `Point`, `Option`).
    *   **Type Arguments:** Other type expressions provided as parameters to a type name (e.g., `i32` in `Array i32`). Arguments are space-delimited.
*   **Parentheses:** Used for grouping type sub-expressions to control application order (e.g., `Map String (Array i32)`).
    *   **Nullable Shorthand:** `?TypeName` (desugars to a union `nil | TypeName`). See Section [4.6.2](#462-nullable-type-shorthand-).
    *   **Result Shorthand:** `!TypeName` (desugars to a union `Error | TypeName`). See Section [11.2.1](#1121-core-types-type-type).
    *   **Function Type Syntax:** `(ArgType1, ArgType2, ...) -> ReturnType`. See Section [7](#7-functions).
    *   **Wildcard Placeholder:** `_` used to explicitly denote an unbound type parameter. See Section [4.4](#44-reserved-identifier-_-in-types).

#### 4.1.3. Parametric Nature of Types

*   **Universally Parametric:** Conceptually, *all* types in Able are parametric, meaning they have zero or more type parameters associated with their definition.
    *   A primitive type like `i32` has zero type parameters.
    *   A generic type like `Array` (as defined) intrinsically has one type parameter (the element type).
    *   A generic type like `Map` intrinsically has two type parameters (key and value types).
*   **Type Parameters:** These act as placeholders in a type's definition that can be filled in (bound) with specific types (arguments) when the type is used.

#### 4.1.4. Parameter Binding, Polymorphism, and Type Constructors

*   **Bound Type Parameter:** A type parameter is considered **bound** when a specific type (which could be a concrete type, a type variable from an enclosing scope, or another type constructor) is provided as an argument for it.
    *   In `Array i32`, the single type parameter of `Array` is bound to the concrete type `i32`.
    *   In `Map String User`, the two type parameters of `Map` are bound to `String` and `User`.
    *   In `struct Foo T { value: T }`, within the scope of `Foo`, `T` is a type variable acting as a bound parameter.
*   **Unbound Type Parameter:** A type parameter is considered **unbound** if:
    *   An argument for it is not specified.
    *   The wildcard placeholder `_` is explicitly used in its position. See Section [4.4](#44-reserved-identifier-_-in-types).
*   **Concrete Type:** A type expression denotes a **concrete type** if *all* of its inherent type parameters (and those of any nested types) are bound to specific types or type variables. Values can only have concrete types.
    *   Examples: `i32`, `String`, `Array bool`, `Map String (Array i32)`, `Point`, `?String`.
*   **Polymorphic Type / Type Constructor:** A type expression denotes a **polymorphic type** (or acts as a **type constructor**) if it has one or more unbound type parameters. Type constructors are compile-time expressions, never runtime values. V12 permits them only in type-constructor aliases, explicit interface self patterns, the matching implementation targets described in §§4.1.7 and 10.2.3, and as the arguments of constructor parameters (§7.1.6). They are not arguments of ordinary type parameters. Interface-typed existentials such as `Display` are concrete runtime types; `Display _` (an interface with an unbound parameter) is not a concrete type unless all its parameters are bound. When using interface names in type positions (existential/dynamic types), all interface type parameters must be fully bound. For example, `Display` is valid, `Display String` (if parameterized) is valid, but `Mappable _` is not a valid type and cannot appear in type positions.
    *   Examples:
        *   `Array` (parameter is unspecified) - represents the "Array-ness" ready to accept an element type.
        *   `Array _` (parameter explicitly unbound) - same as above.
        *   `Map String` (second parameter unspecified) - represents a map constructor fixed to `String` keys, awaiting a value type. Equivalent to `Map String _`.
        *   `Map _ bool` (first parameter unbound) - represents a map constructor fixed to `bool` values, awaiting a key type.
        *   `Map` (both parameters unspecified) - represents the map constructor itself. Equivalent to `Map _ _`.
        *   `?` (type-level operator) denotes the nullable constructor mapping `T` to `nil | T`; it is not a standalone type.


    Value positions require concrete types (no unbound parameters):

    - A parameter, variable, field, or return type annotation must be a concrete type. Using a type constructor with unbound parameters (e.g., `Array`, `Map String _`, `Mappable _`) in a value position is invalid.
    - Instead, make the function/definition generic and bind the parameters via type variables.

    ```able
    ## VALID (generic binds the element type)
    fn len<T>(xs: Array T) -> i64 { ... }

    ## INVALID (unbound element type in value position)
    ## fn bad(x: Array) -> i64 { ... }

    ## VALID (map with generic value type)
    fn keys<V>(m: Map String V) -> Array String { ... }
    ```

    - Call-site inference binds generic parameters from arguments/results; annotations that leave parameters unbound are rejected. This reconciles the rule “values can only have concrete types” with convenient polymorphism at call sites.

    Interface/existential use must be fully bound in type positions:

    - Using an interface name as a type denotes a dynamic/existential type and must be fully bound with all its own parameters (if any). `Display` (no params) and `Display String` (if parameterized) are valid types; `Mappable _` is not.

#### 4.1.5. Type Constraints

Type constraints restrict the types that can be used for a generic type parameter. They ensure that a given type implements one or more specified interfaces.

*   **Syntax:**
    *   `TypeParameter : Interface1` (Requires `TypeParameter` to implement `Interface1`)
    *   `TypeParameter : Interface1 + Interface2 + ...` (Requires implementation of all listed interfaces)
*   **Usage Locations:**
    1.  **Generic Parameter Lists:** Directly within angle brackets `< >` (if used) or space-delimited lists for function, struct, interface, or impl definitions.

        > **Delimiter Rules for Generic Parameters**
        >
        > - When generic parameters are enclosed in angle brackets `<...>`, **parameters must be comma-delimited**.
        >   **Example:** `<A, B, C>`, `<T: Display, U: Clone>`
        >
        > - When generic parameters are specified **without** angle brackets (such as in type applications, struct or union declarations, or interface headers), **parameters are space-delimited**.
        >   **Example:** `Array i32`, `Map String User`, `struct Pair T U`, `interface Mappable K V`
        >
        > - Constraints on parameters can be specified inline (e.g., `T: Display`) or in a `where` clause, regardless of delimiter style.
        ```able
        fn process<T: Display>(item: T) { ... }
        struct Container T: Numeric + Clone { data: T }
        impl<T: Debug> Display for MyType T { ... }
        ```
    2.  **`where` Clauses:** As an alternative or addition to inline constraints, a `where` clause can be placed after the parameter list (for functions) or the type/interface declaration (for structs, interfaces, impls) to specify constraints. This is often preferred for readability with multiple or complex constraints.
        ```able
        ## Function with where clause
        fn complex_fn<A, B, C>(a: A, b: B) -> C
          where A: Hash, B: Display, C: Default + Cmp B {
          ## ... function body ...
        }

        ## Struct with where clause
        struct ConstrainedContainer K V
          where K: Hash + Eq, V: Clone {
          key: K,
          value: V
        }

        ## Interface with where clause
        interface AdvancedMappable A for M _
          where M: Iterable A {
          ## ... signatures ...
        }

        ## Implementation with where clause
        impl<T> Display for MyType T
          where T: Numeric + Default {
          ## ... implementation ...
        }
        ```

*   **Constructor parameters:** A parameter declared as `F _` (§7.1.6) is bounded by interfaces for constructors, and the bound leaves out the parameters that stand for the open places: `where F: Functor` for `interface Functor A for F _`. A bound may also be on an application of it: `where F i64: Display`.

*   **Types made with a parameter:** In a function or method, the bound may be on a type that mentions a type parameter: `fn show_all<T>(xs: Array T) -> String where Array T: Display { xs.to_string() }`. Each call proves it for its own `T`, whichever implementation provides it: `Array T` may have one where `T` has none. In the body, a value of that very type has the methods of the bound; the bound says nothing about `T` alone. A struct, a `methods` block and an implementation take such a bound as well: `struct Shelf T where Array T: Display { items: Array T }` may be named only with arguments that meet it, and its methods may rely on it (§4.5.1).

*   **Semantics:** The compiler enforces these constraints regardless of whether they are defined inline or in a `where` clause. If a type argument provided for a constrained parameter does not implement the required interface(s), a compile-time error occurs. Constraints allow the code within the generic scope to safely use the methods defined by the required interfaces on values of the constrained type parameter.

#### 4.1.6. Subtyping and Inference (clarifications)

- There is no general structural subtyping in Able. Interface implementations do not create a static subtyping lattice. Instead, use:
  - Algebraic unions for disjunction of alternatives.
  - Existential/interface types for dynamic dispatch views.
- Type argument inference is rank-1 and local to one function, method, or
  struct-literal call. It unifies the complete invariant argument shapes and
  then the expected result shape. If the result would not fit the expected
  type, inference is repeated with the expected shape first and the arguments
  are converted into the resulting parameter types (§7.1.4, "Widening to the
  expected type"); parameters stay invariant either way. When the expected result is an interface type
  and the call produces a different nominal type, the expected shape is reached
  through the single implementation that the resulting upcast selects
  (§7.1.4, §10.3.4); this does not make implementations a subtyping relation.
  It neither generalizes a local value binding
  nor infers a type parameter's kind from an application such as `F T`, except
  where a function applies its own parameter (§7.1.6).
- Every ordinary type parameter has value-type kind: after substitution it
  denotes one fully bound type. All call-site type arguments must therefore
  resolve to concrete types. Where inference cannot bind every parameter,
  specify concrete arguments explicitly, e.g., `identity<i64>(0)`, or reject
  the call.
- Higher-rank and impredicative inference are not part of v12. A polymorphic
  callable may be introduced only by an explicitly generic function or
  anonymous-function declaration; an unannotated local lambda remains
  monomorphic as specified in §7.2.2.

#### 4.1.7. Variance, Coercion, and Higher-Kinded Types (minimal rules)

- Variance:
  - All type parameters are invariant in v12. V12 provides no syntax for declaring covariance or contravariance, so no type can opt out of invariance. A conversion valid for `A` to `B` does not imply a conversion from `F A` to `F B`; this includes stdlib containers (`Array T` is invariant in `T`). Function types are invariant in the same way: an `Array (i64 -> i64)` is not an `Array (i64 -> !i64)`. A function *value* converts to another function type under §7.2.4, which makes a new function.
- Coercion:
  - There is no implicit subtyping-based coercion. Coercions occur only via explicit constructors/conversions, upcasts into a union, or upcasts of a concrete value into an interface type (§10.3.4). Numeric widening follows operator rules in §6.3.2; no silent narrowing.
  - Discard to `void` applies only where the expected type is exactly `void`: the expression is evaluated and its value dropped. A union that contains `void` does not discard, except the value of an assignment that ends a body (below). A value is upcast into a union only when it fits one of the members as it is, so a value that fits no member is a type error rather than becoming `void`:
    ```able
    fn log_it() -> void { 42 }             ## valid: 42 is discarded
    fn done() -> !void { void }            ## valid: success
    fn fail() -> !void { MyError {} }      ## valid: an Error stays an Error
    fn label() -> (String | void) { "x" }  ## valid: fits String
    fn bad() -> (String | void) { 42 }     ## error: 42 fits neither member
    ```
  - An assignment or declaration may end the body of a function or lambda whose result is a union with `void`, such as `!void` or `?void`, also as the end of a branch, a `match` clause, a `rescue` clause or an inner block that gives the body's value. When the assigned value fits no other member, it is dropped and the body completes with `void`. A value that fits another member is the result, as for any expression, and one of whose alternatives only some fit is a type error. A value of a type parameter's type fits a member only if every type the parameter may stand for does. Only assignments are treated this way: a call or any other expression there must fit a member.
    ```able
    fn put(xs: Array i64) -> !void { xs[0] = 7 }             ## void
    fn rename(u: User, name: String, really: bool) -> !void {
      if really { u.name = name }                            ## void either way
    }
    fn keep(last: Slot, e: IOError) -> !void { last.error = e }  ## the Error: it fits
    fn bad_pop(xs: Array i64) -> !void { xs.pop() }          ## error: ?i64 fits no member
    ```
    The error of an indexed assignment that fails (§14.1.1) is the result when the union can hold any `Error`: `put([])` returns the `IndexError`. In a function that returns `?void` or `BadName | void` it is raised, as after an assignment in the middle of a body.
- HKTs (type constructors as parameters):
  - V12 has two higher-kinded forms. A function or method may declare a
    constructor parameter, `fn add_one<F _>(x: F i32) -> F i32`, or show it by
    its use alone (§7.1.6).
    An interface may have an explicit self pattern such as
    `for M _` (or a multi-parameter pattern containing additional `_`
    positions). The pattern binds `M` as a compile-time constructor within
    that interface. `Self A` and `M A` may appear in its signatures, defaults,
    constraints, and matching implementation validation.
  - An implementation supplies the constructor through its bare target, as in
    `impl Mappable A for Array`. Selection from a concrete receiver fixes that
    constructor before a call is lowered. No constructor is carried at
    runtime.
  - A type alias may contain `_` and thereby name a compile-time constructor.
    Such an alias is not a valid parameter, field, local, or return annotation
    until every parameter is bound. A parameterized alias such as
    `type Items T = Array T` is the ordinary way to produce concrete alias
    applications.
  - A parameter that a signature uses as a type of its own (`x: T`) cannot be
    applied in it as well (`T i32`), and a bare or partially applied
    constructor cannot be passed for it. V12 has no first-class constructor
    values, constructor-valued fields, constructor parameters that take
    constructors themselves (`<F (_ _)>`), or runtime constructor
    dictionaries.
  - The only erased `_` value signatures are explicit host `extern`/kernel
    ABI declarations. They mark a deliberate dynamic host boundary and do not
    extend the source-language HKT system.

### 4.2. Primitive Types

| Type     | Description                                   | Literal Examples                    | Notes                                           |
| :------- | :-------------------------------------------- | :---------------------------------- | :---------------------------------------------- |
| `i8`     | 8-bit signed integer (-128 to 127)            | `-128`, `0`, `10`, `127_i8`         |                                                 |
| `i16`    | 16-bit signed integer (-32,768 to 32,767)       | `-32768`, `1000`, `32767_i16`        |                                                 |
| `i32`    | 32-bit signed integer (-2³¹ to 2³¹-1)           | `-2_147_483_648`, `0`, `42_i32`      | Default type for integer literals.              |
| `i64`    | 64-bit signed integer (-2⁶³ to 2⁶³-1)           | `-9_223_..._i64`, `1_000_000_000_i64`| Underscores `_` allowed for readability.        |
| `i128`   | 128-bit signed integer (-2¹²⁷ to 2¹²⁷-1)      | `-170_..._i128`, `0_i128`, `170_..._i128`|                                                 |
| `u8`     | 8-bit unsigned integer (0 to 255)             | `0`, `10_u8`, `255_u8`              |                                                 |
| `u16`    | 16-bit unsigned integer (0 to 65,535)           | `0_u16`, `1000`, `65535_u16`        |                                                 |
| `u32`    | 32-bit unsigned integer (0 to 2³²-1)            | `0`, `4_294_967_295_u32`            | Underscores `_` allowed for readability.        |
| `u64`    | 64-bit unsigned integer (0 to 2⁶⁴-1)            | `0_u64`, `18_446_..._u64`           |                                                 |
| `u128`   | 128-bit unsigned integer (0 to 2¹²⁸-1)          | `0`, `340_..._u128`                 |                                                 |
| `f32`    | 32-bit float (IEEE 754 single-precision)      | `3.14_f32`, `-0.5_f32`, `1e-10_f32`, `2.0_f32` | Suffix `_f32`.                                  |
| `f64`    | 64-bit float (IEEE 754 double-precision)      | `3.14159`, `-0.001`, `1e-10`, `2.0`  | Default type for float literals. Suffix `_f64` optional if default. |
| `String` | Immutable sequence of Unicode chars (UTF-8) | `"hello"`, `""`, `` `interp ${val}` `` | Double quotes or backticks (interpolation). String literals evaluate to `String` directly.      |
| `bool`   | Boolean logical values                        | `true`, `false`                     |                                                 |
| `char`   | Single Unicode code point        | `'a'`, `'π'`, `'💡'`, `'\n'`, `'\u{1F604}'` | Single quotes. Supports escape sequences.       |
| `nil`    | Singleton type representing **absence of data**. | `nil`                               | **Type and value are both `nil` (lowercase)**. Often used with `?Type`. Falsy, as only `false` is besides (§6.11). |
| `void`   | Singleton unit type with exactly one value.   | `void`                              | Represents successful completion without data. Distinct from `nil`. Truthy. Where the expected type is exactly `void`, any expression may be implicitly coerced to it; the produced value is discarded (§4.1.7). |

*(See Section [6.1](#61-literals) for detailed literal syntax.)*

> **Single `String` type + naming rules**
>
> Able exposes exactly one textual type: `String`. String literals evaluate to `String` directly, and the standard library methods described in §6.12.1 live on that same type. Naming follows a simple rule: lowercase is reserved for scalar primitives (`bool`, numeric widths, `char`, `nil`, `void`); every other built-in/nominal type uses PascalCase (`String`, `Array`, `Result`, `Error`, `Range`, etc.). Older material may show lowercase `string`; treat it only as a historical alias for `String`.

#### 4.2.1. Opaque Host Handles

Able includes opaque host-handle primitives used by the IO/OS/process stdlib:
`IoHandle` and `ProcHandle`. These values wrap host runtime objects (file
handles, processes, sockets, etc.) and are **not** inspectable from Able code.
They are only constructible by host externs or stdlib helpers and are distinct
from the concurrency `Future` handle in §12 (which represents an Able async task).

Semantics:
- Equality/inequality use **identity** (two handles are equal iff they wrap the
  same host object).
- Hashing uses an identity hash suitable for hash maps/sets.
- Display produces a placeholder string (e.g., `<IoHandle>`); no internal
  details are exposed.
- Ordering comparisons (`<`, `>`, `<=`, `>=`) are invalid and raise.
- Handles are not serializable.
- `Clone` and `Default` are not provided: a file or a process cannot be copied.

### 4.3. Type Expression Syntax Details

*   **Simple:** `i32`, `String`, `MyStruct`
*   **Generic Application:** `Array i32`, `Map String User` (space-delimited arguments)
*   **Grouping:** `Map String (Array i32)` (parentheses control application order)
*   **Function:** `(i32, String) -> bool`
*   **Nullable Shorthand:** `?String` (Syntactic sugar for `nil | String`, see Section [4.6.2](#462-nullable-type-shorthand-))
*   **Result Shorthand:** `!String` (Syntactic sugar for `Error | String`, see Section [11.2.1](#1121-core-types-type-type))
*   **Wildcard:** `_` denotes an unbound parameter (e.g., `Map String _`).

### 4.4. Reserved Identifier (`_`) in Types

The underscore `_` can be used in type expressions to explicitly denote an unbound type parameter, contributing to forming a polymorphic type / type constructor. Example: `Map String _`.

### 4.5. Structs

Structs aggregate named or positional data fields into a single type. Able supports three kinds of struct definitions: singleton, named-field, and positional-field. A single struct definition must be exclusively one kind. All fields are mutable.

Note on immutability: The language does not provide `const`/`immutable` qualifiers for bindings or fields. Immutability is achieved by design (e.g., exposing no mutators, returning new values) or by using library-provided persistent data structures. Projects may adopt conventions enforcing single-assignment or immutable APIs; the core language does not enforce it.

#### 4.5.4. Immutability Patterns (Guidance)

- Prefer API designs that avoid in-place mutation. Provide “with-” style constructors that copy and override selected fields:
  ```able
  Address { ...base, zip: "90210" }
  ```
- Expose read-only accessors and avoid exporting mutators; keep mutating helpers internal.
- Offer persistent data structures in stdlib for common types (e.g., vectors/maps) and document their semantics.
- Use builders for complex construction, then hand out values with no mutators.
- Concurrency: prefer sharing immutable data across tasks to avoid coordination costs; if mutation is required, use `Mutex` or channels (§12.5).

#### 4.5.1. Singleton Structs

Represent types with exactly one value, identical to the type name itself. Useful for simple enumeration variants or tags.

##### Declaration
```able
struct Identifier
```
*(Optionally `struct Identifier {}`)*

-   **`Identifier`**: Names the type and its unique value (e.g., `Red`, `EOF`, `Success`).

##### Instantiation & Usage
Use the identifier directly as the value.
```able
status = Success
color_val: Color = Red ## Assuming 'union Color = Red | ...'
```
Matched using the identifier in patterns: `case Red => ...`.

#### 4.5.2. Structs with Named Fields

Group data under named fields.

##### Declaration
```able
struct Identifier [GenericParamList] [where <ConstraintList>] {
  FieldName1: Type1,
  FieldName2: Type2
  FieldName3: Type3 ## Comma or newline separated, trailing comma ok
}
```
-   **`Identifier`**: Struct type name.
-   **`[GenericParamList]`**: Optional space-delimited generics (e.g., `T`, `K V: Display`). Constraints can be inline or in the `where` clause. When omitted, Able infers generic parameters from free type names of the short form (`T`, `K1`) appearing in the field types (see §7.1.5). For example, `struct Box { value: T }` implicitly declares `struct Box T { value: T }`.
-   **`[where <ConstraintList>]`**: Optional clause for specifying constraints on `GenericParamList`. The constraints must hold wherever the struct is named with concrete type arguments (`Sorted Person` is an error when `Sorted` requires `T: Ord` and `Person` does not implement it). Naming the struct with a type parameter in a function, method or struct signature implies the constraints inside that declaration (implied bounds); its callers must still satisfy them. A value of the struct keeps the implementations that satisfied these constraints where it was constructed (§10.3.6).
-   A named field may not share its name with a method of the struct's `methods` blocks; an interface method may have a field's name (§9.4).
-   **`FieldName: Type`**: Defines a field with a unique name within the struct.

##### Instantiation
Use `{ FieldName: Value, ... }`. Order doesn't matter. All fields must be initialized. Field init shorthand `{ name }` is supported.
```able
Identifier [GenericArgs] { Field1: Value1, Field2: Value2, ... }
## GenericArgs space-delimited if explicit, often inferred.
p = Point { x: 1.0, y: 2.0 }
username = "Alice" ## Assume username exists
u = User { id: 101, username, is_active: true } ## Shorthand
```

##### Field Access
Dot notation: `instance.FieldName`.
```able
x_coord = p.x
```

##### Functional Update
Create a new instance based on other instances using spread syntax. The literal always produces a *fresh* struct; no source value is mutated.

```able
StructType { ...Source1, ...Source2, FieldOverride: NewValue, ... }
addr = Address { ...base_addr, zip: "90210" }
```

Semantics:

1.  **Named structs only:** Functional update applies exclusively to named-field structs. Positional structs raise `"Functional update only supported for named structs"` if `...` appears inside the literal.
2.  **Type compatibility:** Every spread expression must evaluate to the *same struct type* (after substituting concrete type arguments) as the literal being constructed. For generics, both the literal and the spread sources must share identical type arguments after inference; otherwise evaluation raises `"Functional update source must be same struct type"`.
    ```able
    struct Point T { x: T, y: T }
    p_i32: Point i32 := Point { x: 1, y: 2 }
    origin_f64: Point f64 := Point { x: 0.0, y: 0.0 }
    n: i32 := 5

    Point { ...p_i32, x: 10 }       ## OK (T inferred as i32)
    Point { ...origin_f64, x: 5 }   ## OK: the literal 5 adopts f64 (§6.1.1), so x is 5.0
    Point { ...origin_f64, x: n }   ## Error: mismatched type arguments, n is an i32
    ```
3.  **Evaluation order:** Entries evaluate left-to-right. Each spread expression runs once and copies its fields into the accumulating result before later spreads/overrides run. Field expressions (`field: expr`) evaluate after all earlier spreads in the literal body.
4.  **Overwrite rules:** Later sources overwrite earlier sources field-by-field. Explicit field clauses (including shorthand `field`) override whatever value the same field had from prior spreads.
5.  **Partial spreads:** There is no syntax to spread a subset of fields; each `...Source` copies every field defined on the struct. To drop a field, simply override it with a new value (including `nil` where allowed).
6.  **Diagnostics:**
    - Spreading a non-struct or a struct of a different nominal type raises `"Functional update source must be same struct type"`.
    - Using `...` in a positional struct literal raises `"Functional update only supported for named structs"`.
    - Missing required fields after all spreads/overrides are processed raise the same diagnostics as ordinary struct literals.
7.  **Immutability guarantee:** Since updates allocate a fresh struct, later mutation of the new value does not affect the sources. This mirrors record-update semantics in other languages and keeps aliasing predictable.
8.  **Compile-time enforcement:** Static checkers are encouraged to verify type compatibility and redundant spreads, but the runtime rules above are the authoritative behaviour.

Example combining multiple spreads and overrides:

```able
struct Address {
  line1: String,
  line2: ?String,
  city: String,
  state: String,
  zip: String
}

home := Address {
  line1: "123 Able St",
  line2: nil,
  city: "San Mateo",
  state: "CA",
  zip: "94401"
}

shipment := Address {
  ...home,
  line2: "Attn: Receiving",
  zip: "94070",
  ...overrides   ## later overrides win
}
```
`shipment` copies every field from `home`, adjusts two of them, then applies whatever entries `overrides` supplies. None of the source structs are mutated.

##### Field Mutation
Modify fields in-place using assignment (`=`). Requires the binding (`instance`) to be mutable.
```able
instance.FieldName = NewValue
p.x = p.x + 10.0
```

#### 4.5.3. Structs with Positional Fields (Named Tuples)

Define fields by their position and type. Accessed by index.

##### Declaration
```able
struct Identifier [GenericParamList] [where <ConstraintList>] {
  Type1,
  Type2
  Type3 ## Comma or newline separated, trailing comma ok
}
```
-   **`Identifier`**: Struct type name (e.g., `IntPair`, `Coord3D`).
-   **`[GenericParamList]`**: Optional space-delimited generics. Constraints can be inline or in the `where` clause. Free type names of the short form (`T`, `K1`) inside the field list implicitly become generic parameters when no list is provided (see §7.1.5).
-   **`[where <ConstraintList>]`**: Optional clause for specifying constraints on `GenericParamList`.
-   **`Type`**: Defines a field by its type at a specific zero-based position.

##### Instantiation
Use `{ Value1, Value2, ... }`. Values must be provided in the defined order. All fields must be initialized.
```able
Identifier [GenericArgs] { Value1, Value2, ... }
pair = IntPair { 10, 20 }
```

##### Field Access
Dot notation with zero-based integer index: `instance.Index`.
```able
first = pair.0 ## Accesses 10
second = pair.1 ## Accesses 20
```
Compile-time error preferred for invalid literal indices. Runtime error otherwise.
-   The number of values supplied in a positional literal must match the field count. Otherwise evaluation raises `"Struct 'Identifier' expects N fields, got M"`.

##### Functional Update
Not supported via `...Source` syntax for positional structs. Create new instances explicitly.

##### Field Mutation
Modify fields in-place using indexed assignment (`=`). Requires the binding (`instance`) to be mutable.
```able
instance.Index = NewValue
pair.0 = pair.0 + 5
```

### 4.6. Union Types (Sum Types / ADTs)

Represent values that can be one of several different types (variants). Essential for modeling alternatives (e.g., success/error, presence/absence, different kinds of related data).

#### 4.6.1. Union Declaration

Define a new type as a composition of existing variant types using `|`. The order of variants in the definition (`A | B` vs `B | A`) is not semantically significant for type checking. Implementations may choose any internal representation; authors should not rely on variant position. For readability the spec adopts the conventional order `FailureVariant | SuccessVariant` where applicable (e.g., `nil | T`, `Error | T`). Operators such as propagation (`!`) are defined by the presence of specific failure variants (`nil` for `Option`, a value implementing `Error` for `Result`), not by their position in the union.

##### Syntax
```able
union UnionTypeName [GenericParamList] = VariantType1 | VariantType2 | ... | VariantTypeN
```
-   **`union`**: Keyword.
-   **`UnionTypeName`**: The name of the new union type being defined.
-   **`[GenericParamList]`**: Optional space-delimited generic parameters applicable to the union itself.
-   **`=`**: Separator.
-   **`VariantType1 | VariantType2 | ...`**: List of one or more variant types separated by `|`.
    -   Each `VariantType` must be a pre-defined, valid type name (e.g., primitive, struct, another union, generic type application, or interface type).
    -   A union may contain itself inside another type, as JSON does: `union Json = i32 | Array Json`. Containing itself directly, or through other unions only, is a compile-time error (`union Loop = Loop | i32`): "a Loop is a Loop or a number" says nothing about its values.

##### Examples
```able
## Simple enumeration using singleton structs
struct Red; struct Green; struct Blue;
union Color = Red | Green | Blue

## Option type (direct)
union Option T = nil | T

## Result type (direct; uses interface type 'Error')
union Result T = Error | T

## Mixing types
union IntOrString = i32 | String

## Payload-bearing variants (named fields)
struct Circle { radius: f64 }
struct Rectangle { width: f64, height: f64 }
struct Triangle { a: f64, b: f64, c: f64 }
union Shape = Circle | Rectangle | Triangle
```

Note: Each `VariantType` in a union may be a concrete type (e.g., `i32`, `Point`), another union, a generic application (e.g., `Array i32`), or an interface type (e.g., `Error`, `Display`). Using an interface name as a variant denotes an existential value implementing that interface (dynamic dispatch). For example, `Result T = Error | T` is valid and corresponds to values that are either a concrete error type implementing `Error` or a success value of type `T`.

Interface variants: construction and matching

- Construction/upcast: When a union lists an interface like `Error`, any concrete value whose type implements that interface can be used directly; the upcast to the existential interface variant is implicit.

``` able
res1: !String = "ok"              ## success variant
res2: !String = IndexError { index: 5, length: 2 } ## implicitly upcasts to Error | String
```

- Matching/narrowing: Pattern matching can use typed patterns to narrow existential interface variants either to the interface itself or to specific concrete error types.

``` able
r: !i32 = some_op()
msg = r match {
  case n: i32       => `ok:${n}`,      ## success
  case e: Error     => e.message(),    ## interface-wide handler (open set)
}

msg2 = r match {
  case n: i32             => `ok:${n}`,
  case e: IndexError      => `bad index ${e.index}`,
  case _: Error           => "failed",  ## ensure coverage of other errors
}
```

#### 4.6.2. Nullable Type Shorthand (`?`)

Provides concise syntax for types that can be either a specific type or `nil`.

##### Syntax
```able
?Type
```
-   **`?`**: Prefix operator indicating nullability.
-   **`Type`**: Any valid type expression.

##### Equivalence
`?Type` is syntactic sugar for the union `nil | Type`. This follows the `FailureVariant | SuccessVariant` convention. The `?` operator applies only to type positions (it does not prefix expressions or constructors). A `?Type` value is assignable only where both `nil` and `Type` are (`?i64` fits `i32 | i64 | nil`, but `?i32` does not fit `i32`), and it cannot be an operand of any operator except the nil check and the member comparisons with `==` and `!=` (§14.1.5) and the truthiness operators `&&`, `||`, `!` (§6.3.2). Check it with a condition, `if age { age + 1 }` or `if age := user.age { age + 1 }` (§8.1.1 item 7), or take its value with `!` or `!!` (§11.2.2, §11.2.3), `or` (§11.2.4), `match` or `as` (§6.3.5).

##### Examples
```able
name: ?String = "Alice"
age: ?i32 = nil
maybe_user: ?User = find_user(id)
```

*(See Section [11.2.1](#1121-core-types-type-type) for `!Type` shorthand)*

#### 4.6.3. Constructing Union Values

Create a value of the union type by creating a value of one of its variant types.

```able
c: Color = Green

## Option (direct)
opt_val: Option i32 = 42
opt_nothing: Option i32 = nil

## Result values are directly either Error or T
## res_ok: Result String = "Data loaded"
## res_err: Result String = SomeConcreteError { details: "File not found" }

val: IntOrString = 100
val2: IntOrString = "hello"

## Several members could hold a number of another type: the narrowest member
## that holds all its values is taken, then the one of the same signedness
small := 5_i16
n: i32 | i64 = small      ## an i32
b: u32 | i32 = small      ## an i32

## Constructing payload-bearing variants
shape1: Shape = Circle { radius: 2.0 }
shape2: Shape = Rectangle { width: 3.0, height: 4.0 }
shape3: Shape = Triangle { a: 3.0, b: 4.0, c: 5.0 }
```

#### 4.6.4. Using Union Values

The primary way to interact with union values is via `match` expressions (See Section [8.1.2](#812-pattern-matching-expression-match)), which allow safely deconstructing the value based on its current variant.

```able
## Assuming struct F { deg: f64 }, struct C { deg: f64 }, struct K { deg: f64 }
## and union Temp = F | C | K
## temp: Temp = F { deg: 32.0 }
## desc = temp match {
##   case F { deg } => `Fahrenheit: ${deg}`,
##   case C { deg } => `Celsius: ${deg}`,
##   case K { deg } => `Kelvin: ${deg}`
## }

maybe_name: ?String = get_name_option()
display_name = maybe_name match {
  case s: String => s, ## Matches non-nil string
  case nil      => "Guest"
}

## Pattern matching on payload-bearing variants
shape_area = shape1 match {
  case Circle { radius } => 3.141592653589793 * radius * radius,
  case Rectangle { width, height } => width * height,
  case Triangle { a, b, c } => {
    s = (a + b + c) / 2.0
    (s * (s - a) * (s - b) * (s - c)).sqrt() ## Assume sqrt available
  }
}
```

What all members of a union can do needs no `match`: when each member implements `Area`, `shape.area()` calls the method of the member that is held, and the union satisfies `T: Area` (§10.2.8).

### 4.7. Type Aliases

Type aliases introduce a new identifier that stands for an existing type expression. They are purely compile-time substitutions: an alias does **not** define a fresh nominal type, allocate storage, or change runtime representation. Everywhere the alias appears, the compiler behaves exactly as if the aliased type expression had been written directly.

#### 4.7.1. Syntax

```able
type Identifier [GenericParamList] [where <ConstraintList>] = TypeExpression
```

-   **`type`**: Keyword introducing the alias. Aliases are declared at package scope alongside structs/unions/interfaces; local aliases inside functions/blocks are prohibited to keep the type namespace static and tooling-friendly.
-   **`Identifier`**: Name of the alias. Alias names share the type namespace with structs/unions/interfaces and must be unique within a module.
-   **`[GenericParamList]`**: Optional **space-delimited** generic parameters with inline constraints (same delimiter rules as §4.1.5). Angle-bracket syntax (`<T>`) is not permitted for aliases. A trailing `where` clause may express additional bounds.
-   **`TypeExpression`**: Any valid type expression (primitives, structs, unions, interface existentials, generic applications, shorthand such as `?T`/`!T`, other aliases, etc.). The right-hand side may reference earlier aliases so long as expansion terminates.

Examples:

```able
type UserID = u64
type Result T = Error | T
type MapOf K V = Map K V
type Either L R = L | R

import time
type Timestamp = time.Instant
```

#### 4.7.2. Generic Aliases & Substitution

-   Generic aliases behave like other generic type definitions: every use must ultimately bind all parameters (either explicitly or via inference) so the alias denotes a concrete type. Wildcards (`_`) follow the same rules described in §4.1.4.
-   Expansion is capture-avoiding and eager. When type checking encounters an alias name, it substitutes the right-hand side—plugging in any provided type arguments—before performing equality checks, constraint solving, or interface lookups. Consequently, `type UserID = u64` means `UserID` and `u64` are indistinguishable to the typechecker.
-   Because aliases are transparent, they cannot be used to work around coherence rules. Declaring both `impl Display for u64` and `impl Display for UserID` is a redeclaration error; both target the same underlying type.

#### 4.7.3. Scope, Visibility, and Imports

-   Aliases obey the module’s visibility/export mechanics (e.g., `pub type` in host scaffolding, explicit export lists, etc.). Importing a module brings its exported aliases into scope just like other types: `import net.http; request: http.Request = ...`.
-   Within a module, aliases participate in lexical scoping: once declared, they are visible throughout the remainder of the file. Re-declaring the same alias name in the same scope is an error; shadowing via nested modules is allowed but discouraged unless intentionally creating versioned namespaces.
-   Because aliases live in the type namespace, they do not interfere with value-level identifiers. `type Path = String` can coexist with `fn Path() -> Path` (though readability may suffer).
-   Importing aliases is **type-only**: `import pkg.{Alias}` (or `import pkg.{Alias::Local}`) makes the alias name available in type positions within the importing module, but does **not** create a runtime value binding. Renames apply only to the type namespace.

#### 4.7.4. Interaction with `methods`, `impl`, and Type-Based Features

-   `methods`/`impl` headers accept any type expression. If an alias appears there, it is expanded before registration. Attaching methods to an alias therefore attaches them to the underlying type:
    ```able
    type UserID = u64
    methods UserID {
      fn to_hex(self: UserID) -> String { self.format("0x%X") }
    }
    ## Equivalent to `methods u64 { ... }` and subject to the same restrictions on primitives.
    ```
-   Interface constraints, `where` clauses, and type inference treat aliases identically to their expansions. Diagnostics should mention both names when it improves clarity (e.g., “`UserID` (alias of `u64`) does not implement `Hash`”).
-   Aliases have no runtime identity, so they do not affect reflection metadata, host-language FFI bindings, or serialization schemas; exporters should emit the canonical underlying type.

#### 4.7.5. Recursion and Termination Rules

-   Alias resolution must terminate. Direct self-reference (`type Node = Node`) or mutually-recursive aliases without an intervening nominal type are rejected at compile time (`"Type alias expansion does not terminate"`).
-   Recursive data structures should be modeled with structs/unions and may then be wrapped by an alias for convenience:
    ```able
    struct ListNode T { value: T, next: ?ListNode T }
    type List T = ?ListNode T
    ```
    Here `List` is legal because the recursion flows through the nominal `ListNode` definition rather than the alias itself.

#### 4.7.6. Usage Examples

```able
type Milliseconds = u64
type Handler T = T -> void
type RequestResult = Result Response

fn set_timeout(duration: Milliseconds, cb: Handler void) {
  scheduler.schedule(duration, cb)
}

fn fetch(url: String) -> RequestResult {
  http.request(url)
}
```

`Milliseconds` is interchangeable with `u64`, but the alias documents intent and enables API-specific validation without inventing a new nominal type. The same applies to `RequestResult`, which is simply `Result Response` with a descriptive name.

## 5. Bindings, Assignment, and Destructuring

This section defines variable binding, assignment, and destructuring in Able. Able uses `=` and `:=` for binding identifiers within patterns to values. `=` primarily handles reassignment/mutation but implicitly declares bindings when no matching identifier exists; `:=` is the tool for explicitly declaring new bindings (and shadowing) while optionally reassigning existing names in the same pattern when at least one new name is introduced. Bindings are mutable by default.

### 5.0. Mutability Model

-   **Binding vs Value mutability:** There is a strong distinction between a binding (the name-to-location association) and the value bound to it. These are independent:
    -   Binding mutability (rebinding): By default, bindings may be reassigned; `=` can rebind an existing name to a new value; `:=` declares new bindings (and may reassign existing names in the same pattern when at least one new name is introduced).
    -   Value mutability (in-place mutation): Values are not assumed to be immutable. Unless a type or API is explicitly documented as immutable, values are generally mutable (e.g., struct fields, array elements, map entries) and can be changed in place.
-   **Reference semantics:** All Able values are references to heap-allocated objects (including structs, arrays, maps, user-defined aggregates). Mutating a value through one binding is observable through every other binding that aliases the same value. There is no implicit copy-on-write or value-type behaviour; APIs that need isolation must perform explicit `clone` operations or create fresh values.
-   **Important distinction:** Rebinding a name (e.g., `x = ...`) replaces which value the name refers to. Mutating a value (e.g., `x.field = ...`, `arr[i] = ...`) changes the underlying value itself. Even if you avoid rebinding `x`, mutating through `x` will update the value that any other aliasing references observe.
-   **Design note:** Favor immutable designs where appropriate by using types that expose no mutators or are explicitly documented as immutable. Projects may also adopt single-assignment discipline by policy; the language does not add per-binding mutability annotations.

Additional note: There is no `const` keyword and no per-field immutability modifier. Mutation control is expressed by API design and by choosing value vs. rebinding operations.

### 5.1. Operators (`:=`, `=`)

*   **Declaration (`:=`)**: `Pattern := Expression`
    *   Declares **new** mutable bindings in the **current** lexical scope for identifiers introduced by `Pattern` that do not already exist in the current scope, and
    *   Reassigns identifiers in `Pattern` that already exist in the current scope.
    *   At least one identifier in the `Pattern` must be new to the current scope; otherwise, it is a compile-time error ("no new bindings on left side of :=").
    *   This is the **required** operator for **shadowing**: if an identifier introduced by `Pattern` has the same name as a binding in an *outer* scope but not in the current scope, `:=` creates a new, distinct binding in the current scope that shadows the outer one.
    *   Parameters, the variable of a `for` loop and the names a `match` clause binds belong to a scope around the body, so `:=` in the body may shadow them too. The expression on the right still means the outer binding, with its type:
        ```able
        fn label(name: i64 | String) -> String {
          name := name match { case n: i64 => `${n}`, case text: String => text }
          name                                       ## a String from here on
        }
        ```
    *   Example (Shadowing and update):
        ```able
        package_var := 10 ## Assume declared at package level

        fn my_func() {
          ## package_var is accessible here (value 10)
          package_var := 20  ## Declares NEW local binding 'package_var', shadows package-level one
          print(package_var)  ## prints 20 (local)

          ## '=' reassigns the innermost binding in scope. With a local 'package_var',
          ## this modifies the local, not the package-level binding.
          package_var = 30  ## Reassigns the local 'package_var'
        }
        my_func()
        print(package_var)  ## prints 10 (package-level was unaffected by local ':=')
        ```

*   **Assignment (`=`)**: `LHS = Expression`
    *   Performs **reassignment** of existing bindings or **mutation** of fields/elements. If no matching binding exists, it implicitly declares one in the current scope (see §5.3.1). Use `:=` when you need the compiler to enforce “this introduces a new binding” (e.g., for deliberate shadowing).
    *   **If `LHS` is an Identifier:**
        *   Able looks up the identifier in the current lexical scope chain. If found, the binding is reassigned.
        *   If no binding exists in any accessible scope, `=` allocates a new mutable binding in the current scope and assigns the RHS value.
        *   Attempting to assign to an immutable binding or a value imported as read-only is still an error.
    *   **If `LHS` is a Destructuring Pattern (e.g., `Point {x, y}`, `[a, b]`):**
        *   The pattern is matched atomically. For each identifier inside the pattern:
            - If a mutable binding exists (current or enclosing scope), it is reassigned.
            - If no binding exists, the identifier is declared in the current scope and then assigned.
        *   The pattern must be irrefutable unless the assignment has an `else` block (§5.4) or is a condition (§8.1.1). A match that fails in those forms leaves all bindings untouched.
    *   **If `LHS` is a Field/Index Access (`instance.field`, `array[index]`):**
        *   Performs **mutation** on the specified field or element, provided it's accessible and mutable. These forms never declare new bindings.
    *   It is a compile-time error if `LHS` attempts to reassign an immutable binding, mutate a non-existent field/index, or otherwise violates access checks. Implementations without a static checker must surface a runtime error instead of silently ignoring the assignment.
    *   Example (Implicit declaration vs. reassignment):
        ```able
        count = 1        ## No prior binding => declares `count` in the current scope
        count = count+1  ## Reassignment

        do {
          count = 5      ## Reassigns outer binding (no new local binding introduced)
          local_total = 0  ## Declares new binding because none existed
        }

        { acc, delta } = Step { acc: 10, delta: 5 }   ## struct Step { acc: i32, delta: i32 }
        ## Declares acc/delta if missing; otherwise reassigns them atomically
        ```

### 5.2. Patterns

Patterns are used on the left-hand side of `:=` (declaration) and `=` (assignment) to determine how the value from the `Expression` is deconstructed and which identifiers are bound or assigned to.

Pattern binding forms (named-field contexts) follow these rules (the same grammar applies in `:=` / `=` assignments and in `match` / `rescue` patterns):
- `::` is the **rename operator** for patterns. It never performs namespace traversal; use dot (`.`) for packages/static methods.
- `field` is shorthand for `field::field` (bind the field to a local of the same name).
- `field::binding` binds the field to the specified binding name.
- `field: Type` binds the field to a same-named local with a type annotation. `:` never renames.
- `field::binding: Type` combines a rename with a type annotation.
- `field: Literal` compares the field and binds nothing (§5.2.3).
- Any of the binding forms may be followed by a nested pattern to destructure the field value, e.g., `field::b: Address { street, city }` destructures the field value after binding/annotating `b`.

**Where patterns appear and what failure means.** Patterns appear in `match`/`rescue` clauses, on the left of `:=`/`=`, in `for` loops, and in the conditions of `if`, `elsif` and `while`. Relative to the static type of the value being matched, a pattern is *irrefutable* (it matches every value), *impossible* (it matches no value), or *refutable* (otherwise); §5.2.7 defines these.

- An impossible pattern is a compile-time error everywhere (§5.2.8).
- A refutable pattern is allowed only in a `match`/`rescue` clause, in an `if`/`elsif`/`while` condition (§8.1.1, §8.2.1), or in a declaration or assignment with an `else` block (§5.4). Elsewhere it is a compile-time error; narrow first with `as` (§6.3.5), a condition, or `match`.

Consequently a declaration, assignment or loop outside those forms never fails to match at run time.

#### 5.2.1. Identifier Pattern

The simplest pattern binds the entire result of the `Expression` to a single identifier.

*   **Syntax**: `Identifier`
*   **Usage (`:=`)**: Declares a new binding `Identifier`.
    ```able
    x := 42
    user_name := fetch_user_name()
    my_func := { a, b => a + b }
    ```
*   **Usage (`=`)**: Reassigns the nearest mutable binding if one exists; otherwise declares a new binding in the current scope before assigning. Use `:=` when you intend to shadow an outer binding and want the compiler to enforce “new binding required.”
    ```able
    x = 50      ## Reassigns existing x if present, otherwise declares it
    counter = 0 ## Declares `counter` if not already defined
    ```
*   **Usage in a clause** of `match`, `match?` or `rescue`: a name that names a singleton struct matches that value (`case Red =>`, §4.5.1), and the name of any other type matches the values of that type, as `_: Circle` does (§5.2.7); for a generic struct its type arguments are those of the value (`case Box =>`). Any other name is a variable, which matches every value. A variable of a clause starts with a small letter: a plain name that starts with a capital letter and names no type is an error, since it is nearly always a misspelled type. This holds for the elements of an array pattern as well. Names in `:=` and `=` (`RATE := 3`) and names inside a struct pattern are not concerned.
    ```able
    struct Red
    struct Green
    union Colour = Red | Green
    shape match { case Circle => "round", case _: Square => "square" }
    c match { case Red => "stop", case Gren => "go" }
        ## error: `Gren` names no type here; did you mean `Green`?
    n match { case x if x == RATE => "the rate", case _ => "another" }
        ## compares with the value of a variable
    ```

#### 5.1.1. Typed Declarations with `:`

You may annotate identifiers (or nested pattern bindings) with a type using `Identifier: Type` syntactic sugar alongside either operator:

-   `Identifier: Type := Expression`
-   `Identifier: Type = Expression`

In both cases the type annotation narrows what values may be bound, while the operator determines whether new bindings must be introduced (`:=`) or whether the runtime may fall back to reassigning/implicitly declaring (`=`).

Key rules:

1.  **Evaluation order:** The RHS of `:=` and `=` always evaluates first; `OP=` has the order of §5.3.1. Errors raised before binding mean no mutation/declaration occurs.
2.  **Type checking:** The annotation is a typed pattern (§5.2.7). When the value's static type is assignable to `Type` (widening, such as `i32` into `?i32`), the declaration is irrefutable. When no value of the static type can have `Type` (`y: String := 4`), it is a compile-time error. Otherwise it is refutable and follows §5.2: write `s := v as String`, `if s: String := v { ... }`, or `s: String := v else { ... }`.
3.  **Operator behavior:**
    -   `:=` enforces the “at least one new binding in the current scope” rule (§5.1). Typed names behave exactly like untyped names with the additional type assertion.
    -   `=` follows the rules described earlier: reuse an existing binding if present; otherwise implicitly declare one in the current scope. The annotation applies in either case, effectively declaring the static type when a new binding is created.
4.  **Shadowing & compatibility:** When reassigning through either operator, the annotated type must be compatible with the binding’s declared type. Attempting to narrow to an incompatible type is a compile-time error.
5.  **Patterns:** Typed fields inside destructuring patterns inherit these semantics. For example, `{ count: i64 := arr.size() }` declares `count` with type `i64`, while `{ count: i64 = arr.size() }` reassigns/declares depending on existing bindings.

Examples:

```able
total: i64 := 0          ## Declares `total` with type i64
total: i64 = total + 5   ## Reassigns after asserting the type stays i64

ratio: f64 = compute_ratio()  ## Declares if `ratio` was absent, otherwise reassigns

fn demo() {
  threshold: u32 := 10   ## Forces a new local binding, shadowing any outer one
  limit: u32 = threshold ## Reuses the just-declared binding
}
```

Typed destructuring remains governed by §5.2.7; the addition here simply clarifies that annotations work uniformly with both `:=` and `=` while respecting their respective binding rules.

#### 5.1.2. Types from Later Use

When an unannotated `name := Expr` declares a single identifier and the type of `Expr` leaves type arguments undetermined (`Array.new()`, `HashMap.new()`, `[]`, `#{}`, or a generic call whose type parameters neither its arguments nor its context fix), the missing arguments come from later uses of `name` in the same block, including nested blocks that do not redeclare it. A use is a method call on `name`, an index form on it, passing `name` as an argument, assigning it to a typed binding, returning it, or a later assignment `name = value`, which gives it the type of the value. A use of a field of `name` counts as well, and decides the type arguments of its struct: after `s := Stack { items: [] }`, `s.items.push(3)` makes `s` a `Stack i32`. So does giving either to a function without parameter types (§7.1.1): the uses in its body count as if they stood at the call, and so do those in a method without parameter types that is called on `name`. `name[k]` and `name[k] = v` count as the calls of `Index.get` and `IndexMut.set` they stand for (§14.1.1), for every type that implements these; `name[k] op= v` counts as assigning a value of the type of `v`, if the operator gives such a value for two of them. All such uses must agree. If no use determines an argument, or two uses disagree, it is a compile-time error that asks for an annotation. A use inside a lambda or a `spawn` body counts only if no use outside of them decides. Evaluation order is unchanged.

The numbers of an array or map literal made only of unsuffixed literals are open in the same way (§6.1.1): `xs := [1, 2]` takes its number type from the first of these uses that decides one its literals fit, and is an `Array i32` if there is none. After that its type is fixed, and a use that disagrees is an error that names the earlier one.

```able
counts := HashMap.new()            ## HashMap String i32
for w in words { counts.set(w, 1) }

ages := HashMap.new()              ## HashMap String i64
ages["Ada"] = 36_i64

xs := Array.new()
xs.push(3)                         ## xs: Array i32
xs.push("a")                       ## error: xs is Array i32 from the line above; annotate xs

ids := [1, 2]
ids.push(5_i64)                    ## ids: Array i64

found := []
if ready { found = ["a"] }         ## found: Array String

jobs := Channel.new(4)             ## Channel i32: no use outside the task decides
spawn { jobs.send(1) }
```

**Names that start as nil.** An unannotated `name := nil` declares a `?T`, where `T` is the type of the first value other than `nil` that is stored in `name` later, in the order of the source, also inside a lambda. (If that value is a `?T` itself, `name` has its type.) A number literal without a suffix decides only if no other stored value does (§6.1.1). If nothing is stored whose type is known, it is a compile-time error that asks for an annotation: `found: ?Item := nil`. As everywhere, later values must fit the type (§5.1.3).

```able
best := nil                        ## ?i32
for x in [3, 5, 1] { if best == nil || x > best { best = x } }

mixed := nil                       ## ?i32
mixed = 3
## mixed = "x"                     ## error; for both, write `mixed: i32 | String | nil := nil`
```

#### 5.1.3. Binding Types

A binding's type is fixed where it is declared: its annotation, or without one the static type of the value that declares it (the right side of `:=`, or of the `=` that implicitly declares it, §5.3.1), completed by §5.1.2 when type arguments are missing. Every later assignment to the binding must be assignable to that type, with the usual conversions (widening into a nullable type, a union, or a wider numeric type); otherwise it is a compile-time error. Assignments inside lambdas follow the same rule, so a binding has one type everywhere it is visible. To hold values of several types, annotate a union.

```able
count := 0                 ## i32: an unsuffixed literal's default type (§6.1.1)
count = 5
count = "3"                ## error: String is not assignable to i32

shape := Circle { r: 1 }   ## Circle
shape = Square { side: 2 } ## error
s: Shape := Circle { r: 1 }
s = Square { side: 2 }     ## OK

label := if c { 1 } else { "one" }   ## i32 | String
label = 2                            ## OK
```

A binding declared from an unsuffixed numeric literal, or a literal-only expression (§6.1.1), takes its type from its first later assignment or compound assignment with a numeric value the literal fits; without one it has the literal's default type. After that the type is fixed as above. The binding has this one type from its declaration on, also where it is read before that assignment:

```able
n := 0          ## pending: the literal decides nothing yet
n += 7_i64      ## n is i64 (0 fits i64)
n = "x"         ## error: n is i64

total := 0                      ## an i64 from here on, because of the last line
print(total)
total += 5_000_000_000_i64
```

An unannotated declaration from `nil` takes its type from what is stored in the name later (§5.1.2). A package variable cannot: write `found: ?Item := nil`.

Dynamic code (§6.10) is not statically checked: an unannotated binding there accepts any value, and assigning a value that does not fit an annotated binding or a struct field raises an error.

#### 5.1.4. Package Variables

A variable declared at package level is visible in the whole package, in every file, as functions and types are. Functions, methods, implementations, tests and lambdas may use it above its declaration:

```able
fn over(n: i64) -> bool { n > LIMIT }

LIMIT := 100_i64
```

**Which statement declares it.** The first `:=` with the name, or, if there is none, the first `=` with the name at package level (§5.3.1), unless the name is imported. An `=` in a function assigns the package variable wherever that is declared; it declares a local only if the package has no such name.

**Start-up.** The package-level statements of a package run once, from top to bottom, file by file in the order of the file names, after those of the packages it imports. A statement that reads or writes a later variable itself, outside every function, lambda and `spawn` body, is a compile-time error; so is a declaration that reads its own variable. A read inside a function that runs before the declaration raises an `Error` that names the variable. What such an early call assigns is replaced when the declaration runs.

```able
DOUBLE := RATE * 2                   ## compile-time error: RATE is declared below
START := first()                     ## raises: Undefined variable 'RATE'
fn first() -> i64 { RATE }
RATE := 5_i64
```

**Types.** The type comes from the declaration (§5.1.3), in which functions with an omitted return type (§7.1.1) may appear, and those may use other variables. A variable whose type depends on itself this way is a compile-time error that asks for an annotation:

```able
SEED := next()                       ## error: annotate SEED (SEED: i64 := next())
fn next() { SEED + 1 }
```

#### 5.2.2. Wildcard Pattern (`_`)

The wildcard `_` matches any value but does not bind it to any identifier. It's used to ignore parts of a value during destructuring.

*   **Syntax**: `_`
*   **Usage**: Primarily used *within* composite patterns (structs, arrays). Using `_` as the entire pattern (`_ = Expression`) is allowed and simply evaluates the expression, discarding its result.
*   **Example**:
    ```able
    { x: _, y } := get_point() ## Declare y, ignore x
    [_, second, _] := get_three_items() else { return } ## Declare second, ignore first and third
    _ = function_with_side_effects() ## Evaluate function, ignore result
    ```

Note on `_` vs `%` vs `@`:

- `_` in patterns: wildcard (ignore value) — only valid in pattern positions (§5.2). Not an identifier.
- `_` in types: unbound type parameter placeholder (§4.4). Forms a polymorphic type constructor. In the `<...>` list of a function, `F _` declares a constructor parameter (§7.1.6).
- `%` in expressions: modulo operator (§6.3.2). No dedicated pipe-topic token exists.
- `@`, `@n` in expressions: placeholder lambdas (§7.6.3).

#### 5.2.3. Struct Pattern (Named Fields)

Destructures instances of structs defined with named fields.

*   **Syntax**: `[StructTypeName] { FieldEntry, ... }`
    *   `StructTypeName` (optional): If present, the value must be an instance of this struct; otherwise type is inferred/checked.
    *   `FieldEntry` forms:
        - `field` — shorthand binding (`field::field`), binds the field to a local of the same name.
        - `field::binding` — binds the field to `binding` (rename). `::` is reserved for pattern renames, never for namespace traversal.
        - `field: Type` — binds the field to a same-named local with a type annotation (`:` never renames).
        - `field::binding: Type` — binds to `binding` with a type annotation.
        - `field: Literal` — compares the field with a literal pattern (number, negative number, string, character, `true`, `false` or `nil`) and binds nothing. `field: nil` is the literal, not a type.
        - Any of the binding forms above may be followed by a nested pattern to destructure the field value, e.g., `address::addr: Address { street, city }`. The type name is optional: `address { street, city }` takes it from the field.
    *   `...` is not supported; unmentioned fields are ignored, extra pattern fields still error.

*   **Example**:
    ```able
    struct Point { x: f64, y: f64 }
    struct Address { street: String, city: String, zip: String }
    struct Person { name: String, age: i32, address: Address }

    p := Point { x: 1.0, y: 2.0 }
    home := Address { street: "123 Main", city: "SF", zip: "94107" }
    david := Person { name: "David", age: 40, address: home }

    ## Shorthand bindings
    { x, y } := p                 ## binds x = 1.0, y = 2.0
    { x::x_coord } := p           ## binds x_coord = 1.0

    ## Type annotations on bindings
    { x: f64, y } := p            ## x annotated f64, y inferred
    { x::x64: f64 } := p          ## rename + type annotation

    ## Nested destructuring with rename + type
    Person { name::who, address::addr: Address { street, city, zip } } := david
    ## who="David", addr=david.address, street/city/zip bound from addr

    ## Assignment (reuse existing bindings)
    existing_x = 0.0; existing_y = 0.0
    Point { x::existing_x, y::existing_y } = p ## reassigns existing_x, existing_y

    ## Match/rescue patterns use the same grammar
    p match {
      case Point { x: 0, y } => `on the y axis at ${y}`,  ## a literal: only where x == 0
      case Point { x, y } => `Point: ${x}, ${y}`
    }
    ```
*   **Semantics**: Matches fields by name. If `StructTypeName` is present, the pattern matches only instances of that struct type; whether that can fail is decided statically (§5.2). Each referenced field must exist (`"Missing field 'name' during destructuring"`); extra pattern fields are an error and unmentioned fields are ignored. Type annotations on fields are typed patterns (§5.2.7): widening is irrefutable, narrowing makes the pattern refutable. A literal is compared as `field == literal` is (§5.2, §10.3.5), so an integer literal takes the type of a float field; it makes the pattern refutable, or impossible where the field's type holds no such literal (§5.2.8). The same rules apply in assignment (`=`), declaration (`:=`), and pattern positions in `match`/`rescue`.

#### 5.2.4. Struct Pattern (Positional Fields / Named Tuples)

Destructures instances of structs defined with positional fields.

*   **Syntax**: `[StructTypeName] { Pattern0, Pattern1, ..., PatternN }`
    *   `StructTypeName`: Optional, the name of the struct type.
    *   `Pattern0, Pattern1, ...`: Patterns corresponding to the fields by their zero-based index. The number of patterns must match the number of fields defined for the struct type.
*   **Example**:
    ```able
    struct IntPair { i32, i32 }
    struct Coord3D { f64, f64, f64 }

    pair := IntPair { 10, 20 }
    coord := Coord3D { 1.0, -2.5, 0.0 }

    ## Declaration (:=)
    IntPair { first, second } := pair ## Declares first=10, second=20
    { x, y, z } := coord           ## Declares x=1.0, y=-2.5, z=0.0

    ## Ignore positional fields (Declaration :=)
    { _, y_val, _ } := coord       ## Declares y_val=-2.5

    ## Reassignment / Initial Binding Example (=)
    existing_a = 0 ## existing binding
    existing_b = 0 ## existing binding
    { existing_a, existing_b } = IntPair { 100, 200 } ## Assigns 100 to existing_a, 200 to existing_b
    { new_x, new_y, new_z } := coord ## Declare new_x, new_y, new_z in current scope
    ```
*   **Semantics**: Matches fields by position. If `StructTypeName` is present, the pattern matches only instances of that struct type; whether that can fail is decided statically (§5.2). The number of patterns must equal the field arity (`"struct field count mismatch in destructuring"`), and the value must be a positional instance (`"expected positional struct value"`); in statically checked code both are compile-time errors (impossible patterns, §5.2.8).

#### 5.2.5. Array Pattern

Destructures instances of the built-in `Array` type.

*   **Syntax**: `[Pattern1, Pattern2, ..., ...RestIdentifier]` or `[Pattern1, ..., ...]`
    *   `Pattern1, Pattern2, ...`: Patterns matching array elements by position from the start.
    *   `...RestIdentifier`: Optional. If present, matches all remaining elements *after* the preceding positional patterns and binds them as a *new* `Array` to `RestIdentifier` (only valid with `:=`).
    *   `...`: If `...` is used without an identifier, it matches remaining elements but does not bind them.
*   **Example**:
    ```able
    data := [10, 20, 30, 40]

    ## Declaration (:=)
    ## data's length is not part of its type, so these patterns are refutable (§5.2)
    [a, b, c, d] := data else { return } ## Declares a=10, b=20, c=30, d=40
    [first, second, ...rest] := data else { return } ## Declares first=10, second=20, rest=[30, 40]
    [x, _, y, ...] := data else { return } ## Declares x=10, y=30, ignores second element and rest
    if [head, ...] := data { print(head) } ## Or branch on the match
    [single] := [99] ## An array literal has a known length: irrefutable
    [] := [] ## Matches an empty array (declares nothing)

    ## Reassignment / Initial Binding Example (=)
    existing_head = 0 ## existing binding
    ## Note: Assigning to a rest pattern with '=' is likely invalid or needs careful definition.
    ##       Typically, '=' would assign to existing elements by index/pattern.
    [existing_head, element_1] = [1, 2] ## Assigns 1 to existing_head; declares element_1 if missing (§5.3.1)
    [existing_head, element_1] = [element_1, existing_head] ## Swap
    ```
*   **Semantics**: Matches elements by position. A pattern without a rest matches only arrays of exactly that length; one with a rest matches arrays at least that long. Because an `Array` type does not fix its length, an array pattern is refutable unless it is `[...]` or `[...rest]`, or the value is an array literal whose element count the pattern accepts. The clauses of a `match` can cover all lengths together, as `case []` and `case [first, ...rest]` do (§8.1.2). Rest patterns must be identifiers or `_`; other forms raise `"unsupported rest pattern type"`.
*   **Values of an open type**: Whether an interface value, such as the `Error` of a `!T`, a value of a type parameter, or a value from code loaded at run time (§6.10) is an array shows when the code runs. An array pattern tests it then: another value does not match, and the elements that it binds have no static type. Write `case xs: Array i32` where their type matters.
*   **Mutability:** Array elements themselves are mutable (via index assignment `arr[idx] = val`). This uses the `IndexMut` protocol defined in §14.

#### 5.2.6. Nested Patterns

Patterns can be nested arbitrarily within struct and array patterns for both `:=` and `=`.

*   **Example (`:=`)**:
    ```able
    struct Point { x: f64, y: f64 } ## Assuming Point is defined elsewhere
    struct Data { id: u32, point: Point }
    struct Container { items: Array Data }

    val := Container { items: [ Data { id: 1, point: Point { x: 1.0, y: 2.0 } },
                               Data { id: 2, point: Point { x: 3.0, y: 4.0 } } ] }

    Container { items [ Data { id::first_id, point { x::first_x } }, ...rest_data ] } := val else { return }
    ## (refutable: items might be empty)
    ## Declares first_id = 1
    ## Declares first_x = 1.0
    ## Ignores y of the first point, which the pattern does not mention
    ## Declares rest_data = [ Data { id: 2, point: Point { x: 3.0, y: 4.0 } } ]
    ```

#### 5.2.7. Typed Patterns (Type Guards)

Typed patterns refine a match by requiring the value to conform to a given type.

*   **Syntax**: `Identifier: Type` or `_: Type`
    *   `Identifier: Type`: Matches if the subject is of `Type`, and binds it to `Identifier`.
    *   `_: Type`: Matches if the subject is of `Type`, discards the bound value.
*   **Examples**:
    ```able
    value match {
      case s: String => print(s),
      case n: i32 => print(n + 1),
      case _: Error => log("got error"),
      case _ => print("unknown")
    }
    ```
*   **Semantics**: Acts as a runtime type guard. This does not introduce new static subtyping; it narrows within the matched branch only.
*   **A test converts nothing.** Where a pattern decides what happens next - in a clause of `match`, `match?` and `rescue`, in the condition of `if`, `elsif` and `while`, and in a declaration with `else` (§5.4) - a typed pattern matches a value that has the type already:
    -   the value's own type is `Type`, with the same type arguments; numbers of another width or kind do not match, even where a declaration would widen them;
    -   or `Type` is an interface, `Error` included, that the value's type implements;
    -   or `Type` is a union, `?T` or `!T`, and one of its members matches by these rules. The value is then bound as that union.

    So for `v: i32 | i64` the clause `case n: i64` takes no `i32`, and `case n: i32` after it is reachable. What a clause covers (§8.1.2) is what it matches by this rule.
    ```able
    fn size(v: i32 | i64) -> String {
      v match { case n: i64 => "long", case n: i32 => "short" }   ## size(3_i32) is "short"
    }
    if n: i64 := v { use(n) }        ## only for an i64
    n: i64 := v else { return }      ## the same
    case n: i32 => n as i64          ## converts where the program says so
    ```
    `as?` on a value of a union, an optional, a result or an interface is such a test too: `v as? i64` is `nil` when `v` is an `i32` (§6.3.5.1). `as` converts.
*   **A declaration converts.** In a plain declaration, an assignment and a parameter the annotation is the type that the value gets, by the conversions of §5.3: `x: i64 := an_i32` widens, `x: i64 := v` with `v: i32 | i64` widens an `i32`, and `x: ?i32 := 5` makes an optional.
*   **Literal patterns** compare by value and are no tests for a type (§5.2.2): for `v: i32 | i64`, `case 3` matches both an `i32` and an `i64` that is 3, and so does `case 3_i64`. A number literal in the value of a condition or of a declaration with `else` takes the type of the annotation, as elsewhere (`if x: i64 := 5`, §6.1.1).
*   **Generic code:** the rule looks at the type a value has, not at the name in the source. Where `T` is `i32`, a value of type `T` matches `case n: i32` and not `case n: i64`, and `case x: T` matches every `i32`. Code compiled at run time has the same rule.

Static refutability is always relative to the subject's resolved static type.
An unguarded `_` or binding identifier is irrefutable. A typed binding and a
typed discard have identical coverage: either is irrefutable for a subject
domain wholly contained by its annotation. A struct pattern is irrefutable for
an exact struct domain only when each present nested pattern and type
annotation is irrefutable; unmentioned named fields do not make it refutable.
Ordinary Array patterns are refutable because an Array type does not prove its
runtime length. A guard makes its complete clause refutable for static
coverage, regardless of the pattern.

A pattern is impossible when no value of the subject's static type can match it (§5.2.8). A pattern that is neither irrefutable nor impossible is refutable; §5.2 says where refutable patterns are allowed.

Typed patterns may appear on the left of `:=` and `=` (standalone or inside struct and array patterns). Narrowing a union to one member is refutable:

```able
v: i32 | String := read()
n: ?i32 := 5                       ## widening: irrefutable
s := v as String                   ## assert (raises if v is an i32)
if s: String = v { use(s) }        ## branch
s: String := v else { return nil } ## or leave
s: String := v                     ## error: refutable
y: String := 4                     ## error: impossible
```

#### 5.2.8. Impossible Patterns

A pattern is impossible, and a compile-time error, when it cannot match any value of the subject's static type:

-   a literal pattern whose type cannot hold any value of the subject type (`case "a"` against `i32`), or `nil` against a type without `nil`;
-   a typed pattern or discard, struct pattern or array pattern whose type is disjoint from every member of the subject type (`case nil` or `case _: Square` against `u8 | IteratorEnd`). Where the pattern is a test (§5.2.7), that includes a number type that is no member of the subject type, `case n: i64` against `i32` or `?i32`: write `case n: i32`, and convert with `n as i64`. Where it converts, `x: i64 := an_i32` is possible.

No pattern is impossible against an interface component, a type parameter, or a value of unknown type: dynamic code may add implementations at run time (§6.10), so disjointness cannot be proven, just as enumerating implementations never exhausts an interface (§8.1.2).

### 5.3. Semantics of Assignment/Declaration

1.  **Evaluation Order**: The `Expression` (right-hand side) is evaluated first to produce a value. Any side effects of the RHS occur before any binding or reassignment effects on the LHS. A compound assignment (`x += e`) has an order of its own, that of `x = x + e` (§5.3.1).
2.  **Matching & Binding/Assignment**: The resulting value is then matched against the `Pattern` or `LHS` (left-hand side).
    *   **`:=`**: Resulting value matched against `Pattern` (LHS). Declares new bindings in the current scope for names not already bound in the current scope and reassigns names that already exist in the current scope. At least one new name must be introduced; otherwise, it is a compile-time error.
    *   **`=`**: Resulting value matched against `LHS` pattern/location specifier.
        *   If `LHS` is a destructuring pattern, identifiers that exist are reassigned and the others are declared in the current scope (§5.1, §5.3.1).
        *   If `LHS` is an identifier or field/index access, it performs **reassignment** or **mutation** on the existing target.
        *   It is a compile-time error if any target location for reassignment/mutation does not exist, is not accessible, or is not mutable.
    *   **Match Failure**: Only the forms in §5.2 can fail to match. In a condition, failure selects the other branch (§8.1.1, §8.2.1); with an `else` block, the block runs (§5.4). No binding changes on failure. Dynamic code (§6.10) is not checked, so an unconditional refutable declaration or assignment can occur there; when its match fails, it raises an error at that statement.
3.  **Mutability**: Bindings introduced via `:=` are mutable by default. The `=` operator requires the target location(s) (variable, field, index) to be mutable.
4.  **Scope**: `:=` introduces bindings into the current lexical scope. `=` operates on existing bindings/locations found according to lexical scoping rules.
5.  **Type Checking**: The compiler checks for compatibility between the type of the `Expression` and the structure expected by the `Pattern`/`LHS`. Type inference applies where possible. A binding keeps the type it was declared with (§5.1.3).
6.  **Result Value and Truthiness**:
    *   Success: A simple assignment or declaration of a single value evaluates to the **RHS value assigned to the LHS location**, including a variable, field, or indexed location. Required language-level conversions are applied before both storage and the successful assignment result. For example, `x: i64 := 0; r := (x = 13_i32)` stores an `i64` in `x` and yields an `i64` for `r`: the explicit suffix fixes the literal's source type, and assignment then widens that value. Indexed assignment returns that value after `IndexMut.set` succeeds; it does not return the setter's `void` success value; when `set` fails, the assignment evaluates to the error, and one whose value is not used raises it (§14.1.1). Destructuring continues to return the original RHS after the entire pattern succeeds; it does not return the individual bindings created by the pattern. As a condition, the result has the truth of that value (§6.11).
    *   Failure: see item 2.

#### 5.3.1. Mutable Reassignment (`=`)

Plain `=` is the mechanism for mutating existing bindings, fields, and indexed locations. Able uses mutable lexical storage for every binding introduced via `:=`; reassigning that binding writes a new reference into the same storage slot rather than creating a shadow copy.

*   **Storage semantics:** `:=` allocates storage for each identifier it introduces. `=` reuses that storage and overwrites it with the newly evaluated value. Reads that occur after the assignment within the same scope (including inside loops) observe the updated value.
*   **Declaration fallback:** If a name referenced inside the `=` pattern is not bound in the current lexical scope (nor any enclosing scope) the runtime treats the assignment as a declaration and allocates a fresh mutable binding in the current scope before writing the value. In other words, `=` prefers reassignment but degrades gracefully into declaration when no binding exists. Use `:=` when you want the compiler to enforce “this must declare something new”; use `=` when you want “assign here, declaring if necessary.”
    ```able
    ## `result` already exists, so `=` reassigns
    result := 0
    result = compute()

    ## `total` does not exist yet; `=` implicitly declares it in the current scope
    total = 42
    print(total)  ## OK, binding created moments earlier
    ```
    Shadowing rules follow the normal lexical model: if an outer scope defines `name` but the current scope does not, `name = value` mutates the outer binding. To deliberately shadow, use `name := value`.
*   **Snapshot matching:** When the left-hand side is a destructuring pattern, the runtime evaluates the RHS once, attempts to match the resulting value against the pattern using the *current* bindings, and only commits the reassignment if the entire pattern succeeds; otherwise nothing changes and the failure is handled as in §5.3.
*   **Evaluation order:** RHS side effects happen first. Once the RHS produces a value, destructuring proceeds left-to-right. Individual identifiers update in textual order. Field/index targets (`point.x`, `arr[i]`) evaluate their receiver/index expressions exactly once and then mutate the resolved storage location.
*   **Evaluation order of `x OP= e`:** the order of `x = x OP e`, with the parts of the target evaluated once:
    1.  the parts of the target, from left to right: the receiver of `b.n`, the receiver and then the index of `xs[i]`; a name has none;
    2.  the old value is read;
    3.  `e` is evaluated;
    4.  the operator is applied, and its result is stored.

    This holds for names, captured variables, package variables, fields, indexed locations, operators of one's own types, and code compiled at run time. If a step fails, the later ones do not happen: a failed read of `xs[i]` leaves `e` out (§14.1.1).
    ```able
    x := 1
    f := { => x = 10; 5 }
    x += f()            ## 6, as x = x + f(): the old value is read before f runs
    xs[i()] += g()      ## i, then the read, then g, then the write
    ```
*   **Mutability checks:** Attempting `=` against an immutable binding, a missing identifier, or a non-assignable location is a compile-time error. Interpreters running without the static checker should surface a runtime error instead of silently ignoring the assignment.
*   **Destructuring updates:**
    ```able
    struct Point { x: i64, y: i64 }
    current := Point { x: 1, y: 2 }
    Point { x, y } = current
    x = x + 10           ## writes back into x's storage cell
    y = y + 20
    ```
    Because `{ x, y } = current` succeeds atomically, either both bindings are updated to refer to `current`'s fields or neither changes if the RHS fails to match the pattern shape.
*   **Loops and imperative code:**
    ```able
    count := 3
    while count > 0 {
      print(count)
      count = count - 1    ## `=` must mutate the existing binding
    }
    ```
    Each iteration observes the newly written value of `count` because `=` mutates the storage cell allocated by the initial `:=`.
*   **Fields and indexed locations:** Assignments such as `point.x = point.x + 1` or `arr[i] = arr[i] * scale` mutate the designated storage in place. Indexing relies on the `IndexMut` interface; map and array entries update without replacing the containing aggregate value.

`=` introduces new bindings when no such binding had existed in the lexical scope or the enclosing lexical scope. When a binding had alrady existed, then the `=` functions as a reassignment, in which the original binding is mutated. Use `:=` when you need to declare a new binding or shadow names; use `=` when existing bindings need to point at a different value or when introducing a new binding without having to think about whether a binding already existed.

### 5.4. Declarations with `else`

```able
Pattern := Expression else { Block }
Pattern = Expression else { Block }
```

The pattern may be refutable. If the value matches, the bindings are made as usual and remain in scope after the statement. If it does not, no binding changes and `Block` runs. `Block` must not complete normally: every path ends in `return`, `raise`, `rethrow`, `break` or `continue`.

The `else` responds only to match failure, not to truthiness: `s: ?String := v else { ... }` binds `nil` without running the block.

When `Expression` is an `if` chain it must be parenthesized, since a trailing `else` would otherwise belong to the `if`.

```able
[a, b] := parts else { return nil }
for pair in pairs {
  [a, b] := pair else { continue }
  print(a + b)
}
```

## 6. Expressions

Units of code that evaluate to a value.

### 6.1. Literals

Literals are the source code representation of fixed values.

#### 6.1.1. Integer Literals

-   **Syntax:** A sequence of digits `0-9`. A single underscore `_` may stand between two digits for readability and is ignored (`1_000`); two in a row are an error (`1__0`, usually a typing mistake). Prefixes `0x` (hex), `0o` (octal), `0b` (binary) are supported.
-   **Type:** An unsuffixed integer literal with no resolving context defaults to `i32`. This v12 default is fixed and is not configurable. A resolving numeric context may adopt the literal when it fits, as defined below. Type suffixes can explicitly specify the type: `_i8`, `_u8`, `_i16`, `_u16`, `_i32`, `_u32`, `_i64`, `_u64`, `_i128`, `_u128`.
-   **Examples:** `123`, `0`, `1_000_000`, `42_i64`, `255_u8`, `0xff`, `0b1010_1111`, `0o777_i16`.
-   **Range:** A suffixed literal must fit its suffix type; otherwise it is a compile-time error (`129_i8`: `"literal 129 does not fit in i8"`).

##### Literal Typing & Context

1.  **Default types:** Unsuffixed integer literals start life as `i32`. Float literals default to `f64` (see §6.1.2). These defaults apply only when no other information constrains the literal.
2.  **Explicit suffix wins:** Supplying a suffix (`42_u8`, `0xff_i64`) locks the literal's source type. It never contextually adopts another type. Subsequent contexts must accept that source type through ordinary assignability (including a permitted widening); otherwise compilation fails. A required assignment widening converts both the stored value and the assignment result (§5.3); it does not change the literal's source type.
3.  **Contextual adoption:** When a literal appears in a context that requires a specific integer type (variable declaration with annotation, parameter type, struct field, return expression, typed pattern, etc.), the compiler attempts to adopt that type. Adoption succeeds if—and only if—the literal’s value fits within the target type’s representable range. Otherwise it is a compile-time error (`"literal 300 does not fit in u8"`).
    *   **Examples:**
        ```able
        small: u8 = 200        ## OK (fits)
        ## too_big: u8 = 300    ## Error: literal does not fit in u8

        duration: i64 = 1_000_000_000_000  ## Literal adopts i64 from the annotation
        offset := 0         ## No annotation ⇒ defaults to i32 until constrained later
        ```
    *   **Operands:** An unsuffixed literal that is an operand of a binary arithmetic (`+`, `-`, `*`, `/`, `//`, `%`, `/%`), comparison (`==`, `!=`, `<`, `<=`, `>`, `>=`), bitwise (`.&`, `.|`, `.^`) or range (`..`, `...`) operator adopts the other operand's type when that type is a primitive numeric type. An integer literal adopts integer and float types. A float literal adopts only float types; next to an integer operand it keeps `f64`, and §6.3.2 makes the expression `f64`. The typed operand decides; an expected type for the whole expression does not override it.
    *   **Operator implementations:** When the other operand has a non-primitive type `L`, the literal adopts the operand type `R` of `L`'s implementation of the operator's interface (`impl Mul R for L`, §14.1) if `L` has exactly one such implementation. Implementations whose operand type no number has, such as a struct, do not count: with `impl Sub Date i64 for Date` and `impl Sub i64 Date for Date`, `date - 7` is the second. If several are left, the literal keeps its default type (`i32` for an integer literal, `f64` for a float literal) when one of them takes that type, and otherwise the expression is ambiguous (compile-time error). `d * 3` with only `impl Mul i64 for Duration` multiplies by `3_i64`.
    *   **Literal-only expressions:** An expression built only from unsuffixed literals, parentheses, unary `-` and the operators above is adopted as a unit: every literal in it adopts the same type as an operand would (so a float literal adopts only a float type), whether that type comes from a typed operand next to the expression or from an expected numeric type of the expression (annotation, parameter, field, return). Arithmetic on the adopted literals is ordinary typed arithmetic of that type.
    *   **Siblings:** In the results of the branches of `if`, `match`, `rescue` and `or`, the values a `loop` or `breakpoint` may give, and the elements of an array literal (and the keys or values of a map literal), an unsuffixed literal or literal-only expression adopts the type of its typed siblings when they all have the same primitive numeric type, under the same rules as operands. `if c { b } else { 0 }` and `[b, 0]` with `b: u8` are `u8` and `Array u8`.
    *   **`/%`:** Two literal-only operands take the integer type `T` of an expected `DivMod T`: `d: DivMod i64 := 9 /% 4`.
    *   **At every depth:** An array or map literal made only of unsuffixed literals (a map literal: whose keys, or whose values, are) is as open as they are: it takes the type that its surroundings need, whatever it is nested in. The elements of sibling array literals are siblings of each other, as are the keys and the values of sibling map literals, and an array or map with a type of its own beside them counts with its element, key or value type. So with `n: i64`, `[[n, 1], [2]]`, `[[1], [2_i64]]` and `if c { [1] } else { [n] }` hold only `i64`, `#{ "a": [1], "b": [2_i64] }` is a `HashMap String (Array i64)`, and `same([1], [n])` with `fn same<T>(a: T, b: T) -> T` has `T = Array i64` (§7.1.4). What decides may also be a later use of the name that the literal declares (§5.1.2). Only literals adopt: a value that has a type keeps it (with `small: Array i32`, `[small, [3_i64]]` is an `Array (Array i32 | Array i64)`), a suffixed literal keeps its suffix, and a literal that does not fit the type is an error, never a reason for a wider one.
    *   **Whole numbers beside floats:** When no sibling has a numeric type of its own and one of the unsuffixed literals or literal-only expressions is a float, the others are `f64` too: `[1.5, 2]` and `[1, 2.0]` are `Array f64`, and `if c { 1.5 } else { 2 }` is `f64`. A sibling that is no number takes no part (`[1.5, 2, nil]` holds `f64` and `nil`). Array literals made only of such literals adopt together: `[[1.5], [2]]` is `Array (Array f64)`. A variable, a call or a suffixed literal has a type of its own, which does not change: with `n: i32`, `[1.5, n]` and `[1.5, 2_i32]` are `Array (f64 | i32)`. Without a float the literals keep their default, `i32`. An expected type goes before this rule.
    *   **Integer operators beside floats:** `//`, `%`, `/%`, `.&`, `.|`, `.^`, `.<<` and `.>>` need integers. A literal-only expression with one of them, as `7 // 2`, therefore never becomes a float because of a sibling. It has a type of its own there, `i32`, as a variable would: `[1.5, 7 // 2]` is `Array (f64 | i32)` and holds `1.5` and `3`, and `if c { x } else { 7 % 4 }` with `x: f64` is `f64 | i32`. Beside integers it adopts their type (`[b, 7 // 2]` with `b: u8` is `Array u8`). The values of a map literal must have one type (§6.1.9), so `#{ "a": 1.5, "b": 7 // 2 }` needs an annotation such as `HashMap String (f64 | i32)`.
    *   **Counts:** The right operand of `.<<`, `.>>` and `^` is a count, not a value. Types never flow between a count and the value it applies to; each takes its type from its own context or its default.
    *   **Negative literals:** A unary `-` applied directly to an integer literal forms a negative literal for fitting, so `-128` fits `i8`, and `-1` fits no unsigned type.
    *   **Examples:**
        ```able
        b: u8 := 200
        b = b + 1                 ## 1 adopts u8: b is 201 (b += 1 is the same)
        b + 300                   ## Error: literal 300 does not fit in u8
        b + 100                   ## u8 arithmetic: raises OverflowError
        b + 100_i32               ## suffix: no adoption; promotes to i32 (§6.3.2), 300
        n: i64 := 3
        big := n + 5_000_000_000  ## the literal adopts i64
        for i in 0...n { }        ## 0 adopts i64: an i64 range
        x: i64 := 1 + 2           ## literal-only: both literals adopt i64
        a: i32 := 5
        y: i64 := a + 1           ## 1 adopts i32; the i32 sum widens to i64 on assignment
        g: f32 := 2.0_f32
        h := g * 0.5              ## 0.5 adopts f32: f32
        m := a + 0.5              ## 0.5 keeps f64: f64
        k: i64 := 1 .<< 40        ## 1 adopts i64 from the annotation; 40 is a count
        small: i8 := -128         ## negative literal fits i8
        ```
4.  **Flow into generics:** An unsuffixed literal argument of a generic call stays pending until inference binds the parameter (§7.1.4), then adopts the bound type and must fit. Inside generic code, an unsuffixed literal adopts a type parameter `T` (as an operand next to a `T` value, or from an expected type `T`) only when `T` is bounded by `Numeric` (§14.1.4), also beside an expression of type `T` such as `x * x`; otherwise `T` is not a numeric context and the other rules apply. There is no promotion between `T` and other types, so a float literal also adopts `T`. Whether the literal fits is an obligation of each instantiation, checked where `T` is bound, like a where-clause obligation (§9.5); a binding made at run time (§6.10) checks it when the binding is made.
    ```able
    fn bump<T>(x: T) -> T where T: Numeric { x + 1000 }
    bump(5_i64)    ## 1005
    fn square_plus_one<T: Numeric>(x: T) -> T { x * x + 1 }
    square_plus_one(1.5)   ## 3.25: the 1 is a T, here an f64
    ## bump(5_u8)   ## Error at this call: literal 1000 does not fit in u8
    ```
5.  **Implicit widening contexts:** Assigning or passing an integer literal to a wider integer type (e.g., literal `5` to `i64`, literal `200` to `u32`) is always allowed as long as the literal fits. Able does **not** automatically narrow; when a narrower type is required, ensure the literal fits exactly or add an explicit conversion helper.
6.  **No hidden rounding:** Integer literals never auto-convert to floats unless the context explicitly requires a floating-point type (e.g., `f64`, `f32`). In such contexts, the literal adopts the requested float type with an exact conversion if representable; otherwise the value is rounded according to IEEE-754 rules.
7.  **Diagnostics:**
    -   Literal-too-wide for context ⇒ compile-time error pointing to the literal and the expected type.
    -   Literal used with no resolving context and exceeding the default type (e.g., `3_000_000_000` with default `i32`) ⇒ remains an `i32`-typed literal and raises `OverflowError` when evaluated unless a suffix or explicit context is supplied. Implementations may diagnose the inevitable overflow earlier.
    -   Tooling SHOULD surface notes suggesting adding a suffix or annotation when inference stalls.

#### 6.1.2. Floating-Point Literals

-   **Syntax:** Include a decimal point (`.`) or use scientific notation (`e` or `E`). Underscores `_` are allowed for readability.
-   **Type:** By default, float literals are inferred as `f64`. The suffixes `_f32` and `_f64` explicitly denote the type. An unsuffixed float literal adopts `f32` in a context that requires `f32`, under the same rules as integer literals (§6.1.1); the value is rounded to the nearest `f32`, and a finite literal outside the `f32` range is a compile-time error. Float literals never adopt integer types.
-   **Examples:** `3.14`, `0.0`, `-123.456`, `1e10`, `6.022e23`, `2.718_f32`, `_1.618_`, `1_000.0`, `1.0_f64`.

#### 6.1.3. Boolean Literals

-   **Syntax:** `true`, `false`.
-   **Type:** `bool`.

#### 6.1.4. Character Literals

-   **Syntax:** A single Unicode scalar value (code point) enclosed in single quotes `'`. Special characters can be represented using escape sequences:
    *   Common escapes: `\n` (newline), `\r` (carriage return), `\t` (tab), `\\` (backslash), `\'` (single quote), `\"` (double quote - though not strictly needed in char literal).
    *   Unicode escape: `\u{XXXXXX}` where `XXXXXX` are 1-6 hexadecimal digits representing the Unicode scalar value.
-   **Type:** `char`.
-   **Validation:** After escape processing the literal must contain exactly one Unicode scalar value. Sequences that expand to multiple scalars are rejected at compile time.
-   **Examples:** `'a'`, `' '`, `'%'`, `'\n'`, `'\u{1F604}'`.

#### 6.1.5. String Literals

-   **Syntax:**
    1.  **Standard:** Sequence of characters enclosed in double quotes `"`. Supports the same escape sequences as character literals.
    2.  **Interpolated:** Sequence of characters enclosed in backticks `` ` ``. Can embed expressions using `${Expression}`. Supports the same standard escape sequences as double-quoted strings; it additionally recognizes \` for a literal backtick and \$ for a literal dollar sign before braces. See Section [6.6](#66-string-interpolation).
-   **Type:** `String`. Strings are immutable.
-   **Examples:** `"Hello, world!\n"`, `""`, `` `User: ${user.name}, Age: ${user.age}` ``, `` `Literal: \` or \${` ``.

##### String Representation

-   `String` values represent immutable sequences of UTF-8 bytes.
-   Operations that inspect textual structure (code points, grapheme clusters, normalisation) are performed through library routines (`String.chars()`, `String.graphemes()`, `String.to_nfc()`, etc.) rather than implicit runtime behaviour.
-   The `char` type corresponds to a single Unicode code point value (`u32` range). A distinct `Grapheme` type in the standard library models user-perceived characters; it is derived from strings via segmentation helpers.
-   Unless specified otherwise, indices and spans refer to byte offsets within the UTF-8 sequence.
-   Required `String` helper methods are listed in §6.12.1.

#### 6.1.6. Nil Literal

-   **Syntax:** `nil`.
-   **Type:** `nil`. The type `nil` has only one value, also written `nil`.
-   **Usage:** Represents the absence of meaningful data. Often used with the `?Type` (equivalent to `nil | Type`) union shorthand. `nil` itself *only* has type `nil`, but can be assigned to variables of type `?SomeType`. As the type of a result it says that a function gives `nil` and nothing else: `fn nothing() -> nil { nil }`. A function that gives no value at all returns `void`.

#### 6.1.7. Array Literals

-   **Syntax:** `[Expression, ...]` with optional trailing commas/newlines. Empty arrays use `[]`.
-   **Evaluation order:** Elements evaluate left-to-right and each value is stored into a fresh `Array` allocation. The literal expression's value is the fully populated array.
-   **Typing:** Every element must be assignable to a single element type `T`. Elements of different types form the least upper bound (e.g., `[1, "a"]` infers `T = i32 | String`); an unsuffixed literal element first adopts the type of its siblings (§6.1.1), so `[b, 0]` with `b: u8` is `Array u8`, and `[1, 2.0]` is `Array f64`. This holds inside nested literals too: `[[b], [0]]` is `Array (Array u8)`. An empty literal requires contextual typing or an explicit annotation (e.g., `values: Array String = []`).
-   **Examples:**
    ```able
    evens := [0, 2, 4, 6]
    matrix := [
      [1, 0],
      [0, 1]
    ]
    ```

#### 6.1.8. Struct Literals

-   **Syntax:** `TypeName { field: value, ... }` for named structs; `TypeName { value1, value2, ... }` for positional structs (named tuples). Spread/functional update forms (`TypeName { ...existing, field: override }`) follow the struct semantics in §4.5.
-   **Evaluation order:** The struct expression evaluated after its arguments/fields evaluate left-to-right. Each literal produces a fresh heap allocation.
-   **Typing:** The literal's shape must match the struct definition. For named structs all required fields must be assigned exactly once. For positional structs the arity must match. Type inference flows from the struct definition and any surrounding expected type. When a struct type is generic and explicit type arguments are omitted, the compiler infers them from field expressions and contextual expectations (assignment targets, return types, or other expected types). If any type argument remains unbound after inference, it is a compile-time error and must be specified explicitly.
-   **Examples:**
    ```able
    struct Point { x: f64, y: f64 }
    origin := Point { x: 0.0, y: 0.0 }

    struct Pair { String, i32 }
    result := Pair { "count", 42 }

    struct Box T { value: T }
    fn wrap<T>(value: T) -> Box T { Box { value } }
    boxed: Box u8 = Box { value: 1 }
    ```

#### 6.1.9. Map Literals

Able v12 introduces a dedicated literal form for hash-map values. Map literals construct the standard library `HashMap K V` (from `able.collections.hash_map`), which implements the `Map` interface.

-   **Syntax:** `#{ KeyExpr: ValueExpr, ... }`. Entries are comma-delimited; trailing commas and multiline formatting are permitted. Whitespace is insignificant outside expressions. The empty literal is written `#{}`.
-   **Type inference:** Literal entries must agree on a single key type `K` and value type `V`. The compiler infers `HashMap K V` from the entries when possible. If either dimension cannot be inferred (e.g., `#{}`), provide context or an explicit annotation (either `HashMap K V` or the `Map K V` interface):
    ```able
    counts: HashMap String u64 = #{}
    view: Map String u64 = counts
    data := #<String, String>{ "name": user.name, "id": user.id }
    ```
-   **Key constraints:** The key type must satisfy the same requirements imposed by the standard library `Map` implementation (typically `Hash + Eq`). Using a key expression whose type cannot act as a map key is a compile-time error. A map literal uses the implicit `Hash` and `Eq` implementations of its scope (§10.2.5, §10.3.5); it takes no `using` clause.
-   **Evaluation order:** Entries evaluate left-to-right. Each `KeyExpr` evaluates exactly once; `ValueExpr` may observe side effects from prior insertions. The literal produces a fresh mutable map and inserts entries sequentially.
-   **Duplicate keys:** Later entries with the same key overwrite earlier ones, including entries introduced by spreads.
-   **Spread/updates:** Literal bodies may include `...Expression` clauses that merge the entries from an existing map value before processing subsequent key/value pairs:
    ```able
    merged := #{
      ...defaults,
      "timeout_ms": 5000,
      ...user_overrides
    }
    ```
    Each spread expression must evaluate to a `HashMap K V` (or another map implementation that can enumerate entries) compatible with the literal's inferred key/value types. Spreads execute in place: entries insert in the position of the spread, and later clauses can overwrite them.
-   **Runtime checks:** Attempting to spread a non-map value or inserting a key/value that does not conform to the inferred `Map K V` type raises an `Error` at runtime (or a compile-time diagnostic when statically provable).
-   **Examples:**
    ```able
    headers := #{
      "content-type": "application/json",
      "x-trace": request.trace_id
    }

    overrides := #{
      ...headers,
      "x-trace": new_trace_id,
      user.id: user.token
    }
    ```
    The second literal copies the entries from `headers`, replaces the `x-trace` key, and adds a user-specific entry. Because literals allocate new map instances, later mutation of `overrides` does not affect `headers`.

### 6.2. Block Expressions (`do`)

Execute a sequence of expressions within a new lexical scope.

*   **Syntax:** `do { ExpressionList }`
*   **Semantics:** Expressions evaluated sequentially. Introduces scope. Evaluates to the value of the last expression.
*   **Example:** `result := do { x := f(); y := g(x); x + y }`

### 6.3. Operators

This section defines the standard operators available in Able, their syntax, semantics, precedence, and associativity, closely following Rust's precedence model but using `~` for bitwise NOT.

#### 6.3.1. Operator Precedence and Associativity

Operators are evaluated in a specific order determined by precedence (higher binds tighter) and associativity (order for operators of the same precedence).

| Precedence | Operator(s)           | Description                             | Associativity | Notes                                                     |
| :--------- | :-------------------- | :-------------------------------------- | :------------ | :-------------------------------------------------------- |
| 15         | `.`                   | Member Access (fields, methods, UFCS)   | Left-to-right |                                                           |
| 14         | `()`                  | Function/Method Call                    | Left-to-right |                                                           |
| 14         | `[]`                  | Indexing                                | Left-to-right |                                                           |
| 14         | `!` (postfix)         | Propagate `?T`/`!T`                     | Left-to-right | Applies to expressions like `arr[i]!`, `foo()!`, `a.b()!` |
| 13         | `^`                   | Exponentiation                          | Right-to-left | Binds tighter than unary `-`. `-x^2` == `-(x^2)`          |
| 12         | `-` (unary)           | Arithmetic Negation                     | Non-assoc     | (Effectively Right-to-left in practice)                 |
| 12         | `!` (unary)           | **Logical NOT**                         | Non-assoc     | (Effectively Right-to-left in practice)                 |
| 12         | `.~` (unary)          | **Bitwise NOT (Complement)**            | Non-assoc     | (Effectively Right-to-left in practice)                 |
| 11.5       | `as`, `as?`           | Type Cast, Optional Type Cast           | Left-to-right | Binds tighter than `*`/`+`; looser than unary.          |
| 11         | `*`, `/`, `//`, `%`, `/%` | Multiplication; float div; Euclidean int div; modulo; div-with-remainder | Left-to-right | `//`, `%`, and `/%` use Euclidean integer division. |
| 10         | `+`, `-` (binary)     | Addition, Subtraction                   | Left-to-right |                                                           |
| 9          | `.<<`, `.>>`          | Left Shift, Right Shift                 | Left-to-right |                                                           |
| 8          | `.&` (binary)         | Bitwise AND                             | Left-to-right |                                                           |
| 7          | `.^`                  | Bitwise XOR                             | Left-to-right |                                                           |
| 6.5        | `.|` (binary)         | Bitwise OR                              | Left-to-right |                                                           |
| 6          | `>`, `<`, `>=`, `<=`    | Ordering Comparisons                    | Non-assoc     | Chaining requires explicit grouping (`(a<b) && (b<c)`) |
| 5          | `==`, `!=`            | Equality, Inequality Comparisons        | Non-assoc     | Chaining requires explicit grouping                     |
| 4          | `&&`                  | Logical AND (short-circuiting)          | Left-to-right |                                                           |
| 3          | `||`                  | Logical OR (short-circuiting)           | Left-to-right |                                                           |
| 2          | `..`, `...`           | Range Creation (inclusive, exclusive)   | Non-assoc     |                                                           |
| 1          | `\|>`                 | Pipe Forward                            | Left-to-right | Binds tighter than assignment; looser than `||`/`&&`      |
| 0          | `:=`                  | **Declaration and Initialization**      | Right-to-left | See Section [5.1](#51-operators---)                     |
| 0          | `=`                   | **Reassignment / Mutation**             | Right-to-left | See Section [5.1](#51-operators---)                     |
| 0          | `+=`, `-=`, `*=`, `/=`, `%=`, `.&=`, `.|=`, `.^=`, `.<<=`, `.>>=` | Compound Assignment                      | Right-to-left | Desugars to `a = a OP b` (no `^=`).                       |
| -1         | `\|>>`                | Low-Precedence Pipe Forward             | Left-to-right | Binds looser than assignment (lowest)                    |

*(Note: Precedence levels are relative; specific numerical values may vary but the order shown is based on Rust.)*

#### 6.3.2. Operator Semantics

*   **Arithmetic (`+`, `-`, `*`, `/`, `//`, `%`, `/%`, `^`):**
    *   Numeric promotion (P1) applies whenever both operands of a binary arithmetic (`+`, `-`, `*`, `/`, `//`, `%`, `/%`) or bitwise (`.&`, `.|`, `.^`) operator are primitive numbers. Comparisons use the rule under Comparison below. Shift counts and `^` exponents are not promoted (see below).
        1.  **Classify operands.** Each operand is either an integer (signed/unsigned, width 8–128) or a float (`f32`, `f64`). Literals adopt operand types per §6.1.1 before this step.
        2.  **Floating precedence:** If either operand is floating-point, both convert to the wider float (if any side is `f64`, promote both to `f64`; otherwise promote to `f32`). The expression type is that float. For `/`, two integer operands also convert to `f64` (see the division family). The integer-only operators (`//`, `%`, `/%`, bitwise) reject float operands.
        3.  **Integer-only rules (both operands are integers):**
            -   Identical signedness ⇒ promote both to the wider width while keeping signedness (e.g., `i16 + i64` → `i64`).
            -   Mixed signed/unsigned ⇒ promote both to the smallest signed type that can represent both ranges. Only the unsigned operand needs an extra bit, for the sign: compute `needed_bits = max(width(signed), width(unsigned) + 1)` and choose the smallest signed type of at least `needed_bits`. So `i64` with `u8`, `u16` or `u32` stays `i64`, `i32` with `u8` or `u16` stays `i32`, `i32` with `u32` gives `i64`, `i8` with `u16` gives `i32`, and `i64` with `u64` gives `i128`. If no built-in width suffices, emit a compile-time error requesting an explicit big-int implementation or narrowing cast.
            -   So `u128` with a signed operand is an error: the signed operand may be negative, and no built-in type holds every possible result. Cast one of them first: `a + (b as u128)`, which fails when `b` is negative (§6.3.5). An unsuffixed literal adopts `u128`, so `a + 1` needs nothing.
        4.  **Result type:** Arithmetic expressions evaluate to the promoted type. Assigning the result to an even wider type is allowed; narrowing to a smaller type requires an explicit conversion helper.
        5.  **Examples:**
            ```able
            total: i64 = 0
            total = total + 1      ## stays i64

            mix = 5_i8 + 10_u16    ## promotes to i32 (needs 17 bits)
            wide = 1_u64 + (-1_i32) ## needs 65 bits ⇒ i128
            byte = 7_u8
            total = total * 10 + byte  ## i64 and u8 ⇒ i64

            precise = 1_000_000 + 0.5_f64  ## float wins ⇒ f64
            count: i32 = 3
            mean = count * 0.5     ## float wins ⇒ f64
            q = 7_i32 // 2_i64     ## promotes to i64
            ```
    *   **Division family:**
        -   `/` (float division): follows promotion rules above; integer / integer yields `f64`. The result follows IEEE-754: a non-zero value divided by zero is `+Inf` or `-Inf`, and `0.0 / 0.0` (or any `NaN` operand) is `NaN`. No error is raised. `//`, `%` and `/%` are integer operations and still raise `DivisionByZeroError` for a zero divisor.
            ```able
            1.0 / 0.0     ## inf
            -1.0 / 0.0    ## -inf
            0.0 / 0.0     ## NaN (NaN != NaN, §14)
            1 / 0         ## inf: i32 / i32 yields f64
            1 // 0        ## raises DivisionByZeroError
            ```
        -   `//` (Euclidean integer division): integers only. Defines `q` and `r` such that `a = b * q + r` and `0 <= r < |b|` when `b != 0`. If `b > 0`, this matches `q = floor(a / b)`; if `b < 0`, it matches `q = ceil(a / b)`. Zero divisor **raises** `DivisionByZeroError`. Examples: `5 // 3 = 1`; `-5 // 3 = -2`; `5 // -3 = -1`; `-5 // -3 = 2`.
        -   `%` (Euclidean remainder): integers only. `r` is the non-negative remainder from the Euclidean pair above. Zero divisor **raises** `DivisionByZeroError`. Examples: `5 % 3 = 2`; `-5 % 3 = 1`; `5 % -3 = 2`; `-5 % -3 = 1`.
        -   `/%` (Euclidean div-with-remainder): integers only. Returns `DivMod<T> { quotient: T, remainder: T }` where `T` matches the operand integer type. Uses the same `q`/`r` as `//`/`%`; zero divisor **raises** `DivisionByZeroError`.
        -   If the computed quotient or remainder does not fit in the operand integer type (e.g., `min_int // -1`), **raise** `OverflowError`.
    *   **Exponentiation (`^`):**
        -   Floats: follows IEEE-754; negative exponents allowed; `NaN`/`Inf` propagate per host rules.
        -   Integers: defined for non-negative exponents; negative exponents on integers are a runtime error. Overflow raises `OverflowError`.
        -   The exponent may be any integer type (or a float when the base is a float); the result has the base's type, and neither operand is promoted.
    *   **Ratio-aware operations:** The standard library provides a `Ratio` type (`num: i64`, `den: i64`, `den > 0`, gcd-reduced) plus `to_r()` conversions on integers/floats. Arithmetic on `Ratio` mirrors `+`, `-`, `*`, `/` with exact rational results; mixed Ratio/primitive operations follow the Ratio implementation rules (see §6.12.3).
    *   Integer overflow (O1):
        -   Checked by default. On overflow in `+`, `-`, `*`, raises a runtime exception `OverflowError { operation: "integer overflow" }` (§11.3.2).
        -   Integer division and remainder (`//`, `%`, `/%`) by zero already raise `DivisionByZeroError`.
        -   Every fixed-width integer type `T` (`i8`, `i16`, `i32`, `i64`,
            `i128`, `u8`, `u16`, `u32`, `u64`, and `u128`) provides these
            intrinsic instance methods:
            -   `wrapping_add(self: T, rhs: T) -> T`
            -   `wrapping_sub(self: T, rhs: T) -> T`
            -   `wrapping_mul(self: T, rhs: T) -> T`
            -   `saturating_add(self: T, rhs: T) -> T`
            -   `saturating_sub(self: T, rhs: T) -> T`
            -   `saturating_mul(self: T, rhs: T) -> T`
            -   `checked_add(self: T, rhs: T) -> ?T`
            -   `checked_sub(self: T, rhs: T) -> ?T`
            -   `checked_mul(self: T, rhs: T) -> ?T`
        -   These methods do not apply numeric promotion: receiver and
            argument must have the same concrete integer type. The ordinary
            left-to-right method-call evaluation order applies, and each
            operand is evaluated exactly once.
        -   Wrapping arithmetic computes the mathematical result modulo
            `2^N`, where `N` is the type width. A signed result reinterprets
            that bit pattern using two's-complement representation.
        -   Saturating arithmetic returns the exact mathematical result when
            representable and otherwise clamps to the type's minimum or
            maximum value.
        -   Checked arithmetic returns the exact result when representable and
            `nil` on overflow. It does not raise `OverflowError` for arithmetic
            overflow.
        -   These names are reserved intrinsic methods on the primitive
            integer types. User method sets and implementations cannot replace
            their behavior. They do not change the raising semantics of the
            corresponding operators.
*   **Comparison (`>`, `<`, `>=`, `<=`, `==`, `!=`):** Compare values, result `bool`. Two integers compare by mathematical value whatever their widths and signedness (`-1_i32 < 1_u32` is `true`; `i128` against `u128` needs no wider type). An integer compared with a float, or two floats, convert per P1 step 2 first. Other equality/ordering behavior relies on standard library interfaces (`PartialEq`, `Eq`, `PartialOrd`, `Ord`). See §14.
*   **Logical (`&&`, `||`, `!`):**
    *   The operands need not be `bool`: `nil` and `false` are falsy, every other value is truthy (§6.11). The left operand of `&&` and `||` and the operand of `!` are conditions: they may not be of a type with an error beside another value. A value to use after a failure is written with `or`: `load() or { "" }`, not `load() || ""`.
    *   `a && b` (AND):
        -   Evaluate `a`. If `a` is falsy, result is `a` (no evaluation of `b`).
        -   Otherwise, evaluate `b` and return `b`.
        -   Type: union of operand types after flow; commonly `TypeOf(a) | TypeOf(b)`.
    *   `a || b` (OR):
        -   Evaluate `a`. If `a` is truthy, result is `a` (no evaluation of `b`).
        -   Otherwise, evaluate `b` and return `b`.
        -   Type: union of operand types after flow; commonly `TypeOf(a) | TypeOf(b)`.
    *   `!x` (NOT): Returns a `bool` equal to `false` iff `x` is truthy, `true` iff `x` is falsy.
    *   Object identity is preserved for returned operands (no coercion); only `!` yields a `bool`.
*   **Bitwise (`.&`, `.|`, `.^`, `.<<`, `.>>`, `.~`):**
    *   `.&`, `.|`, `.^`: Standard bitwise AND, OR, XOR on integer types (`i*`, `u*`).
    *   `.<<`, `.>>` (Shift semantics, S1):
        -   The shift count may be any integer type; the result has the left operand's type, and neither operand is promoted. Shift count must be in range `0..bits` for the left operand's type. Out-of-range shift counts raise `ShiftOutOfRangeError { shift }`, where `shift` is the offending count as an `i32` (§11.3.2).
        -   Right shift of signed integers is arithmetic (sign-extending), matching Go semantics; right shift of unsigned integers is logical (zero-filling).
        -   Left shift discards the bits shifted out of the left operand's width and never raises `OverflowError` (`1_i8 .<< 7` is `-128`, `255_u8 .<< 4` is `240`).
    *   `.~` (Bitwise NOT): Unary operator, performs bitwise complement on integer types.
*   **Unary (`-`):** Arithmetic negation for signed integers and floats.
    *   Negating the minimum value of a fixed-width integer raises `OverflowError { operation: "integer overflow" }`.
    *   Unary `-` on an unsigned value is a compile-time error (dynamic code raises a runtime error). A `-` written directly before an integer literal forms a negative literal instead (§6.1.1), which fits no unsigned type.
*   **Member Access (`.`):** Access fields/methods, UFCS, static methods. See Section [9.4](#94-method-call-syntax-resolution).
*   **Function Call (`()`):** Invokes functions/methods. See Section [7.4](#74-function-invocation).
*   **Indexing (`[]`):** Access elements within indexable collections (e.g., `Array`). Relies on standard library interfaces (`Index`, `IndexMut`). See §14.
*   **Range (`..`, `...`):** Create `Range` objects (inclusive `..`, exclusive `...`). See Section [8.2.5](#825-range-expressions).
*   **Declaration (`:=`):** Declares/initializes new variables. Evaluates to RHS. See Section [5.1](#51-operators---).
*   **Assignment (`=`):** Reassigns existing variables or mutates locations. Evaluates to RHS. See Section [5.1](#51-operators---).
*   **Compound Assignment (`+=`, etc.):** Shorthand (e.g., `a += b` is like `a = a + b`, with the parts of `a` evaluated once; order in §5.3.1). Acts like `=`.
*   **Pipe Forward (`|>`):** Binds tighter than assignment, looser than `||`/`&&`.
    - Evaluate the LHS (`subject`), then evaluate the RHS once to a callable value.
    - Invoke that callable with `subject` prepended as the first argument, followed by any explicit RHS arguments (if the RHS is itself a partially applied callable).
    - If the RHS is not callable, this is an error. If the callable expects more args than supplied, the result is a partial application; if too many are supplied, it is an error.
    - Placeholders (`@`, `@n`) remain available to build RHS callables concisely; bare `@` is equivalent to `@1`. The RHS can be any expression yielding a callable—parentheses are not required.
    - Examples: `x |> (@ + 1)` applies the unary lambda to `x`; `5 |> add` yields a partial expecting the second argument; `5 |> @ * @ |> @ + @` applies successive placeholder lambdas and yields `50`.
    - A function of a type is a callable like any other: `"Ann" |> User.new` is `User.new("Ann")`.
*   **Low-precedence Pipe (`|>>`)**: Identical semantics to `|>` but with lower precedence than assignment. Useful for post-processing an assignment’s value without extra parentheses:
    - `a = 5 |>> print` parses as `(a = 5) |>> print`, performs the assignment, then pipes the resulting value to `print`.

Compound assignment semantics:
*   Supported forms: `+=`, `-=`, `*=`, `/=`, `%=`, `.&=`, `.|=`, `.^=`, `.<<=`, `.>>=`. The exponent form `^=` is not supported.
*   Desugaring: `a OP= b` is defined as `a = a OP b`, where `OP` is the corresponding binary operator; the steps and their order are in §5.3.1.
*   Single evaluation (C1): `a` is evaluated exactly once. The compiler lowers to an assignment to the same storage location without re-evaluating addressable subexpressions on the LHS.
    -   Example: `arr[i()] += f()` evaluates `i()` once, not twice.
*   Types: Assignment follows the same rules as plain `=` of the desugared form; the target of `a` must be assignable from the result type of `a OP b`.

Precedence examples:
```able
a = x |> (@ + 1)      ## parses as a = (x |> (@ + 1))
a := x |> (@ + 1)     ## same, with declaration
ok = cond || x |> check       ## parses as ok = ((cond || x) |> check) because |> binds looser than ||
a = 5 |>> print    ## parses as (a = 5) first, then pipes the resulting value to print
```

#### 6.3.3. Overloading (Via Interfaces)

Operators are tied to standard interfaces (`Add`, `Sub`, `Mul`, `Div`, `Rem`, `Neg` (for unary `-`), `Not` (for bitwise `.~`), `BitAnd`, `BitOr`, `BitXor`, `Shl`, `Shr`, `PartialEq`, `Eq`, `PartialOrd`, `Ord`, `Index`, `IndexMut`). Their language contracts are defined in §14. Note that logical `!` is not overloaded.

Primitive numbers implement the operator interfaces through kernel built-ins (§14.1.4), so generic code can use operators on them (`fn twice<T>(x: T) -> T where T: Add T T { x + x }`) and methods such as `5.add(1)` exist. Every operator uses the implementation in scope for the expression (§10.2.5, including `using` declarations, §10.3.5). When both operands are primitive numbers, P1 promotion (§6.3.2) first gives them one type; the implementation for that type then computes the result, which with the kernel's implementations is the same-type operation of §6.3.2. Otherwise the operator uses the left operand's implementation for the right operand's type. Implementations are selected at compile time, so an operator whose selected implementation is the kernel's compiles to the plain operation.

> **Operator participation rule:** User code cannot define new operators or overload existing ones directly. The only way for a custom type (e.g., a struct) to participate in an operator is to implement the corresponding standard interface (`Add`, `Eq`, `Index`, etc.). If the interface is not implemented (or not in scope), the operator is unavailable for that type. This keeps the grammar fixed and makes operator behavior explicitly tied to the shared interface contracts.

Operator-to-interface mapping:

- `+` → `Add`
- `-` (binary) → `Sub`; `-` (unary) → `Neg`
- `*` → `Mul`; `/` → `Div`; `%` → `Rem`
- `.&` → `BitAnd`; `.|` → `BitOr`; `.^` → `BitXor`
- `.<<` → `Shl`; `.>>` → `Shr`; `.~` → `Not` (bitwise complement)
- `==`, `!=` → `PartialEq`/`Eq`
- `<`, `>`, `<=`, `>=` → `PartialOrd`/`Ord`
- `[]` (indexing) → `Index`; `[]=` (mutation) → `IndexMut`

These operations are available only when a single applicable implementation is visible in scope per the import-scoped model.

Unnamed implementations of these operator and comparison interfaces whose implementing type and operand types are all primitive numbers are reserved for the kernel; declaring one (e.g., `impl Add i64 i64 for i32`) is a compile-time error. A named one (`Desc = impl Ord for i64`) is allowed and is used wherever it is selected: by an explicit call (§10.3.3), a `using` clause, or a `using` declaration, which then also governs operators in its region (§10.3.5). Implementations that involve a non-primitive type are ordinary:

```able
impl Mul Vec2 Vec2 for f64 { fn mul(self: Self, v: Vec2) -> Vec2 { Vec2 { x: self * v.x, y: self * v.y } } }
2.0 * v    ## uses the implementation above
```

The right operand converts to the operand type of such an implementation as the argument of a function would (§6.3.2, §7.7). An implementation for the operand's own type goes first; otherwise the closest type is taken, and two that are equally close are a compile-time error that names both. The left operand never converts, like the receiver of a method, and the operators on two primitive operands keep their own rules (§6.3.2).

```able
impl Mul i64 Money for Money { fn mul(self: Self, n: i64) -> Money { ... } }
count: i32 := 3
price * count      ## as `price.mul(count)`: the i32 converts to an i64
```

#### 6.3.4. Safe Navigation Operator (`?.`)

`?.` short-circuits member access and method calls when the receiver is `nil`. It is primarily used to traverse optional values without repeatedly writing `match`/`if` guards.

*   **Syntax:**
    ```able
    receiver?.field
    receiver?.method(args...)
    receiver?.field?.nested_field   ## chaining is allowed
    ```
    `receiver` may be any expression. `field`/`method` resolution follows the same rules as normal `.` access (§6.3, §7.4). Safe navigation does not currently apply to indexing; use helper methods (e.g., `arr?.get(i)`) for containers.
*   **Evaluation order:**
    1. Evaluate `receiver` exactly once.
    2. If it evaluates to `nil`, the entire `?.` expression evaluates to `nil` immediately; subsequent field/method lookups and argument expressions are skipped.
    3. If it is non-`nil`, the operator behaves like standard `.` access: resolve the member/method, then (for calls) evaluate arguments left-to-right and invoke the method.
*   **Typing:**
    -   Let the underlying access (if performed via plain `.`) have type `T`. Then `receiver?.member` has type `?T` (i.e., `nil | T`).
    -   The usual union simplification rules apply (`nil | ?U` collapses to `?U`).
    -   When chaining (`a?.b?.c`), each step adopts the `?`-wrapped result of the previous step, so the final type reflects the deepest access that actually executes.
*   **Method calls:** `receiver?.method(args...)` returns `?R`, where `R` is the method’s return type. Arguments are evaluated only when the receiver is non-`nil`.
*   **Side effects:** Because the receiver evaluates even when it is `nil`, any side effects in the receiver expression still occur. Side effects in arguments execute only when the receiver is non-`nil`.
*   **Diagnostics:** Using `?.` on a value whose type statically excludes `nil` is permitted (it simply behaves like `.`), but linters may warn about redundant usage. Applying `?.` to something that cannot be treated as a member access (e.g., literals without fields) is a compile-time error.

Examples:

```able
user: ?User = find_user(id)
name = user?.profile?.display_name or { "Guest" }

timeout_ms = config?.network?.timeouts?.connect or { 1_000 }

fn maybe_length(s: ?String) -> ?i64 {
  s?.len_bytes()
}

log(user?.session()?.token or { "no session" })
```

Each expression above returns `nil` if any receiver in the chain is `nil`; otherwise it produces the same value as the corresponding `.` access. The helper `len()` is shown for illustration; it follows ordinary lookup rules once the safe-navigation step succeeds.

#### 6.3.5. Type Cast Operator (`as`)

The `as` operator performs an **explicit, runtime cast** to a target type. It is the single built-in cast facility; all conversions described here are explicit and never implicit (except where other sections explicitly define numeric promotion or type inference rules).

*   **Syntax:** `Expression as TypeExpression`
    -   Casts are left-associative: `x as u8 as i32` is parsed as `(x as u8) as i32`.
    -   `as` binds tighter than `*`/`+` and looser than unary operators (see §6.3.1).
    -   Parentheses are not required unless needed for grouping.
*   **Evaluation:** Evaluate `Expression` exactly once, then attempt to convert it to `TypeExpression`.
*   **Literals:** An array or map literal that is empty or made only of unsuffixed literals takes its type from the target, since it has none of its own: `[] as Array i32`, `[1, 2] as Array i64`. A number is converted instead (N2): `300 as u8` is `44`.

**Typechecking (C1):** A cast is permitted if **any** of the following holds:
1.  The value is already assignable to the target type (including unions, nullable types, and aliases).
2.  Both the source and target are primitive numeric types (`i*`, `u*`, `f32`, `f64`).
3.  The target is an interface type (explicit interface upcast). If the compiler cannot prove the value implements the interface, it permits the cast but the runtime check may fail.
4.  The value is an `Error` whose payload contains a `value` field that is a struct or singleton of the target type (see runtime rule E2 below).
5.  The target overlaps the source's static type: it is (or contains) a member of a union or nullable source, or the source has an interface component. The cast narrows: it yields the value when it has the target type and raises otherwise.

All other casts are rejected by the typechecker. Numeric conversion (N2) applies only when the source's static type is a primitive numeric type. A cast from a union whose members do not overlap the target is rejected, not converted: with `v: i32 | String`, `v as i64` is an error; write `(v as i32) as i64`.

**Runtime semantics:** If any step below fails, the cast raises a runtime exception (a value implementing `Error`).

**N1. Already-compatible values (no-op).**
If the value already matches the target type, the cast returns the value unchanged. This includes unions (e.g., `nil as ?T`) and alias-expanded matches.

**N2. Numeric casts.**
- **int → int:** Perform a bit-pattern cast to the target width and signedness (wrap/truncate as needed).
- **int → float:** Convert to the target float (`f32`/`f64`), rounding per IEEE-754. Precision loss is allowed.
- **float → float:** Convert to the target float width (`f32`/`f64`), rounding per IEEE-754.
- **float → int:** Truncate toward zero, then **range-check** against the target integer bounds.
  - `NaN` or `±Inf` is an error.
  - Out-of-range results raise `OverflowError { operation: "integer overflow" }`.

**N3. Interface upcast.**
If the target is an interface type, the runtime checks whether the value implements that interface and, if so, returns an interface value that captures the implementation dictionary at the cast site (import-scoped). If the value does not implement the interface, the cast raises an exception.

**E2. Error payload unwrap (raised values).**
If the value is an `Error` that carries a `payload["value"]` which is a struct or singleton of the target type, the cast yields that payload value. This supports typed recovery of values raised via `raise`.

**Examples:**
```able
wrapped := 256_u16 as u8             ## int -> int (wraps to 0)
flt     := 42_i32 as f64             ## int -> float
trunc   := 3.9 as i32                ## float -> int (truncates to 3)

point := Point { x: 1, y: 2 }
show  := point as Display            ## interface upcast

v: i32 | String := read()
s     := v as String                 ## narrowing: raises if v is an i32
```

#### 6.3.5.1. Optional Cast (`as?`)

`Expression as? Type` follows the same typing rules as `as`, but evaluates to `?Type`: the value when it has the target type, `nil` otherwise. `Type` may not contain `nil` (`v as? ?String` is an error: `nil` would be ambiguous). On a value of a union, an optional, a result or an interface it is a test and converts nothing (§5.2.7): for `v: i32 | i64`, `v as? i64` is `nil` when `v` is an `i32`. On a plain value it converts as `as` does, and gives `nil` where `as` raises. In a function that is used with several types the value has the type of each call: in `fn num(x) { x as? i32 }`, `num(3)` is `3` and `num("a")` is `nil`, although `"a" as? i32` is an error where the type stands in the source; `x as i32` raises there. It composes with `or`, `!` and `!!`:

```able
name := v as? String or { "" }
name := (v as? String)!
```

### 6.4. Function Calls

See Section [7.4](#74-function-invocation).

### 6.5. Control Flow Expressions

`if/elsif/else`, `match`, `breakpoint`, `rescue`, `do`, `:=`, `=` evaluate to values. See Section [8](#8-control-flow) and Section [11](#11-error-handling). Loops (`while`, `for`) evaluate to `void` on normal completion; `break` can supply the loop's value.

Assignment/Declaration results: Both `=` and `:=` evaluate to the RHS value; an indexed assignment evaluates to `!Value`, carrying the setter's error, which is raised when the value is not used (§14.1.1). A pattern that may fail appears only in the forms of §5.2, which say what failure does.

### 6.6. String Interpolation

`` `Literal text ${Expression} more text` ``

*   Evaluates embedded `Expression`s (converting via `Display` interface). A method `to_string(self) -> String` in a `methods` block is not the type's text; the compiler warns there when the type has no implementation of `Display`.
*   Concatenates parts into a final `String`.
*   Text segments decode the standard string escapes (`\n`, `\r`, `\t`, `\b`, `\f`, `\\`, quotes, slash, and Unicode escapes) before concatenation. They additionally decode `` \` `` for a literal backtick and `\$` for a literal dollar sign before braces.
*   Multiline strings are supported in both forms:
    -   Backticks: newlines are literal.
    -   Double quotes: newlines are literal characters within the string; standard escapes apply.


### 6.7. Generator Literal (`Iterator { ... }`)

Creates a value implementing `(Iterator T)` by writing imperative code that `yield`s elements on demand. Generators produce values lazily when the consumer calls `next()` on the iterator.

#### Syntax

```able
Iterator { gen => ExpressionList }
Iterator T { gen => ExpressionList }        ## Optional element type annotation
```

-   **`Iterator`**: Introduces a generator literal producing an iterator.
-   **`[T]`**: Optional element type annotation. If provided, all `yield`s must be compatible with `T`. If omitted, `T` is inferred from context or from the union of yielded value types.
-   **`gen`**: Identifier bound to the generator driver within `ExpressionList`.
-   **`ExpressionList`**: Imperative code that may call methods on `gen` (notably `gen.yield(value)` and `gen.stop()`). Last expression's value is ignored.

#### Generator Driver API (within the body)

Note: `IteratorEnd` is a singleton struct used to signal end of iteration; see Section 14 (Core Iteration Protocol) for its definition.

```able
gen.yield(value: T) -> void  ## Yield a value and suspend until next() is called again
gen.stop() -> void           ## Terminate the generator early (subsequent next() => IteratorEnd)
```

#### Typing

-   The generator literal has type `(Iterator T)`.
-   If the annotation `Iterator T { ... }` is present, each `gen.yield(expr)` must type-check as `expr: T'` where `T'` is compatible with `T`.
-   Without an annotation, `T` is:
    -   the context-required element type if present (e.g., a function expects `(Iterator U)`), otherwise
    -   the least upper bound / union of all yielded expression types.
-   A generator that yields no values has element type `T` from context if available; otherwise it is a type error unless an explicit `T` annotation is provided.

#### Semantics

1.  Creation returns an object implementing `Iterator T` with internal suspended state and captured lexical environment.
2.  On `next()`:
    -   Resume execution of `ExpressionList` from the last suspension point until one of:
        -   `gen.yield(v)` is executed: suspend and return `v`.
        -   `gen.stop()` is executed or the body finishes: mark as complete; return `IteratorEnd` and subsequently always `IteratorEnd`.
        -   An exception is raised: propagate the exception to the caller of `next()` (rescuable via `rescue`).
3.  Re-entrancy: It is an error to call `next()` again while the generator is suspended at a `gen.yield` for the same iterator value (single-consumer, sequential usage assumed).
4.  `return` inside the generator body immediately terminates the generator (equivalent to `gen.stop()`).
5.  Local `ensure` blocks run when the generator terminates (normal or via `stop()`/exception).

#### Examples

Simple range generator (inclusive):

```able
fn range_inclusive(start: i32, end: i32) -> (Iterator i32) {
  Iterator i32 { gen =>
    i = start
    while i <= end {
      gen.yield(i)
      i = i + 1
    }
  }
}

for n in range_inclusive(3, 5) { print(n) } ## 3 4 5
```

Ad-hoc generator (filter-map):

```able
fn evens_to_strings(xs: Iterable i32) -> (Iterator String) {
  Iterator String { gen =>
    xs.each(fn (x: i32) {
      if x % 2 == 0 { gen.yield(`even:${x}`) }
    })
  }
}
```

Default `iterator` via generator (ties to Section 14 Core Iteration Protocol):

```able
## In the default of Iterable T.iterator(self)
fn iterator(self: Self) -> (Iterator T) {
  Iterator { gen => self.each(gen.yield) }
}
```

### 6.8. Arrays (`Array T`)

Resizable contiguous sequence of elements of type `T`.

#### Construction and Literals

```able
[]                    ## Array never-typed literal; requires context or annotation
[1, 2, 3]             ## Array i32
[1, 2.0]              ## Array f64: a whole number beside a float (§6.1.1)
[n, 2.0]              ## Array (i32 | f64) with n: i32
arr: Array i32 = []   ## Explicit type annotation
```

#### Typing and Mutability

-   The type `Array T` holds elements of type `T`.
-   Arrays are mutable containers; element mutation uses indexing and requires `IndexMut` in scope.
-   Assignment gives the same array a second name. `xs.clone()` is an array of its own with a clone of each element; `xs.clone_shallow()` is an array of its own with the same elements (§14.1.7).

#### Core Operations

Indexing (returns an `IndexError` value on out-of-bounds):
```able
x = arr[i]                 ## Read element, or return IndexError
arr[i] = v                 ## Write element, or raise the IndexError
r := (arr[i] = v)          ## The assigned value, or the setter's IndexError
```

Safe access:
```able
arr.get(i)    -> ?T        ## nil if out of bounds
arr.set(i, v) -> !void     ## void on success; IndexError if out of bounds
```

Length/capacity:
```able
arr.size()     -> i64
```

Every size, count, capacity, index and offset of something held in memory is an
`i64`: Arrays, Strings (bytes, chars and graphemes), maps, sets, queues and
`Span`s. An `i32` or `u32` index widens to it (§6.3.2). A `u64` does not. There
is no implicit narrowing: a program that keeps a length in an `i32` converts it
(`arr.size().to_i32()!`; the method needs `import able.core.numeric`).

Size limit: an implementation may bound the number of elements of one Array and
the length of one String. An operation that needs more (`push`, `push_all`,
`with_capacity`, `reserve`, a write to `length` or `allocated`, `write_slot`,
String concatenation and repetition) raises an `Error` that names the size asked
for and the limit; elements already stored are unchanged. It never wraps the size. On
the JVM the limit is 2^31 - 8 elements for an Array. A String holds at most
2^31 - 8 UTF-16 code units, or 2^30 - 1 when it has a char above U+00FF.
A read at any `i64` index outside the Array is simply out of bounds.

Push/pop:
```able
arr.push(v)   -> void
arr.pop()     -> ?T        ## nil if empty
```

Iteration:
```able
impl Iterable T for Array T { ... }   ## Provided by the kernel (always in scope, §6.12.0)
for x in arr { ... }
```

Slicing:
```able
arr.slice(start: i64, end: i64) -> !Array T
```

`end` is exclusive. A call is valid exactly when
`0 <= start <= end <= arr.size()`. Invalid bounds return `IndexError` through
the `!` result. A successful call allocates a fresh Array whose length and
capacity are both `end - start`, then shallow-copies the selected element
values in order. Replacing elements, changing length, reserving capacity, or
growing either Array does not affect the other; referenced mutable elements
retain their ordinary value semantics. `Array.slice` never returns a borrowed
host slice or Array view.

#### Semantics

-   Bounds: `arr[i]` and `arr[i] = v` surface `IndexError` via the `Index`/`IndexMut` result (`!`) on out-of-bounds; a write whose value is not used raises it (§14.1.1). `get`/`pop` return `?T`.
-   Direct `set(i, value)` returns `void` after a successful write, even when
    the stored element is `nil`, `false`, or an `Error`. Indexed assignment
    retains its assigned-value result (§5.3 and §14.1.1); assigning `nil`
    successfully still yields `nil`, which postfix `!` propagates.
-   Slicing: `slice(start, end)` uses the end-exclusive bounds and independent
    shallow-copy result specified above.
-   Growth: Amortized doubling
-   Equality/Hashing: Derive from elementwise comparisons if `T: Eq/Hash` (via interfaces in Section 14).
-   See §6.12.2 for the required standard library helper methods (size/push/pop/etc.).

#### Examples

```able
arr: Array i32 = []
arr.push(1)
arr.push(2)
arr[0] = 3
first = arr.get(0) or { 0 }
sum = 0
for x in arr { sum = sum + x }
```

### 6.9. Lexical Details (Comments, Identifiers, Literals)

This section defines source comments and identifier rules.

#### Line Comments

-   Start with `##` and continue to end-of-line.
-   Inside string/interpolated literals, `##` is treated as ordinary text.
-   Block comments are not supported.
-   Doc comments are not supported; use ordinary line comments.

#### Identifiers

-   Source text is UTF-8 (Go-style). Byte Order Mark (BOM) is not permitted. End-of-line may be LF or CRLF.
-   Identifiers use Unicode rules like Go:
    -   identifier = letter { letter | digit }
    -   letter = Unicode letters (categories Lu, Ll, Lt, Lm, Lo, Nl) or `_`
    -   digit  = Unicode decimal digits (category Nd)
-   No normalization is applied; different Unicode sequences are distinct identifiers.
-   Keywords are reserved and cannot be used as identifiers, except as the names of functions, methods and packages (§2).

#### Statement Termination and Line Joining

-   Newlines separate expressions/statements. Semicolons are optional and generally not used.
-   Implicit line joining applies within open delimiters `(` `[` `{` until their closing counterpart.
-   A line that starts with a binary operator, `.`, `?.`, `|>`, `else`, `elsif`, `or`, `rescue` or `ensure` continues the expression before it, inside brackets as well as outside. Empty lines and comments may stand between the two. A `+` or `-` continues only with a space after it (`-x` starts a new expression), and `.~x` starts a new one as well.

#### Trailing Commas

-   Trailing commas are permitted in array literals, struct literals, and import lists.
-   Trailing commas are disallowed in argument lists.

#### Numeric Literals

-   Integer bases: decimal, binary `0b...`, octal `0o...`, hexadecimal `0x...`.
-   Leading zero in a decimal literal is acceptable and does not imply octal.
-   A single underscore `_` is permitted as a separator between two digits; two in a row are not (`1__0`), nor is one at the start or end of the literal, nor adjacent to base prefixes or type suffixes.
-   Type suffixes are allowed and use the form `_<kind>` (e.g., `_i64`, `_u16`, `_i128`, `_u128`). The suffix determines the literal's type; otherwise, type is from context.
-   Floating-point literals support decimal forms (with optional exponent). Hexadecimal float forms are not recognized. No special `NaN` or `Inf` tokens.

### 6.10. Dynamic Metaprogramming (Interpreted)

Able supports a dynamic, interpreted metaprogramming mode that lets you define packages and package-level items (interfaces, impls, functions, structs, unions, methods) at runtime. Dynamic items are:

-   executed by the interpreter (not compiled ahead-of-time),
-   dynamically typed (no static typechecking on newly created items), and
-   usable from compiled code via explicit dynamic bridges and late-bound imports, keeping a clean separation from statically compiled code.

Because dynamic items are not statically checked, the static pattern rules (§5.2, §8.1.2) become run-time checks that fail loudly: a declaration, assignment or `for` pattern that fails to match, and a `match` with no matching clause, raise `MatchError` (a standard error in `able.core.errors`, alongside `UnwrapError`; its message says which). `match?`, `as?`, conditions and `else` blocks behave as in static code.

Code loaded at run time otherwise follows the rules of a file:

-   A second `:=` for a name in one scope is an error (§5.1), also in a later `def` of the same package: `count = 5` gives the variable another value, `count := 5` fails. Functions, types and implementations are replaced by a later `def`.
-   It sees methods and implementations of a package only through an `import` of its own (§13.4); the imports of the program that loads it do not count. Each package remembers its imports from one `def` to the next.
-   An empty array whose element type nothing says (§6.8), such as the one in `first([])` or `items := []`, is not an error: its elements can be anything.
-   A parameter of a function literal whose type nothing in the loaded piece says (§7.2.2), as in `double := { x => x * 2 }`, is not an error either: it can be anything, and so can the result. `double(3)` and `double(1.5)` both work in a later piece, and `double(true)` fails when it runs.

#### Static vs Dynamic Realms

-   Static realm: compile-time symbol table (types/functions/packages) resolved by `import`; used for static typing and dispatch; immutable at runtime.
-   Dynamic realm: runtime symbol table (packages and items created/extended at runtime); resolved by `dynimport`; does not affect static typing or static dispatch.
-   Cross-realm interactions are explicit via `dynimport`, `dyn.package/def_package`, and interface adapters like `dyn.as_interface`.
-   `using` clauses and declarations (§10.3.5) in dynamic code are resolved when the code runs; an unknown or unmatched implementation raises an `Error`.

#### Package Objects and Definition

Dynamic code is organized into package objects (dynamic namespaces):

```able
## Get an existing package (dynamic or compiled-backed) as a dynamic package object
dyn.package(fully_qualified_name: String) -> !dyn.Package

## Define a new dynamic package; returns its package object
dyn.def_package(fully_qualified_name: String) -> !dyn.Package

methods dyn.Package {
  ## Define declarations inside this package's namespace using Able source text (interpreted).
  ## Valid constructs: interfaces, impls (including `derive`), package-level functions, structs, unions, methods.
  fn def(self: Self, code: String) -> !void

  ## Evaluate Able source text in this package and return the last value (or `void`).
  fn eval(self: Self, code: String) -> !Value

  ## Take this package out of the program (see "Removing a Package").
  fn remove(self: Self) -> void
}

## Evaluate Able source text in the implicit dynamic package "dyn.eval".
dyn.eval(code: String) -> !Value
```

Note: `Value` here denotes the runtime value produced by evaluation; `eval` is dynamically typed and does not participate in static inference.

A successful `def` returns the actual `void` value; a failure returns its
`Error`, preserving diagnostic payload and identity. Unlike definition,
evaluation preserves the source's result: evaluating explicit `nil` returns
`nil`. Completion APIs do not alter the propagation rules for transparent
unions. For example:

```able
fn install() -> !void {
  p := dyn.def_package("example")!
  p.def("fn answer() -> i32 { 42 }")!
  void
}
fn main() -> void {
  install() or { err => raise err }
}
```

`install` accepts a propagated `Error`. A statically checked `main() -> void`
must handle that failure explicitly; it cannot use `install()!` to discard it.
A `main() -> !void` may propagate it with `install()!` (§15.3), and any
function may raise it with `install()!!` (§11.2.3).

A `derive` declaration (§10.2.6) in dynamic code is checked when `def`
evaluates it; a field that does not implement the derived interface makes
`def` return an `Error`.

Package headers inside `def`:
-   A `package` header in code passed to `def` (or `eval`) follows the single-segment grammar of §13.2. If the code begins with `package tools` and `p` is bound to package `root`, the definitions land in `root.tools`, a subpackage of `p`.
-   A dotted header such as `package other.tools` is a parse error. To define into a package elsewhere, obtain that package object by its fully qualified name and call `def` on it:
    ```able
    root := dyn.def_package("root")!
    root.def("package tools\nfn version() -> i32 { 1 }")!   ## root.tools

    tools := dyn.def_package("other.tools")!
    tools.def("fn version() -> i32 { 2 }")!                  ## other.tools
    ```

Special-form block sugar:
-   `p.def { ... }` is sugar for passing the enclosed Able source to `p.def("...")`. The block uses normal Able grammar (braces; no special `end`).

#### Removing a Package

`remove()` takes a package that was made at run time out of the program, with the packages below it that were made at run time.

```able
space := dyn.package("plugins.dragon")!
space.remove()
```

-   Its name is free. `dyn.package(name)` returns its usual `Error`, and `dyn.def_package(name)` makes a new, empty package, without the imports and variables of the old one.
-   Objects, functions and running tasks that are still in use go on working as before, the calls between functions of the removed package included.
-   A name bound by `dynimport`, or imported by another package loaded at run time, is looked up where it is used: after the removal that use raises the usual `Error` for a missing package, or finds the new package of that name.
-   `def` and `eval` on the removed package object return an `Error` ("the package plugins.dragon was removed"), also when a new package has the name. Removing it again does nothing.
-   A package that is compiled into the program cannot be removed; `remove` raises an `Error` and leaves it as it is, with what `def` has added to it.
-   Beside other tasks, a lookup finds the package either as before the removal or as after it. A `def` that is running completes before it or returns the `Error`.

**Memory.** A removed package, and a version of a function, type or implementation that a later `def` has replaced, is garbage like any other value: its memory is released once no object, function or task of it is in use. A package that is not removed stays, since its name can be looked up at any time.

#### Dynamic Imports and Late Binding

-   Use `dynimport` (not `import`) to bind names from dynamic packages:
    ```able
    dynimport foo.{bar}
    ```
-   Late binding: names introduced by `dynimport` are resolved at use time. If `foo.bar` is redefined later via `p.def`, subsequent calls to `bar()` see the new definition.
-   Failure modes: A `dynimport` inside a function or block needs its package and names when it runs, and raises an `Error` there if one is missing or private, whether or not the name is used later. A `dynimport` at package level runs before the program can define a package, so its names are looked up where they are used, and the use raises the `Error`. Calling a name that is not callable raises an `Error` at the call.

#### Interop Surfaces

-   Compiled → dynamic:
    -   Call dynamic functions/values via late-bound `dynimport` names.
    -   Or use reflective helpers (e.g., `dyn.call`, `dyn.construct`) if provided by the standard library.
-   Dynamic → compiled:
    -   Dynamic code can call exported compiled functions/types via a host binding table provided to the interpreter.
-   Interface adapters:
    -   To use dynamic objects with static code through interface lenses, adapt them explicitly: `dyn.as_interface(value, Display) -> ?Display`. Only object-safe methods are callable via interface-typed values.
    -   `as_interface` finds the implementations declared in the value's own (dynamic) package together with those statically visible at the call site; no `dynimport` is required. It returns `nil` when neither supplies one.

#### Concurrency and Safety

-   Thread-safety: `dyn.package`, `dyn.def_package`, `dynimport`, and `p.def` are thread-safe. Redefinitions are atomic at symbol granularity.
-   Races: Late-bound lookups observe either the old or new definition; behavior is well-defined at the granularity of whole-symbol replacement.
-   Errors: Parse errors, missing names, arity/shape mismatches return `Error` from dynamic APIs or raise during invocation. Messages about loaded code start with its package and the line and column in the text that was given: `plugins.miner:3:5 unknown function missing`. `dyn.Package.eval`/`dyn.eval` surface `ParseError` with `is_incomplete=true` when a syntax error is detected at end-of-input (useful for REPLs).

#### Performance and Deployment

-   The interpreter is part of the standard Able runtime when dynamic features are used; dynamic facilities are available whenever the interpreter is present.
-   Implementations may JIT or bytecode-compile dynamic functions internally; this is not visible at the language level.

#### Compiled Execution Boundary (AOT Targets)

-   **Static execution:** In compiled targets, all statically-resolved code (imports via `import`, ordinary functions/methods/operators/control flow) must execute as compiled code, without interpreter involvement.
-   **Dynamic-only interpreter use:** The interpreter is invoked only when dynamic features are exercised (`dynimport`, `dyn.package`, `dyn.def_package`, `dyn.eval`, or other dynamic metaprogramming facilities).
-   **Explicit boundary:** Crossing from compiled code into dynamic execution is explicit at the call site (no silent fallback). If the compiler cannot compile a static construct, it is a compile-time error rather than a runtime fallback.
-   **Bidirectional interop:** Dynamic code may call compiled functions through a host binding table. Compiled values must be convertible to dynamic values and back; conversion failures raise `Error`.
-   **No interpreter without dynamic features:** A compiled program that does not use dynamic features must not initialize or depend on the interpreter at runtime.

#### Staged v12 Enforcement Status (Current Go Toolchain)

-   `able build` defaults to static no-fallback policy for non-dynamic programs. Statically unresolved call/member/dispatch paths are compile-time errors unless an explicit implementation override flag is used for migration/debug.
-   Static generated `main.go` uses no-bootstrap execution (`RegisterIn(nil, entryEnv)` then compiled `RunRegisteredMain`) and must not call interpreter program evaluation for non-dynamic entry modules.
-   In no-interpreter static runtime mode, compiled helpers must not consult interpreter registries. Alias expansion and interface-constraint revalidation for generic interface dispatch must instead be satisfied either during lowering/typechecking or through compiler-emitted runtime-independent metadata/helpers. Dynamic features still require explicit boundary entry and interpreter presence.

#### `runtime.Value` Usage Categories (Staged AOT Policy)

For staged v12 AOT targets, a dynamic carrier representation (Go toolchain term: `runtime.Value`) is allowed only in these categories:

-   **Explicit dynamic-boundary crossing:** values/callables passed between compiled static code and dynamic execution (`dynimport`, `dyn.package`, `dyn.def_package`, `dyn.eval`, dynamic callback entry).
-   **Residual runtime-polymorphic adaptation paths:** interface/existential dispatch and callable adaptation only when the concrete receiver/callee is not statically known at the call site **and** the semantics cannot be represented with host-native compiled polymorphism.
-   **Host/ABI conversion points:** extern wrappers, host error adaptation, and runtime bridge glue required to preserve Section 16 semantics.
-   **Runtime service payloads:** scheduler/error/diagnostic payload transport where values are intentionally modeled as dynamic runtime data.

Polymorphism lowering priority for compiled targets:

1.  Direct concrete/static dispatch.
2.  Host-native polymorphism (for Go targets: concrete methods, Go interfaces, and generic specialization/monomorphized forms where applicable).
3.  Dynamic-carrier adaptation (`runtime.Value`-based) only when (1) and (2) cannot preserve Section 10 semantics for the given call site.

`runtime.Value` is **not** a permitted lowering strategy for otherwise-static semantics. In particular, compilers must not require dynamic-carrier locals/dispatch for:

-   statically-typed local bindings/assignment,
-   statically-resolved function/method calls,
-   typed `Array` hot paths (`push`, `len`, `get`, `set`, indexing, and tight loops),
-   static control-flow lowering (`if`, `while`, `for`, `match`) when no dynamic feature is used.
-   nominal/user-defined value representation where concrete host types are available (for Go targets: concrete struct/union/interface-backed compiled representations), i.e., no generic object-model carrier for ordinary static data paths.

If a static construct would require introducing a disallowed dynamic-carrier path, compilation MUST fail (Section "Compiler Failure Semantics for Static Code"), rather than silently routing through interpreter fallback.

#### Compiler Failure Semantics for Static Code (AOT Targets)

-   If a construct is statically analyzable but cannot be lowered by the compiler, compilation MUST fail.
-   The compiler MUST NOT silently route static code through interpreter evaluation to "make it work."
-   At minimum, failures report:
    -   the source location (module + span),
    -   the construct/call site that failed lowering,
    -   the semantic reason category (`unsupported_static_lowering`, `unresolved_static_dispatch`, `missing_compiled_dependency`, or equivalent implementation-defined wording).
-   This rule applies to static calls, static method dispatch, interface dispatch generation, overload lowering, and static stdlib/kernel references.

#### Compiled Runtime ABI Contract (AOT Targets)

The compiled ABI is a language-level contract (not a public memory-layout guarantee). Backing representations may vary by runtime, but these observable behaviors are required:

-   `Array T`: mutable indexed sequence with stable runtime identity, preserving semantics for allocation, indexing, slicing/ranging, length/capacity, and iteration.
-   `BigInt`: stdlib-defined numeric type compiled as ordinary Able code (not a required kernel primitive); it relies on compiled arrays/numeric operators and must not require interpreter fallback for static programs.
-   `Ratio`: runtime/core numeric type preserving normalized ratio arithmetic/comparison semantics defined in this spec.
-   `String`: immutable UTF-8 text value preserving string/char/byte semantics defined in this spec.
-   `Channel T`, `Mutex`, `Future T`: runtime-managed concurrency values preserving Section 12 semantics for scheduling, cancellation, synchronization, visibility, and error behavior.
-   user-defined nominal values (`struct`, `union`, interface views) in static compiled execution: lowered to host-native compiled representations and dispatch paths; interpreter object-model execution is not permitted unless crossing an explicit dynamic boundary.

Compiled code and dynamic code must exchange these values through the explicit boundary without changing language semantics.

#### Compiled Interface Dispatch and Overload Model

-   For statically-known concrete receivers/arguments, implementations MAY emit specialized direct-call paths (monomorphized lowering).
-   For interface-typed/runtime-polymorphic values, compiled output MUST preserve the same coherence/specificity rules as Section 10.
-   Dispatch realization MAY use host-native polymorphism, generated dispatch tables, or a hybrid, so long as observable Able semantics are unchanged.
-   For Go AOT targets, statically representable polymorphism SHOULD be lowered into native Go polymorphism before introducing dynamic-carrier dispatch helpers.
-   Dynamic-carrier dispatch helpers are reserved for residual cases that cannot be represented with host-native polymorphism while preserving Able semantics.
-   Overload resolution in compiled code MUST be semantically equivalent to interpreter/typechecker resolution:
    -   statically-resolved overloads dispatch directly,
    -   runtime-checked overload dispatchers preserve the same deterministic selection and error behavior.
-   Missing interface implementation or overload match in compiled execution must raise the same category of runtime `Error` as interpreter execution for the same program state.

#### Compiled Stdlib/Kernel Resolution Requirements

-   Compiled targets MUST resolve and include the canonical kernel and required stdlib packages as compiled artifacts.
-   Resolution order follows Section 13 package search rules; the selected roots are fixed at compile time for a given build.
-   If a required kernel/stdlib module cannot be resolved for compiled linking, compilation MUST fail (`missing_compiled_dependency` class).
-   User packages cannot shadow canonical kernel/stdlib identities in compiled builds; collisions are build-time errors.

#### Compiled <-> Dynamic Boundary Conversion Rules

Conversions across the explicit boundary are required for:

-   primitives (`bool`, integers, floats, `char`, `String`, `nil`, `void`-equivalent),
-   structured values (`Array`, maps/sets, structs/unions),
-   callable values (functions/methods/closures where supported),
-   error values (`Error`).

Normative requirements:

-   Successful conversions preserve language-visible semantics (value meaning, callable behavior, and required identity/aliasing properties for mutable/shared runtime values).
-   Numeric narrowing/sign or shape mismatches, interface/type mismatches, unsupported value kinds, or invalid callable adaptation MUST raise `Error` at the boundary (never silently coerce to unrelated values).
-   Boundary conversion failures are runtime errors surfaced at the explicit dynamic call site.

#### Examples

Package-oriented usage with relative nesting:
```able
## In dynamic/interpreted execution
p = dyn.package("Qux")!
p.def {
  package Foo;
  import io.{puts}
  fn bar() { puts("hi") }
}

## From compiled code, bind a late-resolving reference to bar.
## This file sits in package Qux's directory, so its full path is Qux.Client.
package Client
dynimport Qux.Foo.{bar}
fn baz() {
  bar()  ## resolves at call time to current Qux.Foo.bar
}
```

Defining a new dynamic package and using a dynamic type:
```able
p2 = dyn.def_package("foo")!
p2.def(`struct Point { name: String, x: i32, y: i32 }`)!
dynimport foo.{Point}
pt := Point { name: "blah", x: 12, y: 82 }
```

This facility deliberately avoids static type guarantees; it offers a clear, explicit bridge between compiled and interpreted worlds via `dynimport`, dynamic package objects, and interface adapters.


### 6.11. Truthiness and Boolean Contexts

A condition may be a value of any type, not only a `bool`. Conditions are those of `if`, `elsif` and `while`, the guards of `match` and `rescue` clauses, the left operand of `&&` and `||`, and the operand of prefix `!`.

1. `nil` and `false` are falsy. Every other value is truthy, `0`, `""`, an empty array, `void` and errors included.
2. `&&` and `||` return one of their operands; `!` returns a `bool` (§6.3.2).
3. **A condition may not hide an error.** It is a compile-time error when the type of a condition has an error beside a value other than `nil`: `!T`, `!bool`, `!void`, `MyError | T`. The error would count as true, and nobody would see it. The program says what is to happen with it:
   - `or { nil }` or `or { false }` when the reason does not matter: `if page := load() or { nil } { ... }`, `if allowed(user) or { false } { ... }`;
   - postfix `!` to return the error to the caller: `if allowed(user)! { ... }`;
   - `match` to treat each case on its own. In a loop that reads until `nil`, use `loop` with `match`: with `or { nil }` a `while` would end at an error as it does at the end of the data.

   In generic code the declared type decides: `T` is allowed, `!T` is not.
4. `?Error` is allowed: it is true when there is an error. So is a type that has only errors, which is always true.
5. A declaration with a typed or destructuring pattern asks whether the pattern matches, and may be used with any type: `if page: String := load() { ... }` runs its block when `load()` gave a `String`, and `else` otherwise. If the pattern matches a `nil` or a `false`, the condition is false (use `match` to tell them apart).

```able
if user { greet(user) } else { show_login() }                      ## user: ?User
if page := load() or { nil } { render(page) } else { show_empty() }
if page: String := load() { render(page) } else { show_empty() }
if { x, y } := try_pair() { use(x, y) } else { handle_fail() }
if load() { ... }        ## error: this condition may be an error (its type is !String)
```

`or { }` handles a `nil` or an error (§11.2.4) and is not a substitute for `else`: after the `if` it would also run when the block evaluates to `nil`.

Code loaded at run time has the same falsy values. It is not checked, so a condition there may be an error, which is truthy.

### 6.12. Standard Library API (Required)

#### 6.12.0. Kernel Library (Host Built-ins)

The interpreters ship a **minimal** “kernel” library implemented in the host runtime. Higher-level helpers described in later subsections are written in Able and layer on top of this kernel surface. The kernel exists so the stdlib can bootstrap itself without depending on host-only functionality.

The kernel exposes only the following surface and depends on a fixed set of host
bridge functions. These bridge names are case-sensitive and form the ABI
contract between an Able implementation and the kernel library.

**Kernel-resident types (always loaded, re-exported by stdlib modules):**
- `Array T`, `HashMap K V`, `Ratio`, `Range`, `RangeFactory`, `Channel T`, `Mutex`,
  `AwaitWaker`, `AwaitRegistration`
- Ordering markers: `Less`, `Equal`, `Greater`, `Ordering`

`HashMap K V` is declared `where K: Hash + Eq`, and the stdlib `HashSet T` is declared `where T: Hash + Eq`. A struct's `where` constraints must hold wherever the type is named with concrete arguments: `HashMap f64 i32` is a compile-time error ("f64 does not implement Hash"). Naming a constrained type in a declaration's signature with a type parameter implies the constraint inside that declaration (implied bounds); callers must still satisfy it.

```able
m: HashMap f64 i32 := HashMap.new()            ## error: f64 does not implement Hash
fn count_keys<K, V>(m: HashMap K V) -> i64 {   ## K: Hash + Eq is implied
  m.size()
}
```

**Kernel scope.** Every public name of `able.kernel` is in scope in every package without an import. A package's own declaration of the same name, or an explicit import of it, shadows the kernel's binding in that package (the kernel's implementations for its own type stay attached to that type).

**Kernel-resident errors (always in scope, re-exported by `able.core.errors` and `able.core.interfaces`):**
- The `Error` interface (§11.3).
- The standard error types the language and runtime raise (§11.3, "Standard Error Types"): `DivisionByZeroError`, `OverflowError`, `ShiftOutOfRangeError`, `RangeError`, `IndexError`, `Span`, `ParseError`, `UnwrapError`, `MatchError`, and `Failure`, which is for programs.

**Kernel-resident iteration (always in scope, re-exported by `able.core.iteration`):**
- The `Iterator T` and `Iterable T` interfaces, `IteratorEnd`, their default methods and the adapter structs those methods return (`map`, `filter`, `take`, `zip`, ...).
- The `Iterable` implementations for the kernel's own types (`Array T`, `Range`, `HashMap K V`).

**Kernel-resident interfaces (always in scope, re-exported by `able.core.interfaces`):**
- `Display`, `Clone`, `Default`
- `PartialEq`, `Eq`, `PartialOrd`, `Ord`
- `Add`, `Sub`, `Mul`, `Div`, `Rem`, `Neg`, `Not`, `BitAnd`, `BitOr`, `BitXor`,
  `Shl`, `Shr`, `Numeric`
- `Hasher`, `Hash`
- `Awaitable`

**Kernel-provided methods (defined in Able, not host bridges):**
- `Array T`: `new`, `with_capacity`, `size`, `len`, `capacity`, `is_empty`, `push`,
  `pop`, `get`, `first`, `last`, `clear`, `read_slot`, `write_slot`, `reserve`,
  `clone_shallow`, `refresh_metadata`
- `HashMap K V`: `new`, `with_capacity`, `clone_shallow`, `raw_get`, `raw_set`, `raw_remove`,
  `raw_contains`, `raw_size`, `raw_clear`, `raw_for_each`, `raw_clone`,
  and the provisional public cursor methods `raw_stamp`, `raw_next_slot`,
  `raw_slot_seq`, `raw_slot_key`, `raw_slot_value`
- `Channel T`: `new`, `send`, `receive`, `try_send`, `try_receive`,
  `receive_into`, `close`, `is_closed`
- `Mutex`: `new`, `lock`, `unlock`, `await_lock`
- `RangeFactory`: `inclusive_range`, `exclusive_range`
- `Range`: `is_inclusive`, `len`, `is_empty`, `contains`, `step_by` (§8.2.5)

**Kernel handle aliases (opaque to Able code):**
```able
type ArrayHandle = i64
type HashMapHandle = i64
type ChannelHandle = i64
type MutexHandle = i64
```

**Global builtins (host-provided):**
- `print(value: _) -> void` — formatting rules:
  - `string`: printed as-is
  - `i32`/`i64`/`i128`: decimal representation
  - `f32`/`f64`: shortest decimal representation, written in full below `1e16` (e.g. `3.14`, `10000000000.0` for `1e10`, `1e16`; §14.1.7); non-finite values print as `inf`, `-inf` and `NaN`
  - `bool`: `true` or `false`
  - `char`: the character itself
  - `nil`: `nil`
  - Arrays: `[el1, el2, el3]` with recursive formatting of elements
  - Structs: if the struct implements `Display` (has `to_string() -> string`), call it; otherwise `Name { field1: val1, field2: val2 }` with the fields in the order of their declaration, `Name { val1, val2 }` for a positional struct, and `Name` alone for a struct without fields
  - A struct or array inside its own default text is written as a number there, `#1`, and its text begins with that number: after `n.next = n`, `print(n)` gives
    `Node #1 { name: a, next: #1 }`, and an array that holds itself `#1 [1, #1]`. Only such values have a number, in the order in which they are first printed within one
    text. A value that merely occurs twice is written out twice. The same holds wherever default text is made: interpolation, `to_string` of an array, and code compiled at run time. A `to_string` of one's own
    is not default text: a cycle through it alone does not end
  - Errors: the error message string
  - Functions/interfaces: `<function>`, `<interface Name>`, etc.
- `same(a: T, b: T) -> bool` — identity: whether both operands are the same object (§14.1.5).
- `await(x)` — waits for a task, a channel, another `Awaitable` or the first of a list of these (§12.6).
- `future_yield() -> void`
- `future_cancelled() -> bool`
- `future_flush() -> void`
- `future_pending_tasks() -> i64`

**Array buffer hooks (host-provided):**
- `__able_array_new() -> ArrayHandle`
- `__able_array_with_capacity(capacity: i64) -> ArrayHandle`
- `__able_array_size(handle: ArrayHandle) -> i64`
- `__able_array_capacity(handle: ArrayHandle) -> i64`
- `__able_array_set_len(handle: ArrayHandle, length: i64) -> void`
- `__able_array_read(handle: ArrayHandle, idx: i64) -> _`
- `__able_array_write(handle: ArrayHandle, idx: i64, value: _) -> void`
- `__able_array_reserve(handle: ArrayHandle, capacity: i64) -> ArrayHandle`
- `__able_array_clone(handle: ArrayHandle) -> ArrayHandle`

Kernel `read_slot` and `write_slot` use signed `i64` indices. A negative index
violates the buffer contract and raises an `Error`; a rejected write leaves
storage unchanged. This low-level contract is distinct from the user-facing
`get`/`set` and `Index`/`IndexMut` results in §§6.8 and 14.1.1.

**HashMap hooks (host-provided):**
- `__able_hash_map_new() -> HashMapHandle`
- `__able_hash_map_with_capacity(capacity: i64) -> HashMapHandle`
- `__able_hash_map_get(handle: HashMapHandle, key: _) -> ?_`
- `__able_hash_map_set(handle: HashMapHandle, key: _, value: _) -> void`
- `__able_hash_map_remove(handle: HashMapHandle, key: _) -> ?_`
- `__able_hash_map_contains(handle: HashMapHandle, key: _) -> bool`
- `__able_hash_map_size(handle: HashMapHandle) -> i64`
- `__able_hash_map_clear(handle: HashMapHandle) -> void`
- `__able_hash_map_for_each(handle: HashMapHandle, visit: (_, _) -> void) -> void`
- `__able_hash_map_clone(handle: HashMapHandle) -> HashMapHandle`
- `__able_hash_map_stamp(handle: HashMapHandle) -> i64`
- `__able_hash_map_next_slot(handle: HashMapHandle, slot: i64, after: i64, limit: i64) -> i64`
- `__able_hash_map_slot_seq(handle: HashMapHandle, slot: i64) -> i64`
- `__able_hash_map_slot_key(handle: HashMapHandle, slot: i64) -> _`
- `__able_hash_map_slot_value(handle: HashMapHandle, slot: i64) -> _`

**Provisional JVM cursor behavior.** At creation, an iterator records
`limit = map.raw_stamp()`, the sequence number of the next insertion.
Start with `slot = 0` and `after = -1`. Call `map.raw_next_slot(slot, after, limit)`
to find the next live entry in insertion order. A result of `-1` ends the
traversal. For a returned slot `i`, read its key, value and sequence number
before mutating the map. Resume with `slot = i + 1` and the saved sequence
number as `after`. Compaction can reuse a slot for a different entry.
Reading an empty or out-of-bounds slot raises an error.

The current iterators and `each` skip entries removed before their turn,
observe updated values when reached and ignore later insertions, including
keys removed and inserted again.

**String/char bridges (host-provided):**
- `__able_String_from_builtin(value: String) -> Array u8`
- `__able_String_to_builtin(bytes: Array u8) -> String`
- `__able_char_from_codepoint(value: i32) -> char`
- `__able_char_to_codepoint(value: char) -> i32`

**Concurrency bridges (host-provided):**
- `__able_channel_new(capacity: i64) -> ChannelHandle`
- `__able_channel_send(handle: ChannelHandle, value: _) -> void`
- `__able_channel_receive(handle: ChannelHandle) -> ?_`
- `__able_channel_try_send(handle: ChannelHandle, value: _) -> bool`
- `__able_channel_try_receive(handle: ChannelHandle) -> ?_`
- `__able_channel_await_try_recv(handle: ChannelHandle, callback: (?_) -> _) -> (Awaitable _)`
- `__able_channel_await_try_send(handle: ChannelHandle, value: _, callback: () -> _) -> (Awaitable _)`
- `__able_channel_close(handle: ChannelHandle) -> void`
- `__able_channel_is_closed(handle: ChannelHandle) -> bool`
- `__able_mutex_new() -> MutexHandle`
- `__able_mutex_lock(handle: MutexHandle) -> void`
- `__able_mutex_unlock(handle: MutexHandle) -> void`
- `__able_mutex_await_lock(handle: MutexHandle, callback: () -> _) -> (Awaitable _)`
- `__able_await_default(callback: () -> _) -> (Awaitable _)`
- `__able_await_sleep_ms(duration: i64, callback: () -> _) -> (Awaitable _)`

**Numeric bridges (host-provided):**
- `__able_ratio_from_float(value: f64) -> Ratio`
- `__able_f32_bits(value: f32) -> u32`
- `__able_f64_bits(value: f64) -> u64`
- `__able_f64_sqrt(value: f64) -> f64`
- `__able_u64_mul(lhs: u64, rhs: u64) -> u64`

**Required runtime protocols:**
- **Error methods:** `message() -> String`, `cause() -> ?Error`; the `value` field is accessible for payloads.
- **Iterator methods:** `next() -> T | IteratorEnd`, `close()`. `close()` is idempotent; after it returns, `next()` returns `IteratorEnd` without resuming iteration. The default `Iterator.close()` is a no-op for non-resource iterators. Iterator wrappers and the default `Iterable.each`, `filter`, `map`, `filter_map`, and `collect` helpers close their input on completion, cancellation, and error exit.
- **Future methods:** `status()`, `value()`, `cancel()`.

All user-facing array and string helpers in §§6.12.1–6.12.2 live in the Able stdlib. Some runtimes currently ship temporary native shims for these helpers; they are **not** part of the kernel contract and will be removed once the stdlib owns the behaviour.

#### 6.12.1. String & Grapheme Helpers

`String` is the canonical immutable UTF-8 container provided by the language. String literals evaluate to `String` directly. Runtimes may still expose helper functions (e.g., `__able_String_from_builtin`, `__able_String_to_builtin`) to convert to/from host-native encodings, but Able programs always operate on the built-in `String` type. Each `String` owns an `Array u8` buffer; mutation happens only through builders (e.g., `StringBuilder`) that emit a new canonical value.

**Required operations**

| Method | Signature | Description |
| --- | --- | --- |
| `len_bytes()` | `fn len_bytes(self: Self) -> i64` | The number of UTF-8 bytes in the string, which is the number of elements of `bytes()`. |
| `len_chars()` | `fn len_chars(self: Self) -> i64` | The number of Unicode code points, which is the number of elements of `chars()`. |
| `len_graphemes()` | `fn len_graphemes(self: Self) -> i64` | The number of user-perceived characters, which is the number of elements of `graphemes()`. |
| `index_of_bytes(needle)` | `fn index_of_bytes(self: Self, needle: String) -> ?i64` | First occurrence of `needle`; returns the number of UTF-8 bytes before it, or `nil`. An empty needle is found at 0. |
| `index_of_chars(needle)` | `fn index_of_chars(self: Self, needle: String) -> ?i64` | As `index_of_bytes`, but returns the number of code points (`char`s) before the match. |
| `index_of_graphemes(needle)` | `fn index_of_graphemes(self: Self, needle: String) -> ?i64` | First occurrence of `needle` that starts and ends on grapheme-cluster boundaries; returns the number of graphemes before it, or `nil`. |
| `last_index_of_bytes/_chars/_graphemes(needle)` | as above | The last such occurrence, counted the same way. |
| `substring_bytes(start, length?)` | `fn substring_bytes(self: Self, start: i64, length: ?i64 = nil) -> !String` | `start`/`length` in UTF-8 bytes; `length` `nil` means to the end. Returns `RangeError` when out of bounds or when a boundary would split a code point. |
| `substring_chars(start, length?)` | `fn substring_chars(self: Self, start: i64, length: ?i64 = nil) -> !String` | `start`/`length` in code points; `RangeError` when out of bounds. |
| `substring_graphemes(start, length?)` | `fn substring_graphemes(self: Self, start: i64, length: ?i64 = nil) -> !String` | `start`/`length` in graphemes; `RangeError` when out of bounds. |
| `split(delimiter)` | `fn split(self: Self, delimiter: String) -> Array String` | Splits by the delimiter (matched by code points). An empty delimiter splits into grapheme clusters. |
| `replace(old, new)` | `fn replace(self: Self, old: String, new: String) -> String` | Returns a new `String` with all non-overlapping occurrences of `old` replaced by `new`. |
| `starts_with(prefix)` | `fn starts_with(self: Self, prefix: String) -> bool` | Tests byte-prefix equality (`prefix.len_bytes()` must fit wholly inside the receiver). |
| `ends_with(suffix)` | `fn ends_with(self: Self, suffix: String) -> bool` | Tests byte-suffix equality. |

Implementations may surface richer helpers (`to_lower`, `to_upper`, normalization utilities, builders, etc.), but the methods above are the portable baseline expected by the v12 spec.

**Iteration & views**

`String` must expose explicit iterators so callers can choose the granularity they need:

| Helper | Signature | Description |
| --- | --- | --- |
| `bytes()` | `fn bytes(self: Self) -> (Iterator u8)` | Iterates raw UTF-8 bytes from left to right without allocating (direct view over the internal `Array u8`). |
| `chars()` | `fn chars(self: Self) -> (Iterator char)` | Yields Unicode code points. Invalid sequences raise `StringEncodingError` (implements `Error`). |
| `graphemes()` | `fn graphemes(self: Self) -> (Iterator Grapheme)` | Yields extended grapheme clusters computed from scalar values. |
| `Grapheme.len_bytes()` | `fn len_bytes(self: Self) -> i64` | Returns the byte width of the cluster. |
| `Grapheme.bytes()` | `fn bytes(self: Self) -> Array u8` | Clones the underlying byte span for low-level processing. |
| `Grapheme.as_string()` | `fn as_string(self: Self) -> String` | Materialises the grapheme as its own `String`. |

The results are `Iterator` values, so they compose with the rest of the collection API (`map`, `take`, etc.). Grapheme segmentation adopts the Unicode rules; runtimes MAY ship simplified tables as long as they agree across interpreters.

**Position units**

- Every `String` method that takes or returns a position, count or length names its unit with a suffix: `_bytes` (UTF-8 bytes), `_chars` (code points, Able's `char`) or `_graphemes` (extended grapheme clusters). The suffix is plural because it names the unit of measure (`len_chars` is the length in chars), not something searched for. Methods without positions (`split`, `replace`, `contains`, `starts_with`, `trim`, ...) have no suffix.
- Costs: searching is O(n) in every unit. Converting a position to `_chars` or `_graphemes` scans from the start of the string (O(position)); converting to `_bytes` is O(1) where strings are stored as UTF-8 and O(position) where they are not (the JVM stores UTF-16).
- Grapheme-level methods (`len_graphemes`, `graphemes()`) derive their counts from the iterator and therefore reflect user-perceived characters. Regex, formatting, and diagnostics may opt into grapheme-aware semantics by explicitly using these APIs (§14.2).
- `len_bytes`, `len_chars` and `len_graphemes` always agree with what the iterators give, also where an implementation finds a length without iterating.

**Errors and builders**

Invalid UTF-8 detected during decoding or iteration produces `StringEncodingError`, an `Error` with the offending byte offset. Indexing mistakes (negative offsets or lengths, out-of-bounds slices, or attempts to split a code point) raise `RangeError` (or a more specific subtype such as `StringIndexError`). Because `String` values are immutable, construction and concatenation flow through `StringBuilder`, which offers `push_char`, `push_bytes`, `push_string`, and `finish() -> Result String`.

Implementation note: these helpers live in the Able stdlib built atop the kernel string/char bridges. Any temporary native implementations in a runtime are compatibility shims and not part of the kernel contract.

#### 6.12.2. Array Helpers

`Array T` values expose the following minimum API (all methods mutate the receiver unless noted):

| Method | Signature | Description |
| --- | --- | --- |
| `size()` | `fn size(self: Self) -> i64` | Returns the current element count. |
| `push(value)` | `fn push(self: Self, value: T) -> void` | Appends `value`, growing the buffer as needed. |
| `pop()` | `fn pop(self: Self) -> ?T` | Removes and returns the last element, or `nil` if empty. |
| `get(index)` | `fn get(self: Self, index: i64) -> ?T` | Returns the element at `index` or `nil` if out of bounds. |
| `set(index, value)` | `fn set(self: Self, index: i64, value: T) -> !void` | Writes to `index` and returns actual `void`, regardless of the stored value; returns `IndexError` (implements `Error`) when out of bounds. |
| `slice(start, end)` | `fn slice(self: Self, start: i64, end: i64) -> !Array T` | Returns an independently-backed shallow copy of `[start, end)`. Bounds require `0 <= start <= end <= len()`; invalid bounds return `IndexError`; result capacity exactly equals its length. |
| `clear()` | `fn clear(self: Self) -> void` | Removes all elements (capacity may be retained). |

Out-of-range `set` returns an `IndexError` value; `get` returns `nil`, and
`pop` on an empty array returns `nil`. `push` appends rather than selecting an
existing index. Returned errors are handled by `or` or propagated by postfix
`!`; raised exceptions are handled by `rescue`. Arrays must continue to
implement `Iterable T` so `for` loops work uniformly.

Implementation note: these helpers live in the Able stdlib and are backed by kernel array buffer hooks for allocation and slot access. Any existing native implementations in a runtime are transitional and not part of the kernel contract.

#### 6.12.3. Numeric Helpers (Ratio, DivMod)

**`Ratio`**

-   Struct: `struct Ratio { num: i64, den: i64 }` with invariants:
    -   `den > 0`.
    -   `(num, den)` always reduced by `gcd(|num|, den)`.
    -   Sign carried by `num` (negative ratios have `num < 0`).
    -   Construction with `den == 0` is invalid and must raise `DivisionByZeroError`.
-   Conversions:
    -   `i*.to_r() -> Ratio` (exact; overflow to `i64` is an error).
    -   `f*.to_r() -> !Ratio` (exact binary expansion; rejects `NaN`/`Inf`/overflow).
-   Arithmetic: `+`, `-`, `*`, `/` defined on `Ratio` (and mixed Ratio/int/float where implemented) return reduced `Ratio` or raise `DivisionByZeroError` when dividing by zero.
-   Equality/ordering: defined via cross-multiplication on reduced forms.

**`DivMod`**

-   Built-in generic struct surfaced by the prelude: `struct DivMod T { quotient: T, remainder: T }`.
-   Produced by the `/%` operator on integer operands. `quotient`/`remainder` use the Euclidean pair `a = b*q + r` with `0 <= r < |b|` (so `q` is floor-based when `b > 0` and ceil-based when `b < 0`).
-   Division by zero raises `DivisionByZeroError`.

**Flooring helpers**

-   Stdlib functions `div_floor`, `mod_floor`, and `div_mod_floor` are provided for integer types and forward to the matching integer methods.
-   Semantics follow floor division: `q = floor(a / b)` and `r = a - b*q`. For `b > 0`, this matches Euclidean `//`/`%`; for `b < 0`, the remainder is negative or zero.
-   Each integer type also exposes methods `div_floor`, `mod_floor`, and `div_mod_floor` with the same semantics and error behavior (division by zero raises `DivisionByZeroError`).

#### 6.12.4. Filesystem Line Iteration

`able.fs.lines(path: Path | String) -> FileLines` opens `path` for lazy UTF-8
text-line iteration. `FileLines` implements `Iterator String` and owns both
the opened `IoHandle` and its `BufferedReader`.

- `next()` returns one line at a time, removes a trailing LF or CRLF, and
  preserves a final unterminated line. It returns `IteratorEnd` after EOF.
- Reaching EOF closes the owned handle. `close()` is idempotent; after an
  explicit close or a read failure, later `next()` calls return `IteratorEnd`
  without another read attempt.
- Opening a missing path, reading a closed/failed handle, and closing a handle
  use the ordinary `IOError` kinds from `able.io` (for example `NotFound` or
  `Closed`). A read failure marks the iterator closed before the error escapes.
- `read_lines_prefix(path, count) -> Array String` opens `path`, materializes
  at most `count` lines using the same normalization, and closes the file as
  soon as that prefix is complete. A non-positive count still validates the
  path and returns an empty Array. It does not read the remainder of the file.
- `read_lines(path)` remains the eager convenience API and is not defined in
  terms of an implicit retained `FileLines` resource.

## 7. Functions

This section defines the syntax and semantics for function definition, invocation, partial application, and related concepts like closures and anonymous functions in Able. Functions are first-class values.

### 7.1. Named Function Definition

Defines a function with a specific identifier in the current scope.

#### 7.1.1. Syntax
```able
fn Identifier[<GenericParamList>] ([ParameterList]) [-> ReturnType] [where <ConstraintList>] {
  ExpressionList
}
```

-   **`fn`**: Keyword introducing a function definition.
-   **`Identifier`**: The function name (e.g., `add`, `process_data`).
-   **`[<GenericParamList>]`**: Optional **comma-delimited** generic parameters and constraints enclosed in angle brackets (e.g., `<T>`, `<T: Display>`, `<A, B, C>`). Constraints can be specified inline here or in the `where` clause. `F _` declares a parameter that stands for a type with an open place, such as `Array` (§7.1.6).
-   **`([ParameterList])`**: Required parentheses enclosing the parameter list.
    -   **`ParameterList`**: Comma-separated list of parameters, each defined as `Identifier: Type` (e.g., `a: i32`, `user: User`) or as `Identifier` alone. A parameter without a type takes the type of the argument at each call (see **Parameters without types** below). `self` is the exception: as the first parameter in `methods`, `impl` and `interface` it has the type `Self` (§9.2).
    -   May be empty: `()`.
-   **`[-> ReturnType]`**: Optional return type annotation. If omitted, a method of an `impl` takes the interface's return type (§10.2.1); otherwise the return type is inferred from the body's final expression or explicit `return` statements, together with every failure the body propagates with `!` (§11.2.2). If the body's last expression evaluates to `void` (e.g., a loop or a function that performs only side effects), there's no explicit `return`, and nothing propagates, the return type is `void`. `main` is the exception: its omitted return type means `void` (§15.2). If the function is intended to return no data, use `-> void`. When the declared return type is `void`, the value of the last expression (or any explicit `return` expression) is ignored and the function is considered to return `void`.
    -   **Recursion.** Functions with omitted return types that call one another, directly or through a cycle of such functions, have their return types inferred together when at least one of them is called from outside the cycle; that call's argument types instantiate any generic members. Each member's return type is the smallest type containing every result its body produces (final expression, `return` values, and failures propagated with `!`, §11.2.2), where a call to a cycle member contributes that member's current return type; the types are recomputed until none grows. A member whose every path recurses into the cycle has return type `void`. If the types would grow without bound (`fn f(n: i32) { if n == 0 { 0 } else { [f(n - 1)] } }`), the cycle is a compile-time error and needs an annotation. If no member is called from outside the cycle, at least one member must declare its return type (compile-time error otherwise).

        ```able
        fn even(n: i32) { if n == 0 { true } else { odd(n - 1) } }   ## inferred bool
        fn odd(n: i32)  { if n == 0 { false } else { even(n - 1) } } ## inferred bool
        fn main() { print(even(10)) }
        ```
-   **A method's own type.** Where a method of a `methods` block has no result type and gives a value of the block's own type, the type arguments that its body leaves open are the block's:

        ```able
        struct Stack T { items: Array T }
        methods Stack T {
          fn new() { Stack { items: [] } }        ## Stack T
          fn push(self, x) { self.items.push(x) }
        }
        s := Stack.new()
        s.push(3)                                 ## s is a Stack i32 (§5.1.2)
        ```

-   **Parameters without types.** A function, a method of a `methods` block and a function declared in a block may leave the types of parameters out. Such a function is checked and compiled for each kind of arguments that it is called with, as if their types were written:

        ```able
        fn twice(x) { x + x }
        fn find(xs, wanted) { for x in xs { if wanted(x) { return x } }; nil }

        twice(3)                         ## 6, an i32
        twice("ab")                      ## "abab", a String
        find([1, 5], { x => x > 4 })     ## ?i32
        ## twice(true)                   ## error: twice(true): '+' has no implementation for bool and bool
        ```

    -   **Each call has its own types.** The types of one call say nothing about another one. A number literal without a suffix has its default type (§6.1.1). The result type, unless it is written, is that of the body with these types, so `twice(3)` is an `i32` and `twice("ab")` a `String`; recursive functions find it as described above.
    -   **Function literals.** A literal without types that is given to such a parameter takes the types that the body calls it with: in `find([1, 5], { x => x > 4 })`, `x` is an `i32`. This also holds when the body passes the function on, to a parameter with a type or to another function without types. If the body never says it, or calls the function with several types, the literal needs its types written.
    -   **Partial calls.** A call with too few arguments, or with `@`, gives a function (§7.5, §7.6.3). Its missing parameters have the types that its place expects, or else those of its first use (§7.2.2): with `fn add(a, b) { a + b }`, `[1, 2].map(add(2))` and `[1, 2].map(add(2, @))` are `[3, 4]`. The call is then checked as one with these types.
    -   **Errors.** What is wrong in the body for the types of a call is an error at that call. The message begins with the call, and a note names the place in the body and the types; if the body failed in a further call of this kind, a note names each of them. What is wrong whatever the arguments are, such as a name that does not exist, is an error in the body, also when nothing calls the function.
    -   **Tests of the type.** A clause, a condition or an `or` that the types of one call make needless is no error, since other calls may need it: `fn show(x) { x match { case n: i32 => "number", case s: String => s } }` takes both `show(1)` and `show("a")`. A clause that cannot match adds nothing to the result type of that call. The clauses together still have to cover the type (§8.1.2).
    -   **Type parameters.** A function that also has written type parameters, as `fn pick<T>(value, fallback: T) -> T`, is checked at the calls for its result only; what is wrong in the body is found when the program is built. The type parameters of a `methods` block do not count here: the receiver says them, so `t.walk(f)` with a `t: Tree i32` checks the body of `walk` with `T = i32`.
    -   **Generic callers.** In `fn g<T>(x: T) { twice(x) }` the calls of `g` say what the argument is. The body of `twice` is checked for each call of `g` with known types, also when that call is reached through further generic functions, and what is wrong is an error at the call that says the types: `g(true): twice(x): '+' has no implementation for bool and bool`.
    -   An exported function may leave types out as well: the other package's calls are checked in the same way, and a note points into the library's source. The types are part of what a reader learns from a signature, so the standard library writes them, and its style guide asks other libraries to.
    -   The methods of an `interface` write their types, `self` excepted: nothing calls them with one kind of argument. The methods of an `impl` take the types that they leave out from the interface (§10.2.1). `extern` functions write theirs (§16).
-   **`[where <ConstraintList>]`**: Optional clause placed after the return type (or parameter list if no return type) to specify constraints on `GenericParamList`.
-   **`{ ExpressionList }`**: The function body block. Contains one or more expressions separated by newlines or semicolons.
    -   **Return Value**: The value of the *last expression* in `ExpressionList` is implicitly returned, *unless* an explicit `return` statement is encountered.

#### 7.1.2. Examples
```able
## Simple function (implicit return)
fn add(a: i32, b: i32) -> i32 { a + b }

## Generic function (implicit return)
fn identity<T>(val: T) -> T { val }

## Function with side effects and explicit void return
fn greet(name: String) -> void {
  message = `Hello, ${name}!`
  print(message) ## Assuming print returns void
  return ## Explicit return void
}

## Function with side effects and inferred void return type
fn log_and_nil(name: String) { ## Implicitly returns void
  message = `Logging: ${name}`
  print(message)
}


## Multi-expression body (implicit return)
fn process(x: i32) -> String {
  y = x * 2
  z = y + 1
  `Result: ${z}` ## Last expression is the return value
}
```

#### 7.1.3. Semantics
-   Introduces the `Identifier` into the current scope, bound to the defined function value.
-   Parameters are bound to argument values during invocation and are local to the function body scope.
-   The function body executes sequentially.
-   The type of a function is `(ParamType1, ParamType2, ...) -> ReturnType`.

#### 7.1.4. Generic Argument Inference and Annotation Rules

- Generic parameters in `fn` definitions may be omitted at call sites; the compiler infers them from argument types and, when needed, the expected return type at the call site.
- The expected type may come from assignment targets, explicit type annotations, return positions (explicit `return` or implicit final-expression returns), or argument positions. This expected type participates in generic inference for the call expression so chained calls (e.g., `iter.collect()`) can infer their output type from the enclosing context.
- **Through `!`, `!!` and `or`:** These pass the expected type on to their operand: where a `u16` is expected, `!` and `!!` expect an operand that gives a `u16` or a failure, and so does the left side of `or`.
  ```able
  fn check<T>(n: T) -> !T { n }
  port: u16 := check(8080)!          ## T is u16
  small: u8 := check(8) or { 3 }     ## T is u8
  ```
- **Argument positions:** When a generic call is an argument of an enclosing call, its expected type is the enclosing callee's parameter type at that position, after substituting the enclosing call's explicit type arguments, its receiver's type arguments, and the type arguments bound by earlier arguments. If that parameter type still mentions an unbound type parameter of the enclosing call, the enclosing call's own expected type binds it for this purpose, where it can (`b: Box u8 := same(box(1))`). The argument is inferred without an expected type if a parameter is open after that, or if the enclosing call is overloaded and the candidates remaining after arity filtering (§7.7) do not all have the same parameter type at that position. Type parameters of two calls are never solved together.
- **Open calls:** A generic call without written type arguments whose type arguments come from unsuffixed literals alone, such as `box(1)`, is as open as they are, however deep they stand. So is a struct literal like `Box { v: 1 }`, a member or method of such a value, arithmetic on them and literals (`box(1).v + 5`), and an `if`, `match` or `do` that results in one. Like a literal (§6.1.1, rule 4), it takes the type that its surroundings need and has the default types otherwise. Needed types come from
  - the expected type, through any number of nested calls, pipes and method calls;
  - other arguments that fix the same type parameter, before or after it;
  - the other operand, array elements, or branches beside it;
  - the target of `as`, unless that is a number type, to which the result is converted (§6.3.5).

  A receiver has no expected type of its own. If the call or member access on an open receiver fails, or its result does not have the expected type, the literals of the receiver take the number type with which it does. The result of an operator is not open: `box(1).v + 5` is an `i32`.

  ```able
  fn box<T>(v: T) -> Box T { Box { v: v } }
  fn same<T>(x: T) -> T { x }

  a: Box u8 := same(same(box(1)))
  b: Array u8 := [1, 2].map { x => x + 1 }.filter { x => x > 2 }
  n: u8 := 7
  c := [box(1), box(n)]           ## Array (Box u8)
  d := box(1).same()              ## Box i32: nothing asks for another type
  ## e: Box u8 := same(box(300))   ## error: 300 is no u8, so this is a Box i32
  m := box(1)
  ## f: Box u8 := m                ## error: m is a Box i32; only literals stay open in a name (§5.1.2)
  ```
- **Expected interface types:** If the expected type is an interface application `I A1 … An` and the call's result type is a nominal type `N T1 … Tm` other than `I`, inference considers the implicit implementations of `I` for `N` (§10.2.5). If exactly one most-specific implementation `impl I B1 … Bn for N P1 … Pm` applies, unifying its `Bi` with the `Ai` binds the call's remaining type parameters, and the result is upcast through that same implementation (§10.3.4). If no implementation or no single most-specific one applies, the expected type binds nothing and ordinary assignability reports any mismatch.
- **Precedence:** Types of the arguments bind first. The expected type binds only parameters that are still unbound and must agree with existing bindings, because inference is invariant. An unsuffixed literal argument does not bind a parameter by itself; it stays pending (§6.1.1, rule 4) and adopts the type the expected type resolves, falling back to its default only when nothing else constrains it. The same holds for an array or map literal of such literals, and for a name that one declared and no use has decided yet (§5.1.2): `same([1], [2_i64])` has `T = Array i64`.
- **Type parameters that only bounds mention:** When the type of a bound's subject is known and the interface's arguments mention a parameter that is still open, the compiler looks for the ways in which that type has the interface: by its own bounds (for a type parameter of the enclosing function), as an interface value, or by a visible implementation (§13.5), also through an interface that extends it (§10.1.2). If exactly one agrees with what is known, it binds the open parameters, before the expected type does. If several do, the expected type or another argument has to decide; otherwise the call is an error that lists them and shows the explicit form.

  ```able
  interface Source V for T { fn next_value(self: Self) -> V }
  impl Source i32 for Ones { ... }
  impl Source i64 for Two { ... }
  impl Source String for Two { ... }
  fn take<C, V>(c: C) -> V where C: Source V { c.next_value() }

  take(Ones {})                 ## V = i32
  text: String := take(Two {})  ## V = String, from the expected type
  ## take(Two {})                ## error: Two implements Source String and Source i64
  take<Two, i64>(Two {})        ## OK
  ```
- **Widening to the expected type:** If the call's result type under those bindings is not assignable to the expected type, inference is repeated with the expected type first: explicit type arguments and receiver bindings stay fixed, the expected type (including the interface rule above) binds the parameters it determines, and the arguments bind only the parameters left unbound. The repeated inference is used when every argument is assignable to its substituted parameter type, using the conversions of §4.1.7 (upcasts into a union, a nullable type, or an interface), and the new result is assignable to the expected type. Otherwise the original bindings stand and ordinary assignability reports the mismatch. A call whose result already fits keeps its argument bindings. For an overloaded callee, this step applies only to the candidate that overload resolution selected (§7.7); it never changes which candidate is selected.

  ```able
  fn identity<T>(x: T) -> T { x }
  fn wrap<T>(x: T) -> Array T { [x] }

  y: ?String := identity("a")      ## T = String; the String result is stored as ?String
  xs: Array ?String := wrap("a")   ## Array String does not fit Array ?String, so T = ?String
  s: ?String := nil
  expect(s).to(eq("a"))            ## EqMatcher String does not fit Matcher ?String, so T = ?String
  m := eq("a")                     ## no expected type: EqMatcher String
  ```
- Inference is invariant and rank-1. It binds ordinary parameters to concrete
  types and constructor parameters to constructors (§7.1.6).
- Annotations in value positions must be concrete. To accept values of a polymorphic family (e.g., any `Array T`), introduce a generic parameter and use it in the annotation: `fn f<T>(xs: Array T) { ... }`.
- When inference is insufficient or ambiguous, provide explicit generics: `identity<i64>(0)`.
- It is a compile-time error to annotate parameters, locals, or fields with unbound type constructors (e.g., `Array`, `Map String _`).

Example (return-context inference):

```able
fn build_set(input: String) -> HashSet u8 {
  input
    .bytes()
    .collect()
}
```

Example (argument-position and interface-expected inference):

```able
fn eq<T>(expected: T) -> EqMatcher T { ... }
impl Matcher T for EqMatcher T { ... }
methods Expectation T { fn to(self: Self, matcher: Matcher T) -> void { ... } }

x: ?i32 := 5
expect(x).to(eq(5))         ## `to` expects Matcher ?i32; the impl gives T = ?i32
n: i64 := 5
expect(n).to(eq(5))         ## T = i64; the literal adopts i64
fn wanted() -> Matcher i64 { eq(5) }   ## return position: T = i64

y: i32 := 5
## expect(x).to(eq(y))       ## Error: y binds T = i32, and EqMatcher i32 is not Matcher ?i32
expect(x).to(eq<?i32>(y))   ## OK: explicit type argument
```

#### 7.1.5. Optional Generic Parameter Declarations

Able infers function-level type parameters when the signature uses free type names of the usual short form: one capital letter, optionally followed by one digit (`T`, `K`, `V`, `T1`). This allows concise definitions without `<T, U>` headers when the type variables are obvious from context.

**Detection rules:**

1.  Collect every type identifier used in the parameter list, return type, and `where` clause.
2.  Remove identifiers that refer to known types in scope (structs, aliases, interfaces, type parameters from enclosing scopes, etc.). A single letter that names a type in scope is that type.
3.  Any remaining identifiers of the short form are treated as inferred generic parameters. The compiler synthesizes a `<...>` list in lexical order of first appearance and applies the same constraint rules as if the parameters had been declared explicitly.
    One that is applied to arguments (`F i32`) is inferred as a constructor parameter with that many places, `<F _>` (§7.1.6).
4.  Any other remaining identifier is a compile-time error, so that a misspelled type name never becomes a type parameter. A type parameter with a longer name must be declared: `fn first<Item>(xs: Array Item) -> ?Item`.

The same rule holds wherever type parameters are inferred: in functions and methods, in the fields of a struct (§4.5.2), in the signatures of an interface and its self type pattern (§10.1.2), and in the targets and interface arguments of `methods`, `impl` and `derive` (§§9.1, 10.2.1, 10.2.6). Everywhere else, such as in union declarations, type aliases, lambdas, annotations and casts, every type name must be a type in scope or a declared type parameter, single letters included. Runtime-defined code (§6.10) follows the same rule; there a definition with an unknown type name fails with an `Error`.

**Constraints:**

- Inline constraints (`T: Display`) or `where` clauses referencing inferred parameters remain valid. The compiler hoists those constraints onto the synthesized parameter list.
- If the body introduces a conflicting declaration for an inferred name, it is a compile-time error (“cannot redeclare inferred type parameter `T`”).
- Ambiguity arises when a name is both a known type and appears as a would-be parameter; developers must disambiguate by explicitly declaring `<T>` (for generics) or fully qualifying the known type (e.g., `pkg.Type`).

**Examples:**

```able
## Explicit generics
fn choose_first<T, U>(first: T, second: U) -> T { first }

## Equivalent implicit form
fn choose_first(first: T, second: U) -> T { first }

## Constraints still work
fn render(item: T) -> String where T: Display { item.to_string() }

## Mixed explicit + implicit: OK but redundant; prefer one style
fn map<T>(value: T, map_fn: (T) -> U) -> Array U { [ map_fn(value) ] }

## A longer name must be declared
fn pick<Item>(xs: Array Item, i: i64) -> !Item { xs[i] }
## fn shout(text: Strng) -> String { ... }  ## Error: unknown type 'Strng'; did you mean String?
```

**Diagnostics:**

- An unknown type name is reported with the types in scope that have a similar name: “unknown type 'Strng'; did you mean String?”. Without a similar name, the message says how to declare a type parameter.
- If the compiler cannot infer all type arguments at call sites, it reports “cannot infer type for parameter `<T>`” just as if `<T>` had been written explicitly.
- If an inferred name collides with a type imported into the same scope, the spec requires the author to disambiguate via explicit `<>` syntax. Implementations should point to both declarations in the error message.

#### 7.1.6. Functions for Any Container (Constructor Parameters)

An ordinary type parameter stands for a complete type. A **constructor parameter** stands for a type with open places, such as `Array` or `HashMap String`. With one, a function can say "the same container, with other contents":

```able
interface Functor A for F _ {
  fn fmap<B>(self: F A, f: A -> B) -> F B
}
impl Functor A for Array { fn fmap<B>(self: Array A, f: A -> B) -> Array B { self.map(f) } }
impl Functor A for Box   { fn fmap<B>(self: Box A, f: A -> B) -> Box B { Box { value: f(self.value) } } }

fn add_one(x: F i32) -> F i32 where F: Functor { x.fmap { n => n + 1 } }
fn lengths(x: F String) -> F i64 where F: Functor { x.fmap { s => s.len_chars() } }

add_one([1, 2, 3])          ## Array i32: [2, 3, 4]
add_one(Box { value: 5 })   ## Box i32
lengths(["a", "bcd"])       ## Array i64: [1, 3]
## add_one(5)               ## error at this call: i32 has no open place for `F i32`
```

**Declaration.** `F _` in the `<...>` list of a function or method, with one `_` for each open place (`<F _, M _ _, T>`). As with `<T>`, what the signature shows may be left out: the places, since `F i32` has one, and the whole declaration when the name has the short form (§7.1.5). These four mean the same:

```able
fn add_one<F _: Functor>(x: F i32) -> F i32 { ... }
fn add_one<F: Functor>(x: F i32) -> F i32 { ... }
fn add_one<F _>(x: F i32) -> F i32 where F: Functor { ... }
fn add_one(x: F i32) -> F i32 where F: Functor { ... }
```

In the signature and the body, `F` is applied to the same number of types everywhere, and `F i32` is then a complete type like any other: the type of a parameter, a result, a local variable or an argument (`Array (F i32)`). `F` alone is no type of a value. Structs, unions, aliases and lambdas do not declare constructor parameters.

**Finding `F`.** A call finds `F` as it finds other type arguments (§7.1.4), from the arguments first and then from the expected type:

-   `F X` matches a type made of a name and its arguments: a struct, a named union, an interface type such as `Iterator i32`, or a type of the kernel such as `Array i32`. An alias counts as what it stands for.
-   The last arguments are the open places, and those before them belong to `F`: `HashMap String i32` matches `F i32` with `F = HashMap String`. Implementations divide a type the same way (`impl Functor V for HashMap K`).
-   Each use of `F` in one call is the same constructor: with `fn join<F _>(a: F i32, b: F i32)`, an `Array i32` and a `Box i32` do not go together.
-   The shorthands `?T` and `!T`, unnamed unions, function types and types without arguments match no constructor parameter.
-   It can be written out as well: `add_one<Array>([1, 2])`, `add_one<HashMap String>(ages)`.

**Bounds.** `where F: Functor`, or `F: Functor` in the `<...>` list (§4.1.5), asks for an implementation of `Functor` for the constructor. The parameters of the interface that stand for the open places, its last ones, are left out; the others are written: `where F: Keyed String` for `interface Keyed K A for F _`. In the body, a value of type `F X` has the methods of the bounds, with `X` in the open place, so that `fmap` with a function `X -> Y` gives an `F Y`.

An implementation may ask something of the elements, as `impl Enumerable A for HashSet where A: Hash + Eq` does. That has to hold for each `F X` on which the function calls a method of the interface, and for each `F Y` that such a call gives. It is checked where `F` is known, and the error stands at the call that chose `F`: `key_lengths(a_hash_set)` names the element type that has no `Hash`. Other needs are bounds of their own: `where F: Functor, F i64: Display`.

**Making a container.** A function of the interface without a receiver is called on the parameter, as on a type (§10.3.2). Its element type comes from the arguments or from the expected type:

```able
interface Monad A for M _ {
  fn pure(value: A) -> M A
  fn then<B>(self: M A, f: A -> M B) -> M B
}

fn sum_both(x: M i32, y: M i32) -> M i32 where M: Monad {
  x.then { a => y.then { b => M.pure(a + b) } }
}
sum_both([1, 2], [10, 20])   ## [11, 21, 12, 22]
```

**Overloads.** A parameter of type `F X` is less specific than one that names the constructor (`Array X`) and more specific than a bare type parameter (§7.7).

**Methods of interfaces** may declare constructor parameters too: `fn traverse<F _, B>(self: T A, f: A -> F B) -> F (T B) where F: Monad`. Such a method cannot be called on an interface value (§10.3.4), since the constructor has to be known when the program is compiled.

Every call is compiled for the constructor it names, as calls of other generic functions are for their types. There is no conversion and no interface value in between.

### 7.2. Anonymous Functions and Closures

Functions can be created without being bound to a name at definition time. They capture their lexical environment (forming closures).

#### 7.2.1. Verbose Anonymous Function Syntax

Mirrors named function definition but omits the identifier. Useful for complex lambdas or when explicit generics are needed.

##### Syntax
```able
fn[<GenericParamList>] ([ParameterList]) [-> ReturnType] { ExpressionList }
```

##### Example
```able
mapper = fn(x: i32) -> String { `Value: ${x}` }
generic_fn = fn<T: Display>(item: T) -> void { print(item.to_string()) }
```

#### 7.2.2. Lambda Expression Syntax

Concise syntax for inline function bodies.

##### Syntax
```able
{ [LambdaParameterList] [-> ReturnType] => ExpressionList }
```
-   **`{ ... }`**: Lambda delimiters.
-   **`[LambdaParameterList]`**: Comma-separated identifiers, optional types (`ident: Type`). No parentheses used. Zero parameters represented by empty list before `=>`.
-   **`[-> ReturnType]`**: Optional return type.
-   **`=>`**: Separator.
-   **`ExpressionList`**: One or more statements separated by `;` or newlines, as in a block: expressions, declarations, loops, `return`, `raise`. The value of the last expression is returned.

##### Examples
```able
increment = { x => x + 1 }
adder = { x: i32, y: i32 => x + y }
get_zero = { => 0 }
complex_lambda = { x, y => temp = x + y; temp * temp }
sum_all = { xs: Array i32 =>
  total := 0
  for x in xs { total = total + x }
  total
}
```

A lambda without types takes them from where it stands: from an expected function
type, which may also be the only member with its number of parameters of a union, an
option or a result (`String | (i32 -> i32)`); from the elements beside it in an array
or map literal that have a function type of their own (`[{ x: i32 => x + 1 },
{ x => x * 2 }]`), or from the function in the other branch of an `if` or `match`;
or from the calls that a function without parameter types makes of it (§7.1.1).

If none of these says what a parameter is, **the first use that does decides**: the
first call of the function that the literal makes, or the first place that the
function is given to, in the order of the source, also when the literal stands in
another one or is the result of a function:

```able
fn adder(a) { { b => a + b } }
adder(3)(4)                              ## 7: b is an i32
fn step(up) { if up { { x => x + 1 } } else { { x => x - 1 } } }
step(true)(5)                            ## 6

plus := adder(1)
plus(2)                                  ## b is an i32
## plus("x")                             ## error: an i32 is expected
```

A literal in a function without parameter types has types of its own for each kind of
arguments of that function: the `b` of `adder("x")` is another one. A number literal
without a suffix decides only if no other use does, as described below. A literal that
nothing ever calls needs its types written.

An unannotated lambda stored in a local binding is monomorphic, whether the
binding is introduced by `:=` or by the implicit-declaration behavior of `=`.
Each use in a complete static callable context constrains the binding to that
exact parameter and result signature. All such constraints must agree after alias
canonicalization; incompatible complete signatures are a compile-time callable
signature mismatch rather than permission to erase the binding to a dynamic
callable carrier. A use that is explicitly dynamic does not supply a static
signature, and an explicitly generic lambda retains its declared polymorphism.
A number literal without a suffix says nothing about the parameter that it is
passed to, so the first use of the parameter in the body that needs a certain
number type decides: with `fn next(x: u64) -> u64`, `f := { s => next(s) }; f(3)`
makes `f` a `u64 -> u64`. If there is none, the parameter has the default type of
the literal (§6.1.1).

#### 7.2.3. Closures

Both anonymous function forms create closures. They capture variables from the scope where they are defined. Captured variables are accessed according to the mutability rules of the original binding (currently mutable by default).

```able
fn make_adder(amount: i32) -> (i32 -> i32) {
  adder_lambda = { value => value + amount } ## Captures 'amount'
  ## Explicit return needed here as last expression is an assignment
  return adder_lambda
}
add_5 = make_adder(5)
result = add_5(10) ## result is 15
```

#### 7.2.4. Function Values of Another Type

A function value is accepted for a function type if a lambda that only passes its arguments on would be. Where an `i64 -> !i64` is expected, `twice: i64 -> i64` stands for `{ n => twice(n) }`:

```able
fn twice(n: i64) -> i64 { n * 2 }
fn words(text: String) -> Array String { text.split(" ") }

fn retry(step: i64 -> !i64) -> !i64 { step(1) or { step(1)! } }
fn count(split: String -> Iterable String, text: String) -> i64 { split(text).count { w => true } }

retry(twice)                         ## i64 converts to !i64
count(words, "a b")                  ## Array String converts to Iterable String
step: i32 -> ?i64 := twice           ## the i32 it is given widens to i64
[1_i64, 2].each(twice)               ## `each` expects `T -> void`: the result is dropped
```

A value of type `(P1, ..., Pn) -> R` converts to `(Q1, ..., Qn) -> S` when

-   both take the same number of parameters,
-   a value of each type `Qi`, which the caller passes, converts to `Pi` as an argument does (§7.4.1), and
-   a value of type `R` converts to `S` as at a `return`: it widens, becomes a member of an optional, result or other union, is seen through an interface, is discarded if `S` is `void`, or, being a function, converts by this rule.

Nothing converts that would not there: an `i64 -> !i64` is no `i64 -> i64`, and an `i32 -> i64` is no `i64 -> i64`.

The rule holds for every function value (a named, generic or overloaded function, a local variable, a method as a value, a partial application, a field) and wherever a value converts to an expected type: arguments, declarations, assignments, fields, elements of a literal and results. The expected type may also be `?F` or `!F`. In any other union a function has to have the type of a member as it is.

Only the value itself converts. An array, struct or other value that holds functions keeps its type (§4.1.7), and so does a value of an interface type such as `Apply`. A value with a fitting method `apply` is accepted where a function is expected (§7.4.4). In code that is compiled at run time, a function passed to a parameter of a function defined there must have the parameter's type (§6.10).

**Identity.** Where the types are the same, the value is passed as it is. Otherwise each conversion makes a new function, as writing the lambda would: with `f: i64 -> !i64 := twice` and `g: i64 -> !i64 := twice`, `same(f, f)` is `true` and `same(f, g)` is `false` (§14.1.5). Functions have no `==`.

### 7.3. Explicit `return` Statement

Provides early exit from a function. (See also Section [11.1](#111-explicit-return-statement)).

#### Syntax
```able
return Expression
return ## Returns void, where void is a possible result
```

#### Semantics
-   Immediately terminates the execution of the current function.
-   The value of `Expression` is returned to the caller.
-   `return` with no expression is equivalent to `return void`. It is valid where `void` is a possible result: in functions returning `void`, `!void`, `?void` or another union with `void`. In a `!void` function it means success:
    ```able
    fn save(changed: bool) -> !void {
      if !changed { return }
      fs.write_text("notes.txt", "...")!
    }
    ```
-   If the surrounding function's return type is `void`, any expression used with `return` is coerced to `void` before the function completes.
-   If used within nested blocks (like loops or `do` blocks) inside a function, it still returns from the *function*, not just the inner block.

### 7.4. Function Invocation

#### 7.4.1. Standard Call

Parentheses enclose comma-separated arguments.
```able
Identifier ( ArgumentList )
```
```able
add(5, 3)
identity<String>("hello") ## Explicit generic argument
```

A call may end with a `using` clause naming named implementations for its generic bounds: `sort(points) using ByX` (§10.3.5).

- If a call supplies **fewer arguments than the callable’s arity**, it produces a *partially applied* callable that captures the provided arguments and expects the remaining ones. Supplying more arguments than the callable accepts is an error.
- If the **final parameter is declared nullable** (`?T`), the call may omit that argument; `nil` is supplied implicitly. This applies to free functions and methods (including shorthand forms) but only to the last parameter.
  ```able
  fn log(message: String, tag: ?String) -> void { ... }
  log("hi")         ## equivalent to log("hi", nil)
  log("hi", "info") ## explicit tag
  ```
  Nullability follows the canonical type, not its spelling. Aliases and unions
  whose alternatives include `nil` have the same omission behavior; this includes
  `!nil` (`Error | nil`) and the singleton `nil` type (`?nil`). A receiver or
  already-bound type argument may establish the final parameter's nullability.
  An unresolved type parameter alone does not establish it, and omission does
  not invent a type argument or default any earlier parameter.

#### 7.4.2. Trailing Lambda Syntax

```able
Function ( [OtherArgs] ) LambdaExpr
Function LambdaExpr ## If lambda is only argument
```

If the last argument is a lambda, it can follow the closing parenthesis. It starts on the line where the call ends, also inside parentheses, where other line breaks are free; the lines inside its braces are its own. A lambda on a line of its own is another expression. If it's the *only* argument, parentheses can be omitted. The call is complete after the lambda and can be chained like any other call.
```able
items.fold(0) { acc, x => acc + x }
items.map { item => item.process() }
items.lazy().filter { x => x > 0 }.map { x => x * 2 }.to_array()
total := add(
  items.fold(0) { acc, x =>   ## the brace stands on the line where `fold(0)` ends
    acc + x
  },
  1)
```

#### 7.4.3. Method Call Syntax

Allows calling functions using dot notation on the first argument. In Able, "methods" are ordinary functions; the `methods` block syntax is a convenience for defining functions whose first parameter is the receiver type. (See Section [9.4](#94-method-call-syntax-resolution) for the full resolution rules and import scoping.)

##### Syntax
```able
ReceiverExpression . FunctionOrMethodName ( RemainingArgumentList )
```

##### Semantics (Simplified)
When `receiver.name(args...)` is encountered:
1.  If `receiver` has a callable field `name`, invoke it.
2.  Otherwise, resolve `name` against the unified callable pool of callables whose first parameter is compatible with the receiver: the receiver type's visible inherent methods (§9.4), interface methods whose implementations are in scope, and free/UFCS functions whose *names are actually in scope*. The most specific candidate is called; among equally specific ones, the nearest (§9.4, step 3).
3.  Invoke the chosen callable with `receiver` prepended as the first argument.
4.  Ambiguity or no match results in an error.

Notes:
- Functions defined inside `methods Type { ... }` whose first parameter is `Self` (written `Self` or a type that resolves to it, or a `fn #` method; §9.3) are exported under their unqualified name (e.g., `foo`). Method-call syntax finds them through the receiver's type (§9.4) without importing that name; calling one as an ordinary function (`foo(value)`) requires the name to be in scope like any other function.
- Functions in `methods` blocks whose first parameter is **not** `Self` are *type-qualified functions*; they export as `Type.foo` (Type = the base nominal name) and are called only with type qualification (`Type.foo<T>(...)`), never via receiver syntax.
- A function with a `Self` first parameter may also be called in type-qualified form, `Type.foo(receiver, ...)`. This considers only the visible method sets of `Type` (never free functions), so it bypasses a same-named function in scope; if several visible method sets define a matching `foo`, qualify by package instead (`pkg.foo(receiver, ...)`).
- Method-call syntax is sugar for calling a function with the receiver as the first argument; there are no special “method objects” beyond the callable values themselves.

##### Example (Method Call Syntax on Free Function)
```able
fn add(a: i32, b: i32) -> i32 { a + b }
res = 4.add(5) ## Resolved via Method Call Syntax to add(4, 5) -> 9
## With `Add` imported as well (`import able.core.interfaces.{Add}`), the method
## `Add.add` of `i32` fits equally well. The package's own function is nearer
## (§9.4); `Add.add(4, 5)` calls the method.

## Inherent instance methods are also callable via UFCS:
methods Point {
  fn #norm() -> f64 { (#x * #x + #y * #y).sqrt() }
}
point = Point { x: 3.0, y: 4.0 }
dist = point.norm()  ## Calls Point.norm via inherent method step (preferred)
dist2 = norm(point) ## UFCS-style invocation; requires `norm` in scope by name
```

#### 7.4.4. Calling a Value (`apply`)

`x(args)` on a value that is not a function means `x.apply(args)`. The methods `apply` of its type take part: those of its `methods` blocks first, then that of the interface `Apply` (§14.1.3), with all that method calls allow (§9.4): several parameters, overloads, type parameters, an optional last parameter, a trailing lambda, a partial call and `using`. A free function named `apply` takes no part, nor does an `apply` of another interface.

```able
struct Area { scale: i32 }
methods Area {
  fn apply(self: Self, width: i32, height: i32) -> i32 { self.scale * width * height }
  fn apply(self: Self, side: i32) -> i32 { self(side, side) }
}

area := Area { scale: 10 }
area(3, 4)                         ## area.apply(3, 4)
[1, 2, 3].map(area)                ## [10, 40, 90]
```

-   **Callees:** a variable, a field (`shop.area(3, 4)`, §9.4) or any other expression (`make_area()(3, 4)`).
-   **Where a function is expected**, a value fits if its `apply` takes those arguments and its result converts to the expected one (§7.2.4). It is passed as `{ args => value(args) }` would be; the value is evaluated once.
-   **Nothing else is callable:** a value that may be `nil` (`?(A -> B)`, `?Area`) is tested for `nil` first, also when it is a field (`button.on_click(event)`), or called with `?.`.

#### 7.4.5. Recursive Functions

A function may call itself, directly or through other functions. It needs a way to end: at least one path through its body on which it does not call itself. A function without one can never return, so it is a compile-time error.

```able
fn factorial(n: i64) -> i64 { if n <= 1 { 1 } else { n * factorial(n - 1) } }   ## fine

fn count(n: i64) -> i64 { count(n + 1) }          ## error: every path calls `count`

fn ping(n: i64) -> i64 { pong(n + 1) }            ## error: ping -> pong -> ping
fn pong(n: i64) -> i64 { ping(n + 1) }
```

-   **Paths:** The branches of `if`, `match`, `or`, `&&`, `||` and `?.` are paths of their own, and so are a loop body that may run zero times, and what follows a `return`, `raise`, `break` or a propagating `!` that may leave the function first. An error that a called function may raise is not a path.
-   **Code that runs later does not count:** a call inside a lambda, a `spawn` or the body of a generator is not made by the function itself. A generator may therefore continue with itself without an end, since it runs only as far as values are asked for:

    ```able
    fn from(n: i32) -> Iterator i32 {
      Iterator i32 { gen =>
        gen.yield(n)
        for x in from(n + 1) { gen.yield(x) }
      }
    }
    ```
-   **Calls that count** are those whose target is known at compile time. A call through an interface value, a bound of a type parameter or a function value may reach another function.
-   The check looks for a path, not at the values: a path that is never taken is not found, and such a recursion ends in stack exhaustion (§11.3.3).
-   Work that is meant to repeat forever is written with `loop { ... }` (§8.2), not as a recursion.

#### 7.4.6. Tail Calls

A function that calls itself as its last step repeats without using more of the call stack, however many rounds it takes. This is guaranteed; no keyword is needed.

```able
fn sum(n: i64, total: i64) -> i64 {
  if n == 0 { total } else { sum(n - 1, total + n) }     ## a tail call
}
sum(100_000_000, 0)                                      ## no stack exhaustion

fn sum_up(n: i64) -> i64 {
  if n == 0 { 0 } else { n + sum_up(n - 1) }             ## not one: the addition comes after it
}
```

-   **Last step:** the operand of `return`, the last expression of the body, and, where one of these is itself such an expression, the last expression of a `do` block, of each branch of `if` and `match`, and of the block of an `or`, and the right operand of `&&` and `||`. In a `void` function it is also a call after which nothing is left to run.
-   **Not a last step:** a call whose result is still used (also by `!`, `!!`, `or` or `rescue`), one inside a block with an `ensure` or `rescue`, one inside a block in which a `replace` statement (§17.4) is in effect, and one in a lambda or `spawn`, which belongs to that lambda or task.
-   **Itself:** the call's target, known at compile time, is the function or method that contains it, with the same type arguments and implementations. Functions that call each other are not covered; they use the stack as usual.
-   **Each round is a call:** the arguments are all evaluated before the parameters take their new values, and a lambda or task created in one round keeps the parameters and variables of that round.
-   A tail call does not make a recursion end: §7.4.5 applies to it as to any other.

### 7.5. Partial Function Application

Create a new function by providing some arguments and using `@` as a placeholder for others. Numbered placeholders `@1`, `@2`, ... refer to specific parameter positions; bare `@` is equivalent to `@1`, and repeated unnumbered placeholders all reference the first argument. The arity is the maximum placeholder index present (at least 1 whenever a placeholder appears).

#### 7.5.1. Syntax
Use `@` (and `@n`) in place of arguments in a function or method call expression.
```able
function_name(Arg1, @, Arg3, ...)
instance.method_name(@, Arg2, ...)
```

#### 7.5.2. Syntax & Semantics
-   `function_name(Arg1, @, ...)` creates a closure.
-   `receiver.method_name(@, Arg2, ...)` creates a closure capturing `receiver`.
    *   To partially apply a static method, use `TypeExpr.static_method(@, ...)`. For a closure expecting the receiver as the first argument, use `InterfaceName.method(@, ...)` in function position and pass the receiver explicitly when calling.
-   `receiver.free_function_name` (using Method Call Syntax access without `()`) creates a closure equivalent to `free_function_name(receiver, @, ...)`.

#### 7.5.3. Examples
```able
add_10 = add(@, 10)      ## Function expects one arg: add(arg, 10)
result = add_10(5)       ## result is 15

## Assuming prepend exists: fn prepend(prefix: String, body: String) -> String
## prefix_hello = prepend("Hello, ", @) ## Function expects one arg
## msg = prefix_hello("World")          ## msg is "Hello, World"

## method call syntax access creates partially applied function
add_five = 5.add ## Creates function add(5, @) via Method Call Syntax access
result_pa = add_five(20)  ## result_pa is 25
```

Note: Expression placeholders use `@`/`@n` only. The underscore `_` is not an expression placeholder; it is reserved for wildcard patterns (§5.2.2) and unbound type parameters in type expressions (§4.4).

#### 7.5.4. Functions That Nothing Uses

A call that leaves out arguments makes a function and runs nothing. Where its value is then dropped, an argument was most likely forgotten. This is no error, since the program has a meaning, but the compiler gives a warning:

```able
fn save(name: String, text: String) -> void { ... }

fn main() -> void {
  save("out.txt")      ## warning: save("out.txt") makes a function that still needs `text`, and nothing uses it
  save                 ## warning: save is a function, and nothing uses it: `save(...)` calls it
  { x: i32 => x + 1 }  ## warning: this is a function, and nothing uses it: a block that runs here is `do { ... }`
  _ = save("out.txt")  ## no warning
}
```

-   The value is dropped in the places where an unused error is refused (§11.2.5): in a statement before the last one of a body, in the last expression of a function that returns `void`, and in the body of a loop or an `ensure` block. The branches of an `if` or `match` in such a place count too.
-   The warning is for a partial call, a placeholder expression, a function literal, and the name of a function or method. It is not for a complete call whose result is a function, nor for a variable that holds one.
-   An assignment uses the value, also one to `_`.

A warning is written to stderr as `warning: path:line:column message`, once for each place, by `able check`, `able run`, `able build` and `able test`. It changes neither the exit status nor the program.

### 7.6. Shorthand Notations

#### 7.6.1. Implicit First Argument Access (`#member`)

Within the body of any function (named, anonymous, lambda, or method), the syntax `#Identifier` provides shorthand access to a field or method of the function's *first parameter*.

##### Syntax
```able
#Identifier
```

##### Semantics
-   Syntactic sugar for `param1.Identifier`, where `param1` is the **first parameter** of the function the `#member` expression appears within.
-   If the function has *no* parameters, using `#member` is a compile-time error.
-   Inside a function `fn func_name(param1: Type1, param2: Type2, ...) { ... }`, an expression `#member` within the function body is syntactic sugar for `param1.member`.
-   This relies on the *convention* that the first parameter often represents the primary object or context (`self`).
-   The `param1` value must have a field or method named `member` accessible via the dot (`.`) operator.
-   This applies regardless of whether the first parameter is explicitly named `self`.

##### Example
```able
struct Data { value: i32, name: String }
methods Data {
    ## Inside an instance method, #value means self.value
    fn display(self: Self) -> void {
        print(`Data '${#name}' has value ${#value}`)
    }
}

## Inside a free function
fn process_data(d: Data, factor: i32) -> i32 {
  ## #value is shorthand for d.value
  incremented = #value + 1
  incremented * factor
}

d = Data { value: 10, name: "Test" }
d.display() ## Prints "Data 'Test' has value 10"
result = process_data(d, 5) ## result is (10 + 1) * 5 = 55
```

#### 7.6.2. Implicit Self Parameter Definition (`fn #method`)

**Allowed only when defining functions within a `methods TypeName { ... }` block or an `impl Interface for Type { ... }` block.**

##### Syntax
```able
fn #method_name ([param2: Type2, ...]) [-> ReturnType] { ... }
```

##### Semantics
-   Syntactic sugar for defining an **instance method**. Automatically adds `self: Self` as the first parameter.
-   `fn #method(p2) { ... }` is equivalent to `fn method(self: Self, p2) { ... }`.
-   `Self` refers to the type the `methods` or `impl` block is for.

##### Example
```able
struct Counter { value: i32 }
methods Counter {
  ## Define increment using shorthand
  fn #increment() -> void {
    #value = #value + 1 ## #value means self.value
  }

  ## Equivalent explicit definition:
  ## fn increment(self: Self) -> void {
  ##  self.value = self.value + 1
  ## }

  ## Define add using shorthand
  fn #add(amount: i32) -> void {
    #value = #value + amount
  }
}

c = Counter { value: 5 }
c.increment() ## c.value becomes 6
c.add(10)     ## c.value becomes 16
```

#### 7.6.3. Placeholder Lambdas (`@`, `@n`)

Placeholders in expression positions create anonymous functions.

*   Bare `@` is equivalent to `@1` (the first argument).
    *   `@ + 1` → `{ x => x + 1 }`
    *   `@ * @` → `{ x => x * x }` (duplicates the first argument)
*   Numbered placeholders refer to specific parameter positions; repeats reuse the same parameter:
    *   `@1 + @1` → `{ x => x + x }`
*   Mixing is allowed; arity is the maximum placeholder index used:
    *   `f(@1, @2, @3)` → `{ x, y, z => f(x, y, z) }`
*   Scope: The smallest enclosing expression that expects a function determines the lambda boundary: `items.map(@.price() * 2)` passes `{ x => x.price() * 2 }`, and in `items.map(@.tags.filter(@ > 2).len())` the inner `@ > 2` is a lambda of its own. A parameter `f: F` with the bound `F: Apply A R` (§14.1.3) expects a function like one of type `A -> R`: `twice(@ + 1, 3)`. So does an index into a value whose `Index` implementation takes a function: `table[@ > 2]!!` reads with `{ x => x > 2 }`. Where no function is expected, the smallest call with a placeholder is the lambda (partial application, §7.5): `print(f(@))` prints a function. If a placeholder spans a whole block, the entire block becomes the lambda body. Parentheses may be used for clarity without changing scope.
*   Nesting: Placeholders inside an explicit lambda (`{ ... }`), iterator body, or `spawn` are scoped to that construct; they do not implicitly convert the outer expression into a placeholder lambda.
*   Errors:
    *   Using `@`/`@n` where a named identifier is required (outside expression placeholders) is a compile-time error.
    *   `@` in the condition of an `if`, or in the head of a `while` or `for`, does not make a function of the whole: a compile-time error. Write the lambda: `xs.map { x => if x > 2 { "big" } else { "small" } }`, not `xs.map(if @ > 2 { ... })`.
    *   Arity mismatches between inferred placeholder lambdas and the expected function type at the call site are compile-time errors.

Example (nested placeholders remain local):
```able
builder = { => ## explicit lambda; returns a callable that doubles its input
  fn_from_placeholder = (@ * 2)   ## placeholder inside lambda produces a separate function
  fn_from_placeholder
}

double = builder()
double(5) ## => 10; the outer lambda stays a normal function, only the placeholder expression becomes callable
```

Interaction with pipes:

- In a pipe step, the RHS must evaluate to a callable and is invoked with the subject as the first argument. Placeholders can be used to construct such callables: e.g., `x |> add(@, 1)`.
- `@`/`@n` construct anonymous functions within ordinary expressions; there is no dedicated pipe-topic token, and `%` is reserved for modulo.


### 7.7. Function Overloading

Able allows multiple functions (or inherent methods) with the same name in the **same scope** when their parameter shapes differ. Overloading never consults return types and does not change interface method contracts (interfaces still declare a single signature per method).

**Eligibility**
- Arity must match the call-site arity (positional arguments only; no defaults/varargs). If the type of the final parameter includes `nil` (`?T`, or another union with `nil`), the call may omit it (treated as `nil`).
- Parameter types must be compatible with the call-site arguments after applying ordinary type rules; a candidate that requires explicit generics is eligible only when the call supplies them.

**Resolution order**
1. Collect visible definitions with the target name in the applicable scope (top-level or inherent method set).
2. Filter by arity match.
3. Type-check each remaining candidate against the call-site arguments, performing generic inference per the existing rules. An argument receives an expected type from the candidates' parameter only when every remaining candidate has the same parameter type at that position (§7.1.4). Discard candidates whose inference fails or whose parameter types are incompatible. Widening a call's type arguments to its expected type (§7.1.4) is not part of this step; it applies to the selected candidate afterwards.
4. If exactly one candidate remains, select it.
5. If multiple remain, choose the **most specific**:
   - A candidate that takes the arguments as they are beats one that converts an argument (to `?T`, `!T`, a union, an interface or a wider number). A parameter of a bare type parameter takes everything and does not count here: for an `Array i32`, `fn f<T>(x: Array T)` beats `fn f(x: ?Array i32)`, and that beats `fn f<T>(x: T)`.
   - Otherwise a non-generic signature beats a generic one.
   - Between generics, a candidate whose parameter types are strictly tighter (concrete types or more instantiated shapes vs type variables) beats a looser one.
   - If no single candidate is strictly most specific, the nearest one is chosen, in the order of §9.4, step 3. If that leaves several, the call is ambiguous.

A call without a receiver, `name(value)`, considers the functions whose name is in scope. These include the methods with a receiver of the package's own `methods` blocks and those imported by name (§9.3), so for them `name(value)` and `value.name()` select the same function. Interface methods are not functions in scope: the name belongs to the interface, and `Interface.name(value)` calls one without receiver syntax.

**Defined twice.** Two functions of one package that share a name in scope and have the same parameter types are a compile-time error at the second one. The names of type parameters and their bounds make no difference, since a call chooses by parameter types only: `fn show<T: Display>(x: T)` and `fn show<T: Hash>(x: T)` are defined twice. A method with a receiver counts with its receiver as the first parameter, so `fn label(c: Cat)` and `methods Cat { fn label(self: Self) }` in one package are defined twice.

**Literal arguments.** A literal without a suffix, a list of them and an open call (§7.1.4) have their default type (§6.1.1) where candidates differ, if one of these takes it: with `width(b: Box i64)` and `width(b: Box i32)`, both `width(box(7))` and `width(Box { v: 7 })` call the second. The literal takes another type only where no candidate takes the default.

**Forwarders.** A function whose own name is nearer than the method it means calls itself: `fn first(xs: Array i32) -> ?i32 { xs.first() }`. That is an error by §7.4.5; the diagnostic names the qualified form, `Array.first(xs)`.

**Lambda arguments.** A lambda fits a parameter when it would fit that of a function without overloads: by its number of parameters, their declared types, and a result that the parameter's result type accepts. If several candidates are left only because of a lambda, the one whose result type is the lambda's own is chosen:

```able
fn both(handler: i64 -> !i64) -> String { "may fail" }
fn both(handler: i64 -> i64) -> String { "exact" }

both { n => n + 1 }                      ## "exact"
both { n => i64.parse(`${n}`)! }         ## "may fail"
```

This looks at the result of the lambda, not at that of the overloaded function, which never takes part. Other function values follow the same order (§7.2.4): a candidate that takes the function as it is comes first, then one that converts its result, then one that drops it. `both(twice)` is `"exact"`.

**Diagnostics**
- If no overloads match: “no overloads match call” (or the existing missing/argument-mismatch diagnostic).
- If multiple equally specific matches remain: “ambiguous overload; candidates: ...”.

**Non-participating surfaces**
- Interface methods are not overloaded; each interface method name has one signature, and multiple interface impls with the same method name remain subject to the impl-specific specificity/ambiguity rules in §10.2.5.
- Instance syntax chooses a named implementation only when a `using` declaration or clause selects it (§10.3.5); otherwise use the impl name in function position (`ImplName.method(value, ...)`) to disambiguate when needed.
**UFCS Callable Pool**: The receiver type's visible inherent methods, interface methods (with implicit impls in scope, §10.2.5), and free functions whose names are in scope can all be candidates via method syntax per §9.4; named impls still require explicit selection or a `using` designation (§10.3.5).

## 8. Control Flow

This section details the constructs Able uses to control the flow of execution, including conditional branching, pattern matching, looping, range expressions, and non-local jumps.

### 8.1. Branching Constructs

Branching constructs allow choosing different paths of execution based on conditions or patterns. Both `if/elsif/else` and `match` are expressions.

#### 8.1.1. Conditional Chain (`if`/`elsif`/`else`)

This construct evaluates conditions sequentially and executes the block associated with the first true condition, with an optional default.

##### Syntax

```able
if Condition1 { ExpressionList1 }
[elsif Condition2 { ExpressionList2 }]
...
[elsif ConditionN { ExpressionListN }]
[else { DefaultExpressionList }]
```

-   **`if Condition1 { ExpressionList1 }`**: Required start. Executes `ExpressionList1` if `Condition1` (`bool`) is true.
-   **`elsif ConditionX { ExpressionListX }`**: Optional clauses. Executes `ExpressionListX` if its `ConditionX` (`bool`) is the first true condition in the chain.
-   **`else { DefaultExpressionList }`**: Optional final default block, executed if no preceding conditions were true.
-   **`ExpressionList`**: Sequence of expressions; the last expression's value is the result of the block.

##### Semantics

1.  **Sequential Evaluation**: Conditions are evaluated strictly in order.
2.  **First True Wins**: Execution stops at the first true `ConditionX`. The corresponding `ExpressionListX` is executed, and its result becomes the value of the chain.
3.  **Default Clause**: Executes if no conditions are true and the clause exists.
4.  **Result Value**: The chain evaluates to the result of the executed block. If no block executes (no conditions true and no default `else {}`), it evaluates to `nil`. One exception: where the chain is the result of a function or lambda that returns a union with `void` and without `nil`, such as `!void`, not executing a block completes it with `void`:
    ```able
    fn save(path: String, changed: bool) -> !void {
      if changed { fs.write_text(path, "new")! }     ## nothing to do otherwise
    }
    ```
5.  **Type Compatibility**:
    *   If a default `else {}` guarantees execution, all result expressions must have compatible types. The chain's type is this common type.
    *   If no default `else {}` exists, non-`nil` results must be compatible. The chain's type is `?CompatibleType`.
    *   Unification rules:
        -   Common supertype via union (C1). If branches yield unrelated types `A` and `B`, the chain type is `A | B`.
        -   Nil special-case (N1). If one branch is `nil` and the other is `T`, the chain type is `?T`.
        -   Result special-cases (R1/R2). If branches are `T` and `!U`, upcast to `!T`/`!U` and unify (overall `!(T | U)` if needed). If branches are `!A` and `!B`, result is `!(A | B)`.
        -   Numeric exactness (E1). No implicit numeric coercions here beyond global operator rules; if numeric types differ and are not otherwise coerced, the unified type is a union (e.g., `i32 | f64`). Unsuffixed literal branches adopt their siblings' type first (§6.1.1), so `if c { b } else { 0 }` with `b: u8` is `u8`, and `if c { 1.5 } else { 2 }` is `f64`.

    Examples:
    ```able
    if c1 { 1 } else { "x" }                ## i32 | String
    if c1 { nil } else { v: T }             ## ?T
    if c1 { v: T } elsif c2 { w: U } else { read() } ## T | U
    if c1 { ok: T } else { read() }         ## if read() -> !U, then !(T | U)
    if c1 { 1 } else { 2.0 }                ## f64: the literals are siblings (§6.1.1)
    if c1 { n } else { 2.0 }                ## i32 | f64 with n: i32 (E1)
    ```
6.  **Declarations in conditions:** A condition may be a declaration or assignment (`if s: String = v { ... }`); its pattern may be refutable. The condition is true when the pattern matched and the value is truthy (§6.11). New names it introduces are in scope only in that branch's block; `=` to a name that already exists updates that binding.
7.  **Checked variables:** Where a condition guarantees that a local variable or a parameter is not `nil`, reading it gives its type without `nil`:
    ```able
    fn next(age: ?i32) -> i32 { if age { age + 1 } else { 0 } }       ## also `if age != nil`
    fn older(age: ?i32) -> i32 { if age == nil { return 0 }; age + 1 } ## the other branch leaves
    fn adult(age: ?i32) -> bool { age != nil && age >= 18 }
    if age := user.age { print(age + 1) }                              ## a variable of the condition
    while node { print(node.value); node = node.next }
    ```
    *   The conditions are `x`, `x == nil`, `x != nil`, a declaration or assignment of `x`, and these combined with `!`, `&&` and `||`. The guarantee holds in the block of the condition, in the operand after `&&` or `||`, in a guard's clause, in the following `elsif` and `else` blocks, and after the `if` when each branch without the guarantee leaves (`return`, `raise`, `break`, `continue`).
    *   An assignment to the variable ends the guarantee from there on; in a loop, an assignment anywhere in the body ends it from the start of the body, unless the loop's own condition checks the variable.
    *   The variable keeps its declared type: `age = nil` is allowed inside the block.
    *   A variable that a lambda, a task or a generator assigns is never guaranteed, since the assignment can happen at any time. Reading a checked variable in a lambda is fine as long as nothing assigns it later.
    *   A field, an element and a package variable are not guaranteed either: other code may change them between the check and the use. Give the value a name in the condition: `if age := user.age { ... }`.
    *   `!`, `!!` and `or` after a checked variable are errors, as after any other value that is never `nil` or an error.

##### Example

```able
grade = if score >= 90 { "A" }
        elsif score >= 80 { "B" }
        else { "C or lower" } ## Guarantees String result
```

#### 8.1.2. Pattern Matching Expression (`match`)

Selects a branch by matching a subject expression against a series of patterns, executing the code associated with the first successful match. `match` is an expression.

##### Syntax

```able
SubjectExpression match {
  case Pattern1 [if Guard1] => ResultExpressionList1
  [ , case Pattern2 [if Guard2] => ResultExpressionList2 ]
  ...
  [ , case PatternN [if GuardN] => ResultExpressionListN ]
  [ , case _ => DefaultResultExpressionList ] ## Optional wildcard clause
}

SubjectExpression match? { ... }  ## same clauses; need not be exhaustive
```

-   **`SubjectExpression`**: The value to be matched.
-   **`match`**: Keyword initiating matching.
-   **`{ ... }`**: Block containing match clauses separated by commas `,`.
-   **`case PatternX [if GuardX] => ResultExpressionListX`**: A match clause.
    *   **`case`**: Keyword.
    *   **`PatternX`**: Pattern to match (Literal, Identifier, `_`, Typed Identifier `name: Type`, Typed Wildcard `_: Type`, Type/Variant, Struct `{}`, Array `[]`). Bound variables are local to this clause. See Section [5.2](#52-patterns).
    *   **`[if GuardX]`**: Optional `bool` guard expression using pattern variables.
    *   **`=>`**: Separator.
    *   **`ResultExpressionListX`**: Expressions executed if clause chosen; last expression's value is the result.

##### Semantics

1.  **Sequential Evaluation**: `SubjectExpression` evaluated once. `case` clauses checked top-to-bottom.
2.  **First Match Wins**: The first `PatternX` that matches *and* whose `GuardX` (if present) is true selects the clause.
3.  **Execution & Result**: The chosen `ResultExpressionListX` is executed. The `match` expression evaluates to the value of the last expression in that list.
4.  **Exhaustiveness**: Compilers SHOULD compute a conservative positive
    exhaustiveness proof from the subject's resolved static type. Only
    unguarded clauses contribute static coverage. An unguarded wildcard or
    binding identifier covers the complete remaining domain. A typed binding
    (`case value: T`) and typed discard (`case _: T`) cover the same semantic
    subset. Closed unions are covered component by component after semantic
    normalization. The literal patterns `true` and `false` together cover
    `bool` (also as a member of a union, e.g. `?bool` with `nil`). Array
    patterns cover an `Array T` together when they leave out no length: the
    patterns without a rest for the lengths 0 to n-1, and one with a rest after
    at most n elements, where every element pattern matches any `T`. So `[]`
    and `[first, ...rest]` cover every array.
    *   Open sets: An existential/interface type (for example `Error`) is an
        open component. It is covered only by an unguarded universal pattern
        or an unguarded typed pattern whose annotation contains that whole
        interface component. Thus both `case error: Error` and
        `case _: Error` cover the open `Error` component. Enumerating concrete
        implementations never exhausts an interface, regardless of which
        implementations are visible during compilation.
    *   A named union's own implementation: `case v: Interface` covers the
        members of a named union `U` that itself implements the interface,
        and that implementation serves them (§10.2.5). It does so too where
        `U` is written in another type: `?U`, `!U`, `U | i32`.
    *   `match` must be exhaustive: it is a compile-time error when these
        coverage rules cannot prove that some clause matches every value of
        the subject's static type. Its type is the common type of its
        clauses.
    *   `match?` need not be exhaustive. When no clause matches it evaluates
        to `nil`, and its type is `?T` for the clauses' common type `T`, as
        for an `if` without `else` (§8.1.1).
5.  **Type Compatibility**: All `ResultExpressionListX` must yield compatible types. The `match` expression's type is this common type.
    *   Unification rules as for `if/elsif/else`:
        -   Union common supertype (C1); `nil` with `T` yields `?T` (N1).
        -   Result cases: `!A` with `!B` → `!(A | B)`; `T` with `!U` → `!(T | U)` (R1/R2).
        -   Numeric exactness (E1) — otherwise, union numeric types; unsuffixed literal branches adopt their siblings' type first (§6.1.1).

    Examples:
    ```able
    x match { case 1 => 1, case _ => "one" }     ## i32 | String
    x match { case v: T => v, case nil => nil } ## ?T
    r match { case a: A => a, case e: Error => default() } ## A | ReturnType(default)
    r match { case a: A => a, case e: Error => recover(e) } ## A | ReturnType(recover)
    ```
6.  **Unreachable clauses:** A clause is a compile-time error when the unguarded clauses before it already cover its domain under the coverage rules of item 4, for example any clause after `case _`. Patterns follow §5.2.8 (impossible patterns are errors).

##### Example

```able
## Assuming Option T = nil | T
description = maybe_num match {
  case x: i32 if x > 0 => `Positive: ${x}`,
  case 0 => "Zero",
  case x: i32 => `Negative: ${x}`,
  case nil => "Nothing"
}
```

### 8.2. Looping Constructs

Loops execute blocks of code repeatedly. Loop expressions (`while`, `for`) evaluate to `void` on normal completion; `break` can supply the loop's value.

#### 8.2.1. While Loop (`while`)

Repeats execution as long as a condition is true.

##### Syntax

```able
while Condition {
  BodyExpressionList
}
```

-   **`while`**: Keyword.
-   **`Condition`**: condition as in §8.1.1, evaluated before each iteration. It may be a declaration: `while [a, b] := next_pair() { ... }` repeats while the pattern matches and the value is truthy; new names are scoped to the body and bound afresh each iteration. In the body a checked variable has its type without `nil` (§8.1.1 item 7).
-   **`{ BodyExpressionList }`**: Loop body executed if `Condition` is true.

##### Semantics

-   `Condition` checked. If `true`, body executes. Loop repeats. If `false`, loop terminates.
-   Evaluates to `void` when it completes without a `break`. If a `break` supplies a value, the loop expression evaluates to that value (or `nil` if the break omits a value) (see §8.3.5).
-   Loop exit occurs when `Condition` is false or via a non-local jump (`break`).

##### Example

```able
counter = 0
while counter < 3 {
  print(counter)
  counter = counter + 1
} ## Prints 0, 1, 2. Result is void.
```

#### 8.2.2. For Loop (`for`)

Iterates over a sequence produced by an expression whose type implements the `Iterable` interface.

##### Syntax

```able
for Pattern in IterableExpression {
  BodyExpressionList
}
```

-   **`for`**: Keyword.
-   **`Pattern`**: Pattern to bind/deconstruct the current element yielded by the iterator. See Section [5.2](#52-patterns).
-   **`in`**: Keyword.
-   **`IterableExpression`**: Expression evaluating to a value implementing `Iterable T` for some `T`.
-   **`{ BodyExpressionList }`**: Loop body executed for each element. Pattern bindings are available.

##### Semantics

-   The `IterableExpression` produces an iterator (details governed by the `Iterable` interface implementation; see §14).
-   The body executes once per element yielded by the iterator, matching the element against `Pattern`.
-   Evaluates to `void` when the iterator is exhausted. If a `break` supplies a value, the loop expression evaluates to that value (or `nil` if the break omits a value).
-   Loop terminates when the iterator is exhausted or via a non-local jump (`break`).
-   A name with a type converts each element as a declaration does (§5.1.1): `for n: i64 in xs { ... }` takes an `Array i32`, and in `for n: i64 in [1, 2]` the literals are `i64`. A type that the elements do not convert to is a compile-time error.
-   `Pattern` must be irrefutable for the element type (§5.2). To handle only some elements, test them in the body: `for s in shapes { if Point { x, y } = s { ... } }` or `[a, b] := pair else { continue }`.

##### Example

```able
items = ["a", "b"] ## Array implements Iterable
for item in items { print(item) } ## Prints "a", "b"

total = 0
for i in 1..3 { ## Range 1..3 implements Iterable
  total = total + i
} ## total becomes 6 (1+2+3)
```

#### 8.2.3. Loop Expression (`loop`)

`loop { ... }` executes its body until a `break` leaves the loop. Like `while`/`for`, `loop` is an expression; unlike them it has no normal completion, so its value is always the one supplied by the `break` that exits it (`nil` for a bare `break`).

##### Syntax

```able
loop {
  BodyExpressionList
}
```

##### Semantics

1.  The loop body runs, then control immediately begins the next iteration. There is no implicit condition.
2.  The only structured way to exit is `break`. A bare `break` yields `nil`; `break value` yields `value`. Labeled `break 'label` may target an enclosing `breakpoint` per §8.3.
3.  `continue` behaves identically to other loops: it skips the rest of the body and starts the next iteration.
4.  Because `loop` is an expression, it can appear wherever a value is expected.
5.  Authors should ensure the body can eventually execute a `break`; otherwise the loop is intentionally infinite.

#### 8.2.4. Continue Statement (`continue`)

Skips the remainder of the current loop iteration and proceeds with the next iteration of the innermost enclosing `for` or `while` loop.

##### Syntax

```able
continue
```

##### Semantics

-   `continue` statements may only appear inside a loop. Encountering `continue` transfers control to the loop's next iteration (or terminates the loop if its condition is now false or the iterator is exhausted).
-   `continue` never carries a value and always evaluates to `nil`.
-   **Labeled continues are not part of Able v12.** Attempting to write `continue 'label` (or any variant with a label) is a static error when detectable by tooling; interpreters must raise a runtime error with message `"Labeled continue not supported"` if such syntax is executed.

##### Example

```able
sum = 0
for n in numbers {
  if n < 0 { continue } ## Skip negative values
  sum = sum + n
}
```

#### 8.2.5. Range Expressions

Provide a concise way to create iterable sequences of integers and characters.

##### Syntax

```able
StartExpr .. EndExpr         ## Inclusive range [StartExpr, EndExpr]
StartExpr ... EndExpr        ## Exclusive range [StartExpr, EndExpr)
StartExpr.up_to(EndExpr)     ## The same range as StartExpr .. EndExpr
StartExpr.down_to(EndExpr)   ## Counts down from StartExpr to EndExpr, both included
```

-   **`StartExpr`, `EndExpr`**: Integer expressions. An unsuffixed literal operand adopts the other operand's type (§6.1.1). Two different integer types are promoted as the operands of `+` are (§6.3.2), and the elements have the promoted type: with `lo: i32`, `lo...xs.len()` counts in `i64`. Two types without a promoted type (`i128` and `u128`) are a compile-time error.
    -   Or both are `char`: `'a'..'z'`. Nothing converts between characters and numbers, so `'a'..3` is a compile-time error.
-   **`..` / `...`**: Operators creating range values.

##### Semantics

-   A range expression creates a range value. It implements `Iterable T` for its element type `T` (§14.1.2) and is written `Range T` in types; `Range` alone is `Range i32`. The bounds are evaluated once, from left to right.
-   **`..` and `...` count up.** A range whose end is below its start is empty, as is `a...a`; `a..a` has one element. So `0..xs.len() - 1` visits nothing when `xs` is empty.
-   **`a.down_to(b)` counts down**, and is empty when `b` is above `a`. There is no other way to write a range that counts down.
-   `up_to` and `down_to` are, like the wrapping and checked operations (§6.3.2), reserved intrinsic methods of `char` and the primitive integer types; no import is needed, and user method sets and implementations cannot replace them. Other types may define methods with these names. The argument is a bound like any other: a literal receiver or argument adopts the other's type, and two integer types are promoted. A negative receiver needs parentheses: `(-1).down_to(-5)`.
-   A range may start or end at the smallest or largest value of its element type; no iteration computes a value outside the range.
-   Ranges of `char` go by code point. The surrogates (0xD800 to 0xDFFF) are no characters and do not count: the character after `'\u{D7FF}'` is `'\u{E000}'`, and steps and `len` count characters.

```able
for i in 1..3 { print(i) }              ## 1 2 3
for i in 3..1 { print(i) }              ## nothing
for i in 0..-1 { print(i) }             ## nothing
for i in 3.down_to(1) { print(i) }      ## 3 2 1
for i in 1.down_to(3) { print(i) }      ## nothing
for i in 0.down_to(-2) { print(i) }     ## 0 -1 -2
for i in 254_u8..255 { print(i) }       ## 254 255
n := 4_i64
n.down_to(0).to_array()                 ## [4, 3, 2, 1, 0], an Array i64
for c in 'a'..'c' { print(c) }          ## a b c
'c'.down_to('a').to_array()             ## [c, b, a], an Array char
('a'..'i').step_by(3).to_array()        ## [a, d, g]
```

##### Range values

Ranges in both directions have one type, so a parameter `r: Range i32` accepts `1..3` and `3.down_to(1)`. Besides the operations of `Iterable`, a range has the following; each takes constant time.

| Member | Meaning |
|---|---|
| `start`, `end`, `inclusive` | The bounds as written, and whether `end` is included |
| `step: i64` | The difference between consecutive elements: 1 for `a..b`, -1 for `a.down_to(b)` |
| `len() -> i64` | The number of elements; raises `OverflowError` when it exceeds `i64` |
| `is_empty() -> bool` | Whether there are none |
| `contains(value: T) -> bool` | Whether `value` is one of the elements |
| `step_by(n: i64) -> Range T` | The first element and every `n`-th one after it, in the range's own direction; raises `RangeError` unless `n` is positive |

Ranges implement `Eq` and `Hash`: two are equal when `start`, `end`, `inclusive` and `step` are (so `(1..3) != (1...4)`, although they have the same elements). `Display` writes them as source does.

```able
(3..1).len()                            ## 0
(3..1).contains(2)                      ## false
10.down_to(0).step_by(5).to_array()     ## [10, 5, 0]
(0..10).step_by(5).to_array()           ## [0, 5, 10]
(0...10).step_by(5).to_array()          ## [0, 5]
(0..10).step_by(5).contains(7)          ## false
(0..10).step_by(0)                      ## raises RangeError
print(5.down_to(2))                     ## 5.down_to(2)
```

**Methods and implementations.** `methods Range T { ... }` and `impl Interface for Range T { ... }`, with `T` a type parameter, serve the ranges of `char` and of every integer type, `i32` included. Bounds restrict them as for other types: `methods Range T where T: ToJson` serves ranges whose elements implement `ToJson`; `where T: Numeric` leaves the ranges of `char` out. `methods Range` and `impl Interface for Range` serve `Range i32` only, `Range i64` only ranges of `i64`. A declaration for `Range` or `Range i32` in the same package takes precedence over one for `Range T`. A named implementation (§10.3) for `Range T` serves the same ranges, those of `i32` included.

```able
methods Range T where T: Numeric {
  fn #width() -> T { #end - #start }
}

impl Describe for Range T { fn describe(self: Self) -> String { `the numbers ${self}` } }

(1..4).width()                          ## 3
(1_i64..4).width()                      ## 3_i64
10.down_to(1).describe()                ## "the numbers 10.down_to(1)"
```

`map`, `filter`, `filter_map` and `flat_map` come from `Iterable` and give an `Array` (§14.1.2).

### 8.3. Non-Local Jumps (`breakpoint` / `break`)

Provides a mechanism for early exit from a designated block (`breakpoint`), returning a value and unwinding the call stack if necessary. Replaces traditional `break`/`continue`.

#### 8.3.1. Defining an Exit Point (`breakpoint`)

Marks a block that can be exited early. `breakpoint` is an expression.

##### Syntax

```able
breakpoint 'LabelName {
  ExpressionList
}
```

-   **`breakpoint`**: Keyword.
-   **`'LabelName`**: A label identifier (single quote prefix) uniquely naming this point within its lexical scope.
-   **`{ ExpressionList }`**: The block of code associated with the breakpoint.

#### 8.3.2. Performing the Jump (`break`)

Initiates an early exit targeting a labeled `breakpoint` block.

##### Syntax

```able
break ['LabelName] [ValueExpression]
```

-   **`break`**: Keyword.
-   **`'LabelName`** (optional): A label identifying a target `breakpoint`. When present, must match a lexically enclosing `breakpoint`. When omitted inside a loop, the loop itself is the target.
-   **`ValueExpression`** (optional): Expression whose result becomes the value of the exited construct. Defaults to `nil` when omitted.

#### 8.3.3. Semantics

1.  **`breakpoint` Block Execution**:
    *   Evaluates `ExpressionList`.
    *   If execution finishes normally, the `breakpoint` expression evaluates to the result of the *last expression* in `ExpressionList`.
    *   If a `break 'LabelName ...` targeting this block occurs during execution (possibly in nested calls), execution stops immediately.
2.  **`break` Execution**:
    *   If a label is provided, finds the innermost lexically enclosing `breakpoint` with the matching `'LabelName`; otherwise, targets the innermost loop.
    *   Evaluates `ValueExpression` (or `nil` if omitted).
    *   Unwinds the call stack up to the target construct.
    *   Causes the target expression (loop or `breakpoint`) to evaluate to the result of `ValueExpression` (or `nil`).
    *   Labeled breaks targeting loops are not permitted in this revision and must raise an implementation error.
3.  **Type Compatibility**: The type of the `breakpoint` expression must be compatible with both the type of its block's final expression *and* the type(s) of the `ValueExpression`(s) from any `break` statements targeting it.
    *   Unification follows the same rules as `if/elsif/else` (C1, N1, R1/R2, E1). All normal block exits and `break` payloads are unified to produce the `breakpoint` expression's type (B1).

    Example:
    ```able
    result = breakpoint 'find {
      for x in xs { if p(x) { break 'find x } }
      nil
    }                    ## If xs: Array T, result: ?T (N1/B1)

    result2 = breakpoint 'mix {
      if c { break 'mix 1 } else { break 'mix "a" }
    }                    ## i32 | String (C1/B1)
    ```

4.  **Asynchrony boundary**: `break` only unwinds the current synchronous call stack. It cannot cross asynchronous boundaries introduced by `spawn`. Attempting to target a `breakpoint` that is not in the current synchronous stack is a compile-time error when detectable, otherwise a runtime error.

#### 8.3.4. Example

```able
search_result = breakpoint 'finder {
  data = [1, 5, -2, 8]
  for item in data {
    if item < 0 {
      break 'finder item ## Exit early, return the negative item
    }
    ## ... process positive items ...
  }
  nil ## Default result if loop completes without breaking
}
## search_result is -2
```

#### 8.3.5. Loop Break Result

Loops evaluate to the value provided by the `break` that terminates them (or `void` on normal completion), which enables expression-oriented looping patterns.

##### Examples

```able
first_even = loop {
  value = stream.next()
  if value == nil { break nil }
  if value % 2 == 0 { break value }
}

## Retry until an operation succeeds, then return its payload
result = loop {
  try_fetch() match {
    case Fetched { payload } => break payload,
    case Retry => continue,
    case Fatal { reason } => break reason
  }
}
```

## 9. Inherent Methods (`methods`)

Define methods (instance or static) directly associated with a specific struct type using a `methods` block. This is distinct from implementing interfaces (Section [10](#10-interfaces-and-implementations)).

### 9.1. Syntax

```able
methods [GenericParams] TypeName [GenericArgs] {
  [FunctionDefinitionList]
}
```
-   **`methods`**: Keyword initiating the block for defining inherent methods.
-   **`[GenericParams]`**: Optional generics `<...>` for the block itself (rare). Free type names of the short form in the target are inferred (§7.1.5).
-   **`TypeName`**: The struct type name (e.g., `Point`, `User`).
-   **`[GenericArgs]`**: Generic arguments if `TypeName` is generic (e.g., `methods Pair A B { ... }`).
-   **`{ [FunctionDefinitionList] }`**: Contains standard `fn` definitions.

### 9.2. Method Definitions

Within a `methods TypeName { ... }` block:

1.  **Method-style functions (first param `Self`):** Operate on an instance of `TypeName`. Defined using:
    *   Explicit `self`: `fn method_name(self: Self, ...) { ... }`
    *   Shorthand `fn #`: `fn #method_name(...) { ... }` (implicitly adds `self: Self` as the first parameter). See Section [7.6.2](#762-implicit-self-parameter-definition-fn-method).
    *   `self` needs no type: a first parameter named `self` without one (`fn close(self)`) has the type `Self`, in `methods`, `impl` and `interface` blocks alike. `self: Self` means the same.
    *   The first parameter's name does not matter; its type does. It counts as `Self` when written `Self` or as a type that resolves to the same type as `Self` (`fn focus(opts: Options)` in `methods Options`, `fn get(b: Box T)` in `methods Box T`). A first parameter of any other type (`fn tag(self: String)` in `methods Options`) makes a type-qualified function, whatever its name.
    *   `Self` refers to `TypeName` (with its generic arguments, if any).
    *   **Export/name:** Unless marked `private`, these export under the unqualified name (`method_name`) and are eligible for method-call sugar/UFCS when the name is in scope.
2.  **Type-qualified functions (first param not `Self`):** Associated with the nominal type but **not** usable via receiver syntax.
    *   Defined without `self` as the first parameter and without `#`.
    *   Exported symbol is `TypeName.function_name` (TypeName = the base nominal name; generic arguments are ignored for the symbol).
    *   Called only with type qualification: `TypeName.function_name<T>(...)` or `pkg.TypeName.function_name<T>(...)`. The function's own type arguments follow its name in angle brackets. The qualifier may carry the type's arguments in parentheses, `(Array i32).new()` (§10.3.2).
    *   Never participates in method-call sugar/UFCS because the first parameter is not `Self`.
    *   May share its name with a field of the type. The two are written differently: a value has the field, the type has the function.
        ```able
        struct Box { size: i32 }
        methods Box { fn size() -> i32 { 42 } }
        b := Box { size: 1 }
        b.size        ## 1
        Box.size()    ## 42
        ```

### 9.3. Example: `methods` block for `Address`

```able
struct Address { house_number: u16, street: String, city: String, state: String, zip: String }

methods Address {
  ## Instance method using shorthand definition and access
  fn #to_s() -> String {
    ## #house_number is shorthand for self.house_number, etc. See Section 7.6.1
    `${#house_number} ${#street}\n${#city}, ${#state} ${#zip}`
  }

  ## Instance method using explicit self
  fn update_zip(self: Self, zip_code: String) -> void {
    self.zip = zip_code ## Could also use #zip here
  }

  ## Static method (constructor pattern)
  fn from_parts(hn: u16, st: String, ct: String, sta: String, zp: String) -> Self {
    Address { house_number: hn, street: st, city: ct, state: sta, zip: zp }
  }
}

## Usage
addr = Address.from_parts(123, "Main St", "Anytown", "CA", "90210") ## Call static method
addr_string = addr.to_s()     ## Call instance method
addr.update_zip("90211")      ## Call instance method (mutates addr)
```

**Exports and function form:**

*   Functions declared inside a `methods` block behave like ordinary module-level functions. Unless marked `private`, they are exported and can be imported alongside other functions.
*   If the first parameter is `Self`, `receiver.method(args...)` is sugar for calling the exported function with `receiver` as the first argument.
*   If the first parameter is **not** `Self`, the export is `Type.method` and it is called only as `Type.method(...)` (or `pkg.Type.method(...)`); it never participates in `receiver.method(...)` sugar.
*   Generic/`where` obligations on the `methods` block continue to apply whether the function is invoked via member syntax (where applicable) or directly by name.

**Imports and visibility:**

*   `import pkg.*` brings both `foo` and `Type.foo` symbols into scope. Selective/rename imports work on both (`import pkg.{foo, Type.bar::alias}`).
*   Package-alias-only imports (`import pkg`) do **not** surface any function names; use qualification (`pkg.foo`, `pkg.Type.foo`) in that case.
*   Re-exports/aliases do not create new nominal types; method sets and type-qualified function symbols attach to the underlying type name.

### 9.4 Method Call Syntax Resolution

This section details how Able resolves `ReceiverExpression.Identifier(ArgumentList)` and how import scoping interacts with method-call sugar/UFCS.

**Resolution Steps (Unified Callable Pool):**

Let `ReceiverType` be the static type of `ReceiverExpression`. The compiler resolves as follows:

1.  **Callable Field:** If `ReceiverType` has a field named `Identifier` whose value is callable (a function or a value with a method `apply`, §7.4.4), call it directly with `ReceiverExpression` removed and `ArgumentList` as arguments. A field that is not callable takes no part in a call: `e.message` reads the field `message`, and `e.message()` calls the interface method `message` (step 2), also when both exist. If step 2 finds nothing either, the error says that the field is not callable.
2.  **Callable Pool:** Gather callables named `Identifier` whose first parameter is compatible with `ReceiverType`. Compatibility covers direct type equality (after alias canonicalization), interface satisfaction, and generic constraints (e.g., `fn foo<T: Display>(x: T, ...)` when `ReceiverType` satisfies `Display`). Sources:
    *   Inherent methods: functions whose first parameter is `Self` in `methods` blocks for the receiver's canonical type, taken from every **visible method set**. A method set is visible at the call site when it is declared (a) in the package that defines the receiver's nominal type, (b) in the current package, or (c) in a package imported at the call site by any import form (including a package-alias-only import), directly or through a re-exporting package (§13.4). The method's own name need not be in scope. A definition reachable both by a name in scope and through a visible method set is a single candidate. Private methods remain usable only inside their declaring package (§13.5). Primitive and kernel-resident types are defined by `able.kernel`; method sets that other packages declare for them are visible through (b) or (c).
    *   Interface methods for interfaces that `ReceiverType` implements and whose implicit impls are in scope (§10.2.5).
    *   For a union, the methods that all its members have (§10.2.8), when the union has none of its own with that name and no free function in the next item fits.
    *   Free/UFCS functions that are **actually in scope by name** (locally defined or imported via wildcard/selective/rename; package-alias-only imports do not contribute names) and whose first parameter matches.
    *   **Excluded:** type-qualified functions (`Type.Identifier`) because their first parameter is not `Self`; call them via type qualification instead.
3.  **Most specific, then nearest:** Apply the overload/specificity rules (§7.7: arity, type specificity, constraints), with the receiver as the first argument. Generic implementation parameters take part before their call-site substitution, just as method-set parameters do. Return types take no part. A function for exactly the receiver's type beats one the receiver must be converted for (§7.7). Where the receiver's type is a type parameter, the methods of its bounds are more specific than functions generic in the receiver, so `fn area<T: Shape>(x: T) -> f64 { x.area() }` calls the method of `Shape`. A method that the type argument has besides its bounds takes no part: with a program's own `interface Monoid` that has `join`, `fn both<W: Monoid>(a: W, b: W) { a.join(b) }` calls that one for a `String`, although a `String` also has the `join` of `Iterable`. Only `"a".join("b")`, where the type is known to be `String`, is ambiguous.

    If several candidates remain equally specific, the nearest is called:
    1.  functions whose name the package itself defines, those of its own `methods` blocks included, or imports by name (`import pkg.{name}`);
    2.  other inherent methods of the receiver's type;
    3.  interface methods, for an interface value those of its interface;
    4.  functions whose name is in scope through a wildcard import or the kernel.

    A name bound in an inner scope hides the same name of an outer one before this order applies. Nearness never makes a less specific candidate win.
4.  **Ambiguity:** If several candidates are equally specific and equally near, emit a compile-time ambiguity error. The caller must disambiguate with explicit qualification (`pkg.name(receiver, ...)`, `Type.name(receiver, ...)`, `Interface.name(receiver, ...)`, or by narrowing imports).
5.  **Dispatch:** Invoke the chosen callable directly with `ReceiverExpression` prepended as the first argument, followed by `ArgumentList`. No pipe transformation is involved.

For example, a concrete Array's inherent `get(index) -> ?T` wins an equally specific `Index.get(index) -> !T`. A call through an `Index` interface view still invokes the interface method. The different return types do not make a concrete receiver call ambiguous.

Name precedence and explicit selection:

```able
## package shapes
struct Widget { value: i32 }
methods Widget { fn bump(self: Self) -> String { "shapes" } }

## package app
import shapes
import shapes.{Widget}
fn bump(w: Widget) -> String { "app" }

w := Widget { value: 1 }
w.bump()            ## "app": the local name wins the tie with the method set
bump(w)             ## "app"
shapes.bump(w)      ## "shapes": package-qualified
Widget.bump(w)      ## "shapes": type-qualified (method sets only)
do {
  import shapes.{bump}
  w.bump()          ## "shapes": the inner import binds the name in this block
}
```

A package overrides an interface method for its own calls in the same way. No other package notices:

```able
import zoo.{Cat, Noise}                    ## zoo: impl Noise for Cat, "meow"
fn noise(c: Cat) -> String { "MINE" }
fn describe<T>(x: T) -> String { "something" }

cat.noise()             ## "MINE": equally specific, and nearer
Noise.noise(cat)        ## "meow"
noises: Array Noise := [cat]
noises[0]!!.noise()     ## "meow": a Noise is not a Cat, so only the interface method fits
```

**Precedence and Error Handling:**

*   A field and an inherent method of one type may not share a name: a method of a `methods` block that takes a receiver (§9.3) and is named like a field of the target struct is a compile-time error at the method, whichever package declares the block. An interface method may be named like a field, since the interface chooses its name (`struct ParseError { message: String }` with `impl Error for ParseError`), and so may a type-qualified function (`Type.name(...)`), which receiver syntax never finds.
*   If a callable field is usable, it wins. Otherwise, resolution uses the unified pool. No match is a compile-time error. When a package of the program or of the standard library that is not imported has such a method, the error names the import to add: "String has no member 'split'; add `import able.text.string` for the method".
*   Operators, `print`, string interpolation, `for` and the other constructs defined through an interface call the method of that interface. Functions in scope never take part, whatever their names: with `fn to_string(c: Cat) -> String` in scope, `cat.to_string()` calls it, while `print(cat)` and `` `${cat}` `` use `Display`. A `using` declaration (§10.3.5) changes both.
*   Named implementations still require explicit selection or a `using` designation (§10.3.5) where applicable; visibility rules apply (visible method sets for inherent methods, per step 2; names in scope for free functions; interface impls must be in scope). Type-qualified functions require type qualification; they are never candidates for receiver syntax.

### 9.5. Method-Set Generics and Where-Clause Obligations

`methods` blocks may declare generic parameters and `where` clauses that impose additional constraints on the receiver or on helper type parameters. These obligations are enforced every time a method from the block is invoked.

- The `Self` alias always refers to the fully instantiated receiver type. Constraints such as `where Self: Display` therefore require the receiver itself to satisfy the referenced interface before the call can succeed.
- Generic parameters declared on the `methods` block (e.g., `methods Pair T { ... }`) behave like function-level generics. Any constraints placed on those parameters—either inline (`T: Display`) or through a `where` clause—must be satisfied once the compiler substitutes the concrete types inferred from the call.
- If a method inside the block introduces additional generics with their own constraints, those obligations are checked alongside the block-level requirements.

When method resolution (Section [9.4](#94-method-call-syntax-resolution)) selects a method from a `methods` block, the compiler instantiates all generic parameters, substitutes `Self` with the receiver type, and then validates the collected obligations. Failure to satisfy any constraint is a compile-time error, and the call does not proceed.

**Example**

```able
interface Display { fn show(self: Self) -> String }

struct Wrapper { value: String }

methods Wrapper where Self: Display {
  fn describe(self: Self) -> String {
    self.show()
  }
}
```

Calling `Wrapper.describe` requires a matching `impl Display for Wrapper`; otherwise the compiler reports that the `methods Wrapper.describe` constraint is not satisfied. The shared fixtures `errors/method_set_where_constraint` and `functions/method_set_where_constraint_ok` illustrate the failing and successful cases.

## 10. Interfaces and Implementations

This section defines **interfaces**, which specify shared functionality (contracts), and **implementations** (`impl`), which provide the concrete behavior for specific types or type constructors conforming to an interface. This system enables polymorphism, code reuse, and abstraction.

### 10.1. Interfaces

An interface defines a contract consisting of a set of function signatures. A type or type constructor fulfills this contract by providing implementations for these functions.

#### 10.1.1. Interface Usage Models

Interfaces serve two primary purposes:

1.  **As Constraints:** They restrict the types allowable for generic parameters, ensuring those types provide the necessary functionality defined by the interface. This is compile-time polymorphism.
    ```able
    fn print_item<T: Display>(item: T) { ... } ## T must implement Display
    ```
    Which implementation satisfies a constraint is chosen at the call site: the implicit one in scope, or one named in a `using` clause (§10.3.5).
2.  **As Types (Lens/Existential Type):** An interface name can be used as a type itself, representing *any* value whose concrete type implements the interface. This allows treating different concrete types uniformly through the common interface. This typically involves dynamic dispatch.
    ```able
    ## Assuming Circle and Square implement Display
    shapes: Array (Display) = [Circle{...}, Square{...}] ## Array holds values seen through the Display "lens"
    for shape in shapes {
        print(shape.to_string()) ## Calls the appropriate to_string via dynamic dispatch
    }
    ```
    *(Note: Using an interface name in a type position denotes a dynamic/existential interface type; using it in a constraint position denotes a static constraint. See Section [10.3.4](#1034-interface-types-dynamic-dispatch).)*

#### 10.1.2. Interface Definition

Interfaces are defined using the `interface` keyword. There are two primary forms:

**Syntax Form 1 (Explicit Self Type Pattern):**

```able
interface InterfaceName [GenericParamList] for SelfTypePattern [where <ConstraintList>] {
  [FunctionSignatureList]
}
```

-   **`interface`**: Keyword.
-   **`InterfaceName`**: The identifier naming the interface (e.g., `Display`, `Mappable`).
-   **`[GenericParamList]`**: Optional space-delimited generic parameters for the interface itself (e.g., `T`, `K V`). Constraints use `Param: Bound` inline or in the `where` clause. A free type name of the short form (`A`, `K1`) in a signature that is neither one of these nor part of the self type pattern is a type parameter of that method (§7.1.5), with a type of its own at each call: `interface Printer for T { fn show(self: Self, x: A) -> A }` allows `p.show(3)` and `p.show("hi")`.
-   **`for`**: Keyword introducing the self type pattern (mandatory in this form).
-   **`SelfTypePattern`**: Specifies the structure of the type(s) that can implement this interface. This defines the meaning of `Self` (see Section [10.1.3](#1013-self-keyword-interpretation)).
    *   **Concrete Type:** `TypeName [TypeArguments]` (e.g., `for Point`, `for Array i32`).
    *   **Generic Type Variable:** `TypeVariable` (e.g., `for T`), a name of the short form of §7.1.5, as is the constructor variable below.
    *   **Type Constructor (HKT):** `TypeConstructor _ ...` (e.g., `for M _`, `for Map K _`). `_` denotes unbound parameters.
    *   **Generic Type Constructor:** `TypeConstructor TypeVariable ...` (e.g., `for Array T`).
-   **`[where <ConstraintList>]`**: Optional clause for specifying constraints on generic parameters used in `GenericParamList` or `SelfTypePattern`.
-   **`{ [FunctionSignatureList] }`**: Block containing function signatures (methods).
    *   Each signature follows `fn name[<MethodGenerics>]([Param1: Type1, ...]) -> ReturnType;`.
    *   Methods can be instance methods (typically taking `self`, which is a `Self`, as the first parameter) or static methods (no such parameter).
    *   Interface definitions may include default method implementations: `fn name(...) { ... }`. Implementations of the interface are allowed to override these default definitions.
    *   The list may be empty. Such an interface states a promise that no signature can express. It is implemented like any other, never by accident, and serves as a bound, as a base and as a type.
        ```able
        ## Promises that `a + b == b + a`.
        interface Commutative {}
        impl Commutative for Vector {}
        fn sum_in_any_order<T: Add T T + Commutative>(xs: Array T, zero: T) -> T { ... }
        ```

**Syntax Form 2 (Implicit Self Type):**

```able
interface InterfaceName [GenericParamList] [where <ConstraintList>] {
  [FunctionSignatureList]
}
```

-   This form omits the `for SelfTypePattern` clause.
-   **`[GenericParamList]`**: Optional space-delimited generic parameters for the interface itself. Constraints use `Param: Bound` inline or in the `where` clause. Free type names in the signatures are type parameters of their method, as in form 1.
-   **`[where <ConstraintList>]`**: Optional clause for specifying constraints on `GenericParamList`.
-   **Semantics:**
    *   The `Self` type within the `FunctionSignatureList` refers directly to the concrete type that implements the interface.
    *   Implementations (`impl`) for this form of interface **cannot** target a type constructor (like `Array` or `Map K _`). They must target specific types (like `i32`, `Point`, `Array i32`, or a generic type variable `T` constrained elsewhere). This form is unsuitable for defining HKT interfaces like `Mappable`.

#### 10.1.3. `Self` Keyword Interpretation

Within the interface definition (and corresponding `impl` blocks):

*   **If `interface ... for SelfTypePattern ...` is used:**
    *   If `SelfTypePattern` is `MyType Arg1`, `Self` means `MyType Arg1`.
    *   If `SelfTypePattern` is `T`, `Self` means `T`.
    *   If `SelfTypePattern` is `MyConstructor _`, `Self` refers to the constructor `MyConstructor`. `Self Arg` means `MyConstructor Arg`. This is used for HKTs.
    *   If `SelfTypePattern` is `MyConstructor T`, `Self` means `MyConstructor T`.
*   **If `interface ... { ... }` (without `for`) is used:**
    *   `Self` refers to the concrete type provided in the `impl ... for Target` block (e.g., if `impl MyIface for i32`, then `Self` is `i32` within that impl).

When the receiver's concrete type is known, `Self` substitution is structural
and recursive. This applies during implementation validation, concrete method
resolution, fully qualified interface calls, and calls through a statically
constrained type parameter. Substitution descends through function parameters
and results, nominal applications, nullable and union types, Arrays, ranges,
futures, callable types, generic constraints, and `where` obligations. Thus an
implementation for `Box` of a method returning `Pair Self` returns
`Pair Box`; it does not introduce an interface value or a runtime conversion.
For a higher-kinded self pattern such as `for F _`, the existing constructor
rule still applies: `Self` denotes `F`, and `Self T` becomes `F T`.

Recursive constraints over `Self` use a finite proof graph. An obligation is
keyed by its fully instantiated subject type, interface, and interface
arguments. Revisiting the identical key closes a back-edge only when that key
is anchored by an implementation or another canonical conformance proof
currently being validated. Every distinct non-cyclic leaf must still be
satisfied. Mutually recursive constraints require anchors for every interface
in the cycle. A cycle whose instantiated arguments keep growing never revisits
an identical key and is rejected as not well-founded. An unanchored cycle
cannot prove its own conformance.

#### 10.1.4. Examples of Interface Definitions

```able
## Form 1: Explicit 'for T' (Generic over implementing type)
interface Display for T {
  fn to_string(self: Self) -> String;
}

## Clone gives an independent copy (§14.1.7).
interface Clone for T {
  fn clone(self: Self) -> Self;
}

## Form 1: Explicit 'for Array i32' (Specific generic type application)
interface IntArrayOps for Array i32 {
  fn sum(self: Self) -> i32;
}

## Form 1: Explicit 'for M _' (HKT - Type Constructor)
interface Mappable A for M _ {
  fn map<B>(self: Self A, f: (A -> B)) -> Self B; ## Self=M, Self A = M A
}

## Form 1: Static method example
interface Blank for T {
  fn blank() -> Self; ## Static method, returns an instance of the implementing type T
}

## Form 2: Implicit Self Type (Cannot be used for HKTs)
interface Hashable {
  fn hash(self: Self) -> u64; ## Self will be the implementing type (e.g., i32, Point)
}

## Form 2: Interface with default implementation
interface Greeter {
    fn greet(self: Self) -> String { "Hello!" } ## Default implementation
}
```

#### 10.1.5. Composite Interfaces (Interface Aliases)

Define an interface as a combination of other interfaces.

**Syntax:**
```able
interface NewInterfaceName [GenericParams] [for SelfTypePattern] = Interface1 [Args] + Interface2 [Args] + ...
```
-   Implementing `NewInterfaceName` requires implementing all constituent interfaces (`Interface1`, `Interface2`, etc.).
-   `for Self` admits every type and means the same as `for T`:
    `interface Shape for Self : Display { ... }` is accepted.
-   A missing `for` clause uses the **implicit self form**, `for
    SelfTypePattern` the **explicit self form**. As a constituent of another
    interface, one declared `for Self` counts as implicit.
-   An implicit composite may contain only implicit constituents. It does not
    silently inherit an explicit constituent's target restriction. If any
    constituent has an explicit self pattern, the composite must declare its
    own explicit self pattern.
-   An explicit composite may combine explicit and implicit constituents. An
    implicit constituent adopts the composite's self pattern for that
    composition.
-   For every explicit constituent, substitute the type arguments supplied by
    the composite's constituent reference into that constituent's self
    pattern. The composite is valid only when every target admitted by the
    composite self pattern is also admitted by the substituted constituent
    pattern. Equivalently, the composite target set must be a subset of each
    explicit constituent target set.
-   Compatibility is structural and uses the same placeholder, wildcard, and
    type-constructor matching rules as `impl` target validation (§10.2.1).
    An incompatible or under-specified composite is a compile-time error; the
    diagnostic must identify the composite, the conflicting constituent, and
    both effective self patterns.

**Declaring a base's method again.** An interface that builds on others (`interface Derived ... : Base`) may declare a method of a base again, also with another result type, other parameters after the receiver, or a default body of its own.

-   The new declaration replaces the base's for every type that implements `Derived`: in method calls on such a type, on a value of the type `Derived`, and in generic code bounded by `Derived`.
-   Seen as the base, by a value of the type `Base` or in code bounded by `Base` alone, the type still has the base's method with the base's signature. Where both signatures are the same, one body serves both (§10.2.2). Where they differ, the base's method is the one that the base's implementation gives: its default body, or the one of a separate `impl Base`. If there is neither, the `impl Derived` is a compile-time error that says so.
-   Two bases that declare a method of one name with different signatures are an error at the derived interface, unless it declares the method itself.
-   A type that implements two interfaces with such a method by separate implementations, one of them the base of the other, uses the derived one's. An interface whose values implement another one (`impl Iterable T for Iterator T`) likewise uses its own method before the other's.

`Enumerable` uses this: `map` on any `Iterable` gives an array, and on an `Enumerable` a collection of the same kind (§14.1.2).

```able
fn doubled(xs: Iterable i32) -> Array i32 { xs.map { n => n * 2 } }

seen := HashSet.from([1, 2])
seen.map { n => n * 2 }     ## a HashSet
doubled(seen)               ## an Array: `doubled` knows only that it is an Iterable
```

**Example:**
```able
## Reader and Writer both use implicit self.
interface ReadWrite = Reader + Writer

## Display and Clone are both declared `for T`.
interface DisplayClone for T = Display + Clone

## The same with `for Self`, here with a body.
interface Shape for Self : Display { fn area(self: Self) -> f64 }

## An explicit composite may add an implicit constituent.
interface DisplayGreeter for T = Display + Greeter

## Generic arguments are substituted before checking target-set containment.
interface ArrayReadable<T> for Array T = Readable<T> + Greeter

## Invalid: IntegerOnly admits only i32, while this composite admits String.
interface StringIntegerOnly for String = IntegerOnly

## Invalid: an implicit composite cannot inherit Display's explicit `for T`.
interface UnderSpecified = Display + Greeter
```

### 10.2. Implementations (`impl`)

Implementations provide the concrete function bodies for an interface for a specific type or type constructor. They establish the link showing that a type *satisfies* an interface contract.

#### 10.2.1. Implementation Declaration

Provides bodies for interface methods. Can use `fn #method` shorthand if desired. `impl` may be declared `private` to restrict visibility to the defining package. An implementation may also be declared with `derive` (§10.2.6); the compiler then writes its body.

**Syntax:**
```able
[ImplName =] impl [<ImplGenericParams>] InterfaceName [InterfaceArgs] for Target [where <ConstraintList>] {
  [ConcreteFunctionDefinitions]
}
```

-   **`[ImplName =]`**: Optional name for the implementation, used for explicit selection (§10.3.3, §10.3.5). Followed by `=`.
-   **`impl`**: Keyword.
-   **`[<ImplGenericParams>]`**: Optional comma-separated generics for the implementation itself (e.g., `<T: Numeric>`). Use `<>` delimiters. Constraints can be specified inline here or in the `where` clause. Free type names of the short form in the header are inferred (§7.1.5).
-   **`InterfaceName`**: The name of the interface being implemented.
-   **`[InterfaceArgs]`**: Space-delimited type expressions for the interface's generic parameters (if any), one argument per parameter. Space-delimited generic applications are only formed when parenthesized; otherwise each term is parsed as its own argument. Parenthesized or prefixed types (`?`/`!`) count as a single argument only when the generic application is parenthesized. Example: for a single-parameter interface, `impl Foo (Map K V) for ...` is valid while `impl Foo Map K V for ...` supplies three arguments and will fail arity checks. For a two-parameter interface, `impl Foo (Map K V) (Array T) for ...` supplies two arguments.
-   **`for`**: Keyword (mandatory).
-   **`Target`**: The specific type or type constructor implementing the interface.
    *   If the interface was defined using `interface ... for SelfTypePattern ...`, the `Target` must structurally match the `SelfTypePattern`.
        *   If interface is `for Point`, `Target` must be `Point`.
        *   If interface is `for T`, `Target` can be any type `SomeType` (or a type variable `T` in generic impls).
        *   If interface is `for M _`, `Target` must be `TypeConstructor` (e.g., `Array`). See HKT syntax below.
        *   If interface is `for Array T`, `Target` must be `Array U` (where `U` might be constrained).
    *   If the interface was defined using `interface ... { ... }` (without `for`), the `Target` **must not** be a bare type constructor (like `Array` or `Map K _`). It must be a concrete type (e.g., `i32`, `Point`), a fully bound generic type (e.g., `Array i32`), or a type variable `T` constrained elsewhere. Implementing such an interface for a type constructor requires the interface to use the `for M _` pattern. **Compile-time error:** Attempting to `impl InterfaceWithoutFor for TypeConstructor` is an error.
-   **`[where <ConstraintList>]`**: Optional clause for specifying constraints on `ImplGenericParams`.
-   **`{ [ConcreteFunctionDefinitions] }`**: Block containing the full definitions (`fn name(...) { body }`) for all functions required by the interface (unless they have defaults). Signatures must match. May override defaults. A method that leaves out its result type takes the interface's, with the interface arguments put in; the body is then checked against it, as if it were written. So do parameters: one without a type has the type of the interface's parameter in the same place, with the interface arguments, the implementing type and the method's own type parameters put in, and `self` is a `Self`. The types may come from a base interface (§10.1.5), and their names need not be imported.
    ```able
    interface Shape for T { fn scale(self, by: f64, unit: Unit) -> Self }
    impl Shape for Square { fn scale(self, by, unit) { Square { side: self.side * by } } }
    ```
    A type that is written must be the interface's.
    ```able
    interface Source V for S { fn pull(self: Self) -> V }
    impl Source i64 for Ones { fn pull(self: Self) { 1 } }   ## -> i64, so the literal is an i64
    ```

-   **Method Availability:** An `impl` block associates the defined methods with the `Target` type for the specific `InterfaceName`. These methods become available through method call syntax (`value.method()`) on values of the `Target` type, subject to the resolution rules (Section [9.4](#94-method-call-syntax-resolution)). They are not directly imported into the scope like names via `import`; instead, the compiler finds them during method lookup based on the receiver's type and the implemented interfaces.

#### 10.2.2. Semantic Effect of `impl`

*   **Association, Not Scoping:** An `impl InterfaceName for TargetType { ... }` block does **not** directly add the defined methods (`ConcreteFunctionDefinitions`) into the namespace or scope of `TargetType` itself. Inherent methods defined in a `methods TargetType { ... }` block are directly associated with the type's scope.
*   **Contract Fulfillment:** The primary role of an `impl` block is to **register** with the compiler that `TargetType` conforms to `InterfaceName`. It provides the necessary evidence (the concrete method bodies) for this conformance.
*   **Method Lookup Table:** Conceptually, the compiler maintains a mapping: for each pair `(InterfaceName, TargetType)`, it knows the location of the function implementations provided by the corresponding `impl` block. This mapping is crucial for method resolution (Section [9.4](#94-method-call-syntax-resolution)).
*   **Visibility:** An `impl` block follows the visibility rules of where it is defined, and the association it creates is used only where the implementation is in scope: in its own package, in packages that import it, and, when it is declared with the interface or with the target type, everywhere (§13.5). Several packages can therefore implement one interface for one type, and each module chooses by its imports. Private types or implementations for private interfaces are restricted.
*   **Dispatch:** When an interface method is called (e.g., `receiver.interface_method()`), the compiler uses the type of `receiver` and the method name to look up the correct implementation via the `(InterfaceName, TargetType)` mapping established by the `impl` block (details in Section [9.4](#94-method-call-syntax-resolution) and Section [10.3](#103-usage)).
*   **Base interfaces:** An implementation of an interface declared with base interfaces (`interface Eq for Self : PartialEq Self`) also implements those bases for the same target. Its methods supply the bases' methods (an `Eq` impl's `eq` serves `PartialEq`); a base method it does not define comes from a default or is a compile-time error. When a separate implementation of the base for the same target is in scope, that implementation is used for the base instead. It then supplies the methods that the derived interface takes over from that base, but none that an interface between them declares again: an `impl Key` with `interface Key for T: Eq` needs an `eq`, from itself or from an `impl Eq`, and a `PartialEq` of the type does not serve. `Eq` and `PartialEq` are the exception: a type has one equality, so the two do not stand beside each other for the same type, and where containers have both, the one of `Eq` is used wherever it holds (§14.1.5).

#### 10.2.3. HKT Implementation Syntax (Refined)

To implement an interface defined `for M _` (like `Mappable`) for a concrete constructor like `Array`:

```able
[ImplName =] impl [<ImplGenerics>] InterfaceName TypeParamName for TypeConstructor [where ...] {
  ## 'TypeParamName' (e.g., A) is bound here and usable below.
  fn method<B>(self: TypeConstructor TypeParamName, ...) -> TypeConstructor B { ... }
}
## Example:
impl Mappable A for Array {
  fn map<B>(self: Array A, f: (A -> B)) -> Array B { ... }
}

## Example for Option (direct union 'nil | T')
union Option T = nil | T
impl Mappable A for Option {
  fn map<B>(self: Self A, f: A -> B) -> Self B {
    self match { case a: A => f(a), case nil => nil }
  }
}
```
*(Note: This syntax is only applicable when the interface was defined using the `for M _` pattern.)*

The constructor target in this syntax is compile-time conformance evidence.
It is fixed by the implementation target and concrete receiver before a
method call is lowered. It is never a runtime value, an ordinary inferred type
argument, or permission to erase `Self A`/`Self B` into a dynamic carrier.

#### 10.2.4. Examples of Implementations

```able
## Implementing Display (defined 'for T') for Point
impl Display for Point {
  fn to_string(self: Self) -> String { `Point(${self.x}, ${self.y})` } ## Self is Point
}

## Implementing Hashable (defined without 'for') for i32
impl Hashable for i32 {
  fn hash(self: Self) -> u64 { compute_i32_hash(self) } ## Self is i32
}

## Implementing Hashable for Point
impl Hashable for Point {
    fn hash(self: Self) -> u64 { compute_point_hash(self.x, self.y) } ## Self is Point
}

## ERROR: Cannot implement Hashable (no 'for') for a type constructor
## impl Hashable A for Array { ... }

## Implementing Blank (defined 'for T', static method) for i32
impl Blank for i32 {
  fn blank() -> Self { 0 } ## Self is i32 here
}

## Implementing Blank for Array T (Requires generic impl)
impl<T> Blank for Array T {
  fn blank() -> Self { [] } ## Self is Array T
}

## Named Monoid Implementations for i32 (Assuming 'interface Monoid for T')
Sum = impl Monoid for i32 {
  fn id() -> Self { 0 }
  fn op(self: Self, other: Self) -> Self { self + other }
}
Product = impl Monoid for i32 {
  fn id() -> Self { 1 }
  fn op(self: Self, other: Self) -> Self { self * other }
}

## Overriding a default method
struct MyGreeter;
impl Greeter for MyGreeter {
    fn greet(self: Self) -> String { "Hi from MyGreeter!" } ## Overrides default
}
```

#### 10.2.5. Overlapping Implementations and Specificity

When multiple `impl` blocks could apply to a given type and interface, Able uses specificity rules to choose the *most specific* implementation. If no single implementation is more specific, it results in a compile-time ambiguity error. Rules (derived from Rust RFC 1210, simplified):

**Applicability set**
- Consider only the *implicit* impls for `(Interface, TargetType)` that unify with the receiver type (including generic substitutions): the unnamed impls in scope (§13.5), and named impls designated by a `using` declaration in scope (which hide the unnamed impls they overlap, §10.3.5).
- Named impls are otherwise chosen only by explicit qualification (§10.3.3) or a `using` clause (§10.3.5).
- The same rules choose a static method: with `impl Make for T` and `impl Make for Array T`, `(Array String).make()`, a `T.make()` where `T` is `Array String`, and `field.Type.make()` in a derive rule are those of `Array T`.
- An implementation for a union, whether the union has a name or is written `A | B`, is one for values whose static type is that union (the order of the members does not matter). It serves neither a value whose type is one of the members nor a smaller union: a `Dog` may belong to several unions, each with an implementation of its own. Give the value the union's type, or implement the interface for the member. The other direction is §10.2.8.
  ```able
  union Pet = Cat | Dog
  impl Noise for Pet { fn noise(self: Self) -> String { "some pet" } }
  pet: Pet := Dog {}
  pet.noise()                ## "some pet"
  noisy: Noise := pet        ## the implementation of Pet
  (Dog {}).noise()           ## error: Dog has no method noise
  ```
- `impl<T> Tag for ?T` is the implementation for every optional type, in each of its spellings (`?i32`, `nil | i32`). A union of one's own with the same members is a type of its own: with `union Opt T = nil | T`, an implementation for `Opt T` does not apply to a `?i32`, nor the other way round.
- The same holds for every named union: it is a type of its own, and a union written out with the same members is another. Each needs its own implementation.
  ```able
  union N = i32 | String
  impl Tag for i32 | String { fn tag(self: Self) -> String { "written out" } }
  n: N := 3
  n.tag()                    ## error: `impl Tag for i32 | String` is not for N; write `impl Tag for N`
  m: i32 | String := 3
  m.tag()                    ## "written out"
  ```

**Specificity ordering (strongest → weakest)**
1. **Concrete target beats generic target**
   `impl Show for Array i32` > `impl<T> Show for Array T`.
2. **Constraint superset beats subset**
   `impl<T: A+B> Show for T` > `impl<T: A> Show for T`.
3. **More-instantiated generics beat less-instantiated**
   `impl<T> Show for Pair T i32` > `impl<U V> Show for Pair U V` when the call site has `Pair i32 i32`.
4. If still tied, the call is ambiguous; no impl is chosen.

**Ambiguity handling**
- If multiple impls remain with no single most-specific winner, emit an ambiguity diagnostic listing candidates and suggest explicit disambiguation (e.g., hiding an import or calling a named impl).
- Interface methods are not overloaded; overloading rules do not resolve interface-impl ambiguity. Named impls remain opt-in: they take part in implicit selection only when designated by a `using` declaration (§10.3.5).

**Dynamic/interface types**
- For interface-typed (existential) values, the impl dictionary is fixed at upcast time using the same rules. Ambiguity at upcast is an error.

**Examples**
```able
interface Show for T { fn show(self: Self) -> String }

## Concrete vs generic
impl Show for Array i32 { fn show(self: Self) -> String { `arr<i32>(${self.size()})` } }
impl<T> Show for Array T { fn show(self: Self) -> String { `arr(${self.size()})` } }
nums_i32: Array i32 = [1,2,3]
nums_str: Array String = ["a"]
nums_i32.show()  ## uses Array i32 impl (more specific)
nums_str.show()  ## uses generic Array T impl

## Constraint superset vs subset
impl<T: Eq+Hash> Show for T { fn show(self: Self) -> String { "eq+hash" } }
impl<T: Eq>      Show for T { fn show(self: Self) -> String { "eq only" } }
x: MyEqHash = ...
x.show() ## picks Eq+Hash impl as more specific

## A type and a union with that type each have their own
impl<T> Show for Box T { fn show(self: Self) -> String { "box" } }
impl Show for Box i32 | i32 { fn show(self: Self) -> String { "either" } }
b := Box { value: 1 }
b.show() ## "box"
v: Box i32 | i32 = b
v.show() ## "either"

## Ambiguous (no winner)
impl<T: A> Show for T { ... }
impl<T: B> Show for T { ... }
y: T where T: A + B = ...
y.show() ## ambiguity diagnostic (no single most specific)

## Named impl disambiguation
Fmt = impl Show for Array i32 { fn show(self: Self) -> String { "fmt" } }
## Instance syntax does not pick named impls unless designated (§10.3.5); call explicitly:
Fmt.show(nums_i32)
```

#### 10.2.6. Derived Implementations

Many implementations say only "do it for each field". A `derive` declaration declares such implementations, and the compiler writes their methods.

```able
struct Point { x: i64, y: i64 }
derive Eq, Hash, Ord for Point
```

stands for

```able
impl Eq for Point {
  fn eq(self: Self, other: Self) -> bool { self.x == other.x && self.y == other.y }
}
impl Hash for Point {
  fn hash(self: Self, hasher: Hasher) -> void { self.x.hash(hasher); self.y.hash(hasher) }
}
impl Ord for Point {
  fn cmp(self: Self, other: Self) -> Ordering {
    self.x.cmp(other.x) match {
      case Equal => self.y.cmp(other.y),
      case result => result
    }
  }
}
```

A struct without fields derives in the same way: its one value equals itself (`derive Clone, Default, Ord for Empty`).

The code is written at compile time. It costs what the written implementation costs, and there is no reflection. It calls the implementations of the fields through their interfaces (`Hash.hash(self.x, hasher)`), so local functions with the same names do not affect it.

**Syntax.**

```able
derive Interface [Args], Interface [Args], ... for Target [with field "name"] [where <ConstraintList>] [{ <field or member>: "name", ... }]
private derive ...
Name = derive Interface [Args] for Target [where <ConstraintList>]
```

`derive rule` declares how an interface is derived (§10.2.7). `derive` is a keyword.

-   For each listed interface the declaration is an implementation `impl Interface Args for Target where ...`. Every rule of §10.2, §10.3 and §13.5 applies to it: export and import, coherence, specificity, named implementations, capture by interface values.
-   The interfaces that can be derived are the seven below, and any interface whose package declares a derive rule. The seven take no `Args`. For the others, a compound argument stands in parentheses: `derive Encode (Array u8) for Point`.
-   `Interface` and `Target` may be aliases (§4.7). In a `derive` and in an `impl` the interface may be named with its package: `import able.json` allows `derive json.ToJson for User`, `import able.json::j` allows `derive j.ToJson for User`, and `impl show.Show for User` names `Show` of package `show`.
-   A `derive` stands where an `impl` may: at the top level of a package, before or after the type, also in dynamic code (§6.10). It cannot stand in a function body.
-   The names in braces are other names for fields of a struct or members of a union, as `{ id: "ID" }`, and `with field "name"` is for a union. Both need an interface whose derive rule has them (§10.2.7); the seven below have neither.
-   `Target` is a struct or a union, with its type arguments. Free type names of the short form in it are type parameters, as in an `impl` (§7.1.5).

**What each interface needs and does.** The fields are taken in the order of their declaration; the fields of a positional struct by position. Every field type (or union member) must implement the interface, with the implementations in scope at the `derive`.

| Interface | For a struct | For a union |
| --- | --- | --- |
| `PartialEq` | `eq` is true when each pair of fields is equal; it stops at the first that is not | not derivable: `==` follows from the members (§14.1.5) |
| `Eq` | the same, and `PartialEq` too (§10.2.2) | the same as `PartialEq` |
| `Hash` | `hash` gives each field to the hasher | hashes the held member; `nil` hashes as one fixed value |
| `Clone` | `clone` makes a new struct from the `clone()` of each field | clones the held member, which it also does without a `derive` when every member has `Clone` (§10.2.8) |
| `Default` | `default` makes a struct from the `default()` of each field type | not derivable |
| `PartialOrd` | `partial_cmp` is the first field comparison that is not `Equal` (`nil` if that field cannot be compared), or `Equal` | not derivable |
| `Ord` | the same with `cmp`, and `PartialOrd` too (§10.2.2) | not derivable |

`Eq` does not follow from `Ord`, and `Hash` does not bring `Eq`: a key of a `HashMap` derives both `Eq` and `Hash`.

A type without the interface cannot be a field of a derived struct. `?T`, `Array T`, `HashMap K V` and the collections of the standard library implement `Clone` when what they hold does, and `Default` whatever they hold: `nil` or an empty collection. So a struct with a field `?Socket` or `Array Socket`, where a `Socket` has no `Clone`, cannot derive `Clone`, but can derive `Default`.

```able
import able.collections.hash_map.{HashMap}

struct Point { x: i64, y: i64 }
derive Eq, Hash, Clone, Default, Ord for Point

struct Version { i32, i32 }                      ## positional: by position
derive Eq, Ord for Version

struct Interval { low: f64, high: f64 }          ## f64 has no Eq
derive PartialEq, PartialOrd for Interval

fn main() {
  a := Point { x: 1, y: 2 }
  b := a.clone()
  print(a == b)                                  ## true
  print(same(a, b))                              ## false
  b.y = 3
  print(a < b)                                   ## true: equal x, then 2 < 3
  names: HashMap Point String := #{ a: "a", b: "b" }
  print(names[Point { x: 1, y: 3 }]!!)           ## b
  origin := Point.default()
  print(`${origin.x},${origin.y}`)               ## 0,0
  print(Version { 1, 9 } < Version { 1, 10 })    ## true
  print(Interval { low: 0.5, high: 1.0 } == Interval { low: 0.5, high: 1.0 })  ## true
  print(Interval { low: 0.5, high: 1.0 } < Interval { low: 0.75, high: 0.0 })  ## true
}
```

Unions:

```able
import able.collections.hash_map.{HashMap}

struct Circle { radius: i64 }
struct Square { side: i64 }
derive Eq, Hash, Clone for Circle
derive Eq, Hash, Clone for Square

union Shape = nil | Circle | Square              ## == comes from the members (§14.1.5)
derive Hash, Clone for Shape

fn main() {
  circle: Shape := Circle { radius: 1 }
  square: Shape := Square { side: 1 }
  none: Shape := nil
  counts: HashMap Shape i64 := #{ circle: 10, square: 20, none: 30 }
  again: Shape := Square { side: 1 }
  print(counts[again]!!)                         ## 20
  print(counts[none]!!)                          ## 30
  copy := circle.clone()
  print(copy == circle)                          ## true
  print(copy == square)                          ## false
}
```

A struct without fields (`struct Dot`, `struct Empty {}`) already has `PartialEq`, `Eq` and `Hash` (§14.1.5). Its derived `clone` and `default` give an instance, and its `cmp` and `partial_cmp` give `Equal`. Where equality exists already, for unions and structs without fields, only a *named* `derive` of it is allowed; for a union it compares with the implementations of the members in scope there.

**Generic types.** Without a `where` clause, each type parameter that occurs in the type of a field (or in a union member) must implement the derived interface. A parameter that occurs in none gets no constraint. A `where` clause replaces these constraints: it has to give all that the fields need. A `derive` for an instance (`Cell i64`) declares an implementation for that instance only.

```able
struct Pair A B { first: A, second: B }
derive Eq, Ord for Pair A B                      ## where A: Eq, B: Eq and where A: Ord, B: Ord

struct Handle T { id: i64 }                      ## T is in no field
derive Eq for Handle T                           ## no constraint on T

struct Named T { name: String, value: T }
derive Eq for Named T where T: Eq + Display      ## replaces the inferred T: Eq

struct Cell T { value: T }
derive Eq for Cell i64                           ## only this one

struct Socket {}

fn equal<T>(a: T, b: T) -> bool where T: Eq { a == b }

fn main() {
  print(equal(Pair { first: 1, second: "a" }, Pair { first: 1, second: "a" }))    ## true
  print(Pair { first: 1, second: "a" } < Pair { first: 1, second: "b" })          ## true
  print(Handle Socket { id: 7 } == Handle Socket { id: 7 })                       ## true
  print(Named { name: "n", value: 1 } == Named { name: "n", value: 2 })           ## false
  print(Cell { value: 1_i64 } == Cell { value: 1_i64 })                           ## true
}
```

**Visibility.** A derived implementation is public unless it is `private`, like an `impl` (§13.5): one in the package of the type comes with the type, one in another package comes with an import of that package. A package may derive for a type of another package if it can name it. All fields of a struct are visible wherever the struct is (§4.5), so every field takes part.

```able
## geo/geo.able
struct Point { x: i64, y: i64 }
derive Eq for Point                   ## comes with Point
private derive Clone for Point        ## for this package
fn twice(p: Point) -> Array Point { [p, p.clone()] }
```

```able
## order/order.able
import app.geo.{Point}
derive Ord for Point                  ## order's own; `import app.order` brings it
```

```able
## main.able
import app.geo.{Point, twice}
import app.order

fn main() {
  a := Point { x: 1, y: 2 }
  print(a == Point { x: 1, y: 2 })    ## true
  print(a < Point { x: 1, y: 3 })     ## true
  print(twice(a)[1]!! == a)           ## true
}
```

**Beside written implementations.** Derived and written implementations mix freely:

-   A field uses its own implementation, written or derived.
-   A type may derive some interfaces and implement others by hand.
-   For one interface and one target there is one unnamed implementation in a scope (§13.5). A second one in the same package is a compile-time error where it is declared, also when nothing uses it. A `derive` beside an `impl` of the same interface, or listing an interface twice, is a duplicate, as two `impl`s are. `Eq` includes `PartialEq`: `derive Eq, PartialEq for T` is the same as `derive Eq for T`.
-   A further one needs a name, and is used when it is selected (§10.3.3). A named `derive` has one interface.

```able
struct Text { value: String }
impl Eq for Text {                               ## written: ignores the length of the text
  fn eq(self: Self, other: Self) -> bool { true }
}

struct Note { id: i64, text: Text }
derive Eq for Note                               ## uses the Eq of Text above
impl Clone for Note {                            ## beside it: another interface
  fn clone(self: Self) -> Self { Note { id: self.id + 1, text: self.text } }
}

struct Task { priority: i64, title: String }
derive Eq for Task
impl Ord for Task {                              ## the usual order
  fn cmp(self: Self, other: Self) -> Ordering { self.title.cmp(other.title) }
}
ByPriority = derive Ord for Task                 ## a second one needs a name

fn main() {
  note := Note { id: 1, text: Text { value: "a" } }
  print(note == Note { id: 1, text: Text { value: "b" } })   ## true
  print(note.clone().id)                                     ## 2
  a := Task { priority: 2, title: "a" }
  b := Task { priority: 1, title: "b" }
  print(a < b)                                               ## true
  print(ByPriority.cmp(a, b))                                ## Greater
}
```

**Errors.** All are compile-time errors at the `derive`.

| Mistake | Message |
| --- | --- |
| a field lacks the interface | `cannot derive Eq for Line: field 'start' of type Vector does not implement Eq` |
| the same, positional | `cannot derive Default for Slot: field '1' of type Socket does not implement Default` |
| the same, in a union | `cannot derive Hash for Shape: member Circle does not implement Hash` |
| `where` gives too little | `cannot derive Eq for Cell T: field 'value' of type T does not implement Eq` |
| a second unnamed implementation | `duplicate implementation of Eq for Point` |
| equality that exists already | `Shape already implements Eq (§14.1.5); remove "Eq" from this derive` |
| `Default`, `PartialOrd` or `Ord` for a union | `cannot derive Ord for union Shape` |
| not a struct or union: a primitive, `Array T`, `A \| B`, an interface, an unknown name | `derive needs a struct or union type: Array i64` |
| missing type arguments of the target | `cannot derive for Cell: expected 1 type arguments, got 0` |
| type arguments for one of the seven | `derive Eq takes no type arguments` |
| a named `derive` with several interfaces | `a named derive must list exactly one interface` |
| a package without that interface | `package 'able.json' has no public interface 'Nope'` |
| a package that is not imported | `unknown package 'nope' in nope.ToJson: import it first` |
| an interface without a rule | `Display is not derivable (derivable: PartialEq, Eq, Hash, Clone, Default, PartialOrd, Ord)` for one of the kernel; an unknown name adds that an interface of a package needs its import; for one of another package ``Show is not derivable: package show, which declares it, has no `derive rule Show` `` |
| a `derive` in a function body | a syntax error |

#### 10.2.7. Derive Rules

The package that declares an interface may say how a struct implements it, and how a union does. Then `derive` can write that implementation for any struct or union, in any package. Rules for unions have a part of their own below.

```able
derive rule Interface [Param ...] for struct T [where each field: Bound [+ Bound ...]] {
  <method definitions>
}
derive rule Interface [Param ...] for union T [with field name] [where each member: Bound, ...] {
  <method definitions>
}

each field in T { <statements> }              ## a statement in a method of a rule
T { each field => <expression> }              ## a struct literal in a method of a rule
```

```able
## show/show.able
interface Show for T { fn show(self: Self) -> String }
impl Show for i64 { fn show(self: Self) -> String { `${self}` } }
impl Show for String { fn show(self: Self) -> String { quoted(self) } }

private fn quoted(text: String) -> String { `'${text}'` }

derive rule Show for struct T {
  fn show(self: Self) -> String {
    out := ""
    each field in T { out = `${out}${field.name}=${field.value.show()};` }
    out
  }
}
```

```able
## main.able
import app.show.{Show}

struct User { id: i64, email: String }
struct Pair A B { first: A, second: B }
derive Show for User
derive Show for Pair A B              ## where A: Show, B: Show

fn main() {
  user := User { id: 1, email: "a@b.org" }
  print(user.show())                                ## id=1;email='a@b.org';
  print(Pair { first: user, second: 2_i64 }.show()) ## first=id=1;email='a@b.org';;second=2;
}
```

`derive Show for User` stands for

```able
impl Show for User {
  fn show(self: Self) -> String {
    out := ""
    do { out = `${out}id=${self.id.show()};` }
    do { out = `${out}email=${self.email.show()};` }
    out
  }
}
```

**The rule.**

-   It is a top-level declaration in the package that declares `Interface`. An interface has at most one for structs, one for unions, and one for unions `with field`.
-   It defines the methods that an `impl` would have to define, and may define those with a default (§10.1.2).
-   `T` is a new name. It stands for the struct of the `derive`, with its type arguments: as a type (`-> T`; `Self` is the same type) and in the struct literal.
-   For an interface with type parameters the rule names each with a new name (`derive rule Write F for struct T`), and the `derive` gives the arguments (`derive Write Csv for Row`).
-   `rule` and `each` are ordinary identifiers everywhere else.

**The fields.** They are taken in the order of their declaration. The name after `each` (`field` below) may be any name.

-   `each field in T { ... }` is a statement of type `void`. Its block is written once for each field, as a block of its own: a name declared in it belongs to that copy. For a struct without fields nothing is written.
-   `T { each field => expression }` makes the struct, each field with the expression written for it. Braces are used for a positional struct too. Nothing else may stand in the literal.
-   `field.name` is the name of the field, a `String` literal: the one that the derive gives it in braces, or else its own. With `derive ToJson, FromJson for User { id: "ID" }` the JSON of a `User` has the key `"ID"`, and the field is still `user.id`. A derive may name any of the fields, and no two may end up with one name. The fields of a positional struct have no names: a rule that uses `field.name` cannot be derived for one.
-   `field.value` is `self.<field>`, or `self.<position>`. It can be read and assigned. It needs a method with `self`.
-   `field.Type` is the declared type of the field, with the type arguments of the struct. It stands where a type may, and before a dot to call a static method: `field.Type.default()`.
-   `field` alone, or with another member, is an error.

```able
interface Parts for T { fn parts(next: () -> i64) -> Self }
impl Parts for i64 { fn parts(next: () -> i64) -> Self { next() } }
impl Parts for String { fn parts(next: () -> i64) -> Self { `text ${next()}` } }

derive rule Parts for struct T {
  fn parts(next: () -> i64) -> Self { T { each field => field.Type.parts(next) } }
}

struct User { id: i64, name: String }
struct Both { User, i64 }                            ## positional
derive Parts for User
derive Parts for Both

fn main() {
  count := 0
  both := Both.parts(fn() -> i64 { count = count + 1; count })
  print(both.0.id)                                   ## 1
  print(both.0.name)                                 ## text 2
  print(both.1)                                      ## 3
}
```

**What a field must implement.** If the rule uses `field.value` or `field.Type`, each field must implement the interface of the rule, with the same type arguments. `where each field: Bound + ...` replaces that; the bounds may name the parameters of the rule. A rule that uses `field.name` only and has no `where` asks nothing of the fields. A type parameter of a generic struct that occurs in a field type gets the same bounds, unless the `derive` has a `where` clause.

```able
interface Write F for T { fn write(self: Self, to: F) -> void }
interface Column for T { fn column(self: Self) -> String }
impl Column for i64 { fn column(self: Self) -> String { `${self}` } }
impl Column for bool { fn column(self: Self) -> String { if self { "yes" } else { "no" } } }

## The fields are columns; they need no Write. F is whatever a derive names.
derive rule Write F for struct T where each field: Column {
  fn write(self: Self, to: F) -> void { each field in T { print(field.value.column()) } }
}

interface Fields for T { fn fields() -> Array String }
derive rule Fields for struct T {                    ## names only: asks nothing of a field
  fn fields() -> Array String {
    names: Array String := []
    each field in T { names.push(field.name) }
    names
  }
}

struct Csv {}
struct Row { id: i64, open: bool }
derive Write Csv, Fields for Row
struct Session { channel: Channel i64 }
derive Fields for Session

fn main() {
  Row { id: 7, open: true }.write(Csv {})            ## 7, then yes
  print(Row.fields())                                ## [id, open]
  print(Session.fields())                            ## [channel]
}
```

The rule is checked where it stands, for a struct with a field (or a union with a member) of an unknown type that implements just these bounds. So a mistake in a rule is reported once, at the rule, and a `derive` fails only when a field lacks a bound.

There is one exception. A field type may be `?U`, and then `value!` returns a nil as well as an error (§11.2.2). A rule that applies `!` to a value of type `!field.Type` or `?field.Type` is therefore refused at a derive with such a field (`enclosing return type !User must accept propagated nil (in what the derive rule for FromJson writes here)`). A rule for such fields takes the value with `match`:

```able
T {
  each field => read<field.Type>(field.name) match {
    case error: Error => { return error },
    case value: field.Type => value
  }
}
```

**Names.** A name in a rule means what it means where the rule stands, whatever the deriving package declares or imports.

-   Functions, types, interfaces and package variables of the rule's package can be used, private ones too, and so can what that package imports. The local names of a rule cannot meet names of the deriving package.
-   Methods and implementations in scope are those of the `derive`, and those that the package of the rule imports or declares for other types. A private *method* or a private *implementation* of the rule's package cannot be used.
-   The type of a field means what it means where the struct is declared.
-   A type, a method set, an implementation or an extern function cannot be declared in a method of a rule; it stands beside the rule.

In the example above `quoted` is private in `app.show`, and `main.able` need not import it. If that package had a `quoted` of its own, the rule would still use the one of `app.show`.

**Rules for unions.** A rule `for union T` is written once for each member instead of once for each field. Here is how `able.json` does it:

```able
derive rule ToJson for union T
  where each member: ToJson, empty member: DataText, one member: DataText, one member: DataNumber, one member: DataArray {
  fn to_json(self: Self) -> JsonValue {
    self match {
      case each empty member => member.name,
      case each member => member_to_json(member.name, member.value)
    }
  }
}

derive rule ToJson for union T with field kind where each member: ToJson {
  fn to_json(self: Self) -> JsonValue {
    self match {
      case each empty member => JsonObject.new().with(kind, member.name),
      case each member => object_with_kind(kind, member.name, member.value.to_json())
    }
  }
}
```

```able
import able.json
import able.json.{FromJson, ToJson}

struct Circle { r: f64 }
struct Path { points: Array i32 }
struct Red
union Shape = Circle | Path
union Item = Shape | Red | i32 | nil
union Event = Shape | Red

derive ToJson, FromJson for Circle
derive ToJson, FromJson for Path
derive ToJson, FromJson for Item
derive ToJson, FromJson for Event with field "type" { Circle: "circle", Path: "path", Red: "red" }

fn main() -> !void {
  items: Array Item := [Circle { r: 1.0 }, Red, 7, nil]
  print(json.encode(items)!)            ## [{"Circle":{"r":1.0}},"Red",7,null]
  events: Array Event := [Circle { r: 1.0 }, Red]
  print(json.encode(events)!)           ## [{"type":"circle","r":1.0},{"type":"red"}]
  print(json.decode<Array Item>("[\"Rad\"]") match { case error: Error => error.message(), case _ => "ok" })
  ## $[0]: expected "Red", {"Circle": ...}, {"Path": ...}, a number or null, got "Rad"
}
```

-   **The members.** They are taken in the order of their declaration. A union or an alias of one among them gives its own members in its place, and `?A` gives `nil` and `A`, so a value is treated by what it is. A type that occurs twice counts once. A member must be a type by itself: not a type parameter (`union Outcome T = T | Failed` can be derived for `Outcome User`, not for `Outcome T`), nor an interface.
-   **Empty members** are the structs without fields. They have nothing to ask an implementation of, so they need none, and a rule treats them apart: `each empty member` stands for them, `each member` for all others.
-   `case each member => expression` is a clause of a `match`, written once for each member as `case <value>: member.Type => expression`. A `match` with such a clause needs one for the empty members too, or `case _`.
-   `each member in T { ... }` and `each empty member in T { ... }` are statements, as `each field in T` is.
-   `member.name` is the name of the member: what the derive gives it in braces, or else the name of its type without type arguments. Only structs can be given a name. `member.Type` is its type, and `member.value` what the value holds: in a clause `case each member`, and for an empty member anywhere.
-   **What a member must implement.** `each member: Bound` is as `each field: Bound` and says nothing of the empty members. `one member: Bound` allows at most one member with that interface: of two, nothing would tell which one a document means. `empty member: Bound` says that the empty members count as one such member.
-   **With a field for the member.** In a rule `for union T with field kind`, `kind` stands for the text that the derive gives in `with field "type"`. Every member is then a struct whose fields have names, or an empty one, and none may have a field of the given name.

`able.json` and `able.encoding.toml` have both forms and follow one rule: a struct with fields stands under its name, one without is its name, and numbers, `String`, `char`, `bool`, `Array` and `nil` stand as they are. Every other library type is a struct, so a `Date` in a union is `{"Date": "2027-01-01"}`. For a field `"type"` the object of the member gets that field first.

**The derive.** All of §10.2.6 applies: the implementation belongs to the deriving package, and may be named, private or constrained. A target without a rule of its form gets a written `impl`.

In dynamic code (§6.10) a package may use the derive rules of compiled packages and declare its own. A new definition of a rule replaces the old one, also for the derives that the package already has.

**Errors.** At the `derive`:

| Mistake | Message |
| --- | --- |
| a field lacks a bound | `cannot derive Show for User: field 'socket' of type Socket does not implement Show` |
| a union, and the rule is for structs; likewise the other way round | ``cannot derive Show for Shape: it is a union, and `derive rule Show` is for structs; write `impl Show for Shape` `` |
| `with field` without such a rule | ``cannot derive Show for Shape: `derive rule Show` has no form `with field` `` |
| not a struct | `derive needs a struct type: bool`, and with a rule for unions `derive needs a struct or union type: bool` |
| two members with the interface of `one member` | ``cannot derive ToJson for Id: members i32 and i64 would look the same, both a DataNumber: put i64 in a struct of its own, such as `struct Other { value: i64 }` `` |
| a type parameter as a member | `cannot derive ToJson for Outcome T: member T can be any type, so nothing tells it from the other members: put it in a struct, or derive for a union with a type in its place, such as Outcome i64` |
| two members with one name, and the rule uses `member.name` | `cannot derive ToJson for Boxes: its members Box i64 and Box String are both called "Box": put one of them in a struct of its own` |
| a name for no field | `cannot derive ToJson for User: idd is not a field; those are id, name` |
| two fields with one name | `cannot derive ToJson for User: its fields id and name are both called "name"` |
| names, and the rule does not use `field.name` | ``cannot derive Show for User: `derive rule Show` does not use the names of the fields, so they get no others`` |
| a name for no member | `cannot derive ToJson for Shape: Circel is not a member with a name; those are Circle, Path` |
| a field for the member that a member has | ``cannot derive ToJson for Shape: member Path has a field "kind" itself: choose another name in `with field "kind"` `` |
| the same with a member that is no struct | `cannot derive ToJson for Shape: member i64 has no fields, so it cannot have the field "type": put it in a struct of its own` |
| a positional struct, and the rule uses `field.name` | `cannot derive Show for Pair: its fields have no names, and the rule uses field.name` |
| a wrong number of type arguments | `Write has 1 type arguments, and this derive gives 0` |
| no rule | ``Show is not derivable: package show, which declares it, has no `derive rule Show` `` |

At the rule:

| Mistake | Message |
| --- | --- |
| an interface of another package | `a derive rule stands in the package that declares its interface, and this one declares no interface Display` |
| a second rule | `Show has two derive rules` |
| a method that the interface does not have | `more is not a method of Show` |
| a method missing | `impl Show for T missing method 'show'` |
| a wrong number of parameters | `the derive rule names 0 type arguments of Write, which has 1` |
| a parameter that is not a new name | ``a derive rule holds for every type argument of its interface, so i64 stands for one with a new name: `derive rule Write A for struct T` `` |
| a bound that is not an interface | `the derive rule of Show asks its fields for Array i64, which is not an interface` |
| a use of a field that its bounds do not give | `cannot access member 'shown' on type parameter Field` |
| `field` alone | `'field' stands for a field: use field.name, field.value or field.Type` |
| another member | `a field has no 'kind' in a derive rule: use field.name, field.value or field.Type` |
| `field.value` without `self` | ``field.value is the field of a value, and this method has no `self` `` |
| `each` over another type | `` `each field in U`: a rule can go through the fields of T only`` |
| something beside `each` in a literal | `` `each` gives every field of the literal, so nothing can stand beside it`` |
| a literal of `T` with named fields | ``write `T { each field => value }`: a rule does not know the fields of T`` |
| a declaration in a method | `... cannot stand in a method of a derive rule: write it beside the rule` |
| `each` outside a rule | `` `each` stands for the fields or members of the type in a `derive rule` only`` |
| `case each member` without the empty ones | `` `case each member` leaves out the members without fields: add `case each empty member => ...` `` |
| `member.value` outside such a clause | ``member.value is what a value of the union holds: write `self match { case each member => ... }` `` |

#### 10.2.8. Interfaces and Methods Common to Union Members

A value of a union type always holds a value of one member. What every member can do, the union can do too:

```able
interface Area for T { fn area(self: Self) -> f64 }
impl Area for Circle { fn area(self: Self) -> f64 { 3.14 * self.radius * self.radius } }
impl Area for Square { fn area(self: Self) -> f64 { self.side * self.side } }
methods Circle { fn name(self: Self) -> String { "circle" } }
methods Square { fn name(self: Self) -> String { "square" } }

union Shape = Circle | Square

fn total<T: Area>(items: Array T) -> f64 { items.fold(0.0) { sum, item => sum + item.area() } }

fn describe(shape: Shape, shapes: Array Shape) -> String {
  view: Area := shape                                     ## as an interface value
  `${shape.name()} ${shape.area()} ${view.area()} ${total(shapes)}`
}
```

**Interfaces.** A union implements an interface when every member implements it and each method of the interface, those of its base interfaces included, has `Self` as the type of its first parameter and otherwise at most as its whole result. Each method, also one with a default body, calls the method of the member that is held. A result `Self` is then a value of the union: `shape.clone()` is a `Shape`.

-   The members must implement the interface with the same type arguments. `Array i64 | HashSet i64` is `Iterable i64`; a union of an `Iterable i64` and an `Iterable String` has no `Iterable` implementation.
-   An interface with a static method, or with `Self` in another parameter, inside the type of a result (`Array Self`) or in a constraint, does not follow from the members: `other: Self` could be another member, and a static method has no value that chooses one. Such a union needs an implementation of its own. `PartialEq` and `Eq` have a rule for unions (§14.1.5). `Hash` and `Display` follow the general rule.
-   For an interface composed of others (§10.1.5), each constituent is decided by itself.
-   The rule applies to unnamed unions, unions of generic types (`Box T | Circle`) and nested unions, whose members count as members of the outer union. A union that contains itself (`union Json = String | Array Json` with `impl<T: Size> Size for Array T`) implements the interface when each member does, given that the union does.

**Inherent methods.** A union has a method that a `methods` block visible at the call (§9.4) defines for each member with the same parameter types, apart from the receiver, and the same result type. Overloaded methods and methods with type parameters do not count. When the members have the name both as such methods and through an interface, the inherent methods are called, as for a single type. If the members share it through two unrelated interfaces, the call is ambiguous; `Area.area(shape)` chooses one.

**What comes first.** The implementation of the union follows from its members only when it has none: `impl Area for Shape`, `derive Hash for Shape` or a method in `methods Shape` is used instead when it exists, and so is a free function in scope that takes the union. A function for one member only (`fn noise(c: Cat)` for a `Cat | Dog`) does not fit: the value may hold another member.

**Absence and errors.** `?T`, `!T` and other unions with a `nil` or `Error` member get nothing from this rule: handle `nil` and the error first. (`?T` has `Clone` and `Default` from implementations of its own, §14.1.7; `nil | A | B` is `?(A | B)` there.)

The implementations of the members are those in scope where the union's is needed. The rule gives a union what its members have, not a member what the union has (§10.2.5).

### 10.3. Usage

This section explains how interface methods are invoked and how different dispatch mechanisms work.

#### 10.3.1. Instance Method Calls and Dispatch

When calling a method using dot notation `receiver.method_name(args...)`:

*   **Resolution:** The compiler follows the steps outlined in Section [9.4](#94-method-call-syntax-resolution). If resolution points to an interface method implementation (Step 3), the specific `impl` block is identified.
*   **Static Dispatch (Monomorphization):**
    *   If the `receiver` has a **concrete type** (`Point`, `Array i32`, etc.) at the call site, the compiler knows the exact `impl` block to use. It typically generates code that directly calls the specific function defined within that `impl` block.
    *   This also applies when the `receiver` has a **generic type `T` constrained by the interface** (e.g., `fn process<T: Display>(item: T) { item.to_string() }`). During compilation (often through monomorphization), the compiler generates specialized versions of `process` for each concrete type `T` used together with the implementations selected for its bounds, and the `item.to_string()` call within each specialized version directly calls the correct implementation for that concrete type.
    *   This is the most common form of dispatch – efficient and resolved at compile time.
*   **Dynamic Dispatch:**
    *   This occurs when the `receiver` has an **interface type** (e.g., `Display` used in a type position — see Section [10.3.4](#1034-interface-types-dynamic-dispatch)). The actual concrete type of the value is not known at compile time.
    *   The call `receiver.method_name(args...)` is dispatched at *runtime*. The `receiver` value carries an **implementation dictionary** (a method table captured at upcast) that maps method names to implementations for the interface view. The runtime looks up `method_name` in this dictionary and calls the selected implementation.
    *   Dictionary entries may be polymorphic (accept type arguments and constraint dictionaries) so generic/default interface methods can be called on interface-typed values without object-safety restrictions.
    *   This enables runtime polymorphism but incurs a small runtime overhead compared to static dispatch.

```able
p = Point { x: 1, y: 2 } ## Concrete type Point
s = p.to_string()       ## Static dispatch to 'impl Display for Point'

fn print_any<T: Display>(item: T) {
  print(item.to_string()) ## Static dispatch within monomorphized versions of print_any
}
print_any(p)      ## Instantiates print_any<Point>, calls Point's to_string
print_any("hi")   ## Instantiates print_any<String>, calls String.to_string

## Dynamic dispatch example (see 10.3.4)
displayables: Array Display = [p, "hi"]
for item in displayables {
  print(item.to_string()) ## Dynamic dispatch via vtable based on item's concrete type
}
```

#### 10.3.2. Static Method Calls

Static methods defined within an interface (those not taking `self`) are called on a type.

*   **Rule:** Always call statics using `TypeExpr.static_method(args...)`, where `TypeExpr` is a type (e.g., `i32`, `(Array f64)`, `Point`, or a type variable `T` in a context where `T: Interface`), or a generic type without its arguments, which the call then supplies.
    *Example:*
    ```able
    zero_int = i32.blank()                 ## Calls impl Blank for i32
    empty_f64_arr = (Array f64).blank()    ## Calls impl Blank for Array f64

    fn make_blank<T: Blank>() -> T { T.blank() }  ## Generic static call via bound type variable
    ```
*   **Generic type without arguments:** `Array.unit(5)` finds the arguments of `Array` as a call of a generic function finds its type arguments (§7.1.4): from the call's arguments and from the expected type. Where neither says enough, write the type: `(Array i32).empty()`.
    ```able
    interface Wrap A for M _ { fn unit(value: A) -> M A }
    impl Wrap A for Array { fn unit(value: A) -> Array A { [value] } }

    numbers := Array.unit(5)              ## Array i32, from the argument
    bytes: Array u8 := Array.unit(5)      ## Array u8, from the expected type
    ```
*   **Constructor parameter:** In a function with `where M: Monad`, where `M` stands for a container, `M.pure(5)` is such a call on the constructor that the caller's argument fixed (§7.1.6).
*   **Disambiguation using Named Impls:** If multiple `impl` blocks could provide the static method (e.g., `Sum` and `Product` implementing `Monoid`), use the implementation name:
    ```able
    sum_id = Sum.id()       ## Calls static 'id' from 'Sum = impl Monoid for i32'
    prod_id = Product.id()  ## Calls static 'id' from 'Product = impl Monoid for i32'
    ```

#### 10.3.3. Disambiguation (Named Impls and Explicit Paths)

When method call resolution (Section [9.4](#94-method-call-syntax-resolution)) results in ambiguity (multiple equally specific interface methods) or when you need to explicitly choose a non-default implementation, use more qualified syntax:

1.  **Named Implementation Calls:** If an implementation was named (`ImplName = impl ...`), you can select its methods explicitly, but not via instance method syntax.
    *   **Static Methods:** `ImplName.static_method(args...)` (as shown above).
    *   **Instance Methods — disallowed as instance syntax:** You may not write `receiver.(ImplName.method)(...)` or otherwise select a named impl via `receiver.method(...)` syntax (only `using`, §10.3.5, makes a named impl the one `receiver.method(...)` uses). Instead, call the method in function position by qualifying with the implementation name and passing the receiver explicitly, or use the pipeline operator:
        ```able
        ## Assuming Sum/Product impl Monoid for i32
        res_sum = Sum.op(5, 6)         ## 11
        res_prod = Product.op(5, 6)    ## 30

        ## Pipeline-friendly form
        res_sum2 = 5 |> Sum.op(6)
        ```
        This style avoids ambiguity while keeping instance method syntax unextended.

2.  **Fully Qualified Interface Calls:** To resolve ambiguity between interfaces even without named implementations, you can specify the interface explicitly using function style and passing the receiver as the first argument:
    ```able
    ## Assume Type implements InterfaceA and InterfaceB, both having 'conflicting_method'.
    val: Type = ...
    result_a = InterfaceA.conflicting_method(val, args...)
    result_b = InterfaceB.conflicting_method(val, args...)
    ```
    *   **Note:** This relies on the compiler being able to determine the correct `impl` for `InterfaceA for Type` and `InterfaceB for Type` respectively. If ambiguity still exists (e.g., multiple `impl InterfaceA for Type`), named implementations are likely necessary.

3.  **Generic Code:** To make generic code use a named implementation, use a `using` clause or declaration (§10.3.5).

#### 10.3.4. Interface Types (Dynamic Dispatch)

Using an interface name as a type denotes a dynamic/existential interface value: a value of some concrete type that implements the interface, with method calls dispatched at runtime.

*   **Syntax:** Use the interface name directly in type positions (variable declarations, parameter/return types, composite types like arrays/maps/unions).
    ```able
    struct Circle { radius: f64 }
    struct Square { side: f64 }

    impl Display for Circle { fn to_string(self: Self) -> String { `Circle(${self.radius})` } }
    impl Display for Square { fn to_string(self: Self) -> String { `Square(${self.side})` } }

    ## Create an array holding values viewed through the 'Display' interface lens
    shapes: Array Display = [Circle { radius: 1.0 }, Square { side: 2.0 }]
    for s in shapes { print(s.to_string()) }
    ```
*   **Method Calls:** When a method is called on an interface-typed value (`item.to_string()` where `item` has type `Display`), the implementation corresponding to the underlying concrete type (captured at upcast time) is invoked at runtime.
*   **Static vs Dynamic Use:**
    -   In constraint positions (`T: Display` or `where T: Display`), `Display` is a static bound; calls are resolved at compile time.
    -   In type positions (`x: Display`, `Array Display`, `Error | T`), `Display` is a dynamic/existential; calls are resolved at runtime.
*   **Dictionary-based dispatch:** Interface-typed values carry an implementation dictionary captured at upcast time. The dictionary includes methods from the interface itself plus any interfaces the interface type implements (including base interfaces and explicit `impl` relationships).
    -   Every implicit or explicit upcast whose concrete source type is known selects one implicit implementation (§10.2.5, including `using` designations). If multiple applicable implementations have no single most-specific winner, the upcast is a compile-time error even when no interface method is called. A runtime-checked cast whose source type is not statically known applies the same selection rule when evaluated and raises an ambiguity error rather than choosing by declaration or import order.
    -   Each method slot is fixed when the dictionary is captured. An explicit implementation method occupies its slot; otherwise the interface default occupies it. Calls made by a default body through `self` use that same captured interface view, so an override in another slot remains observable.
    -   Generic interface methods are callable on interface-typed values. Call-site type arguments instantiate the already-captured method slot and its constraint dictionaries; they do not rerun implementation selection.
    -   Dynamic call safety is classified per interface method from its raw signature, before substituting the hidden concrete receiver. The dispatch receiver may be exactly `self: Self`. All other parameters and results must contain no `Self`, except for the exact-result rule below. A method that is static-only does not invalidate its interface declaration or implementation; attempting to select or call that method through an interface-typed value is a compile-time error.
    -   An exact top-level `Self` return type is dynamically safe and is treated as the same fully bound interface type. The returned concrete value is wrapped with the originating interface definition, interface arguments, and captured dictionary (e.g., `Clone.clone` on a `Clone` interface value returns a `Clone` value carrying the same dictionary). Consumer scope never re-resolves that result.
    -   Every other non-receiver occurrence of `Self` makes the method static-only. This includes an additional `Self` parameter; `Self` nested in a parameter or result under nullable, nominal, union, result, Array, future, range, or callable construction; a higher-kinded application such as `Self T`; and a method-level constraint or obligation that exposes or equates the hidden concrete self type. Such methods remain valid for concrete receivers, fully qualified interface calls with a known concrete receiver, and calls through one statically constrained type parameter.
    -   A compiler or runtime must not make a static-only method dynamically callable by recursively boxing fields, reinterpreting a nominal carrier, assuming undeclared variance, or erasing generic arguments. In particular, `Pair Box` is not implicitly transformed into `Pair Interface`. This is the general existential boundary rule and does not authorize special handling for any named nominal or container type.
*   **Import-Scoped Model:** The concrete implementation used for a dynamic/interface-typed value is fixed at the upcast site (where a concrete value is converted to an interface type) based on the implicit impls in scope there (§10.2.5). Copies, parameter passing, returns, storage, and `Self`-returning interface calls retain that captured choice. Consumers do not need the implementation in scope, and newly visible implementations cannot replace it.

*   **Exhaustiveness reminder:** Because interface types represent open sets
    of implementors, visible concrete implementations never exhaust an
    interface-typed value. An unguarded wildcard/binding or a typed pattern
    covering the whole interface does: `case value: Interface` and
    `case _: Interface` have identical coverage. Guarded clauses do not
    contribute to a static exhaustiveness proof.

#### 10.3.5. Selecting Implementations (`using`)

Generic code receives, for each bound of its type parameters, the implicit implementation in scope at the call (§10.2.5). A `using` clause on one call, or a `using` declaration for a whole scope, selects named implementations instead. Both take names of implementations that the compiler resolves; `using` does not accept expressions. A block decides how long a `using` declaration lasts, and `using` only decides which implementation is meant; there is no separate form of block for it.

```able
struct Point { x: i64, y: i64 }
derive Eq, Hash, Ord for Point                  ## the usual meaning
ByX = impl Ord for Point {                      ## a second ordering
  fn cmp(self: Self, other: Self) -> Ordering { self.x.cmp(other.x) }
}

fn sort<T: Ord>(xs: Array T) -> void { ... }

sort(points)                               ## the unnamed Ord
sort(points) using ByX                     ## sorts by x
points.max() using ByX                     ## method calls too
s: HashSet User := HashSet.new() using ByEmailEq, ByEmailHash   ## static calls

Desc = impl<T> Ord for T where T: Ord {    ## reverse any ordering
  fn cmp(self: Self, other: Self) -> Ordering { other.cmp(self) }
}
sort(numbers) using Desc                   ## largest first
```

**Per call.**

-   **Form:** `Call using ImplRef, ...`, where `Call` is a function call, method call, static call (`Type.f()`) or a call with a trailing lambda, and each `ImplRef` is the name of a named implementation in scope or a package-qualified one (`geo.ByX`). The clause starts on the line where the call ends. It is part of the call, so `(parse(s) using Strict)!` needs the parentheses. Only calls take a `using` clause: type arguments (`<...>`), casts, upcasts and map literals do not.
-   **Inference first:** Overloads and type arguments are resolved without looking at `using` (§7.1.4, §7.7). The listed implementations are matched afterwards.
-   **Obligations covered:** The clause applies to the call's obligations: the bounds of the callee's type parameters (inline or `where`), the `where` clauses of the `methods` block or `impl` that supplies the callee, and every obligation needed to prove those (proving `Pair Point Point: Ord` through `impl Ord for Pair A B where A: Ord` needs `Point: Ord`, which `using ByX` also supplies). A listed implementation of interface `I` for target `P` supplies every obligation `T: I` whose `T` unifies with `P`.
-   **The call itself:** The clause also selects what a `using` declaration around only this call would select: the method that receiver syntax calls (`cat.noise() using Loud`), and the implementation an argument carries into a parameter of interface type (`announce(cat) using Loud` for `fn announce(n: Noise)`). A selected method is called even when a function in scope would be nearer (§9.4). The receiver and the arguments are expressions of their own: `f(cat.noise()) using Loud` does not change the inner call.
-   **One implementation per interface and type:** All obligations `Point: Ord` in one call use the same implementation. Two listed implementations that both fit one obligation are a compile-time error.
-   **Every listed implementation must be used:** `sort(names) using ByX` (no `Point` obligation) is a compile-time error: `ByX (Ord for Point) is not used by this call`.
-   **No self-use:** A named implementation never satisfies an obligation from its own `where` clause; that obligation is resolved as if the implementation were not listed. So `Desc` above compares with the implicit `Ord`.
-   **Base interfaces:** An implementation of `Eq` also satisfies `PartialEq Self`, and one of `Ord` also `PartialOrd Self` (§10.2.2).
-   **Not the callee's own code:** Concrete code inside the callee is unaffected. If `sort` itself compares two `Point`s, it uses the implementations of its own scope; generic code sees the selection only through its type parameters.
-   **Partial application** (§7.5) fixes the selection in the resulting callable, also for what the later arguments carry: `cat |> announce(@) using Loud` and `cats.map(announce(@) using Loud)` use `Loud`. If nothing gives the type of `@` and no other part of the call uses a listed implementation, that implementation counts as not used; a lambda whose parameter has a type says it. A call of a callable value has no bounds, so `using` on it is an error (no listed implementation is used).
-   **`Hash` and `Eq` go together:** If a call's obligations include both `T: Hash` and `T: Eq` and `using` replaces only one of them, it is a compile-time error, because equal values must hash equally (§14.1.5).

**Per scope.**

```able
import geo.{Point, ByX}

fn report(points: Array Point) -> void {
  using ByX
  sort(points)                             ## by x
  print(points.max())                      ## by x
  p < q                                    ## by x: operators use the implicit impl
}

fn steps(xs: Array Point, a: Point, b: Point) -> void {
  sort(xs)                                 ## the unnamed Ord
  using ByX
  sort(xs)                                 ## by x
  using ByY
  sort(xs)                                 ## by y: ByY hides ByX from here on
  do {
    using ByX
    print(a < b)                           ## by x, inside this block only
  }
  print(a < b)                             ## by y again
}
```

-   **Form:** `using ImplRef, ...` is a statement, not an expression. It may appear at the top level of a file or as a statement in any block (function and lambda bodies, `do`, `if`/`elsif`/`else`, loop bodies, `match` arms). It is resolved entirely at compile time: it creates no value, binds no name and does nothing when executed.
-   **Region in a block:** from the `using` statement to the end of the enclosing block, like a binding declared with `:=`. Statements before it are unaffected; nested blocks within the region inherit it, and when a nested block ends, the selections outside it apply again.
-   **Region at top level:** the whole file, wherever the statement appears in it (top-level declarations do not depend on their order). It does not extend to the package's other files.
-   **Effect:** In that region each designated implementation is an implicit implementation for the types its target covers: for those types it takes part in §10.2.5 selection (method calls, operators, generic bounds, upcasts) and hides every unnamed implementation of the same interface. Types its target does not cover keep their unnamed implementations: under `using BySecond` with `BySecond = impl<T> Ord for Pair T i32`, `Pair String i32` values compare with `BySecond` and `Pair i32 String` values with the ordinary `Ord` for `Pair`. This includes the kernel implementations for primitives: under `using Desc`, `3 < 5` is `false` and `3.cmp(5)` is `Greater`, because operators and methods use the same selected implementation.
-   **Local only:** A designation is not exported, re-exported or imported. It adds no name and renames nothing: the implementation must already be in scope under its own name (or be package-qualified), and selective import with renaming (`import pkg.{ImplName::Alias}`, §13.4) remains the only way to rename it.
-   **Sequence and nesting:** a `using` statement hides, from its line on and for the types its target covers, every designation already in effect (earlier in the same block or in an enclosing one) of the same interface; for other types, and for other interfaces, earlier designations remain. Two overlapping designations that take effect at the same point (in one `using` statement, or both at a file's top level) are a compile-time error.
-   **Lexical, not dynamic:** a designation affects only code written in its region. A function called from the region keeps the selections of its own body; the region's selections reach generic code only through the bounds of calls written in the region (§10.3.5, per call). Lambdas and `spawn` blocks written in the region keep its selections wherever they later run.
-   Values built in the region carry its implementations out of it (§10.3.4, §10.3.6); a value built before the `using` statement keeps the implementations it was built with. Implementation bodies written in the region (including derived ones, §10.2.6) use it for their fields.
-   **Type parameters:** a type parameter's bound acts as a designation made at the declaration's signature, holding the implementation the caller supplied. A `using` statement in the body whose implementation's target fits the type parameter as written (as `impl<T> Ord for T` does) hides that bound from the statement on, like any later overlapping designation. A designation for a concrete type (`impl Ord for i32`) never fits a type parameter, so it does not change operations on values of type `T`, even when `T` is `i32` at a call; a generic body therefore behaves the same for every type argument given the same implementations.

    ```able
    fn smaller<T: Ord>(a: T, b: T) -> bool {
      using Desc            ## Desc = impl<T> Ord for T where T: Ord (above)
      a < b                 ## reverses the caller's ordering of T
    }
    smaller(3, 5)                   ## false
    smaller(p, q) using ByX         ## descending by x: Desc's own T: Ord is ByX

    fn smaller_i32<T: Ord>(a: T, b: T) -> String {
      using DescI32         ## DescI32 = impl Ord for i32
      `${a < b} ${3 < 5}`   ## a < b uses the caller's Ord; 3 < 5 uses DescI32
    }
    smaller_i32(3, 5)               ## "true false"
    ```
-   A per-call `using` clause overrides a designation for that call.
-   A function in scope that is as specific as the designated method and nearer (§9.4) is still the one receiver syntax calls; `ImplName.method(value)` or a `using` clause at the call selects the implementation.
-   A literal pattern (`case "a"`, `case 3`) matches when the subject equals the literal under the `PartialEq` implementation in scope, exactly as `subject == literal` there would, with an integer literal without a suffix taking the type of a float subject; with the kernel implementations this is exact equality.

#### 10.3.6. Implementations Captured by Values

A value whose struct declares bounds keeps the implementations selected for those bounds where it was constructed, wherever it is used afterwards:

```able
emails: HashSet User := HashSet.new() using ByEmailEq, ByEmailHash
emails.add(alice)                          ## compares by email
store.remember(emails)                     ## another package, other impls in scope
emails.contains(alice2)                    ## still by email, wherever it is called
```

-   **Capture:** When a struct literal is evaluated for a struct whose declaration has bounds (`struct HashSet T where T: Hash + Eq`), the implementations selected for those bounds at the literal are stored with the new value. Inside `HashSet.new() using ByEmailEq, ByEmailHash`, the literal's `T: Eq` is `new`'s own bound, so it is `ByEmailEq`.
-   **Use:** In a method called on such a value (`self`), obligations on the struct's type parameters from the struct's own bounds are satisfied by the value's stored implementations, not by the caller's scope. Copies, arguments, returns and storage keep the stored choice: `emails.clone()` still compares by email. So does a functional update: `Holder { ...h, v: p }` has the implementations of `h` (§4.5.2).
-   **Not part of the type:** A `HashSet User` built by email and one built with the implicit implementations have the same type. A method that combines two values (`a.union(b)`) uses the receiver's implementations.
-   Map literals (§6.1.9) and other constructions that are not calls use the implicit implementations of their scope, including any `using` designation.

This is the struct counterpart of the dictionary an interface value captures at upcast (§10.3.4).


## 11. Error Handling

Able provides multiple mechanisms for handling errors and exceptional situations:

1.  **Explicit `return`:** Allows early exit from functions.
2.  **`Option T` (`?Type`) and `Result T` (`!Type`) types:** Used with V-lang style propagation (`!`) and handling (`or {}`) for expected errors or absence.
3.  **Exceptions:** For exceptional conditions, using `raise` and `rescue`.

### 11.1. Explicit `return` Statement

Functions can return a value before reaching the end of their body using the `return` keyword. (See also Section [7.3](#73-explicit-return-statement)).

#### Syntax
```able
return Expression
return ## Returns void, where void is a possible result
```

-   **`return`**: Keyword initiating an early return.
-   **`Expression`**: Optional expression whose value is returned from the function. Its type must match the function's declared or inferred return type.
-   If `Expression` is omitted, `void` is returned; it must be a possible result of the function (`void`, `!void`, `?void`; §7.3).

#### Semantics
-   Immediately terminates the execution of the current function.
-   The value of `Expression` (or `void`) is returned to the caller.
-   If used within nested blocks (like loops or `do` blocks) inside a function, it still returns from the *function*, not just the inner block.

#### Example
```able
fn find_first_negative(items: Array i32) -> ?i32 {
  for item in items {
    if item < 0 { return item }
  }
  return nil
}

fn process_or_skip(item: i32) -> void {
    if item == 0 {
        log("Skipping zero")
        return ## Early return void
    }
    process_item(item)
}
```

### 11.2. V-Lang Style Error Handling (`Option`/`Result`, `!`, `or`)

This mechanism is the default for handling *expected* errors or optional values gracefully without exceptions.

Policy:
-   Public and internal APIs that can fail in expected ways SHOULD return `!T` (or `?T` when absence is not an error) and use `!`/`or {}` at call sites.
-   Use exceptions only for truly exceptional conditions (see Section 11.3), not for routine control flow or recoverable failures.

#### 11.2.1. Core Types (`?Type`, `!Type`)

-   **`Option T` (`?Type`)**: Represents optional values. Defined implicitly as the union `nil | T`. Used when a value might be absent. (See Section [4.6.2](#462-nullable-type-shorthand-)).
    ```able
    user: ?User = find_user(id) ## find_user returns nil or User
    ```
-   **`Result T` (`!Type`)**: Represents the result of an operation that can succeed with a value of type `T` or fail with an error. Defined implicitly as the union `Error | T`. This follows the `FailureVariant | SuccessVariant` convention. The `!` shorthand is purely syntactic and does not depend on the variant order in user-declared unions.
    A value whose type implements `Error` is always the failure, also where `Type` is that type: with `impl Error for String`, a `String` returned as `!String` is an error, and such a function has no way to return a text as its success.
    ```able
    ## Required core interface. Runtimes seed this contract during bootstrap;
    ## able.core.interfaces provides its canonical standard-library definition.
    interface Error {
        fn message(self: Self) -> String
        fn cause(self: Self) -> ?Error { nil }
    }

    ## Result T is implicitly: union Result T = Error | T
    ## !Type is syntactic sugar for Result T

    ## Example function signature
    fn read_file(path: String) -> !String { ... } ## Returns Error or String
    ```

    Notes:
    - Shorthands compose positionally in types and apply to the immediate type to their right. For example, `?(!T)` denotes `nil | (Error | T)`. Parentheses are recommended when combining shorthands for readability.
    - The shorthands commute: `?(!T)` and `!(?T)` both denote `nil | Error | T`.

#### 11.2.2. Error/Option Propagation (`!`)

The postfix `!` operator simplifies propagating `nil` from `Option` types or `Error` from `Result` types up the call stack.

##### Syntax
```able
ExpressionReturningOptionOrResult!
```

##### Semantics
-   Applies to an expression whose type is `?T` (`nil | T`) or `!T` (`Error | T`).
-   An expression whose declared type has neither `nil` nor an error is a compile-time error here and under `!!`, for `void` too: with `fn save() -> void`, `save()!` would suggest that a failure is handed on. A value of an interface type or of a type parameter may be a failure, so there both are allowed (as for `or`, §11.2.4).
-   If the expression evaluates to the "successful" variant (`T`), the `!` operator unwraps it, and the overall expression evaluates to the unwrapped value (of type `T`).
-   If the expression evaluates to the "failure" variant (`nil` or an `Error`), the `!` operator causes the **current function** to immediately **`return`** that `nil` or `Error` value.
-   **Requirement:** The function containing the `!` operator must itself return a compatible `Option` or `Result` type, or a supertype union that contains `nil` and/or `Error` respectively. For example, a function returning `nil | Error | T` may use `!` on both `?U` and `!V` values.
-   Failure depends on the actual value, not its union spelling: `nil` and
    `Error` propagate; all other values, including `void` and ordinary
    `false`, are yielded successfully. Aliases, explicit unions, `?`, and `!`
    obey the same rule. `!nil` has no special success interpretation for nil.
-   **Generic code.** The declared type of the operand decides which values are
    failures, not the type arguments of a call. For `x: !T` only an `Error` is a
    failure: when `T` is `?i64`, a `nil` is a value of `T`, and `x!` yields it.
    For `x: ?T` only `nil` is one: when `T` is `!i64`, `x!` yields an `Error`. A
    value of type `T` alone may fail either way. `!!`, `or` and `match` follow
    the same rule.
    ```able
    fn each<T>(make: () -> !T, n: i64) -> !(Array T) {
      found: Array T := []
      for _ in 1..n { found.push(make()!) }   ## with T = ?i64, a nil is an element
      found
    }
    ```
-   Static checking must verify that the enclosing return type accepts every
    possible propagated failure. The discard-to-void coercion cannot turn a
    propagated `Error` into success, including in a `!void` return.
-   **Inferred return types.** When the enclosing function or lambda has no
    declared return type and no expected function type supplies one, its
    inferred return type is the union of its result (final expression and
    `return` values, §7.1.1) and the failure members of every `!` operand in
    its body: `nil` from an optional operand, and the operand's Error members
    (`Error` itself for `!T`). Each member keeps its meaning; nothing is
    converted. `main` is the exception: its omitted return type means `void`
    (§15.2), so it must handle `nil` with `or`, `else` or `match`, and must
    declare `-> !void` (or `-> !i32`) to propagate an `Error`.

    ```able
    fn first_word(words: Array String) {   ## inferred: ?String
      w := words.get(0)!                   ## [] returns nil
      `got ${w}`
    }

    fn bump(values: Array f64, at: i32) {  ## inferred: ?!void (nil | void | Error)
      total := values.get(at)! + 1.0       ## missing index returns nil
      values.set(0, total)                 ## !void: void, or the IndexError
    }
    ```
-   **Package level.** `!` outside every function and lambda body (in a
    package-level binding or statement) is a compile-time error: no function
    receives the failure. Handle it with `or`, `else` or `match`.

    ```able
    xs := [1, 2]
    x := xs.get(5)!              ## compile-time error: `!` at package level
    y := xs.get(5) or { 0 }      ## fine
    ```

Nested and composite cases:

- If the operand’s type is a union that may include both `nil` and `Error` (e.g., `nil | Error | T`, possibly arising from `?(!T)`), `expr!` unwraps the `T` on success and returns early on either `nil` or `Error`.

- For `?(!T)` and `!(?T)`, a single postfix `!` is sufficient and unambiguous: if the value is `nil`, return `nil`; if it is an `Error`, return that error; otherwise yield the `T` value. There is no need to chain `!`.
    - Symmetry: the same behavior applies to `!(?T)` since both forms normalize to `nil | Error | T`. A single postfix `!` handles either failure; the order of members in the written union does not change its behavior.

``` able
## Single-step propagation/unwrap across both nil and Error
## !(?i32) ≡ nil | Error | i32
fn flatten(x: ?(!i32)) -> !(?i32) { x! }
```

##### Example
```able
## Assuming read_file returns !String (Error | String)
## Assuming parse_data returns !Data (Error | Data)
fn load_and_parse(path: String) -> !Data {
    content = read_file(path)! ## If read_file returns Err, load_and_parse returns it.
                               ## Otherwise, content is String.
    data = parse_data(content)! ## If parse_data returns Err, load_and_parse returns it.
                                ## Otherwise, data is Data.
    return data ## Return the successful Data value (implicitly wrapped in Result)
}

## Option example
fn get_nested_value(data: ?Container) -> ?Value {
    container = data! ## If data is nil, return nil from get_nested_value
    inner = container.get_inner()! ## Assuming get_inner returns ?Inner, propagate nil
    value = inner.get_value()! ## Assuming get_value returns ?Value, propagate nil
    return value
}
```

#### 11.2.3. Unwrap or Raise (`!!`)

The postfix `!!` operator yields the successful value of an `Option` or
`Result`, and raises an exception when there is none. Use it where a missing
value or an error indicates a bug rather than an expected outcome; use `!` to
hand an expected failure to the caller.

##### Syntax
```able
ExpressionReturningOptionOrResult!!
```

`!!` is a single postfix token. `(x!)!` with parentheses remains two
propagation operators.

##### Semantics
-   Applies to the same operand types as `!` (§11.2.2): `?T`, `!T`, and unions
    containing `nil` and/or `Error`. Failure is decided by the actual value, as
    for `!`.
-   On the successful variant, the expression evaluates to the unwrapped value
    (type `T`).
-   On `nil`, it raises `UnwrapError`, a standard runtime error defined in
    `able.core.errors` alongside `DivisionByZeroError` (a struct with no fields
    implementing `Error`; message `"unwrapped nil"`).
-   On an `Error` value, it raises that same error value unchanged, so
    `rescue` patterns match its actual type and `message()` is the original.
-   `!!` places no requirement on the enclosing function's return type and is
    allowed in any expression context, including `main`, lambdas, and `void`
    functions.
-   The raised exception follows §11.3: it unwinds until a matching `rescue`,
    and an unrescued one ends the program per §15.3.
-   The standard library's `unwrap()` methods on `Option` and `Result` have
    exactly the semantics of `!!`.

| | `x!` | `x!!` |
|---|---|---|
| success | unwrapped value | unwrapped value |
| `nil` | returns `nil` from the current function | raises `UnwrapError` |
| `Error` | returns the error from the current function | raises the error |
| allowed in | functions whose return type accepts the failure | any function |

##### Example
```able
fn read_port(path: String) -> !i32 {
  text := fs.read(path)!       ## a missing file is returned to the caller
  parse_i32(text)!
}

fn main() -> void {
  port := read_port("port.txt")!!   ## any failure raises; unrescued, exit code 1
  args := os.args()
  if args.len() > 0 {
    name := args.get(0)!!            ## cannot be nil here; a nil would be a bug
  }
}
```

#### 11.2.4. Error/Option Handling (`or {}`)

Provides a way to handle the `nil` or `Error` case of an `Option` or `Result` immediately, typically providing a default value or executing alternative logic. Implementations also treat any value that implements the `Error` interface as a failure for the purposes of `or` handling.

##### Syntax
```able
ExpressionReturningOptionOrResult or { BlockExpression }
ExpressionReturningOptionOrResult or { err => BlockExpression } ## Capture error
```

##### Semantics
-   Applies to an expression whose type is `?T` (`nil | T`) or `!T` (`Error | T`). Implementations must also treat *any* value whose runtime type implements the `Error` interface as a failure value for `or` (even if the static type is a plain union).
-   `or` handles returned failure values only. An exception raised while evaluating the left expression or the handler continues to propagate normally; it is not converted into a returned failure value or caught by `or`. Use `rescue` to catch a raised exception.
-   Ordinary `false` and `void` are successful values and skip the handler.
    Boolean-context falsiness does not determine `or` failure.
-   An expression whose declared type has neither `nil` nor an error makes the
    handler dead code, which hides that failures go unnoticed: a compile-time
    error, for `void` too. A value of an interface type or of a type parameter
    may be an error, so there `or` is allowed.
    ```able
    fn save() -> void { ... }
    save() or { print("could not save") }
    ## error: save() cannot fail, so `or` never runs; declare it `-> !void` if it can
    ```
-   If the expression evaluates to the "successful" variant (`T`), the overall expression evaluates to that unwrapped value (`T`). The `or` block is *not* executed.
-   If the expression evaluates to the "failure" variant (`nil` or an `Error`/`Error`-implementer):
    *   The `BlockExpression` inside the `or { ... }` is executed.
    *   In the form `or { err => ... }`, `err` (or the chosen name) is bound to the failure value within the `BlockExpression`. Its type says what the expression can fail with: `Error` when only with an error, `?Error` when with an error or `nil`, and `nil` when only with `nil`. The checker therefore asks for the `nil` case before `err.message()`:
        ```able
        fn find(id: i64) -> !(?User) { ... }

        name := load(id) or { e => print(e.message()); return }   ## load gives !User: e is an Error
        user := find(id) or { e =>                                ## e is a ?Error
          e match {
            case nil => print("no such user"),
            case problem: Error => print(problem.message())
          }
          return
        }
        ```
        In generic code the declared type decides, not the type arguments of a call (§11.2.2): for `x: !T`, `err` is an `Error`, for `x: ?T` it is `nil`. A value of type `T` alone may fail either way, so there `err` is a `?Error`. A value that run-time code gave (§6.10) has no type for the checker, and neither has its `err`: `err.message()` works when it is an error, and raises when it is `nil`.
    *   The entire `Expression or { ... }` expression evaluates to the result of the `BlockExpression`.
-   **Type Compatibility:** The type of the "successful" variant (`T`) and the type returned by the `BlockExpression` must be compatible. The overall expression has this common compatible type. If the two types are distinct and no expected type is provided by the surrounding context, the overall type is inferred as their union.

##### Example
```able
## Option handling
config_port: ?i32 = read_port_config()
port = config_port or { 8080 } ## Provide default value if config_port is nil
## port is i32

## Result Handling with error capture
user: ?User = find_user(id) or { err => ## Assuming find_user returns !User
    log(`Failed to find user: ${err.message()}`)
    nil ## Return nil if lookup failed
}

## Result Handling without capturing error detail
data = load_data() or { ## Assuming load_data returns !Array T
    log("Loading failed, using empty.")
    [] ## Return empty array
}
```

#### 11.2.5. Unused Errors

An expression whose value may be an error is an error of the compiler where that value is not used. An error that is dropped in silence hides the failure: the program goes on as if the file had been written. The program says what it wants with one of four forms:

```able
fn save(path: String, text: String) -> !void { ... }

save(path, text)                                       ## error: the value may be an error, and nothing uses it
save(path, text) or { e => log(e.message()) }          ## handle it
save(path, text)!                                      ## return it (the function returns a Result)
save(path, text)!!                                     ## raise it
save(path, text) or {}                                 ## ignore it, on purpose
```

-   *May be an error* means that the static type has an error among its values: `!T`, `Error`, a type that implements `Error`, or a union with such a member. A `?T` alone is not meant: a missing value is no failure.
-   *Not used* is the value of every statement but the last of a block, and of the last one too where the block's own value is not used: in the body of a `-> void` function or lambda, of a loop or a generator, in an `ensure` block, and at the end of an `if`, `match`, `do`, `rescue` or `ensure` that is itself such a statement. In a function that returns `!void` the last expression is the result, so its error reaches the caller.
-   The rule holds for every expression, calls of methods and operators included. An omitted return type counts as inferred: `fn first(xs: Array i64, n: i64) { xs[0] = n }` returns the error of the write, and `-> void` raises it instead (§14.1.1).
-   An assignment is not such an expression. What it does with an error is told in §5.3 and §14.1.1.
-   A task keeps its failure, so `spawn { save(path, text)! }` alone is allowed. Waiting for its end takes one of the forms: `task.value()!!` raises the failure, `task.value() or {}` only waits.
-   A value of an unknown type, from code that is defined at run time, is not checked. Within such code the rule holds for the types it knows, and the definition fails.

### 11.3. Exceptions (`raise` / `rescue`)

For handling truly *exceptional* situations that disrupt normal control flow, often originating from deeper library levels or representing programming errors discovered at runtime. Division/Modulo by zero raises an exception. Exceptions are orthogonal to `Option`/`Result`: the `!` propagation operator does not interact with exceptions; use `rescue` to handle them.

Policy:
-   Exceptions (via `raise`) are reserved for unrecoverable errors: programmer bugs (e.g., integer overflow), invariant/contract violations, resource corruption, or OS-level fatal errors. Array bounds failures use the returned values specified in §6.8 and §14.1.1.
-   Do not use exceptions for expected error cases in library or application APIs. Prefer returning `!T` and handling with `!`/`or {}`.
-   Interop: Exceptions from host languages should be converted to `!T` at the boundary where feasible (see Section 16). Use `rescue` sparingly for top-level fault containment.
-   Tooling note: Projects may enable lints/warnings to discourage `raise`/`rescue` in API implementations, except for approved exceptional cases.

#### 11.3.1. Raising Exceptions (`raise`)

The `raise` keyword throws an exception value, immediately interrupting normal execution and searching up the call stack for a matching `rescue` block.

##### Syntax
```able
raise ExceptionValue
```
-   **`raise`**: Keyword initiating the exception throw.
-   **`ExceptionValue`**: An expression evaluating to the value to be raised. The value must implement the `Error` interface; raising a non-`Error` value is a compile-time error.

##### Example
```able
struct DivideByZeroError {} ## Implement Error interface
impl Error for DivideByZeroError {
  fn message(self: Self) -> String { "Division by zero" }
  fn cause(self: Self) -> ?Error { nil }
}

fn divide(a: i32, b: i32) -> i32 {
    if b == 0 {
        raise DivideByZeroError {}
    }
    a // b
}
```

#### 11.3.2. Rescuing Exceptions (`rescue`)

The `rescue` keyword provides a mechanism to catch exceptions raised during the evaluation of an expression. It functions similarly to `match` but operates on exceptions caught during the primary expression's execution. `rescue` forms an expression.

##### Syntax
```able
MonitoredExpression rescue {
  case Pattern1 [if Guard1] => ResultExpressionList1,
  case Pattern2 [if Guard2] => ResultExpressionList2,
  ...
  [case _ => DefaultResultExpressionList] ## Catches any other exception
}
```

-   **`MonitoredExpression`**: The expression whose execution is monitored for exceptions.
-   **`rescue`**: Keyword initiating the exception handling block.
-   **`{ case PatternX [if GuardX] => ResultExpressionListX, ... }`**: Clauses similar to `match`.
    *   Execution starts by evaluating `MonitoredExpression`.
    *   **If No Exception:** The `rescue` block is skipped. The entire `rescue` expression evaluates to the normal result of `MonitoredExpression`.
    *   **If Exception Raised:** Execution of `MonitoredExpression` stops. The *raised exception value* becomes the subject matched against the `PatternX` in the `case` clauses sequentially.
    *   The first clause whose `PatternX` matches the exception value (and whose optional `GuardX` passes) is chosen.
    *   The corresponding `ResultExpressionListX` is executed. Its result becomes the value of the entire `rescue` expression.
    *   If no pattern matches the raised exception, the exception continues propagating up the call stack. A final `case _ => ...` can catch any otherwise unhandled exception within this `rescue`.
-   **Type Compatibility:** The normal result type of `MonitoredExpression` must be compatible with the result types of all `ResultExpressionListX` in the `rescue` block. If multiple handler branches produce distinct types and no common supertype is otherwise constrained by context, the overall type is the least upper bound (typically a union) of the normal and handler result types.

##### Example
```able
result = do {
            divide(10, 0) ## This will raise DivideByZeroError
         } rescue {
            case e: DivideByZeroError => {
                log("Caught division by zero!")
                0 ## Return 0 as the result of the rescue expression
            },
            case e: Error => { ## Catch any other Error
                log(`Caught other error: ${e.message()}`)
                -1
            },
            ## No final 'case _', other exceptions would propagate
         }
## result is 0

value = risky_operation() rescue { case _ => default_value } ## Provide default on any error
```

##### Error Interface

Errors must implement the `Error` interface. `cause` names the error that led to this one; an implementation that does not write it has none (`nil`).

`void` and `nil` may not implement `Error`: `impl Error for void` and `impl Error for nil` are compile errors. `void` means successful completion in `!void` (§11.2.2) and `nil` means absence in `?T`; an implementation would give the same value both meanings. An Error without a payload is a named empty struct, such as `struct Cancelled {}`. For the same reason `Error` cannot be implemented for every type (`impl<T: Named> Error for T`), for an interface (`impl Error for Named`) or for a union with `nil` (`impl Error for ?i32`): each would reach `nil`, `void` or an open set of types.

```able
interface Error {
  fn message(self: Self) -> String
  fn cause(self: Self) -> ?Error { nil }
}
```

Runtime-generated errors (raised by the interpreter or stdlib helpers) automatically implement these members. They also expose a `value` field that returns the underlying payload used to construct the error (or `nil` when no payload exists). This enables Able programs to write handlers such as `err.value match? { case ChannelClosed {} => ... }` (`match?`, since the payload may be anything) without needing to reify the channel helper structs manually.

##### Standard Error Types

The standard library defines a small set of core error types implementing `Error` that the language/runtime may raise:

```able
## Arithmetic
struct DivisionByZeroError {}
impl Error for DivisionByZeroError { fn message(self: Self) -> String { "division by zero" } fn cause(self: Self) -> ?Error { nil } }
struct OverflowError { operation: String }
impl Error for OverflowError { fn message(self: Self) -> String { self.operation } fn cause(self: Self) -> ?Error { nil } }
struct ShiftOutOfRangeError { shift: i32 }
impl Error for ShiftOutOfRangeError { fn message(self: Self) -> String { `shift ${self.shift} out of range` } fn cause(self: Self) -> ?Error { nil } }

## Indexing
struct IndexError { index: i64, length: i64 }
impl Error for IndexError { fn message(self: Self) -> String { `index ${self.index} out of bounds for length ${self.length}` } fn cause(self: Self) -> ?Error { nil } }

## Parsing
struct Span { start: i64, end: i64 }
struct ParseError { message: String, span: Span, is_incomplete: bool }
impl Error for ParseError { fn message(self: Self) -> String { self.message } fn cause(self: Self) -> ?Error { nil } }

## For programs: an error that is only a text
struct Failure { message: String }
impl Error for Failure { fn message(self: Self) -> String { self.message } }
```

The language itself never raises a `Failure`. It is in scope everywhere, like the others: `raise Failure { message: "no such user" }`. A struct of one's own is for errors that callers tell apart or that carry more than a text.

`Span` offsets are measured in UTF-8 bytes (`start` inclusive, `end` exclusive). `ParseError.is_incomplete` is true when the parser detects a missing token at end-of-input (e.g., an incomplete statement).

Language-defined raises map to these errors:

-   Division or remainder by zero raises `DivisionByZeroError`.
-   Integer overflow raises `OverflowError { operation: "integer overflow" }`; shift-out-of-range raises `ShiftOutOfRangeError { shift }` with the offending count.

Array bounds failures produce an inspectable `IndexError { index, length }`
in the indexing operation's result (§14.1.1). An explicit `raise` of that Error
uses the exception rules below.

##### Raising Rules

-   Only values implementing `Error` may be raised with `raise`. Attempting to `raise` a non-`Error` value is a compile-time error.
-   `rescue` matches on the concrete error value (existential `Error`), including specific types like `DivisionByZeroError` and a catch-all `case _: Error`.
-   A rescue clause list may intentionally be partial. If no clause matches,
    the original raised value continues propagating. Impossible patterns
    (§5.2.8) and unreachable clauses (§8.1.2 item 6) are errors in rescue
    clauses too; the subject is the open `Error` interface.
-   An unguarded wildcard/binding or whole-`Error` typed handler proves
    handler-selection exhaustiveness. `case error: Error` and
    `case _: Error` have identical coverage. Concrete error handlers never
    collectively exhaust the open `Error` interface, and guarded handlers do
    not contribute static coverage.
-   A compiler may omit only the unmatched-handler re-propagation branch after
    a positive proof. That proof does not imply that a selected handler body
    cannot itself raise, rethrow, return, or otherwise transfer control.

##### Rethrow

Within a `rescue` clause, `rethrow` re-raises the currently handled exception.

```able
data = risky() rescue {
  case e: ParseError => { log(e.message()); rethrow }
  case _: Error => default
}
```

##### Ensure

An `ensure` block always runs after normal completion or `rescue`. Its value is discarded; it cannot override the result unless it raises.

#### 11.3.3. Runtime Exceptions (no panic abstraction)

Able does not have a distinct panic mechanism. All exceptional conditions are modeled as exceptions (values implementing `Error`) and handled via `raise`/`rescue`, with one exception: stack exhaustion.

**Stack exhaustion** (recursion, direct or mutual, deeper than the implementation's call stack) is fatal. It is not an `Error` value, `rescue` cannot catch it and `ensure` blocks do not run. The program writes `stack overflow: recursion too deep` to standard error and exits with status 1. The depth limit is implementation-defined.

## 12. Concurrency

Able provides lightweight concurrency primitives inspired by Go. Asynchronous execution uses the `spawn` keyword, which returns the task as a `Future T`; `value()` waits for its result.

### 12.1. Concurrency Model Overview

-   Able supports concurrent execution, allowing multiple spawned tasks to run seemingly in parallel.
-   The underlying mechanism (e.g., OS threads, green threads, thread pool, event loop) is implementation-defined but guarantees the potential for concurrent progress.
-   Communication and synchronization between concurrent tasks use `Future`, `Channel`, and `Mutex` as defined in this section.

#### 12.1.1. Shared Values, Ownership, and Data Races

Crossing a task boundary does not change Able's ordinary value and alias
semantics. A spawned closure captures the same bindings and referenced values
that an ordinary closure would capture. Passing a value to a function or
through a channel likewise does not implicitly clone, freeze, move, or transfer
that value. In particular, `spawn` and channel operations do not require an
implementation to box a primitive/native carrier, copy a nominal value or
Array, or introduce a runtime ownership wrapper solely because another task can
observe it.

Able v12 has no language-enforced ownership, move, or borrow system. Programs
may follow an ownership-transfer discipline by convention—for example, a
sender may stop using a mutable value after sending it—but the send itself does
not invalidate the sender's aliases. Programs that require an independent
snapshot must construct one explicitly using the value's documented copying or
persistent-data API.

For concurrency semantics, a *memory location* is one independently mutable
piece of program state, such as a mutable binding, struct field, Array element,
map entry, or mutable state exposed by a nominal value. Two accesses
*conflict* when they access the same location from different concurrent tasks
and at least one access is a write. Ordinary reads and writes, including
primitive-valued field, element, and binding accesses, are not implicitly
atomic or synchronizing.

The *happens-before* relation is the transitive closure of:

- evaluation order within one task;
- all caller actions sequenced before submission of a `spawn` task before the
  first action of that task;
- a channel send before its corresponding receive, and channel close before a
  receive that observes the closed-and-drained indication;
- `Mutex.unlock()` before a later successful `Mutex.lock()` on the same mutex;
- actions in a task before that task resolves or fails its Future, and that
  terminal transition before `value()` or implicit Future evaluation returns
  (or raises) because of it; a `status()` call that observes `Resolved` or
  `Failed` has the same observation ordering.

Cancellation is not a join. Observing `Cancelled` or a cancellation request
does not prove that the task has stopped and does not publish arbitrary task
writes. `future_flush()` and `future_pending_tasks()` are diagnostic helpers,
not synchronization operations.

A program has a *data race* when conflicting accesses are not ordered by
happens-before. Data races are programming errors. Their behavior is
unspecified, and implementations are not required to detect or dynamically
serialize them. A typechecker or optional diagnostic tool MAY report provable
or suspected races, but accepting a program does not certify it as race-free.
Implementation-internal locks used to protect an interpreter's environments or
runtime bookkeeping do not make a source-level race valid or portable.

For a data-race-free program, observable behavior MUST be consistent with some
sequential interleaving that respects each task's evaluation order and the
happens-before edges above. Runtime services make their own internal state
thread-safe, but that protection does not extend to mutable values reachable
through a channel payload, Future result, or other shared alias. Programs must
order every conflicting access to such data with language-visible
synchronization.

### 12.2. Asynchronous Execution (`spawn`)

The `spawn` keyword initiates asynchronous execution of a function call or a block, returning the task: a `Future T` that can be inspected and cancelled, and whose `value()` waits for the result.

#### 12.2.1. Syntax

```able
spawn FunctionCall
spawn BlockExpression
```

-   **`spawn`**: Keyword initiating asynchronous execution.
-   **`FunctionCall`**: A standard function or method call expression (e.g., `my_function(arg1)`, `instance.method()`).
-   **`BlockExpression`**: A `do { ... }` block expression.

#### 12.2.2. Semantics

1.  **Call Preparation and Asynchronous Start**:
    -   For `spawn FunctionCall`, prepare the call in the **calling task**, using ordinary call evaluation rules. Evaluate the callable expression (including a method receiver) once, then evaluate its argument expressions once in left-to-right order. Preserve the resulting callable and argument values for the asynchronous invocation. Argument preparation and required parameter conversions happen before submitting the invocation to the runtime executor and before returning the `Future`.
    -   Argument preparation may block the caller. If evaluating the callable, receiver, or an argument raises an exception, or preparing the call fails, that failure occurs in the caller: no asynchronous invocation is submitted and no `Future` is returned. An `Error` merely returned by an argument expression remains an ordinary argument value, subject to the usual parameter rules.
    -   Only execution of the prepared callable's **body** is asynchronous. The caller does not wait for that body to finish. A reassignment of an argument variable after preparation does not replace its captured argument value; mutable objects and closures retain their ordinary aliasing and capture semantics.
    -   For `spawn BlockExpression`, execute the **whole block** in the asynchronous task. Expressions inside the block are not evaluated in the caller. Lexical captures follow the normal closure rules.
    -   The block is its own propagation context, like a lambda body (§11.2.2): `!` inside it ends the block with the failure. A propagated `Error` fails the task (`status()` is `Failed`; `value()` returns the `Error`); a propagated `nil` resolves the task with `nil`. `!` never returns from the function that contains the `spawn`, which may already have returned.
    -   Partial application and placeholder scoping retain their ordinary rules (§7.4.1, §7.5, §7.6). If the call expression constructs a callable instead of invoking a body, the `Future` resolves to that callable; `spawn` does not implicitly invoke it.
    -   The runtime *executor* is a scheduling abstraction that may be backed by goroutines, threads, fibers, or a cooperative queue. A submitted task may start before or after the caller's next statement; observing the `Future` is not required to start it.

    ```able
    task := spawn work(read_file())
    ## read_file() runs in the caller; work's body runs asynchronously.
    ## A raised read failure reaches the caller's rescue.

    task := spawn do { work(read_file()) }
    ## Both read_file() and work() run in the asynchronous task.
    ## A raised read failure is recorded by the Future.
    ```
2.  **Return Value**: After any caller-side call preparation succeeds, the `spawn` expression returns a `Future T` without waiting for the asynchronous body to complete.
    -   `T` is the return type of the `FunctionCall` or the type of the value the `BlockExpression` evaluates to.
    -   If the function/block returns `void`, the return type is `Future void`.
3.  **Independent Execution**: The asynchronous task runs independently until it completes, fails, or is cancelled.

#### 12.2.3. The `Future T` Interface

A `Future T` is a task that `spawn` started. The structs, union, and interface below are the canonical runtime surface; every implementation exposes them with these names.

##### Definition (Conceptual)

```able
## Represents the status of an asynchronous task.
## Status variants are singleton structs. 'Failed' carries the task's Error.
struct Pending;
struct Resolved;
struct Cancelled;
struct Failed { error: Error }
union FutureStatus = Pending | Resolved | Cancelled | Failed

## Represents a failure of the future itself, such as cancellation.
struct FutureError { details: String }
impl Error for FutureError {
  fn message(self: Self) -> String { self.details }
  fn cause(self: Self) -> ?Error { nil }
}

## A task
interface Future T for HandleType { ## HandleType is the concrete type returned by 'spawn'
  ## Get the current status of the task.
  fn status(self: Self) -> FutureStatus

  ## Attempt to retrieve the result value.
  ## Blocks the *calling* thread until the task status is Resolved, Failed, or Cancelled.
  ## Returns 'T' on success, the Error the task failed with, or a 'FutureError' if it was cancelled.
  fn value(self: Self) -> !T

  ## Request cancellation of the asynchronous task.
  ## Best-effort and idempotent: if Pending, may transition to Cancelled; if Resolved, no effect.
  ## Races are allowed; whichever terminal state is reached first wins.
  fn cancel(self: Self) -> void
}
```

Implementations may enrich `FutureError` with platform-specific fields, but they MUST preserve the `message()` contract and keep `status()`, `value()`, and `cancel()` available with the semantics spelled out below.

##### Semantics of Methods

-   **`status()`**: Returns the current state (`Pending`, `Resolved`, `Cancelled`, `Failed`) without blocking. `Failed.error` is the same `Error` that `value()` returns. `status()` never runs user code: in particular it does not call the error's `message()`.
-   **`value()`**: Blocks the caller until the task finishes (resolves, fails, or is definitively cancelled).
    -   If `Resolved`, returns the result, of type `T`. The task runs once; every further call returns the same result.
    -   If `Failed`, returns the original `Error` that the task's body propagated or raised, unchanged: a `match` can name its type and read its fields. When the future itself failed (the runtime could not complete the body for a reason that is not an Able `Error`), returns a `FutureError` describing the failure.
    -   If `Cancelled`, returns an error value of type `FutureError` indicating cancellation.
-   **`cancel()`**: Sends a cancellation signal to the asynchronous task. The task is not guaranteed to stop immediately or at all unless designed to check for cancellation signals.

##### Example

```able
page: Future String = spawn fetch("http://example.com")

## Ask for the status; this does not wait.
if page.status() match { case Pending => true, case _ => false } { print("Still working...") }

## Wait for the result, and handle a failure.
page.value() match {
  case text: String => print(`Success: ${text}`),
  case e: Error => print(`Failed: ${e.message()}`)
}

## Ask the task to stop; this does not wait either.
page.cancel()
```

Propagation inside spawned tasks:

- Within a spawned task body, the postfix `!` operator behaves as usual. Early returns triggered by `!` return from the task’s function. Observers then see the resulting `Future` state:
  - If the task function returns `!T`, `value()` returns that `!T` as it is; results are not nested.
  - If the task function raises an exception (unhandled), `value()` returns the raised `Error`.

Cancellation example:

``` able
handle = spawn do {
  ch = Channel.new(0)
  ## ... periodically check a user-provided cancellation flag or channel ...
  ## on cancel, exit early (return void)
}
handle.cancel()
st = handle.status()
```

#### 12.2.4. Runtime Helpers

Able exposes a small set of helper functions for coordinating asynchronous work. These functions are implemented natively by each runtime but share the same observable behaviour:

-   **`future_yield()`** - Signals the executor that the current task is willing to yield so other queued work can run. Cooperative executors MUST requeue the yielding task behind any currently runnable work (providing a round-robin effect when multiple tasks yield). On Go’s goroutine executor the call is a no-op advisory hint: Go’s scheduler decides when the goroutine runs next. Programs MUST NOT rely on fairness guarantees beyond “other tasks have an opportunity to make progress”. Outside a task it does nothing.
-   **`future_cancelled()`** - Returns `true` when the cancellation of the running task has been requested, `false` otherwise. Outside a task it returns `false`. Implementations SHOULD integrate this check with their cancellation primitives (e.g., Go `context.Context`).
-   **`future_flush()`** - Invokes the current executor's drain operation.
    It takes no arguments. It is provided primarily for deterministic testing
    and fixture harnesses. A serial executor drains runnable queued work; a
    pre-emptive executor waits for current work to settle, but may return when
    all remaining tasks are blocked on external work. Programs MUST NOT rely on
    a particular scheduling order or use this helper for functional
    synchronization.
-   **`future_pending_tasks()`** - Returns an `i64` count of runnable tasks currently queued on the executor. Cooperative runtimes MUST surface their queue length so fixtures/tests can assert that drains complete. Pre-emptive runtimes MAY return `0` (or a best-effort approximation of outstanding work) when their host scheduler does not expose per-queue metrics. The helper is diagnostic-only; programs MUST NOT rely on its value for functional correctness.

The helpers rely on the executor contract:

```able
## Conceptual interface implemented by each runtime.
interface Executor {
  fn schedule(task: () -> void) -> void
  fn ensure_tick() -> void
  fn flush() -> void
  fn pending_tasks() -> i64 ## optional / best-effort for diagnostic helpers
}
```

Runtimes can provide different executor implementations (goroutine-backed, cooperative queue, deterministic serial) as long as the observable semantics described above are preserved.

#### 12.2.5. Failures That Nobody Asks For

A task that fails while nobody looks must not fail in silence. When a task has failed, nobody has asked it, and nobody can any more, its failure is reported on stderr. The program goes on, and its exit status stays as it is.

```able
fn save(name: String) -> void { raise DiskFull { path: name } }

fn main() -> void {
  spawn { save("a.txt") }
  ...
}
```

```
Unhandled error in a task: disk full
  at main.able:1:33
  called from main.able:4:11
  task started at main.able:4:3
```

The message has the error's `message()`, a line `caused by: ...` for each cause, the place where the error was raised with the calls that led there, and the place of the `spawn`.

-   **Failed.** The task ended with an error: one that its body raised or propagated, so that its `status()` is `Failed`, or an `Error` that is its result. With `fn save() -> !void`, `spawn save()` and `spawn { save()! }` are reported alike. The report of a returned error has no place where it was raised. A cancelled task has not failed.
-   **Asked.** Somebody has asked the task when `value()` gave its error, when `await` raised or returned it, or when `status()` was `Failed`. The `status()` of a task that returned its error is `Resolved`, which does not tell of it. A task of a `with_tasks` group counts as asked, since the group passes its error on.
-   **When.** At once when the task fails, if nothing holds it: for `spawn` as a statement, as the last expression of a function that returns `void`, and for `_ = spawn ...`. Otherwise when the last reference to the task is gone and the garbage collector has found that out, which may be much later, and at the latest when the program ends, also by `exit` or by an error of `main`. Each failure is reported once.
-   **Own handler.** `on_task_failure { failure => ... }` of `able.concurrency` takes these failures instead of the message: `failure.error` is the error and `failure.report` the text above. The handler gets one failure after the other, in a task of its own, and a later call of `on_task_failure` takes its place. The program waits for it before it ends, for at most five seconds. If the handler fails, its error and the failure that it was given are printed.
-   **Tests.** In `able test` a failure belongs to the test that started the task, also by way of other tasks, and makes that test fail; the message is the report.
    -   When the body of a test ends, `able test` waits for the tasks that it started, for at most one second in all. Tasks that are done cost no time. Those of the `before_each` and `after_each` hooks are waited for after the `after_each` hooks, within the same second. A failure that nobody has asked for by then counts.
    -   A task that still runs after that is left alone. If it fails later, the report on stderr names the test, `Unhandled error in a task of the test "files saves": disk full`, and the run as a whole fails (§17.2).
    -   A test that expects the failure asks for it, `task.value()`, or sets `on_task_failure`, which then holds for the tasks of this test only.

Code loaded at run time follows the same rules.

### 12.3. Tasks Are Ordinary Values

A `Future T` is a value like any other: it can be assigned, stored in fields and collections, passed, returned and captured, and none of this waits for it. Nothing turns a task into its result but `value()` and `await(task)`, which return `!T` (§12.2.3, §12.6).

```able
fn expensive(n: i32) -> i32 { n * n }

task := spawn expensive(10)
logged := spawn do { log("started") }

print("Spawned tasks...")          ## runs at once
print(task.status())               ## does not wait
result := task.value()!!           ## waits; 100
print(`Result: ${result}`)
logged.value()!!                   ## waits until the line is logged
```

-   **A task where its result is needed is a compile-time error** that names `value()`. This holds for assignment to a variable, field or element of type `T`, for arguments and returned values, for operators, for `!`, `!!` and `or`, for patterns, and for members and elements of the result.

    ```able
    n: i32 := task                 ## error: write task.value()
    task + 1                       ## error
    task or { 0 }                  ## error: write task.value() or { 0 }
    task.area()                    ## error, unless a method takes the task itself
    ```
-   **Conditions:** a task is neither `nil` nor `false`, so it would always be true. A task as a condition, as an operand of `&&` or `||`, or under prefix `!` is an error (§6.11).
-   **Comparison:** tasks have no `==`. `same(a, b)` tells whether two variables hold the same task (§14.1.5).
-   **Text:** `print(task)` and `` `${task}` `` give the text `[future]` without waiting.
-   **Failures:** the failure of a task goes to whoever asks the task: `value()` returns the error, and `task.value()!!` raises it. A failure that nobody asks for is reported on stderr (§12.2.5).

Code loaded at run time follows the same rules; where a type is known only when the code runs, the error is raised there.

### 12.4. Scheduling and Blocking

##### Scheduler fairness

Runtime schedulers are expected to provide eventual forward progress for runnable tasks, matching the behaviour of the Go runtime. Hosts that already provide pre-emptive scheduling—such as Go—inherit this property automatically and require no additional instrumentation. Cooperative implementations SHOULD emulate the same effect (for example, by yielding after bounded interpreter work or after blocking operations) so user-visible semantics remain aligned across runtimes. Implementations may offer additional test-only executors that enforce deterministic interleavings (e.g., always running the next ready task after a `future_yield()`), but those guarantees are outside the core language contract.

##### Blocking operations (host + IO)

Blocking operations MUST suspend only the calling task. Other runnable tasks
MUST continue to make progress, even when the blocked operation originates from
host extern bodies or stdlib IO/process helpers.

Cooperative runtimes MUST integrate blocking host operations with the scheduler
(e.g., suspend the current task and resume on completion, or offload the host
call to a worker thread). This guarantee applies even when blocking operations
occur in the entrypoint; runtimes MAY execute `main`/top-level evaluation as an
implicit task to preserve progress for other spawned tasks. From Able code, these calls
remain synchronous; the suspension is an implementation detail.

##### Re-entrant waits

`task.value()` may itself be called from within other spawned tasks (and even nested inside additional `value()` calls). Implementations MUST treat these operations as re-entrant:

- If the awaited task has already completed, `value()` returns immediately with the memoized result/error just as it would in top-level code.
- If the awaited task is still pending, the caller simply blocks until the awaited task resolves. Cooperative executors MUST continue to make progress by either resuming the awaited task inline (e.g., by draining the deterministic queue) or by ensuring it stays scheduled; they may not deadlock merely because the wait originated from another task.
- Pre-emptive runtimes (e.g., the Go goroutine executor) can rely on the host scheduler, but they must still guarantee that nested waits eventually unblock once the awaited task finishes.

This requirement ensures programs with nested future waits (see the shared re-entrancy fixtures) behave the same way across interpreters and targets.

### 12.5. Synchronization Primitives (Crystal-style APIs, Go semantics)

Able provides standard library types `Channel T` and `Mutex` with APIs similar to Crystal, but the semantics are aligned with Go. These types are declared in Able source and use `extern <target>` bodies plus `prelude` initialisation to call into host-provided helpers; interpreters MUST expose the required native helpers so the APIs function uniformly across targets.

#### Channel T

Typed conduit for sending values between concurrent tasks.

Construction:
```able
## Unbuffered (rendezvous)
ch: Channel i32 = Channel.new(0)

## Buffered
ch_buf: Channel String = Channel.new(64)
```

Core API:
```able
methods Channel T {
  ## Send a value. Blocks if the buffer is full (or if unbuffered until a receiver is ready).
  fn send(self: Self, value: T) -> void

  ## Receive a value. Blocks until a value is available or the channel is closed and drained.
  ## Returns nil when the channel has been closed and drained (Go's (x, ok) with ok=false).
  fn receive(self: Self) -> ?T

  ## Attempt to send without blocking. Returns true if the value was sent, false otherwise.
  fn try_send(self: Self, value: T) -> bool

  ## Attempt to receive without blocking. Returns a value if available, or nil if none/closed.
  fn try_receive(self: Self) -> ?T

  ## Close the channel. Further sends raise an error; receivers drain any buffered values, then receive() yields nil.
  fn close(self: Self) -> void

  ## Returns true if the channel has been closed.
  fn is_closed(self: Self) -> bool

  ## Receives into `target`; false once the channel is closed and drained. Unlike
  ## `receive`, it tells a nil that was sent from the end.
  fn receive_into(self: Self, target: Array T) -> bool
}
```

Semantics (Go-compatible):
-   Unbuffered channels (capacity 0) are rendezvous; send/receive both block until paired.
-   Buffered channels block send when full and block receive when empty; element order is FIFO.
-   `close()` may be called by the last sender; multiple closes raise a `ChannelClosed` (§12.7).
-   Sending on a closed channel raises a `ChannelSendOnClosed`.
-   `receive()` returns `?T` and yields `nil` when the channel is closed and drained.
-   Nil channels (uninitialized variables) block forever on send/receive; closing a nil channel raises a `ChannelNil`.
-   Cancellation is cooperative: if a suspended send/receive observes that its owning spawned task has been cancelled before progress is made, it unwinds with a cancellation error (mirroring Go’s `context` cancellation). Cancellation does **not** implicitly close the channel.
-   Happens-before and payload aliasing follow §12.1.1: a send publishes prior
    actions to the corresponding receive, but it neither copies the payload nor
    protects later accesses through aliases.

Iteration:
```able
## Channels are Iterable; iteration blocks, ending when closed and drained.
impl Iterable T for Channel T {
  fn iterator(self: Self) -> (Iterator T) {
    Iterator { gen =>
      loop {
        v = self.receive()
        if v == nil { break }
        gen.yield(v)
      }
    }
  }
}

for v in ch { print(v) } ## Ends when channel is closed and drained
```

Notes:
-   `await` (§12.6) takes channels as they are, together with tasks, timers and other channels: `await([orders, phone])`.
-   Timeouts and cancellation can be modeled using auxiliary channels or higher-level APIs. Long-running tasks should periodically check for cancellation via user-defined channels or flags; there is no implicit ambient cancellation context.
-   Implementation note: no dedicated AST nodes exist for channels or mutexes. All operations are ordinary method calls; runtimes must extend their value representations (e.g., `V10Value`) with host-backed channel/mutex variants and integrate blocking operations with the cooperative scheduler.

Shared-data guidance and patterns:

- Prefer message passing (channels) over shared mutable memory. Design APIs to
  transfer ownership by convention or pass explicitly constructed immutable
  snapshots between tasks.
- When sharing mutable values across tasks, guard all access with `Mutex` and keep critical sections minimal. Avoid holding a lock across blocking operations (e.g., channel send/receive, I/O).
- Use `with_lock` helpers to guarantee unlock on early returns/exceptions.
- Consider copy-on-write or persistent structures when contention is high.

#### Mutex

Mutual exclusion primitive to protect shared data.

Construction and API:
```able
m = Mutex.new()
m.lock()
## critical section
m.unlock()

## With helper to avoid forgetting to unlock
fn with_lock<T>(m: Mutex, f: () -> T) -> T {
  m.lock()
  result = f()
  m.unlock()
  result
}

val = with_lock(m, fn() { compute() })
```

Semantics:
-   Non-reentrant: locking a mutex already held by the current task blocks permanently. This matches Go’s `sync.Mutex`: the waiter never acquires the lock, so programs must ensure a task releases the mutex before calling `lock()` again (for example, by structuring critical sections carefully or using `with_lock` helpers).
-   No poisoning: if an exception occurs while the mutex is held, subsequent lockers proceed; ensuring state consistency is the user's responsibility.
-   Memory ordering follows §12.1.1: an unlock happens-before a later
    successful lock on the same mutex. A mutex does not own or automatically
    discover the values it protects; every task must consistently guard
    conflicting accesses to those values.

### 12.6. `await` and the `Awaitable` Protocol

`await` waits for one thing, or for the first of several. It is a function like `print`: always in scope, and a declaration of that name hides it (§7.4).

#### 12.6.1. Operands and Results

| Operand | Result | The same as |
| --- | --- | --- |
| `task: Future T` | `!T` | `task.value()` |
| `channel: Channel T` | `?T`, `nil` once it is closed and drained | `channel.receive()` |
| `arm: Awaitable T` | `T` | what `arm.commit()` returns |
| an iterable of these | the result of the element that is ready first | |

```able
await(task)!
await(orders) or { "no more orders" }

await([orders, phone, Await.sleep(2.seconds()) { => "late" }]) match {
  case text: String => print(text),          ## from `orders`, or the timer
  case number: i64 => print(number),         ## from `phone`
  case nil => print("closed")
}
```

-   **Lists:** any iterable of any length, and tasks, channels, timers and other arms may be mixed. The result type is the union of what the elements give. A list that is empty raises an `Error`: "nothing to wait for: the list is empty"; for the literal `[]` it is a compile-time error.
-   **One value is taken:** only the winner gives its value. What the other channels hold stays there, and the other tasks go on.
-   **Failures are values:** a task that failed gives its error, as `value()` does; `await` does not raise it.
-   **One before many:** an operand that can be awaited itself is awaited itself, although it is iterable: `await(c)` with `c: Channel (Future T)` gives the next task. An operand whose type is a union of one and many is a compile-time error.
-   **As a method and as a value:** `tasks.await()` is `await(tasks)` unless the operand has a method of that name (§9.4), and `tasks.map(await)` gives an array of results.
-   **`Await.default { => value }`** is an arm that wins at once when no other arm is ready. A list may have one.
-   **`Await.sleep(duration) { => value }`** is an arm that is ready after `duration`.

#### 12.6.2. Evaluation Rules

1.  Evaluate the operand once; a list is read to its end, and the arms keep its order.
2.  For every non-default arm ask whether it is ready (`is_ready()`, §12.6.3). If one or more are, choose a winner by the fairness rule (§12.6.5).
3.  If none is ready:
    - take the default arm if there is one; otherwise
    - call `register(waker)` on every arm, park the current task, and block until a waker fires. The runtime then looks again, takes the ready arm, and cancels the other registrations.
4.  The result is what the winner's `commit()` returns. If another task was faster and the winner has nothing to give any more, go on with step 2.

#### 12.6.3. `Awaitable` Interface

```able
interface Awaitable Output for SelfType {
  fn is_ready(self: Self) -> bool;
  fn register(self: Self, waker: AwaitWaker) -> AwaitRegistration;
  fn commit(self: Self) -> Output;
  fn is_default(self: Self) -> bool { false }
}
```

-   `is_ready()` is a non-blocking probe. It must not consume the underlying resource irrevocably; if the arm needs to capture data (e.g., received channel value) it stores it internally so `commit()` can read it later.
-   `register` attaches the arm to the runtime scheduler. Arms MUST call `waker.wake()` when they transition from pending to ready.
-   `AwaitRegistration` is an opaque handle the runtime uses to cancel the arm if another arm wins first.
-   `commit()` executes exactly once for the winning arm and returns the result of `await`; an arm made with a callback invokes it here. Any buffered value captured during `is_ready()` is consumed here.
-   `is_default()` returns `true` only for the default arm returned by `Await.default`; the default implementation returns `false` so other awaitables do not opt in accidentally.

A `Future T` is an `Awaitable (!T)`: a task can be kept and passed where such an arm is wanted, and it satisfies a bound `F: Awaitable (!T)`. A `Channel T` is no `Awaitable`, as several tasks may wait for the same channel; `await` makes an arm for each channel it is given.

#### 12.6.4. Examples

```able
## Serves whichever shop calls first, until all have closed.
open := shops
while open.len() > 0 {
  await(open.map { shop => shop.orders }) match {
    case order: Order => serve(order),
    case nil => open = open.filter { shop => !shop.orders.is_closed() }
  }
}

## The first answer wins; the other tasks are then not needed.
answers := mirrors.map { mirror => spawn { download(mirror) } }
page := await(answers)!
for task in answers { task.cancel() }
```

#### 12.6.5. Fairness & Cancellation

-   **Fair selection:** When multiple arms become ready, runtimes must choose fairly so no arm is starved by source order (shuffle, rotating cursor, etc.).
-   **Blocking:** Only the winning arm’s operation commits; others remain pending for later calls of `await`.
-   **Cancellation:** If the enclosing spawned task is cancelled while blocked, runtimes must wake the awaiting task and propagate the same cancellation error used by other blocking primitives.

### 12.7. Channel and Mutex Error Types

Standardized error structs:

- `ChannelClosed`: Raised by closing a closed channel, and by APIs that treat closure as exceptional (e.g., strict receive helpers).
- `ChannelNil`: Raised when attempting to operate on a `nil` channel reference.
- `ChannelSendOnClosed`: Raised immediately when sending on a closed channel (also by an arm of `await`).
- `ChannelTimeout`: Raised by helper APIs that implement deadlines/timeouts.
- `MutexUnlocked`: Raised when `unlock()` is called on an unlocked mutex.
- `MutexPoisoned`: Reserved for future poisoned-mutex semantics when a task panics while holding the lock.

Implementations must convert host-language panics/exceptions into these error values before surfacing them to Able code.

## 13. Packages and Modules

Packages form a tree of namespaces rooted at the name of the library, and the hierarchy follows the directory structure of the source files within the library.

### 13.1. Package Naming and Structure

*   **Root Package Name**: Every package has a root package name, defined by the `name` field in the `package.yml` file located in the package's root directory.
    -   It is one plain name of letters, digits, `_` and `-` that does not start with a digit and is not a reserved word. A dot in it is an error: dots separate the parts of a package name, so a project is called `shop_tools` and not `shop.tools`. The keys under `dependencies` are such names too.
*   **Unqualified Names**: All individual package name segments (directory names, names declared with `package`) must be valid identifiers.
*   **Qualified Names**: Package paths are composed of segments delimited by periods (`.`), e.g., `root_package.sub_dir.module_name`.
*   **Types of one name**: a type belongs to the package that declares it. `map.Point` and `score.Point` are two types, each with its own methods and implementations; `map.Point | score.Point` has both as members.
*   **Directory Mapping**: Directory names containing source files are part of the package path. Hyphens (`-`) in directory names are treated as underscores (`_`) when used in the package path. Example: A directory `my-utils` becomes `my_utils` in the package path.
    -   Imports use the mapped identifier form. For a directory `my-utils`, write `import my_utils;` (not `import my-pkg;`).
*   **Source directory**: when a directory `src` lies beside `package.yml`, package names start in it: `src/store/item.able` belongs to `inventory.store`, just as `store/item.able` does in a project without `src`. Only that directory is left out of names; a `src` further down (`tools/src`) is a segment like any other, and so is one without a `package.yml` beside it.
    -   Files outside `src` keep their names from the project's root: `tests/store.test.able` belongs to `inventory.tests`.
    -   A package has its files either inside `src` or outside it. `store/` together with `src/store/`, or a `main.able` beside `package.yml` together with files directly in `src`, is a compile-time error that names both files.

    ```
    inventory/
    ├── package.yml          (name: inventory)
    ├── src/
    │   ├── main.able        inventory
    │   └── store/
    │       └── item.able    inventory.store
    └── tests/
        └── store.test.able  inventory.tests
    ```

### 13.2. Package Declaration in Source Files

*   **Single-segment declaration**: `package` accepts exactly one identifier segment (e.g., `package math;`). Qualified names such as `package util.math;` or any use of `::` are invalid; nested packages must be expressed via directories.
*   **Directory prefix always included**: The directory path of the file (relative to the package root, or to its source directory `src` (§13.1), after hyphens are normalized to underscores) always prefixes the package path. A package declaration appends one additional segment; it never skips or replaces the directory-derived prefix.
*   **Optional Declaration**: A source file can optionally declare which sub-package its contents belong to using `package <unqualified-name>;`.
*   **Implicit vs. explicit package**:
    *   If a file `src/foo/bar.able` contains `package my_bar;`, and the root package name is `my_pkg`, its fully qualified package is `my_pkg.foo.my_bar`.
    *   If a file `src/foo/baz.able` has *no* `package` declaration, its fully qualified package is determined by its directory path relative to the root: `my_pkg.foo`.
    *   If a file `src/foo/qux.able` declares `package root;`, its fully qualified package is `my_pkg.foo.root` (the `foo` directory still contributes to the package path).
*   **Multiple Files**: Multiple files can contribute to the same fully qualified package name, either by residing in the same directory (without `package` declarations) or by declaring the same package name within different directories.

#### Example

Assume a package root `/home/david/projects/greet` with `package.yml` specifying `name: hello_world`.

```
/home/david/projects/greet/
├── package.yml         (name: hello_world)
├── foo.able            (no package declaration)
├── bar.able            (contains: package bar;)
├── utils/
│   ├── helpers.able    (no package declaration)
│   └── formatters.able (contains: package fmt;)
└── my-data/
    └── models.able     (contains: package data_models;)

```

This structure defines the following packages:

*   `hello_world`: Contains definitions from `foo.able`.
*   `hello_world.bar`: Contains definitions from `bar.able`.
*   `hello_world.utils`: Contains definitions from `utils/helpers.able`.
*   `hello_world.utils.fmt`: Contains definitions from `utils/formatters.able`.
*   `hello_world.my_data.data_models`: Contains definitions from `my-data/models.able`. (Note `my-data` -> `my_data`).

### 13.3. Package Configuration (`package.yml`)

A single file, `package.yml`, defines a project's build configuration, dependencies, package metadata, etc. The directory containing `package.yml` is the root of the library.

```yaml
name: hello_world
version: 1.0.0
license: MIT

authors:
- David <david@conquerthelawn.com>

dependencies:
  collections:
    github: davidkellis/able-collections
    version: ~>0.16.0 ## Example version constraint
```

Every key but `name` is optional. An unknown key is an error that names it.

| Key | Meaning |
| --- | --- |
| `name` | The name of the root package. |
| `version`, `license`, `authors` | Facts about the package. |
| `targets` | Programs by name: `count: tools/count.able`. `able run count` and `able build count` mean that file, and the first target is the one meant without a name. A project needs none: every package with a public `fn main` is a program under its package name. |
| `dependencies` | The packages that this one needs, each under the name it is imported by. |
| `dev_dependencies` | The same, for tests only: test files (`*.test.able`, `*.spec.able`) and files under the directory `tests` may import them, and the packages that depend on this one do not get them. |

A dependency is a version constraint (`collections: ~>0.16.0`) or a mapping that says where the package is:

| Key | Meaning |
| --- | --- |
| `version` | The versions that fit. |
| `github` | A repository `owner/name` on GitHub. |
| `git` | The URL of any other Git repository. Not together with `github`. |
| `tag`, `branch`, `rev` | The tag, branch or commit to take from the repository. Without one, `version` chooses among its tags. |
| `path` | A directory, relative to `package.yml`, for packages that are developed together. It may be a directory of the project itself, such as `lib/money`. |

*   **The key is the name.** A dependency is imported by its key in `dependencies`, whatever name its own `package.yml` gives it: with `shapes: {github: someone/able-shapes}`, `import shapes`. In its own files the package keeps its own name, and two packages may use different keys for one dependency. A key cannot be the name of the project itself.
*   **What is imported is listed.** A file may import packages of its own project, the standard library (`able`) and the packages listed in the `package.yml` of its own package, `dev_dependencies` in test files only. Any other import is a compile-time error, also when the package is there because another dependency needs it: `main.able:2:1 colors is not listed in package.yml; add it under dependencies`. A program then does not break when a dependency stops using a package. The rule holds for the files of each dependency and its own `package.yml`. A program without a `package.yml` has no dependencies.
*   **A directory with its own `package.yml`** is a package root of its own. Its files do not belong to the project around it, which can use them as a dependency by `path` only.
*   **One version.** A program has one version of each package. When two packages ask for the same one, its version has to satisfy both; if none does, that is an error that names them.

**Lockfile.** `able deps install` and the commands below choose a version of each dependency, and of what the dependencies need, and record the choice in `package.lock` beside `package.yml`. The file belongs under version control. It means the same on every machine: a `path` is relative to it, and it holds no time, no place of a package cache and nothing about the standard library or the kernel in use. A `branch` is recorded as the commit it was at; `able deps update` takes newer versions and commits.

`able run`, `check`, `build` and `test` compare the lockfile with `package.yml` first:

*   If the locked versions still satisfy it, they are used, also when newer ones exist, and the file stays as it is.
*   Otherwise, and when there is no lockfile, the dependencies are resolved again, what still fits stays, and the file is written. One line on standard error says so and why.
*   With `--locked` the second case is an error, which names `able deps install`. That is for automatic builds, which should use what was tested. For `able run`, the option stands before the program.

Locked packages that are missing from the cache are fetched in either case.

### 13.4. Importing Packages (`import`)

The `import` statement makes identifiers from other packages available in the current scope.

*   **Syntax Forms**:
    *   Package import: `import io;` (makes `io.puts` etc. available)
    *   Wildcard import: `import io.*;` (brings all public identifiers from `io` into scope - use with caution)
    *   Selective import: `import io.{puts, gets, SomeType};` (brings specific identifiers into scope)
    *   Renamed package import: `import internationalization::i18n;` (imports package under alias)
    *   Renamed selective import: `import io.{puts::print_line, gets};` (imports specific items with optional renames)
    *   `::` in imports is the rename operator only; package traversal continues to use dot (`.`). Outside imports and struct patterns, `::` has no meaning.
*   **Scope**: Imports can occur at the top level of a file (package scope) or within any local scope (e.g., inside a function).
*   **No circles**: packages may not import each other, directly or through others, as it would be unclear which one starts first. The compile-time error lists the circle: `import cycle: app.a -> app.b -> app.a`. Move what both need to a third package.
*   **Binding Semantics**: Importing an identifier creates a new binding in the current scope. This binding refers to the same underlying definition (function, type, etc.) as the original identifier in the imported package.
*   **Own names and selective imports win over wildcard imports**: a name that the package declares at package level, or that a selective import binds, takes precedence over the same name from `import pkg.*`, so a name added to a library does not break the packages that use it. The library's definition stays reachable as `pkg.name` through a package import, and methods are not affected (§9.4). A selective import is a request for that very name: declaring it as well is a compile-time error.
    ```able
    import able.spec.*                             ## has a `describe` too
    fn describe(s: String) -> String { `my ${s}` } ## `describe` means this one
    ```
*   **Two wildcard imports may bring the same name.** If it means different definitions, neither import binds it, and only a use of it is an error; the message names both packages. Types, interfaces and package variables follow the same rule as functions.
    ```able
    import demo.red.*         ## both packages have a `paint`,
    import demo.blue.*        ## and nothing is wrong until it is used
    paint()                   ## error: 'paint' comes from the wildcard imports of demo.blue and demo.red

    import demo.red.*
    import demo.blue.{paint}  ## says which one: `paint` is the one of demo.blue
    ```
    In a block, an import binds its names from there to the end of the block, over the names of the surrounding scopes; there too a wildcard import leaves alone the names that the block itself has declared or imported by name.
*   **Qualified Access Is First-Class**: A package alias binding supports member access (`pkg.name`) that yields the exported runtime value. The resulting value can be passed around like any other value (e.g., `iter.map(pkg.to_ascii_lower)` or `fn f = pkg.some_helper`). Type aliases remain type-only and do not introduce runtime values.
*   **Imports do not re-export**: names a package imports (selectively or by wildcard) are bindings in that package only. Another package that imports it sees them only if it `export`s them (`export Box`, `export * from pkg`).
*   **Bundles**: a package may consist of `export * from` statements only. One import of it stands for an import of each of those packages: their methods and implementations are visible, and their public names are names of the bundle. The standard library's bundle for everyday code is `able.std`:
    ```able
    import able.std                       ## methods of String, Array, HashMap, numbers, ...
    import able.std.{HashSet}             ## a type, by its name
    words := "a b".split(" ")
    ```
    -   Two packages of a bundle may export functions of one name from `methods` blocks of different types (`map` of `Array` and of `String`). They stay one overloaded name, as they are inside one package (§7.7), and so they are when two wildcard imports bring them.
    -   Any other name that two packages export with different definitions is a compile-time error at the second `export`.
*   **Re-exports preserve identity**:
    -   Selective or wildcard imports that are immediately re-exported (e.g., `import able.kernel.{Array}; export Array;` or `export * from able.kernel;`) do **not** create a new type. They bind the same nominal definition to an additional package path.
    -   Method or `impl` blocks declared for a re-exported struct/union/interface extend that original nominal type. Once the exporting package is imported (in any form), those methods become available through method-call syntax on all values of that type, regardless of where the value was constructed (§9.4).
    -   The only way to get a distinct nominal type is to declare a new `struct/union/interface` with its own name. Aliases (§4.7) and re-exports never introduce a fresh nominal type.
*   **Aliases extend the underlying type (even when the alias is private)**:
    -   `type Alias = Target` never introduces a new nominal type. Any `methods Alias { ... }` or `impl Interface for Alias` attaches to `Target`.
    -   The alias binding itself follows normal visibility rules; a private alias cannot be imported. However, public methods/impls defined for that alias are exported and become available to all packages that import the defining package (directly or through a re-exporting package that depends on it). Consumers do **not** need the alias binding to call those methods; importing the package is enough.
    -   Method/impl visibility is determined by the method/impl declaration's own `private` flag, not by the alias binding's visibility.
    -   Alias chains must be fully expanded to the canonical underlying type before method-set/impl lookup and dispatch.
    -   This applies to all packages, not just `able.kernel`: a package that wraps `foo.Bar` with `type Baz = foo.Bar` can add methods on `Baz`, and those methods extend `foo.Bar` for any client that imports the wrapper package.
    -   Implementations and method sets must be keyed by the canonical underlying type so that alias visibility does not gate method availability. The only way to obtain a distinct nominal type is to declare a fresh `struct/union/interface`.
    -   If multiple visible method sets attach the same method signature to the same canonical type, the call is ambiguous. Distinct signatures participate in overload resolution per §7.7; `impl` selection still follows §10.2.5.

#### Dynamic Imports (`dynimport`)

The `dynimport` statement binds identifiers from dynamically defined packages (created or extended at runtime via dynamic metaprogramming). It is resolved at runtime in the interpreter and is always available in Able builds that include the interpreter.

*   **Syntax Forms**:
    *   Package import: `dynimport foo;`
    *   Selective import: `dynimport foo.{Point, do_something};`
    *   Renamed import: `dynimport foo::f;`
*   **Resolution**:
    *   Looks up a dynamic package object via `dyn.package("foo")` and binds requested names from its current dynamic namespace.
    *   Fails at runtime with `Error` if the package or names do not exist: inside a function or block when the import runs, at package level where the name is first used (§6.10).
*   **Scope**: May appear at top level or in local scopes of interpreted execution.
*   **Interoperability**: Dynamic imports can coexist with static imports; identical names follow normal shadowing rules (innermost wins).
*   **The same package imported both ways**: `import counter` and `dynimport counter` give two copies of the package's variables, each with its own start-up, since loaded code may be redefined while the program runs. The types are the same: a `counter.Mark` made by one is a `counter.Mark` for the other.

### 13.5. Visibility and Exports (`private`)

*   **Default**: All identifiers defined at the top level (package scope) are public and exported by default.
*   **`private` Keyword**: Prefixing a top-level definition with `private` restricts its visibility to the current package only. Private identifiers cannot be imported or accessed directly from other packages.
*   **Where declarations stand:** types (`struct`, `union`, `interface`, `type`), implementations and `methods` blocks are declared at package level only. Inside a function, a lambda (a test example too) or any other block they are a compile-time error.
*   **Implementations Visibility:**
    -   `impl` and `derive` (§10.2.6) are top-level definitions and follow the same visibility rules as other top-level items.
        *   Default: public (exported).
        *   `private impl ...`: Visible only within the defining package.
    -   Import-scoped resolution: An unnamed implementation is used in a module, for method calls, bounds, operators, conversions to an interface type and every other purpose, only if it is **in scope** there:
        *   the module's own package declares it; or
        *   the module imports a package that provides it, by any import form (also `import pkg`, and for the rest of its block an import inside a block). A package provides the public implementations it declares, those of the packages it re-exports whole (`export * from pkg`), and, for a type it re-exports by name or through a public alias, those that its own imports provide (§13.4); or
        *   it is declared **at home**: its package also declares the interface, or a struct, union or interface that the target names. For `impl Display for Box Money` the homes are the packages of `Display`, `Box` and `Money`. Type arguments of the interface do not count, nor do bounds, so a blanket `impl<T: Named> Show for T` is at home only with `Show`. The implementations of `able.kernel` are always in scope. A module sees an implementation at home only if the package of the interface is its own or one of its direct or indirect dependencies: an interface that a program declares does not change method lookup in the libraries it uses.
    -   No fallback: an implementation that is merely loaded, because some other package imports it, is not used. The error at the use says that the type does not implement the interface here and names the packages whose import would provide it. A dependency therefore never chooses an implementation for the packages that use it.
    -   Generic code: a function's body uses the implementations chosen at the call that satisfied its bounds (§10.3.5), whatever its own package imports. Values that captured an implementation keep it (§10.3.4, §10.3.6).
    -   Interface-typed values (dynamic dispatch) carry their implementation dictionary. If a package constructs a value of type `Interface` using a visible `impl` and returns it, consumers can call interface methods on that value even if the `impl` is not in scope in the consumer package.
    -   Unnamed coherence (per package scope): A package declares at most one unnamed (default) `impl` for a pair `(Interface, TargetType)`; a second one is a compile-time error. Packages that a module imports may each have one. That is no error by itself, as with a name that two wildcard imports bring (§13.4): each of those packages uses its own. Where the module needs an implementation for the pair, for a method call, an operator, a bound or a conversion to the interface type, more than one in scope, those at home included, is a compile-time error that lists them, unless one is more specific (see below) or a `using` designation hides the others (§10.3.5).
    -   Named implementations are chosen only explicitly: in function position (§10.3.3), by a `using` clause, or by a `using` designation (§10.3.5). A designation is local to its scope; it is not exported and binds no name. Named implementations follow the same visibility/import rules as other top-level items. Named impl identifiers must be unique within the importing scope; if collisions occur, use selective import with renaming (`import pkg.{ImplName::Alias}`).
    -   No orphan restriction: Packages may define `impl Interface for TargetType` even if they do not own the interface or the type. Which implementation is used is determined by what impls are in scope in the using package (via its imports) and by its `using` clauses and designations (§10.3.5), except that values keep the implementations captured where they were built (§10.3.4, §10.3.6).

    -   Specificity with multiple visible impls: If more than one unnamed `impl` is visible for the same `(Interface, TargetType)`, and one is strictly more specific (§10.2.5), the more specific one is chosen; otherwise, ambiguity is a compile-time error. Use imports to hide the undesired impl or call explicitly via a named implementation.

```able
## In package 'my_pkg'

foo = "bar" ## Public

private baz = "qux" ## Private to my_pkg

fn public_func() { ... }

private fn helper() { ... } ## Private to my_pkg

## Visibility examples

## Private concrete type and private impl; export only the interface view
private struct Hidden { value: i32 }
private impl Display for Hidden { fn to_string(self: Self) -> String { `${self.value}` } }

fn make_display() -> Display { Hidden { value: 42 } }

## In another package, resolution via imports
## import my_pkg
## d = my_pkg.make_display()
## print(d.to_string())        ## OK: dynamic dispatch works; impl dictionary came with 'd'
## h = my_pkg.Hidden { value: 7 } ## ERROR: 'Hidden' is private
##
## Competing third-party impls are isolated by imports
## If two packages provide different default impls for the same (Interface, Type),
## each consuming package chooses which one to import; only imported impls participate.
## import shop.money.{Money}
## import shop.us              ## impl Display for Money: "$5"
## import shop.report.{line}   ## itself imports shop.eu: "5 EUR"
## print(money.to_string())    ## "$5"; without `import shop.us`, an error naming it
## print(line(money))          ## "5 EUR": shop.report chose for its own code
```

Typing and dynamic imports:

- Names brought in via `dynimport` are late-bound and not statically typed. In statically compiled code, they can be:
  - Called dynamically (raising an Error at runtime if shape/arity is incompatible), or
  - Adapted to interface types explicitly via `dyn.as_interface(value, Interface)` to cross into statically typed APIs.
- Using `dynimport`ed values directly in static type positions (e.g., as a parameter with a specific static type) is not permitted unless adapted as above.
- A `dynimport` in a function or block needs its names when it runs and raises an `Error` there if one is missing or private (§6.10). One at package level runs before the program can define a package, also when the package is on disk: its names are looked up where they are used, and the use raises the `Error`.
- The names that a package exports from another one (§13.4, `export`) are imported like its own.

### 13.6. Standard Library Packaging (`able.*`)

-   Able distributes an Able-authored **kernel** bundle versioned with the toolchain. The kernel lives under `<tool-root>/kernel/src` (or an equivalent embedded extraction cache) and is automatically injected ahead of workspace code to surface host bridges (scheduler/channel/mutex/string/hasher shims).
-   The standard library is a normal package named `able`, but its canonical source is an external git repository managed by the dependency resolver. Tooling installs/caches it under `$ABLE_HOME/pkg/src/able/<version>/src` (for example via `able setup`) and resolves it through the normal lockfile + search-path model.
-   When a manifest does not declare an explicit `able` dependency, tooling injects an implicit stdlib dependency pinned to the toolchain stdlib version and resolves the canonical git tag `v<toolchain-stdlib-version>` (not a floating branch). `able setup` and first-run auto-install use the same pin.
-   **A missing library:** when no stdlib is selected (§13.6.3) and none is installed, every command that needs it installs it. In a terminal it asks first, `The standard library isn't installed. Install it now? [Y/n]`; Enter means yes, and the command goes on once it is installed. Without a terminal it is installed unasked, and one line on standard error says so. If the answer is no or the installation fails, for example without a network, the command ends with an error that names `able setup`. A program never runs without the library.
-   `import able.*` always resolves against whichever canonical `able` root the loader selects. User code MUST NOT publish an `able` namespace; any root whose manifest declares `name: able` is treated as stdlib, not ordinary user code. Distinct visible `able` roots are never silently shadowed and never merged.
-   Global resolver overrides map canonical git URLs to local package roots (persisted under `$ABLE_HOME/overrides.yml`; CLI surface: `able override add/remove/list`). Overrides are intended for development/testing and apply before remote fetch for matching git dependencies.
-   Lockfiles do not record the stdlib (§13.3): which one is used follows from the toolchain, the constraint for `able` in `package.yml` if there is one, and the machine (§13.6.3). A manifest that names a `path` or `git` source for `able` is the exception. Override-backed stdlib resolutions may intentionally diverge from the toolchain pin and are treated as explicit local-development opt-ins.
-   Tooling treats resolved kernel/stdlib roots as read-only inputs at runtime. Local edits rely on dependency resolution controls (lockfile pin, global override, or `ABLE_MODULE_PATHS` search roots).

#### 13.6.1. Candidate `able` roots and canonicalization

For stdlib resolution, a **candidate `able` root** is any discovered package root whose `package.yml` declares:

```yaml
name: able
```

The implementation MUST canonicalize each candidate before comparing or selecting roots. Canonicalization is path-based and is intended to collapse trivial duplicate spellings of the same physical stdlib checkout.

A candidate root canonicalizes as follows:

1.  Convert the discovered root to an absolute normalized path.
2.  If the package directory has a `src` subdirectory and the discovered root is the package directory rather than the source directory, canonicalize to `<package-root>/src`.
3.  If the discovered root is already the source directory, keep that directory.
4.  If the implementation has a stronger filesystem-identity normalization step available (for example symlink resolution), it MAY apply it, provided it does so consistently across all candidate roots in the invocation.

Two candidate `able` roots are considered the **same root** only if they canonicalize to the same final source directory. Otherwise they are **distinct roots**.

This means the following spellings are treated as the same root when they ultimately refer to the same source directory:

-   relative vs. absolute spellings of the same path
-   `<stdlib-root>` vs. `<stdlib-root>/src` when that `src` directory is the package source root
-   duplicate path-list entries that normalize to the same directory

#### 13.6.2. Source classes

Every visible candidate `able` root belongs to one source class for selection and diagnostics:

-   **`lockfile`**: a stdlib root selected by manifest/lockfile dependency resolution
-   **`override`**: a root selected by the global override entry for the canonical stdlib git URL (persisted under `$ABLE_HOME/overrides.yml`)
-   **`env`**: a root discovered through `ABLE_MODULE_PATHS` or `ABLE_PATH`
-   **`cache`**: a canonical installed stdlib under `$ABLE_HOME/pkg/src/able/<version>/src`
-   **`workspace`**: a workspace/current-directory/explicitly-provided root that declares `name: able`

`workspace` roots are not normal user packages. Because `able` is reserved, they participate only as stdlib candidates and collision sources.

An override entry for the canonical stdlib git URL is an explicit instruction of the form “for the stdlib dependency, use this local package root instead of the fetched or cached canonical install.” It is therefore stronger than generic environment search-path injection.

An `env` candidate from `ABLE_MODULE_PATHS` or `ABLE_PATH` is weaker and more ambient. It means “this root is visible to package discovery.” If such a root declares `name: able`, it is offering a stdlib root, but it is not automatically allowed to replace a stronger stdlib decision.

#### 13.6.3. Canonical stdlib root selection

Each invocation of `able run`, `able check`, `able test`, compiled entrypoints, fixtures, or other tooling that resolves imports MUST select exactly one **canonical `able` root**.

All `import able.*` resolution for that invocation binds to the selected canonical root. Stdlib selection is therefore a single-root choice, not an ordinary path-order shadowing rule.

Selection is deterministic and uses the following precedence.

For **manifest-based** runs (that is, runs whose entry resolution is governed by a manifest/lockfile):

1.  If a lockfile-selected `able` root is present, select it.
2.  Otherwise, if a global override for the canonical stdlib git URL is present, select that override root.
3.  Otherwise, if exactly one `env` candidate `able` root is visible through `ABLE_MODULE_PATHS` / `ABLE_PATH`, select it.
4.  Otherwise, if a cached canonical installed stdlib is present under `$ABLE_HOME/pkg/src/able/<version>/src`, select it.
5.  Otherwise, install it (§13.6); if that fails, report an error: no stdlib root is available.

For **ad hoc / no-manifest** runs:

1.  If a global override for the canonical stdlib git URL is present, select that override root.
2.  Otherwise, if exactly one `env` candidate `able` root is visible through `ABLE_MODULE_PATHS` / `ABLE_PATH`, select it.
3.  Otherwise, if a cached canonical installed stdlib is present under `$ABLE_HOME/pkg/src/able/<version>/src`, select it.
4.  Otherwise, install it (§13.6); if that fails, report an error: no stdlib root is available.

This precedence exists to preserve reproducibility:

-   manifest + lockfile selection is project-local and wins for manifest-based runs
-   override selection is an explicit machine-local stdlib-development opt-in
-   environment path injection remains available for ad hoc runs, fixtures, and local experiments, but does not silently overturn a stronger stdlib decision
-   cached canonical installs remain the final fallback when no stronger source has chosen the stdlib

#### 13.6.4. Collision semantics

After selecting the canonical `able` root, the implementation MUST check for other visible candidate `able` roots.

If any other **distinct** candidate `able` root remains visible, the invocation MUST fail with a stdlib collision error.

The implementation MUST NOT:

-   silently shadow one `able` root with another based on search-path order
-   merge files from multiple distinct `able` roots into a single assembled stdlib
-   treat ambient `ABLE_MODULE_PATHS` order as authoritative for choosing the stdlib

The implementation MAY allow duplicate visibility of the same canonicalized root. For example, the following are valid if both spellings canonicalize to the same final source directory:

-   an override root visible both through `$ABLE_HOME/overrides.yml` and `ABLE_MODULE_PATHS`
-   a cached install referenced through different equivalent path spellings
-   `<stdlib-root>` and `<stdlib-root>/src`

The following are errors:

-   a manifest lockfile selects stdlib root **A**, but `ABLE_MODULE_PATHS` exposes a distinct stdlib root **B**
-   a global override selects stdlib root **A**, but cache discovery or env discovery exposes a distinct stdlib root **B**
-   `ABLE_MODULE_PATHS` / `ABLE_PATH` expose two distinct visible `name: able` roots
-   a workspace or explicit user-supplied package root declares `name: able` while a different canonical stdlib root is also visible

The reason for this strictness is that the stdlib is part of the language contract. Allowing two distinct `able` roots to coexist would make interface availability, package contents, and even core language-backed library behavior depend on accidental path ordering.

#### 13.6.5. Required diagnostics

A stdlib collision diagnostic MUST identify:

-   the selected canonical root
-   the conflicting distinct root or roots
-   the source class of each root (`lockfile`, `override`, `env`, `cache`, or `workspace`)

The diagnostic SHOULD make clear whether the conflict arose because:

-   a stronger source selected one root and a weaker source exposed another
-   multiple environment-provided `name: able` roots were visible simultaneously
-   a workspace root illegally attempted to claim the reserved `able` namespace

Implementations SHOULD report concrete canonicalized source paths so the user can remove the ambiguity directly.

### 13.7. Module Search Paths & Environment Overrides

`able run`/`able check` build a search order for package discovery before loading any modules. The combined list (duplicates removed) is constructed as follows:

1.  The directory containing the entry manifest plus every ancestor discovered by walking up from the entry file until a `package.yml` is found (see §13.1–§13.4). This is the *workspace root* and is always first.
2.  The current working directory and any explicit paths passed on the CLI (reserved for future flags) so ad-hoc scripts can import sibling files without manifests.
3.  Entries from `ABLE_PATH` (OS path list). This predates `ABLE_MODULE_PATHS` and is kept for backward compatibility.
4.  Entries from `ABLE_MODULE_PATHS` (also an OS path list). This is the preferred knob for injecting additional package roots—fixtures, local dependency mirrors, dynamic package sandboxes, etc. Both interpreters honor it for static imports *and* `dynimport`.
5.  Canonical stdlib + kernel roots selected by resolver/tooling:
    - the single canonical `able` root selected under §13.6,
    - cached canonical installs under `$ABLE_HOME/pkg/src/...`,
    - resolver-selected roots from lockfile sources,
    - kernel roots discovered from tool installation paths or embedded-kernel extraction.

Each search root is normalised to an absolute directory, verified to exist, and assigned a root package name. If a `package.yml` is present, its `name` field (after sanitising hyphen → underscore) becomes the root segment; otherwise the directory name is used. A root and its own source directory `src` (§13.1) are one root, whichever is listed. All `.able` files under the root participate in package assembly, and `package` statements inside those files may append further segments. For package paths other than `able.*`, if the same package path appears in multiple roots, the loader reports a collision rather than silently shadowing one with another. `able.*` is resolved through the canonical-root selection rule in §13.6 rather than by generic root-order competition.

`dynimport` uses the same ordered search list. At runtime it scans each root for the requested package path, falling back to later roots when a module is absent. For `able.*`, `dynimport` follows the same canonical stdlib-root rule as static imports and MUST NOT select a distinct stdlib root merely because it appears later or earlier in the generic search list. This makes it possible to host production packages under the workspace root while letting tests or REPL sessions inject overrides via `ABLE_MODULE_PATHS=/tmp/able-overrides` without changing the selected stdlib accidentally.

A program made by `able build` finds packages at run time among those that it was built with: the packages of its project, its dependencies and its library. It carries them, so their sources need not be there, and it looks neither in the current directory nor in the place of the original sources. Entries of `ABLE_PATH` and `ABLE_MODULE_PATHS` can add roots whose names the program does not have.

## 14. Standard Library Protocols

This section defines the language-visible protocols used by core syntax and
runtime behavior. The canonical implementation is the external `able-stdlib`
package: `able.core.interfaces` supplies the callable, indexing, and error
protocols and re-exports the kernel's operator, `Numeric`, comparison and
hashing protocols, while `able.core.iteration` supplies iteration and range.
The kernel supplies the primitive implementations named below. A conforming
stdlib must expose these signatures and semantics; it may add APIs without
changing the protocol contracts here.

Editorial note on built-ins vs. stdlib:

- Aside from primitives (`i*`, `u*`, `f*`, `bool`, `char`, `nil`, `void`), core collection/concurrency types used in this spec (e.g., `String`, `Array T`, `HashMap K V`, `Channel T`, `Mutex`, `Range`, plus interfaces like `Map K V`) are defined in the standard library. Syntactic constructs that reference them (array literals/patterns, indexing, ranges `..`/`...`) rely on those stdlib interfaces being in scope (e.g., `Index`, `Iterable`, `Range`). Implementations MUST provide a canonical stdlib that satisfies these expectations for the syntax to be usable. The kernel library is bundled with the toolchain/runtime; the stdlib is resolved as a normal dependency (defaulting to the canonical cached/installable `able` package when unspecified).

### 14.1. Language-Supported Interface Catalogue

The following interfaces enable core syntax/semantics. A type participates in a feature by implementing the corresponding interface(s) and ensuring the implementations are in scope at the call site.

#### 14.1.1. Indexing (`Index` / `IndexMut`)

```able
interface Index Key Value for Self {
  ## Return the element at `key`, or IndexError (or subtype) if out of range.
  ## Calls return an Error on failure so callers can propagate via `!` or inspect directly.
  fn get(self: Self, key: Key) -> !Value
}

interface IndexMut Key Value for Self {
  ## Write `value` at `key`, or return IndexError if out of range.
  ## Calls return an Error on failure so callers can propagate via `!` or inspect directly.
  fn set(self: Self, key: Key, value: Value) -> !void
}
```

-   `receiver[key]` desugars to `receiver.Index.get(key)` and returns `!Value`.
-   `receiver[key] = value` requires both `Index` + `IndexMut` and uses `receiver.IndexMut.set(key, value)` to perform the write. The method still returns `!void`; the assignment expression returns the RHS value passed to the setter on success, or the setter's `Error` on failure. Its result is therefore `!Value`. A direct call to `set` continues to return `!void`. Any conversion required for `Value` is completed before evaluating the receiver or key. In dynamic code, where `Value` is known only from the receiver, the conversion happens after the receiver and before the key. The RHS, receiver, and key are each evaluated once, in that order (§5.3.1); the assignment does not call `get` to read the value back.
-   For `receiver[key] OP= value`, evaluate the receiver and the key once, in that order, then call `Index.get` (§5.3.1). If the getter returns an `Error`, return that same Error without evaluating `value`, applying the operator or calling `set`. Otherwise evaluate `value`, compute the new value with the corresponding operator and call `IndexMut.set` once. Return the computed value on setter success, or the setter's Error on failure. Operator exceptions retain their ordinary raising behavior.
-   An indexed assignment, plain or compound, whose value is not used raises the error of the setter, or of the getter for `OP=`. A failed write is a mistake in the program far more often than an expected outcome, and a dropped error would hide it. It is raised as by `raise`: `rescue` catches it, and in a task it fails that task. The value is not used when the assignment is a statement in the middle of a body, in a loop body, or at the end of a body that returns `void`; §4.1.7 says what happens at the end of a `-> !void` function. To handle the error as a value, use the assignment as one: `(xs[i] = v) or { e => ... }`, `(xs[i] = v)!`.
    ```able
    fn fill(xs: Array i64) -> void { xs[0] = 7 }     ## fill([]) raises IndexError
    ok := (xs[9] = 7) or { _ => 0 }                  ## the error as a value
    ```
-   Implementations should surface `IndexError` (or a subtype implementing `Error`) when `key` is invalid so callers can propagate or inspect it.

In statically checked code, indexing retains its `!Value` type; it does not
implicitly select the successful `Value` alternative. Before accessing a field,
calling a method, invoking a callable, or applying an operator that requires
`Value`, the caller must handle, propagate, or narrow the possible `Error`
(§11.2). For example, use `(people[0] or { err => raise err }).name` when `name`
belongs to the element type. Storing, returning, or inspecting the entire
indexed result does not require unwrapping it. Code executing in the
dynamic realm retains the runtime checks specified in §6.10.

Example:

```able
struct Foo { items: Array i64 }

impl Index i64 i64 for Foo {
  fn get(self: Self, idx: i64) -> !i64 { self.items[idx] }
}

impl IndexMut i64 i64 for Foo {
  fn set(self: Self, idx: i64, value: i64) -> !void {
    self.items.set(idx, value)!
    void
  }
}

foo := Foo { items: [10, 20, 30] }
value = foo[1]        ## -> 20
foo[2] = 40           ## Mutates foo.items[2]
assigned := (foo[2] = 41)  ## -> 41 on success, or Error on failure
```

#### 14.1.2. Iteration (`Iterator` / `Iterable`)

```able
struct IteratorEnd;

interface Iterator T for Self {
  fn next(self: Self) -> T | IteratorEnd;
  fn close(self: Self) -> void {}
}

interface Iterable T for Self {
  fn each(self: Self, visit: T -> void) -> void { ... }
  fn iterator(self: Self) -> (Iterator T) { ... }
  fn lazy(self: Self) -> (Iterator T) { self.iterator() }
  fn fold<B>(self: Self, initial: B, f: (B, T) -> B) -> B { ... }
  fn collect<C>(self: Self) -> C where C: Default + Extend T { ... }
  fn sum(self: Self) -> T where T: Numeric { self.fold(T.zero()) { total, x => total + x } }
  fn product(self: Self) -> T where T: Numeric { self.fold(T.one()) { total, x => total * x } }
  fn map<U>(self: Self, f: T -> U) -> Array U { ... }
  fn filter(self: Self, predicate: T -> bool) -> Array T { ... }
  fn filter_map<U>(self: Self, f: T -> ?U) -> Array U { ... }
  fn flat_map<U>(self: Self, f: T -> Iterable U) -> Array U { ... }
}

## Every iterator is iterable over its remaining elements.
impl Iterable T for Iterator T {
  fn iterator(self: Self) -> (Iterator T) { self }
}

interface Extend T for Self {
  fn extend(self: Self, value: T) -> Self
}
```

Lazy adapters live on `Iterator` (not `Iterable`) and return new iterators:

```able
interface Iterator T for Self {
  fn next(self: Self) -> T | IteratorEnd;
  fn map<U>(self: Self, f: T -> U) -> Iterator U { ... }
  fn filter(self: Self, f: T -> bool) -> Iterator T { ... }
  fn filter_map<U>(self: Self, f: T -> ?U) -> Iterator U { ... }
}
```

Eager, type-preserving transforms live on `Enumerable` (HKT), using `Default` + `Extend`:

```able
interface Enumerable A for C _ : Iterable A {
  fn map<B>(self: C A, f: A -> B) -> C B
    where C B: Default + Extend B { ... }
}
```

-   `for element in collection { ... }`, `collection.each(...)`, and generator-based helpers rely on `Iterable` (see “Core Iteration Protocol” below for default bodies).
-   Implementers may override `each` or `iterator` (or both) for efficiency. At least one must be supplied; the companion default derives the other.
-   Operations that consume the elements (`fold`, `collect`, `sum`, `product`, and the stdlib's other terminal operations) are default methods on `Iterable`, so they are the same on collections, ranges and iterators. `collect` relies on `Default` + `Extend` to build an accumulator.
-   `sum` and `product` combine the elements in iteration order starting from `T.zero()` or `T.one()`, so an empty iterable yields that identity: `[1, 2, 3].sum()` is `6`, and an empty `Array i64` sums to `0_i64`. Overflow raises `OverflowError`, as the operators do.
-   **`map`, `filter`, `filter_map` and `flat_map`** exist on everything that a `for` loop can go through. What they give depends on the most specific interface that the type has (§10.1.5, "Declaring a base's method again"):

    | The type is | The result is |
    | --- | --- |
    | only an `Iterable`, such as a type of one's own or a range | an `Array`, at once |
    | an `Enumerable`, such as `HashSet` | a collection of the same kind, at once |
    | an `Iterator` | another `Iterator`, which works as it is read |

    A type's own method of that name in a `methods` block comes first, as always (§9.4). `String` has its own four, over its chars: `map` and `filter` give a `String`, `filter_map` and `flat_map` an `Array`. Over bytes or graphemes, write `text.bytes().filter_map(f)`.
    ```able
    Countdown { from: 3 }.map { n => n * 2 }   ## [6, 4, 2], with no more than `impl Iterable i32 for Countdown`
    ```
-   Call `collection.lazy()` (or `collection.iterator()`) to opt into lazy adapters.
-   `close()` is the public iterator lifecycle operation. Its default is an
    idempotent no-op. Resource-owning implementations override it; after a
    successful close, `next()` returns `IteratorEnd` without resuming work.
    `for`, `Iterable.each`, `filter`, `map`, `filter_map`, and `collect` close
    their input on normal completion, early exit, and error exit.

Example—exposing a custom ring buffer as iterable:

```able
struct RingBuffer { storage: Array i64, len: u32 }

impl Iterable i64 for RingBuffer {
  fn iterator(self: Self) -> (Iterator i64) {
    Iterator i64 { gen =>
      i = 0
      while i < self.len {
        gen.yield(self.storage[i]!!)
        i = i + 1
      }
    }
  }
}
```

#### 14.1.3. Callable Values (`Apply`)

```able
interface Apply Args Result for Self {
  fn apply(self: Self, args: Args) -> Result
}
```

-   `Apply A R` is the bound for everything that is called with one value: `fn twice<F: Apply A A, A>(f: F, x: A) -> A { f(f(x)) }`. Functions of one parameter implement it.
-   A call `value(args...)` does not need it: any method `apply` makes a value callable (§7.4.4). A bound `F: Apply A R` asks for an implementation, as every bound does.

Example:

```able
struct Multiplier { factor: i64 }

impl Apply i64 i64 for Multiplier {
  fn apply(self: Self, input: i64) -> i64 { self.factor * input }
}

doubler := Multiplier { factor: 2 }
result = doubler(21)   ## -> 42 via Apply.apply
```

#### 14.1.4. Arithmetic & Bitwise Operators

Operators are never customized directly; user-defined types participate by implementing the standard interfaces below. Each mapping corresponds to §6.3.2/§6.3.3 and the compiler requires that exactly one applicable implementation is in scope.

```able
interface Add Rhs Result for Self { fn add(self: Self, rhs: Rhs) -> Result }
interface Sub Rhs Result for Self { fn sub(self: Self, rhs: Rhs) -> Result }
interface Mul Rhs Result for Self { fn mul(self: Self, rhs: Rhs) -> Result }
interface Div Rhs Result for Self { fn div(self: Self, rhs: Rhs) -> Result }
interface Rem Rhs Result for Self { fn rem(self: Self, rhs: Rhs) -> Result }

interface Neg Result for Self { fn neg(self: Self) -> Result }
interface Not Result for Self { fn not(self: Self) -> Result }            ## bitwise complement

interface BitAnd Rhs Result for Self { fn bit_and(self: Self, rhs: Rhs) -> Result }
interface BitOr  Rhs Result for Self { fn bit_or(self: Self, rhs: Rhs) -> Result }
interface BitXor Rhs Result for Self { fn bit_xor(self: Self, rhs: Rhs) -> Result }

interface Shl Shift Result for Self { fn shl(self: Self, amount: Shift) -> Result }
interface Shr Shift Result for Self { fn shr(self: Self, amount: Shift) -> Result }
```

- `+` → `Add`
- `-` (binary) → `Sub`; `-` (unary) → `Neg`
- `*` → `Mul`
- `/` → `Div`
- `%` → `Rem`
- `.&` → `BitAnd`
- `.|` → `BitOr`
- `.^` → `BitXor`
- `.<<` → `Shl`
- `.>>` → `Shr`
- `.~` → `Not`

Implementers pick whatever `Result`/`Shift` types make sense (often `Self`/`u32`), but all operands must be concrete types.

A type may implement one of these interfaces several times, for different types on the right. The right operand's type selects the implementation:

```able
impl Mul i64 Money for Money {
  fn mul(self: Self, n: i64) -> Money { Money { cents: self.cents * n } }
}
impl Mul f64 Money for Money {
  fn mul(self: Self, rate: f64) -> Money { Money { cents: ((self.cents as f64) * rate) as i64 } }
}
price := Money { cents: 200 }
price * 2_i64     ## Money { cents: 400 }
price * 1.5       ## Money { cents: 300 }
```

`Numeric` names the types with same-type arithmetic and identities, so generic numeric code needs one bound:

```able
interface Numeric for Self : Add Self Self + Sub Self Self + Mul Self Self {
  fn zero() -> Self;
  fn one() -> Self;
}

fn sum_of_squares<T>(xs: Array T) -> T where T: Numeric {
  xs.fold(T.zero()) { total, x => total + x * x }
}
```

Built-in implementations (kernel; always in scope; user code cannot declare another unnamed implementation for these pairs, see §6.3.3 and §14.1.7). For every integer type `I` (`i8` … `u128`), every float type `F` (`f32`, `f64`) and every integer type `C`:

| Interface | Integers `I` | Floats `F` |
| :-- | :-- | :-- |
| `Add`, `Sub`, `Mul` | `Add I I for I`, … | `Add F F for F`, … |
| `Div` | `Div I f64 for I` (integer `/` yields `f64`) | `Div F F for F` |
| `Rem` | `Rem I I for I` | — |
| `Neg` | `Neg I for I`, signed `I` only | `Neg F for F` |
| `BitAnd`, `BitOr`, `BitXor`, `Not` | `BitAnd I I for I`, …, `Not I for I` | — |
| `Shl`, `Shr` | `Shl C I for I`, `Shr C I for I` | — |
| `Numeric` | `zero()` is `0`, `one()` is `1` | `0.0`, `1.0` |

Each built-in method computes exactly what the operator computes on same-type operands (§6.3.2), including `OverflowError`, `DivisionByZeroError` and `ShiftOutOfRangeError`. The standard library implements `Numeric` for `Ratio`, `BigInt` and `BigUint`. `//`, `/%` and `^` have no interfaces and are available only on primitive operands.

#### 14.1.5. Comparison & Hashing

- `==`/`!=` require `PartialEq` (or the stronger `Eq`) for the operands' types. A type with neither is a compile-time error: equality never falls back to comparing identity or fields. Three cases need no written implementation:
  - **Member comparisons.** A value of a union type (including `?T` and `!T`) compares with a value of one of its member types `M`, in either operand order, when `M` implements `PartialEq`: the result is `true` exactly when the union holds an `M` equal to the other operand. The other members need no equality. An example is `values[0] == 7`, where indexing yields `!T`.
  - **Unions.** A union whose members all implement `PartialEq` implements it too, and likewise for `Eq`: values of different members are unequal, and values of the same member compare with that member's `eq`. So two `?i64` values compare, and two `nil`s are equal.
  - **Singleton structs** (§4.5.1) have exactly one value, so each implements `Eq` and `Hash`: `c == Red` is `true` exactly when `c` is `Red`.
- **The nil check.** `x == nil` and `nil == x` are `true` exactly when `x` is `nil`, and `x != nil` is the opposite, for a value of every type. Only a type with `nil` as an alternative (`?T`, a union with `nil`) can hold it. For a value of any other type the result is always `false`, and the compiler warns: `n == nil` with `n: i32` is almost always a mistake, but it is harmless, and generic code may ask it of a `T` that is `?i32` in one call and `i32` in another. The comparison never calls user code, so that it means the same everywhere: an implementation `PartialEq nil for X`, named ones included, is a compile-time error, as is a bound or a base interface `PartialEq nil`. A type that wants to say that it is empty has a method for it, such as `is_empty()`. `case nil` for a type without `nil` stays an error (§5.2.8).
- The kernel implements `Eq` and `Hash` for `Array T` when `T` does, and `PartialEq` when `T` implements only `PartialEq`: two arrays are equal when they have the same length and pairwise-equal elements in order. `HashMap K V` implements `Eq` when `V: Eq` (`PartialEq` when `V: PartialEq`): the same number of entries and, for every key, an equal value. Its `Hash` (when `V: Hash`) does not depend on iteration order.
- Other structs (including positional structs) and other user-defined types have `==` only through an implementation of `PartialEq` or `Eq`, written by hand or derived (§10.2.6): `derive Eq, Hash for Point`.
- `<`, `<=`, `>`, `>=` require `PartialOrd` (or `Ord`).
  - `Ord` is a complete order: `cmp` puts any two values in order. An implementation writes only `cmp`; `partial_cmp` has a default that returns its result, and the operators use `cmp`.
  - `PartialOrd` is for types with values that cannot be compared with each other. For two such values `partial_cmp` returns `nil`, and then `<`, `<=`, `>` and `>=` are all `false`.
- Hash-based containers use `Hash` together with `Eq`; kernel `HashMap` and stdlib `HashSet` use the `Hash`/`Eq` implementations captured when the map or set was created (§10.3.6); select others with `HashMap.new() using KeyEq, KeyHash`.

```able
a := [1, 2]
c := [1, 2]
a == c                       ## true: Array i64 implements Eq
struct Point { x: i64, y: i64 }
Point { x: 1, y: 2 } == Point { x: 1, y: 2 }   ## error: Point does not implement PartialEq
opt: ?Point := nil
opt == nil                   ## true: the nil check needs no Eq on Point
3 == nil                     ## false, with a warning: an i32 is never nil
xs := [7]
xs[0] == 7                   ## true: !i64 holds the i64 7
```

**Identity.** The global builtin `same(a: T, b: T) -> bool` reports whether two values are the same object. It never calls `eq` or any other user code, and no implementation can override it. `!same(a, b)` is its negation.

- Struct instances, arrays, maps, closures, futures, channels, mutexes and host handles are objects: `same` is `true` exactly when both operands refer to the one object, so a mutation through one is visible through the other. Each struct literal, array literal, lambda, bound method and constructor call creates a new object.
- For union and interface values, `same` compares the values they hold; values of different types are never the same.
- Numbers, `bool`, `char`, `nil`, `void` and `String` have no identity, so `same` compares their values. Floats compare their bit patterns, so `same(NaN, NaN)` is `true` and `same(0.0, -0.0)` is `false`. This gives every runtime the same answer and keeps `same` usable in generic code.

```able
a := [1, 2]
b := a
c := [1, 2]
same(a, b)                   ## true: one array
same(a, c)                   ## false: equal contents, two arrays
a == c                       ## true: Eq compares contents
b.push(3)                    ## a sees the 3 as well; c does not
```

**The `Eq` contract.** An `Eq` implementation is an equivalence relation: reflexive (`a == a`), symmetric (`a == b` implies `b == a`) and transitive (`a == b` and `b == c` imply `a == c`). `PartialEq` must be symmetric and transitive but need not be reflexive (`NaN != NaN`). Implementations cannot check these laws; breaking one is a bug in that implementation, and hash-based containers then behave unpredictably.

**One equality for a type.** `Eq` includes `PartialEq`. An unnamed `PartialEq T for T` beside an unnamed `Eq for T`, written or derived, is a compile-time error at the second of the two: one of them would decide `==` and the other never run. They may stand together when the `PartialEq` covers types that the `Eq` does not, as for a container whose elements may have either. The `Eq` is then used wherever it holds, also where only `PartialEq` is asked for. Comparisons with another type (`PartialEq Other for T`) and named implementations are not affected. One `derive Eq, PartialEq for T` declares one implementation (§10.2.6).

```able
impl Eq for Box T where T: Eq { ... }
impl PartialEq (Box T) for Box T where T: PartialEq T { ... }   ## allowed: for Box f64

derive Eq for Point
impl PartialEq Point for Point { ... }        ## error: Point already has an equality
impl PartialEq String for Point { ... }       ## allowed: compares a Point with a String
Near = impl PartialEq Point for Point { ... } ## allowed: used only where it is named
```

**What `==` is for.** `a == b` gives one `bool`, for collections too: two arrays are equal or they are not. Comparing element by element is a method that returns a collection (`xs.zip(ys).map { pair => pair.first == pair.second }`). "Close enough" is no equality, since it is not transitive: give it an interface or a method of its own (`approx_eq(a, b, 1e-9)` of `able.math`), never an implementation of `PartialEq`.

**Identity implies equality for `Eq`.** For a type implementing `Eq`, `a == b` is `true` when `same(a, b)`, without calling `eq`, and `a != b` is then `false`. A type implementing only `PartialEq` gets no such shortcut:

```able
nan := 0.0 / 0.0             ## there is no literal for it (§6.1.2)
xs := [1.0, nan]
xs == xs                     ## false: f64 is only PartialEq, so the elements are compared
ys := [1, 2]
ys == ys                     ## true at once; no element is compared
```

```able
interface PartialEq Rhs for Self { fn eq(self: Self, other: Rhs) -> bool }
interface Eq for Self : PartialEq Self { fn eq(self: Self, other: Self) -> bool } ## Total equality

union Ordering = Less | Equal | Greater
interface PartialOrd Rhs for Self { fn partial_cmp(self: Self, other: Rhs) -> ?Ordering } ## nil: cannot be compared
interface Ord for Self : PartialOrd Self {
  fn cmp(self: Self, other: Self) -> Ordering;
  fn partial_cmp(self: Self, other: Self) -> ?Ordering { self.cmp(other) }
}

interface Hasher for Self {
  fn finish(self: Self) -> u64;
  fn write_u8(self: Self, value: u8) -> void;
  fn write_bool(self: Self, value: bool) -> void;
  fn write_u16(self: Self, value: u16) -> void;
  fn write_u32(self: Self, value: u32) -> void;
  fn write_u64(self: Self, value: u64) -> void;
  fn write_i8(self: Self, value: i8) -> void;
  fn write_i16(self: Self, value: i16) -> void;
  fn write_i32(self: Self, value: i32) -> void;
  fn write_i64(self: Self, value: i64) -> void;
  fn write_char(self: Self, value: char) -> void;
  fn write_f32(self: Self, value: f32) -> void;
  fn write_f64(self: Self, value: f64) -> void;
  fn write_bytes(self: Self, value: Array u8) -> void;
  fn write_string(self: Self, value: String) -> void;
}

interface Hash for Self {
  fn hash(self: Self, state: Hasher) -> void ## 'Hasher' is the kernel sink used by maps/sets
}
```

The kernel library provides default implementations for the `Hasher` helper
methods listed above in terms of `write_u8`. Multi-byte helpers (`write_u16`,
`write_u32`, `write_u64`) emit big-endian byte order; `write_f32`/`write_f64`
consume `__able_f32_bits`/`__able_f64_bits`, and `write_string` hashes the UTF-8
bytes obtained from `__able_String_from_builtin`.

`PartialOrd` and `Ord` implementations must satisfy the usual ordering laws (antisymmetry, transitivity; totality for `Ord`); as with the `Eq` contract above, violations make language-provided containers behave unpredictably.

```able
struct Amount { value: i64, currency: String }

impl PartialOrd Amount for Amount {
  fn partial_cmp(self: Self, other: Amount) -> ?Ordering {
    if self.currency != other.currency { return nil }
    self.value.cmp(other.value)
  }
}

euro := Amount { value: 5, currency: "EUR" }
yen := Amount { value: 5, currency: "JPY" }
euro < Amount { value: 9, currency: "EUR" }   ## true
euro < yen                                    ## false
euro >= yen                                   ## false too: they cannot be compared
euro.partial_cmp(yen)                         ## nil
```

**Numeric comparisons (intrinsic):**
- Integer and `Ratio` equality are exact and agree across widths after promotion.
- Float equality uses IEEE `==` semantics (`NaN != NaN`, `+0 == -0`).
- Mixed int/float equality promotes to the wider float and compares with IEEE `==`, so `0 == 0.0` and `0 == -0.0`.
- Ordering operators on floats use IEEE comparisons: any comparison involving `NaN` yields `false` for `<`, `<=`, `>`, and `>=`.

Primitive interface impls mirror these intrinsic semantics, except the total order of floats below; users should not expect approximate or epsilon-based equality from `==`.

**The total order of floats.** `f32` and `f64` implement `Ord`. `Ord.cmp` orders numbers as `<` does, puts `NaN` after every other value, `inf` included, and makes `NaN` equal to itself and `-0.0` equal to `0.0`. It therefore agrees with `<` and `==` except where a `NaN` takes part, and everything that asks for `T: Ord` (`sort`, `sorted_by`, `min`, `max`, `TreeMap` keys, a derived `Ord`) accepts floats:

```able
[2.0, 0.0 / 0.0, -1.0].sorted()   ## [-1.0, 2.0, NaN]
[2.0, 0.0 / 0.0, -1.0].max()      ## NaN
```

`Ord` does not extend `Eq`, and floats implement neither `Eq` nor `Hash`: a `NaN` that is not equal to itself could not be found again in a `HashMap`.

The operators `<`, `<=`, `>` and `>=` have one of two meanings on floats, by what the code knows of the type:

- Where the operand's type is `f32` or `f64` itself, or a type parameter bounded by `PartialOrd` without `Ord`, they are the IEEE comparisons.
- Where the operand's type is a type parameter with a bound that is or extends `Ord`, `a < b` means `a.cmp(b)` is `Less` (and `<=`, `>`, `>=` likewise), as for every other type. This holds in the whole body of that declaration, its lambdas included, and is not passed on: a function bounded only by `PartialOrd` compares with IEEE semantics also when a function bounded by `Ord` calls it, and a result returned to a caller that sees `f64` is an ordinary `f64` there.

```able
fn less<T: Ord>(a: T, b: T) -> bool { a < b }
fn partly_less<T: PartialOrd T>(a: T, b: T) -> bool { a < b }

nan := 0.0 / 0.0
1.0 < nan              ## false
partly_less(1.0, nan)  ## false
less(1.0, nan)         ## true: NaN comes last
```

`partial_cmp` on a float gives `nil` when a `NaN` takes part, also through `T: Ord`; `cmp` always gives an `Ordering`.

#### 14.1.6. Display & Errors

-   `Display` supplies `fn to_string(self: Self) -> String` (or similar) so values can appear in string interpolation and diagnostic output.
-   An array implements `Display` when its elements do (`impl Display for Array T where T: Display`), and a hash map always does. `to_string` gives the text that `print` and interpolation write (§6.12.0), which every array has, also one whose elements have no `Display`.

    ```able
    fn label<T: Display>(value: T) -> String { `<${value}>` }

    label([1, 2])           ## "<[1, 2]>"
    [[1, 2], [3]].join("; ")  ## "[1, 2]; [3]"
    ```
-   `Error` defines the minimum surface for throwable/reportable errors (`fn message(self: Self) -> String`; `fn cause(self: Self) -> ?Error`, which is `nil` unless written). Runtime-raised exceptions must produce values implementing `Error`.

#### 14.1.7. Clone, Default, Range, Concurrency

-   `Clone` gives an independent copy, described below.
-   `Default` provides fallback initialization (`fn default() -> Self`).
-   Structs may derive `Clone` and `Default`, and unions `Clone` (§10.2.6).
-   `Range` constructs iterables from `..`/`...` syntax (definitions below).
-   `Future` / `FutureError` describe asynchronous handles (§12.2).

**Clone.** `a.clone()` gives you your own copy. Whatever you change in it, `a` stays the same, and whatever you change in `a`, the copy stays the same. This holds at every depth: a clone of a list clones the items, and the items of the items.

```able
import able.collections.array

fn main() {
  rows := [[1, 2], [3]]
  copy := rows.clone()
  copy[0]!!.push(9)
  copy.push([4])
  print(rows)                        ## [[1, 2], [3]]
  print(copy)                        ## [[1, 2, 9], [3], [4]]

  same_rows := rows.clone_shallow()  ## a new list of the same rows
  same_rows.push([5])
  same_rows[0]!!.push(7)
  print(rows)                        ## [[1, 2, 7], [3]]
}
```

-   A value that cannot be copied has no `clone`: an open file or connection, a process, a lock, a channel, a task, a running iterator, a function. No type's `clone` returns the value itself unless it can never change, as a number, a `String` or a persistent vector of numbers.
-   A type that holds others (`?T`, `Array T`, `HashMap K V`, every collection of the standard library) has `Clone` when `T` (or `K` and `V`) has it. For the others there is `clone_shallow()`, a method of the collections that can be changed: a new collection with the same items. `T { ...a, x: 1 }` is a shallow copy too: the other fields hold the same values as those of `a`.
-   A clone equals its original where the type has `==`, and has the same hash and order. Collections rely on it: they put a cloned key where the original was.
-   `clone` follows the fields and items like a derived `==`. For data that contains itself (a node whose child points back to it) it does not end, and the program stops with a stack overflow. Such a type writes its own `clone`.
-   How long it takes follows from what there is to copy: O(n) for n items, at every depth. When the items can never change, an `Array` or `HashMap` is copied as one block of memory, and a persistent collection is its own clone in O(1).

`Default` is a static interface method and is invoked on a fully bound type (see §10.3.2):

```able
interface Default for Self {
  fn default() -> Self
}

fn default<T: Default>() -> T { T.default() } ## stdlib convenience

zero_count = i32.default()
empty = (Array i32).default()

fn make_default<T: Default>() -> T { T.default() }
```

Built-in implementations:
- Primitives (`bool`, all integer widths, `char`, `String`) ship with implicit implementations of `Display`, `Clone`, `Default`, `Eq`/`Ord`, and `Hash` provided by the kernel library (`able.kernel`). These are always in scope and user code cannot declare another unnamed implementation for the same pair. Named implementations for primitives are allowed (`CaseInsensitive = impl Eq for String`); they are used by explicit calls, `using` clauses and `using` declarations, operators included (§6.3.3, §10.3.5).
- Every integer and float type also ships with the operator and `Numeric` implementations listed in §14.1.4, under the same rules.
- `nil` ships with an implicit `Clone` implementation only; cloning `nil` returns `nil`. `void` has `Clone` in the same way, so that a type with `void` for a parameter (`HashMap String void`) can be cloned. It does not implement `Display`, `Default`, ordering, or `Hash` (a derived union `Hash` hashes a `nil` member as one fixed value, §10.2.6); `x == nil` is the nil check of §14.1.5, and a union containing `nil` compares by the union rule there.
- Float `Display` (used by `print`, interpolation and `to_string`) writes the shortest decimal digits that read back as the same value (for `f32`, the same `f32`). A value with magnitude in `[1e-4, 1e16)`, or zero, is written in plain decimal and always has a fractional part (`1.0`, `536870912.0`, `0.0001`, `-0.0`); other finite values use exponent notation with a lower-case `e`, no `+` sign and no leading zeros in the exponent (`1e16`, `1.5e-7`, `1e21`). Infinities are `inf` and `-inf`; NaN is `NaN`.
- Floats (`f32`, `f64`) ship with implicit `Display`, `Clone`, `Default`, `PartialEq`, `PartialOrd`, and `Ord` implementations, plus the operator and `Numeric` implementations of §14.1.4. `Ord` is the total order of §14.1.5. They do **not** implement `Eq` or `Hash`. Use a wrapper type (e.g., the standard library's `FloatKey`) as the key of a hash-based container.
- `?T` has `Clone` when `T` has it: `nil`, or a clone of the value. It has `Default` for every `T`: `nil`. `!T` has neither, because an `Error` has no `Clone`.
- `Array T` and `HashMap K V` have `Default`, an empty one, for every item type (the keys of a map need `Hash + Eq`, as always).
- Opaque handle primitives (`IoHandle`, `ProcHandle`) ship with implicit implementations of `Display`, `Eq`, and `Hash` using identity semantics. They do **not** implement `Clone`, `Ord` or `Default`.
- Primitive `Hash` implementations must feed raw bytes into the hasher using a
  canonical encoding: integers are hashed as fixed-width two's-complement big-endian
  bytes, `bool` hashes as a single byte `0` or `1`, `char` hashes its Unicode scalar
  value as a 32-bit unsigned integer, and `String` hashes its UTF-8 bytes. Hashing
  is deterministic across runtimes; host bridges may provide bitcast helpers for
  floats, but floats do not implement `Hash` by default.
- Because the runtimes supply these unnamed impls, the stdlib must avoid re-declaring duplicate unnamed implementations for the same `(Interface, Type)` pairs to keep coherence/ambiguity rules intact. Where additional behavior is needed (e.g., custom hashing for composite structs), define implementations on those composite types instead of reintroducing primitive impls.

These interfaces, along with their implementations, form the contract between the language and the standard library. Authors creating new collection or numeric types should conform to these signatures so their types slot seamlessly into existing syntax.

### Core Iteration Protocol

Iteration in Able is based on the `Iterable` and `Iterator` interfaces, along with a special singleton type `IteratorEnd` to signal completion.

```able
## Singleton struct used to signal the end of iteration.
struct IteratorEnd;

## Interface for stateful iterators producing values of type T.
## SelfType represents the concrete iterator type holding the iteration state.
interface Iterator T for SelfType {
  ## Retrieves the next element from the iterator.
  ## Returns the element (of type T) or IteratorEnd if iteration is complete.
  ## This method typically mutates the iterator's internal state.
  fn next(self: Self) -> T | IteratorEnd;

  ## Releases owned resources. The default is an idempotent no-op.
  fn close(self: Self) -> void {}

  ## Lazy adapter example (returns a new iterator).
  fn map<U>(self: Self, f: T -> U) -> Iterator U { ... }
}

## Interface for types that can produce an iterator over elements of type T.
## SelfType represents the collection type (e.g., Array T, Range).
interface Iterable T for SelfType {
  ## Default: iterate by visiting each element. If 'each' isn't overridden,
  ## it is defined in terms of 'iterator'. Users may implement either 'each'
  ## or 'iterator' to make a type Iterable; the other is provided by default.
  fn each(self: Self, visit: T -> void) -> void {
    it = self.iterator()
    do {
      loop {
        nxt = it.next()
        nxt match {
          case v: T => visit(v),
          case IteratorEnd => break
        }
      }
    } ensure {
      it.close()
    }
  }

  ## Creates and returns a new iterator positioned at the start of the sequence.
  ## The return type '(Iterator T)' represents *any* type that implements Iterator T
  ## (an existential type / interface type).
  ##
  ## Default: if 'iterator' isn't overridden, derive it from 'each'. This
  ## constructs an iterator that drives 'each' to yield values.
  fn iterator(self: Self) -> (Iterator T) {
    Iterator { gen => self.each(gen.yield) }
  }

  ## Collects values into an accumulator defined by Default + Extend.
  fn collect<C>(self: Self) -> C where C: Default + Extend T { ... }

  ## Also `filter`, `filter_map` and `flat_map`: an array, at once (§14.1.2).
  fn map<U>(self: Self, f: T -> U) -> Array U {
    result: Array U := []
    for value in self { result.push(f(value)) }
    result
  }
}
```

Eager, type-preserving transforms live on `Enumerable` (HKT), which declares `map` and the others again:

```able
interface Enumerable A for C _ : Iterable A {
  fn map<B>(self: C A, f: A -> B) -> C B
    where C B: Default + Extend B {
    acc: C B = C.default()
    for value in self { acc = acc.extend(f(value)) }
    acc
  }
}

interface Extend T for Self {
  fn extend(self: Self, value: T) -> Self
}
```

#### Range Interface

Provide construction of iterable ranges used by `..` (inclusive) and `...` (exclusive):

```able
interface Range S E Out {
  fn inclusive_range(start: S, end: E) -> Iterable Out
  fn exclusive_range(start: S, end: E) -> Iterable Out
}
```
The operators `StartExpr .. EndExpr` and `StartExpr ... EndExpr` are specified to
produce values that implement `Iterable Out` via `Range` implementations in scope
for the operand types.

### Awaitable Interface (Async Coordination)

`await` (§12.6) relies on the following runtime protocol:

```able
struct AwaitWaker { wake: () -> void }
struct AwaitRegistration { cancel: () -> void }

interface Awaitable Output for SelfType {
  fn is_ready(self: Self) -> bool;
  fn register(self: Self, waker: AwaitWaker) -> AwaitRegistration;
  fn commit(self: Self) -> Output;
  fn is_default(self: Self) -> bool { false }
}
```

-   `Await.default`, which takes a `() -> R`, is defined as an always-ready implementation whose `is_ready` returns `true`, whose `register` is a no-op, and whose `commit` simply invokes the supplied callback.
-   `is_default()` is reserved for that helper; other awaitables leave it at the default `false` implementation so the runtime can spot the single fallback arm.
-   Timers, tasks and other async APIs implement this interface; `await` makes such an arm for each channel.
-   Cooperative runtimes drive the protocol directly; host runtimes (Go, TS, etc.) adapt `register`/`waker` to their native event APIs (wait queues, promises, epoll, …).

### 14.2. Text Modules (`able.text.regex`)

`able.text.regex` provides deterministic, RE2-style regular-expression facilities that run in time linear to the size of the pattern plus the haystack. The module sits on top of the `String`/`Grapheme` helpers from §6.12.1 and exposes a uniform API across every runtime.

#### 14.2.1. Core Types

-   `struct Regex { pattern: String, options: RegexOptions, program: RegexHandle }` — immutable compiled expression. `RegexHandle` is an opaque runtime-specific value; Able code never inspects it directly.
-   `struct RegexOptions { case_insensitive: bool, multiline: bool, dot_matches_newline: bool, unicode: bool, anchored: bool, unicode_case: bool, grapheme_mode: bool }`
    -   Defaults: `case_insensitive=false`, `multiline=false`, `dot_matches_newline=false`, `unicode=true`, `anchored=false`, `unicode_case=false`, `grapheme_mode=false`.
    -   `grapheme_mode` toggles cluster-aware iteration; when true, quantifiers and the `.` atom advance using `String.graphemes()` rather than raw code points.
-   `union RegexError = RegexInvalidPattern | RegexUnsupportedFeature | RegexCompileFailure`, whose members implement `Error`:
    -   `struct RegexInvalidPattern { message: String, span: Span }`
    -   `struct RegexUnsupportedFeature { message: String, hint: ?String }`
    -   `struct RegexCompileFailure { message: String }`
-   `struct Span { start: i64, end: i64 }` — byte offsets into the haystack (`start` inclusive, `end` exclusive). Offsets are measured in UTF-8 bytes and never exceed `String.len_bytes()`.
-   `struct Match { matched: String, span: Span, groups: Array Group, named_groups: Map String Group }`
    -   `found["year"]` and `found[1]` (`!String`) are the text of a group by its name and by its number, counted as in a replacement text: 1 is the first, 0 the whole match. A group that the pattern does not have, or that did not participate, is a `MissingGroupError`. `found.group(...)` takes the same and is `nil` then.
-   `struct Group { name: ?String, value: ?String, span: ?Span }` — `span=nil` when the group did not participate in the match.
-   `struct RegexIter` implements `(Iterator Match)` and yields successive matches against a haystack.
-   `struct RegexSet` stores multiple compiled patterns and exposes aggregate matching APIs.
-   `struct RegexSetMatch { pattern_index: i64, span: Span }` identifies one pattern accepted at an iterator-selected span.
-   `struct RegexSetIter` implements `(Iterator RegexSetMatch)`.
-   `struct RegexScanner` represents a stateful, streaming matcher that supports chunked input (e.g., sockets/files) without re-scanning from the beginning.
-   `struct RegexScannerClosed { message: String }` is raised if input is fed after scanner finalization.
-   `struct RegexBuilder` is an immutable programmatic expression builder.
    Its combinators create supported literals, wildcard, character-class,
    anchor, concatenation, alternation, repetition, and capture expressions.
-   `struct RegexProgram { nfa: NFA, captures: Array RegexProgramCapture }` is
    a caller-owned compiled-program snapshot for deterministic tooling. Each
    `RegexProgramCapture` records its zero-based capture index and optional
    name; mutating the snapshot never changes the compiled `Regex`.

All structs are shareable across threads/procs; compiled programs are immutable and may be cached.

#### 14.2.2. Constructors & Helpers

| Helper | Signature | Description |
| --- | --- | --- |
| `Regex.compile` | `fn compile(pattern: String, options: RegexOptions = RegexOptions.default()) -> !Regex` | Parses, validates, and compiles the pattern. No error is raised at runtime; invalid syntax is reported via `RegexError`. |
| `Regex.is_match` | `fn is_match(self: Regex, haystack: String) -> bool` | Returns true if at least one match exists. |
| `Regex.match` | `fn match(self: Regex, haystack: String) -> ?Match` | Returns the first match (if any). |
| `Regex.find_all` | `fn find_all(self: Regex, haystack: String) -> RegexIter` | Returns an iterator over non-overlapping matches. The iterator captures a reference to the haystack to keep spans valid. |
| `Regex.replace` | `fn replace(self: Regex, haystack: String, replacement: String) -> !String` | Puts `replacement` in the place of every match, after substituting `$1` and `\k<name>` in it by the RE2 rules. |
| `Regex.replace` | `fn replace(self: Regex, haystack: String, replacement: Match -> String) -> String` | Puts what the function returns in the place of every match. It is called synchronously with one fully populated `Match` per non-overlapping match, in search order. |
| `Regex.split` | `fn split(self: Regex, haystack: String, limit: ?i64 = nil) -> Array String` | Splits on non-overlapping matches, preserving empty edge segments. `limit` is the maximum number of delimiter matches to consume; `nil` is unlimited. |
| `Regex.scan` | `fn scan(self: Regex, haystack: String) -> RegexScanner` | Produces a stateful scanner when chunked processing is required. |
| `Regex.from_builder` | `fn from_builder(builder: RegexBuilder, options: RegexOptions) -> !Regex` | Compiles the already-validated builder expression with the same options and NFA semantics as textual compilation. |
| `Regex.to_program` | `fn to_program(self: Regex) -> RegexProgram` | Returns a deep snapshot for tooling; it cannot mutate the regex's execution program. |
| `RegexBuilder` | `empty`, `literal`, `any_scalar`, `char_class`, `start_anchor`, `end_anchor`, `concat`, `alternate`, `repeat`, `zero_or_more`, `one_or_more`, `optional`, `capture_group`, `named_capture` | General supported-expression combinators. Invalid repeat bounds, malformed capture names, and duplicate names return `RegexError`. |
| `RegexBuilder.build` | `fn build(self: RegexBuilder) -> !Regex` | Compiles a builder with default options. |
| `RegexBuilder.build_with_options` | `fn build_with_options(self: RegexBuilder, options: RegexOptions) -> !Regex` | Compiles a builder under the same option validation as `Regex.compile`. |
| `RegexProgram.nfa_snapshot` | `fn nfa_snapshot(self: RegexProgram) -> NFA` | Returns a fresh NFA snapshot. |
| `RegexProgram.dfa_snapshot` | `fn dfa_snapshot(self: RegexProgram) -> !DFA` | Determinizes a fresh snapshot only when all transitions are literal or epsilon; unsupported NFA symbols return an error rather than changing regex semantics. |
| `RegexProgram.captured_names` | `fn captured_names(self: RegexProgram) -> Array RegexProgramCapture` | Returns a fresh deterministic capture metadata snapshot. |
| `regex_is_match` | `fn regex_is_match(pattern: String, haystack: String, options: RegexOptions = RegexOptions.default()) -> !bool` | Convenience helper used throughout the stdlib/testing packages. |

Builder composition is semantic rather than textual: it produces the same
tagged Thompson-NFA operations as the corresponding supported textual regex.
Capture indices follow expression-opening order; combining builders reindexes
the right-hand expression so no capture aliases another. `Regex.to_program()`
returns a deep snapshot, and `RegexProgram.nfa_snapshot()` /
`captured_names()` do the same. `RegexProgram.dfa_snapshot()` is intentionally
limited to NFA programs
whose transition vocabulary the shared DFA converter supports; wildcard,
class, fold, anchor, and capture transitions report an error rather than being
silently approximated. Engines MAY additionally expose deterministic tooling
helpers, but they must not introduce host-regex execution or change matching.
Because a builder has no source text to preserve, a regex made through
`Regex.from_builder` records the deterministic marker `"<builder>"` in its
public `pattern` field; that marker is descriptive only and is never parsed to
execute the expression.

#### 14.2.3. Execution Semantics

-   Searches return the leftmost match; among matches starting there, the one the pattern prefers wins, as in Perl, RE2, Go and Rust: alternatives are tried left to right (`a|ab` on `"ab"` matches `"a"`), greedy quantifiers prefer more repetitions and lazy ones (`*?`, `+?`, `??`) fewer.
-   `\d`, `\w`, `\s` and `\b` are Unicode-aware: `\d` is any decimal digit (`Nd`), `\w` any letter, mark, digit or connector punctuation, `\s` any White_Space scalar, and `\b` a boundary between `\w` and non-`\w`. The flag `(?-u)` (or `unicode=false`) restricts them to ASCII. `\p{Name}`/`\P{Name}` match a Unicode general category (`L`, `Lu`, `Nd`, ...) or script (`Greek`, `Han`, ...), and its complement.
-   Matching walks the haystack in code-point units by default. All pattern constructs—ranges, classes, `.`—interpret text as Unicode scalar values. When `grapheme_mode` is enabled, the engine segments the haystack using `String.graphemes()` before evaluating atoms and quantifiers so user-perceived characters stay intact.
-   `.` excludes U+000A by default. With `dot_matches_newline=true`, `.`
    matches every Unicode scalar value, including U+000A; character classes
    and literals are unaffected.
-   With `case_insensitive=true`, literals and character-class members use
    Unicode simple-case-fold equivalence: their single-code-point fold cycles
    are treated as equal. This does not perform multi-code-point expansion, so
    a one-code-point pattern such as `ß` does not match the two-code-point text
    `SS`. Character-class ranges match when any member of the input scalar's
    fold cycle lies in the range.
-   With the default `multiline=false`, `^` and `$` are zero-width assertions
    for the absolute start and absolute end of the haystack, respectively.
    `$` does not receive a before-final-newline exception. With
    `multiline=true`, `^` additionally matches immediately after U+000A and
    `$` additionally matches immediately before U+000A. No other code point
    is a line boundary in this mode.
-   With `anchored=true`, every compiled pattern behaves as though its complete
    expression were wrapped in those absolute `^` and `$` assertions. A match
    therefore succeeds only when it consumes the entire haystack.
-   Each search (`is_match`, `match`, and each step of `find_all`/`split`/`replace`) runs in O(m·n) time for a pattern of size m and a haystack of n scalars: linear in the haystack for a fixed pattern, with no backtracking blow-up. Iterating all matches can cost O(n²) in total for patterns whose failed attempts rescan the rest of the haystack (`a*b|a` over `aaaa…`), as in RE2. Backreferences and other constructs that require unbounded backtracking are rejected with `RegexUnsupportedFeature`.
-   Matches borrow from the haystack. `Match.matched` and each group’s `value` are `String` instances created by slicing the original bytes; their `span` offsets always refer to the source haystack and remain valid even if the haystack is larger than the matched segment.
-   Ordinary `(...)` capture groups are numbered from zero in opening-parenthesis
    source order. `Match.groups[0]` is therefore the first declared capture;
    the whole match is available separately as `Match.matched` and
    `Match.span`. `(?:...)` is non-capturing and consumes no group index.
    A repeated group reports its final successful iteration. Nested groups
    retain their independent spans, and alternation reports the tags from the
    selected branch.
-   Named groups use `(?P<name>...)` or `(?<name>...)`, where `name` is an ASCII identifier
    (`[A-Za-z_][A-Za-z0-9_]*`). Names are unique within a pattern; an empty,
    invalid, or duplicate name is a `RegexInvalidPattern` error. A named group
    also occupies its ordinary source-order ordinal and populates
    `named_groups[name]`; no separate matching path exists for it. Groups that
    do not participate in the match return `value=nil`, `span=nil`.
-   Literal replacement uses `$0` for the complete match, `$N` for the
    **one-based** ordinal capture `N`, and `\k<name>` for a named capture.
    `$$` emits a literal dollar and `\\` emits a literal backslash. A
    nonparticipating capture expands to the empty string. Invalid, dangling,
    or unknown references are `RegexCompileFailure` errors even when the
    haystack has no match. Replacements are non-overlapping; a zero-length
    replacement advances by one Unicode scalar before continuing, so every
    input scalar remains in the output exactly once unless matched separately.
-   Replacement callbacks run synchronously exactly once for each
    non-overlapping match and are not invoked when there is no match. They
    receive the same fully populated `Match` data as `match`/`find_all`; they
    use the literal form's zero-length Unicode-scalar progression. A callback
    may `raise`; the error propagates to the caller and aborts the operation at
    the current match.
-   `Regex.split` returns the segments between non-overlapping delimiter
    matches and preserves empty leading, trailing, and intermediate segments.
    `limit=nil` consumes every delimiter match; a numeric `limit` consumes at
    most that many matches, so `limit=0` returns the original haystack as its
    sole segment. A zero-length delimiter advances the search by one Unicode
    scalar while retaining that scalar in the following segment, preventing
    loops and UTF-8 splitting.

#### 14.2.4. Regex Sets & Streaming

-   `RegexSet.compile(patterns: Array String) -> RegexSet | Error` and `RegexSet.compile_with_options(patterns: Array String, options: RegexOptions) -> RegexSet | Error` compile every pattern into one combined NFA. Matching APIs include:
    -   `fn is_match(self: RegexSet, haystack: String) -> bool`
    -   `fn matches(self: RegexSet, haystack: String) -> Array i64` (each matching source-pattern index exactly once, in ascending source order)
    -   `fn iter(self: RegexSet, haystack: String) -> RegexSetIter`, where `RegexSetIter` implements `(Iterator RegexSetMatch)`.
-   `RegexScanner` exposes `fn feed(self: RegexScanner, chunk: String) -> void`, `fn flush(self: RegexScanner) -> void`, and `fn next(self: RegexScanner) -> Match | IteratorEnd`. `scan(haystack)` starts an open stream containing `haystack`; callers invoke `flush()` when no more chunks will arrive. Before then, `IteratorEnd` means no match is currently decidable, not necessarily permanent exhaustion. `flush()` is idempotent; feeding a flushed scanner raises an error.
-   Regex-set matching and iteration scan through the combined NFA rather than once per pattern. Its tagged accept states retain source-pattern identity, so equal or overlapping patterns still yield deterministic results. `iter` selects the leftmost match start; at that start each pattern's preferred match follows §14.2.3 (leftmost-first), and the span of the lowest-numbered pattern matching there is selected; every pattern whose preferred match is that span is yielded once in ascending source-pattern order. It resumes after that span, so shorter same-start and overlapping-later candidates are skipped. A zero-width selected span advances one Unicode scalar before continuing. Every supplied pattern receives the same `RegexOptions`; an invalid pattern or unsupported option fails compilation for the whole set.
-   Streaming scanners retain active NFA threads, capture tags, and accumulated input for later `Match` construction; they do not re-scan earlier chunks. After each feed or finalization they may release every byte/code point before the earliest active thread, pending candidate, or capture reference while preserving absolute public spans and the previous scalar needed for line anchors. A candidate that genuinely remains open retains its necessary prefix. Scanners emit the preferred (leftmost-first, §14.2.3) candidate only once no higher-priority thread at that start can still produce a match, or when `flush()` supplies EOF. This preserves non-overlap, Unicode byte spans, captures, absolute anchors, and multiline boundaries across chunks. Callers running large streams may cooperatively yield between `feed` calls.

#### 14.2.5. Integration Points

-   The testing helpers (`able.spec.match_regex`) delegate to `regex_is_match`, so diagnostic output and failure modes flow through the regex module rather than bespoke matchers.
-   Channel/mutex diagnostics (§12.7) and the text processing utilities consume regex spans directly; consumers should treat `Span.start`/`Span.end` as byte offsets and rely on `String.substring_bytes` or `String.graphemes()` when human-facing presentation is needed.
-   Because regex captures rely on byte offsets, any API that displays indices alongside grapheme-oriented UIs must convert them explicitly (e.g., by counting graphemes up to `span.start`).

## 15. Program Entry Point

Able programs may define one or more executables via `main` functions located in packages. This section specifies the entrypoint rules.

### 15.1. Location and Multiplicity

-   Multiple binaries are supported: any package that defines a non-private, top-level `fn main` with a signature permitted by §15.2 produces an executable named after that package path (build tooling may provide renaming). If dependencies also define `main`, they produce their own binaries when built as roots; they do not affect the current package's binary unless explicitly selected by tooling.

### 15.2. Signature and Arguments

-   `main` takes no parameters. Its return type is `T` or `!T`, where `T` is
    `void` or `i32`: `fn main() -> void`, `fn main() -> i32`,
    `fn main() -> !void`, or `fn main() -> !i32`. Any other return type is a
    compile-time error. An omitted return type means `void`: the value of the
    body's last expression is discarded, so `fn main() { count_items() }`
    exits 0 whatever `count_items` returns.
-   Command-line arguments are accessed at runtime via `os.args()`.

### 15.3. Exit Behavior

-   Returning normally from a `void` or `!void` `main` exits with code 0.
-   Returning an `i32` from an `i32` or `!i32` `main` exits with that code.
-   Returning an `Error` from a `!void` or `!i32` `main`, or an exception that
    no `rescue` handles, prints the error's message to standard error, for an
    exception with the file, line and column where it was raised, then a line
    `caused by: <message>` for its `cause()`, for the cause of that, and so on,
    and exits with the error's exit status: `exit_code()` when the error's type
    implements `ExitStatus`, otherwise 1. The rule is the same whether the
    error was returned or raised.
-   `ExitStatus` is defined in `able.core.interfaces`:

    ```able
    interface ExitStatus for Self {
      fn exit_code(self: Self) -> i32
    }
    ```

-   `os.exit(code)` exits immediately with `code` from any task.
-   Exit codes outside 0–255 are passed to the host unchanged; their
    observable value is host-defined.

### 15.4. Background Work

-   The process terminates when `main` returns; background spawned tasks are not awaited (fire-and-forget unless explicitly joined).

### 15.5. Constraints

-   `main` must be top-level, non-generic, non-private, and unique within any package producing a binary.

### 15.6. Example

```able
## Example Entry Point
fn main() -> void {
    print("Hello, Able!")
    ## Access args via os.args()
    ## Exit explicitly if desired: os.exit(12)
}
```

```able
## Exit codes from main and from errors
struct UsageError { message: String }
impl Error for UsageError {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}
impl ExitStatus for UsageError { fn exit_code(self: Self) -> i32 { 64 } }

fn main() -> !i32 {
  pattern := os.args().get(0) or { return UsageError { message: "usage: find PATTERN" } }
  found := search(pattern)!      ## an I/O error prints its message and exits 1
  if found { 0 } else { 1 }      ## 1 means "no match", as with grep
}
```

## 16. Host Interop (Target-Language Inline Code)

Able allows embedding function bodies and package-scope preludes written in the target host language (e.g., Go, Crystal, TypeScript, Python, Ruby, Java). This is distinct from FFI: host interop is for writing target-language code that is compiled/linked as part of the same binary the Able code compiles into. Structs/unions are not implicitly mapped across the boundary; only the core primitive and container mappings listed below are supported. Passing complex data structures requires explicit serialization or manually mirrored struct definitions on the host side with adapter code.

### 16.1. Syntax

#### 16.1.1. Preludes (package scope)

```able
prelude go { import "time"; import "os" }
prelude crystal { require "time" }
prelude typescript { import { readFileSync } from "node:fs"; }
prelude python { import time }
prelude ruby { require "securerandom" }
prelude java { import java.time.Instant; }
```

Rules:
-   May appear only at package scope. Multiple preludes per target are allowed; they are concatenated in order.
-   Host code inside a prelude must follow the host language's top-level syntax rules (e.g., imports for Go).

#### 16.1.2. Extern Host Function Bodies

```able
extern go fn now_nanos() -> i64 { return time.Now().UnixNano() }

extern crystal fn new_uuid() -> String { UUID.random.to_s }

extern typescript fn read_text(path: String) -> !String {
  try { return readFileSync(path, "utf8") } catch (e) { throw host_error(string(e)) }
}

extern python fn now_secs() -> f64 { return time.time() }

extern ruby fn new_uuid() -> String { SecureRandom.uuid }

extern java fn now_nanos() -> i64 { return System.nanoTime(); }
```

Rules:
-   `extern <target> fn ...` provides a full function body in the given host language for that Able function signature.
-   Multiple extern bodies may be provided for the same function (one per target). If none match the current target:
    -   If a pure Able body exists, it is used as fallback.
    -   Otherwise, compilation errors.
-   Extern bodies are allowed only as full function bodies (no inline host expressions/macros).
-   Extern bodies are not permitted inside dynamic packages.

### 16.2. Type Mapping (Strict Core Set)

The following table summarizes mappings. Arrays cross the boundary by ownership instead of copies:
-   An array passed as an argument is **borrowed** for the duration of the call: the host may read and write it during the call, its writes are visible to Able afterwards, and it must copy the array to keep it after the call returns.
-   An array returned by an extern is **transferred** to Able without a copy: the host must not keep or use a reference to it after returning it.
-   Implementations MUST NOT expose Able-managed memory beyond these rules (no pointers that outlive the call).
-   An implementation whose Able array representation differs from the host's (for example an element mapping that changes the type) may still copy, as long as the observable behaviour is the same.

-   Integers: i8/i16/i32/i64/u8/u16/u32/u64/i128/u128 →
    -   Go: int8/int16/int32/int64/uint8/uint16/uint32/uint64/(128-bit if available)
    -   Crystal: Int8/Int16/Int32/Int64/Int128; UInt8/UInt16/UInt32/UInt64/UInt128
    -   TypeScript: number (use with care; IEEE-754; prefer i32/u32/f64)
    -   Python: int (arbitrary precision)
    -   Ruby: Integer (arbitrary precision)
    -   Java: i8/i16/i32/i64 → byte/short/int/long; u8 → byte, reinterpreted in two's complement (Able `200` is Java `(byte) -56`; host code reads it with `Byte.toUnsignedInt`); u16/u32 → int/long; u64/i128/u128 → java.math.BigInteger. Returned values must fit the declared Able range (every `byte` fits `u8`).
-   Floats: f32/f64 → float32/float64 (Go); Float32/Float64 (Crystal); number (TS); float (Python); Float (Ruby)
-   Bool → bool (Go); Bool (Crystal); boolean (TS); bool (Python); TrueClass/FalseClass (Ruby)
-   String → string (Go/TS); string (Crystal/Ruby/Python)
-   Array T → []T (Go); Array(T) (Crystal); T[] (TS); list[T] (Python); Array(T) (Ruby) — borrowed in, transferred out (above)
-   IoHandle/ProcHandle → opaque host object references (Go: interface{} holding `*os.File`/`*exec.Cmd`-like values; TS: object references). Handles are identity-only and may be passed through extern calls but are not introspectable or serializable in Able.
-   ?T (Option) → nil/None/null for "no value" in the host; otherwise T mapping above
-   !T (Result) →
    -   Go: (T, error)
    -   Crystal/TS/Python/Ruby: return T or raise/throw; uncaught becomes Able Error
    -   Java: return T or throw; caught host exceptions become an Able Error result. `!void` has a Java `void` body.

For Java, f32/f64 map to float/double, bool to boolean, char to an int Unicode
scalar, String to java.lang.String, and arrays to Java arrays of the mapped
element type. Borrowing and transfer apply to nested arrays too. Nullable values use null or the
boxed element mapping. A void value uses the singleton `HostSupport.Unit.VALUE`
when a value is required (including inside nullable values), keeping it distinct
from nil. Opaque handles map to host Object references and preserve the wrapped
object's identity. Returned Strings must contain valid Unicode scalar sequences.

### 16.3. Error Mapping

-   Provide `host_error(message: String)` helper inside extern bodies to produce an Able `Error`. The helper's name and signature are standardized across targets; implementations MUST expose it wherever extern bodies are permitted.
-   Go: return (zero, err) → Able `Error` at boundary when `err != nil`.
-   Crystal/TypeScript/Python/Ruby/Java: raise/throw → Able `Error` at boundary.

### 16.4. Concurrency and Execution

-   Extern bodies execute in the caller's goroutine/fiber/thread and may block.
-   If a host extern blocks in a cooperative runtime, it MUST suspend the
    current task and allow other runnable tasks to continue (see §12.4).
-   Target-specific constraints (e.g., Go package import placement, Crystal fibers) apply within preludes/bodies.

### 16.5. Placement and Hygiene

-   Preludes appear only at package scope; extern bodies only as full function bodies.
-   No extern bodies and no preludes within dynamic packages. `def` and `dyn.eval` return an Error for source that has one.
-   Namespaces/imports in host code follow host language conventions.

### 16.6. Multi-Target and Fallback Rules

-   If multiple extern bodies for a function exist, the compiler selects the one whose `<target>` matches the configured compilation target.
-   If none match and a pure Able body exists, it is used. Otherwise, compilation errors.

### 16.7. Examples

Go:
```able
prelude go { import "time"; import "os" }

extern go fn now_nanos() -> i64 { return time.Now().UnixNano() }

extern go fn read_file(path: String) -> !String {
  data, err := os.ReadFile(path)
  if err != nil { return host_error(err.Error()) }
  return string(data)
}
```

Crystal:
```able
prelude crystal { require "uuid" }
extern crystal fn new_uuid() -> String { UUID.random.to_s }
```

TypeScript:
```able
prelude typescript { import { readFileSync } from "node:fs"; }
extern typescript fn read_text(path: String) -> !String {
  try { return readFileSync(path, "utf8") } catch (e) { throw host_error(string(e)) }
}
```

Python:
```able
prelude python { import time }
extern python fn now_secs() -> f64 { return time.time() }
```

Ruby:
```able
prelude ruby { require "securerandom" }
extern ruby fn new_uuid() -> String { SecureRandom.uuid }
```

## 17. Tooling: Testing Framework

Able ships a stdlib-backed testing framework (`able.test.*` protocol + `able.spec`
DSL). Tooling must treat test modules as a distinct build profile so production
builds remain slim but tests can still share package scope.

### 17.1. Test Modules

- Any source file ending in `.test.able` or `.spec.able` is a **test module**.
- Test modules belong to the same package namespace as production modules in the
  same directory tree, so they may access private members.
- Standard commands (`able build`, `able run`, `able check`, etc.) ignore test
  modules unless `--with-tests` is explicitly enabled.
- `able test` always enables the test profile and typechecks production + test
  sources together to preserve privacy semantics.

### 17.2. `able test` Command Contract

- `able test [OPTIONS] [TARGETS...]` discovers test modules in scope, loads them
  once, and evaluates the registered frameworks via `able.test.harness`.
- Discovery uses `able.test.protocol.DiscoveryRequest` with CLI-supplied path,
  name, and tag filters; `--list` performs discovery only. A test is selected when its
  name contains one of the `--name` texts, its file is one of the `--path` files or lies
  below one of these directories, and it has every `--tag`; the filters that are not
  given select everything. `--exclude-name`, `--exclude-path` and `--exclude-tag` leave
  out a test that any of them fits.
- Execution uses `able.test.harness.run_plan` with `RunOptions` populated from
  flags like `--shuffle`, `--repeat`, `--parallel`, and `--fail-fast`.
- `--format` selects the reporter output format (doc/progress/tap/json).
- A test fails when a task that it started fails and nobody asks for that
  failure; `able test` waits for such tasks for up to one second (§12.2.5).
- Exit codes: `0` success, `1` test failures, `2` discovery/runtime errors, `3` no
  test ran. A run without tests fails with a message that says why: there are no
  test files, they hold no tests, or the filters select none. With
  `--allow-empty` such a run succeeds.

### 17.3. Standard Library Surface

- `able.test.protocol` defines the shared structs and interfaces.
- `able.test.registry` stores framework registrations triggered by imports.
- `able.test.harness` provides `discover_all` + `run_plan` orchestration.
- `able.test.reporters` supplies default reporters used by the CLI.
- `able.spec` is the default spec-style DSL; importing it registers a framework.
- Test bodies return `!void` (in `able.spec`, an example body has type
  `ExampleContext -> !void`), so `!` may propagate an `Error` out of a test. A
  returned `Error` fails that test with the error's message, exactly as a
  raised one does; returning normally passes it.

### 17.4. Replacing Functions in Tests (`replace`)

A test module can replace a function or an implementation while a block runs,
also for the calls that other packages make:

```able
## package shop
fn send_mail(text: String) -> void { ... }
fn order(item: String) -> void { send_mail(`order ${item}`) }

## in a test module of another package
sent: Array String := []
do {
  replace shop.send_mail with { text => sent.push(text) }
  shop.order("tea")                       ## sent is ["order tea"]
}
shop.order("tea")                         ## sends a mail

replace impl Noise for Cat with Loud      ## Loud = impl Noise for Cat { ... }
```

`using` and `replace` differ in reach. `using` is lexical: it governs code
written in its region. `replace` is dynamic: it governs everything that runs
while its block does.

- **Form:** `replace Target with Replacement`, a statement inside a block. The
  target is a function in scope or package-qualified, a function of a type
  (`Cat.label`, `Receipt.parse`), or `impl Interface for Type`, which means the
  unnamed implementation visible there. The replacement is the name of a
  function or a lambda, and for an implementation the name of a named
  implementation of the same interface that covers the type. No other
  expression is allowed. `replace` is not a reserved word.
- **Only in test modules** (§17.1). Anywhere else, and at the top level of a
  file, it is a compile-time error. Programs built without test modules contain
  nothing of it.
- **Type:** the replacement has the parameter and result types of the target; a
  lambda takes its parameter types from there. A generic function is replaced
  by a named function with the same signature. If the target is overloaded, the
  replacement's parameter types choose the overload, and it is an error if they
  do not choose one. Private functions can be replaced where they can be called
  (§13.5).
- **Extent:** from the statement to the end of the enclosing block, however the
  block is left (its end, `return`, `break`, `raise`, a propagated error). A later
  `replace` of the same target takes over from its line on. When a block ends,
  what was in effect before it applies again.
- **The original:** while a replacement runs, its target means what it meant
  before that `replace` statement, so a replacement can call the original.
- **Tasks:** a task takes along the replacements in effect at its `spawn` and
  keeps them until it ends; later statements and the end of the block do not
  change them. A task started before the statement is not affected, nor are
  examples that run at the same time (`--parallel`). A lambda sees the
  replacements of the task that runs it, not those of the place where it was
  written.
- **Implementations:** `replace impl` replaces each method of the
  implementation, whichever way it is reached: receiver syntax, operators,
  bounds, and interface values, also ones created before the statement. Code
  that selects a named implementation with `using` keeps that one.
- **Code loaded at run time** (§6.10) has its own copies of the packages it
  imports, as far as it uses them. A replacement does not reach those copies;
  when code with such a copy is loaded while the replacement is in effect, a
  warning on stderr names the target. Pass the function or value as an argument
  there.
- **Not replaceable:** the kernel's implementations for primitive types and
  functions the compiler itself provides; the diagnostic says so.

Code that receives what it depends on as a parameter needs no replacement: a
test passes its own function or a value of its own type.

# Open Work Index

Language-design questions intentionally left unresolved in this specification
are tracked in `spec/TODO_v12.md`. Implementation selection and sequencing live
in `PLAN.md`. Those forward-looking indexes do not alter the normative rules
above.

Completed standard-library, range, named-implementation, and tooling work is
recorded in the project logs and design records rather than repeated as a
trailing specification todo list.
