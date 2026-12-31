# Removing friction from Gosetta

**Status:** changes 1, 2 and 4 to 12 are approved and implemented. Change 3 is
dropped. Change 11 leaves transforms, graph projections and pipelines open.

Goal: a compiler of realistic size should need no workarounds around Gosetta.
The reference case is HVIL, a typed, block-based intermediate language that
is lowered through several IRs to bytecode.

This file has two parts:

- [Changes](#changes) describes twelve changes and their complete eDSL surface.
- [Plan for changes 1 and 8](#plan-for-changes-1-and-8) describes how to
  implement source spans and generated errors together.

## Overview

| # | Change | Public API | Breaking |
| --- | --- | --- | --- |
| [1](#1-source-spans-by-default) | Source spans by default | `irFactory.Span` | Yes |
| [2](#2-numbers) | Numbers in any notation | `\|` in patterns | No |
| [3](#3-contextual-words) | Contextual words (dropped) | None | No |
| [4](#4-lists-and-optional-parts) | Lists and optional parts in syntax | `List`, `NonEmptyList`, `DelimitedBy`, `AllowTrailing`, `RequireTrailing`, `Optional`, `OptionalField` | Only spreading a slice into `Production` |
| [5](#5-stateful-attribute-passes) | Stateful attribute passes for fresh IDs | `StatefulPassFactory`, `StatefulAttrSpec`, `OnAll` | No |
| [6](#6-ir-cycles-and-list-fields) | IR cycles and list fields | None, more specs are accepted | Behavior |
| [7](#7-no-placeholder-rules) | No placeholder lowering rules | None | Unused rules are rejected |
| [8](#8-useful-generated-errors) | Useful generated errors | None | Codes and messages |
| [9](#9-abstract-on-more-passes) | `Abstract` on more passes | `AttrSpec.Abstract`, `TransformSpec.Abstract` | No |
| [10](#10-one-generation-command) | One generation command | `gosetta generate`, removes `Generate` | Yes |
| [11](#11-drivers-modeled-by-go-lean) | Drivers modeled by go-lean | None | Lean proofs |
| [12](#12-no-numbers-in-the-lexer) | No numbers in the lexer | Removes `tokenFactory.Int64` | Yes |

### What has been tested

These were checked in throwaway copies, from generation through Go tests and
`lake build`:

- A directly recursive IR sort with a list of itself already works in
  lowering and validation.
- Lists written as two mutually recursive syntax sorts already parse and
  lower correctly.
- `Abstract` on a lowering keeps the Go driver working. Generation succeeds
  without a `lakefile.toml`.
- go-lean rejects record literals that omit a field.

Everything else is design only.

## Changes

### 1. Source spans by default

Tokens, parser and AST carry spans without any opt-in. Passes keep them.
Lowering is the only place where a compiler author decides about spans.

**Syntax.** Grammar specs do not mention spans:

```go
f.Production(stmt, "LetStmt",
	f.Term[tokens.LetToken](),
	f.Payload[tokens.IdentToken]("Name"),
	f.Term[tokens.AssignToken](),
	f.Child(expr, "Init"),
	f.Term[tokens.SemicolonToken](),
)
```

```go
// generated tokens
type Lexeme struct {
	Token Token
	Span  build.SourceSpan
}

func Lex(src []byte) lean.Result[[]Lexeme, lean.List[build.Diagnostic]]

// generated AST
type LetStmt struct {
	Name string
	Init Expr
	Span lean.Option[build.SourceSpan]
}

func (node LetStmt) UseSpan() lean.Option[build.SourceSpan]
```

The field is optional because synthesized nodes may have no source position.
It has the type that the diagnostic constructor takes:

```go
build.NewDiagnostic("types", "types.mismatch", message, node.Span)
```

**Passes before lowering.** Attribute and validation passes keep spans
unchanged. In a transform, a replacement without a span inherits the span of
the node it replaces. A replacement that has one keeps it, so rewriting
`x + 0` to the existing node `x` still points at `x`.

**IRs and lowering.** An IR node carries a span if its schema says so:

```go
func (irFactory) Span() irField

f.Variant("Load", f.Span(), f.SortField("Target", register)) // keeps its position
f.Variant("Scalar", f.Field[uint64]("Size"))                 // has none
```

The constructor takes the span as a normal argument in field order, so a
lowering cannot forget it:

```go
r := f.For[typed.Load]()
r.Build(mir.MakeLoad,
	r.Field(typed.Load.UseSpan),
	r.Child[mir.Register](typed.Load.UseTarget),
)

// explicit type arguments
r.Field[lean.Option[build.SourceSpan]](typed.Load.UseSpan)
```

`Span` takes no type arguments. Its type comes from the compiler binding.

**What breaks**

- `Lex` returns `[]Lexeme` instead of `[]Token`.
- `Span` is a reserved field name in syntax specs and IR specs.
- Tests that compare parsed trees with hand-built trees have to account for
  spans.
- Lean proofs that match or build AST nodes by position need the extra
  argument.
- Helpers modeled by go-lean that build AST nodes have to set `Span`, because
  go-lean rejects literals that omit a field. They write `Span: node.Span`, or
  `Span: lean.None[build.SourceSpan]()` to inherit it in a transform.

**Limits**

- Spans belong to nodes. A duplicate `let x` points at the whole statement.
  To point at the name alone, the name has to be its own node.
- `Path` stays empty because `Parse` only receives bytes. The driver knows
  the path and adds it when it prints a diagnostic.

### 2. Numbers

```go
f.Pattern("Number", "0b[01]+|0x[0-9a-f]+|[0-9]+", f.String("Text"))
```

- Patterns support `|` at the top level. There are no groups, and an empty
  alternative is rejected.
- Converting the text is not the job of the lexer or parser. The AST keeps it,
  and an [abstract](#9-abstract-on-more-passes) attribute pass converts it with
  Go's `strconv` and reports numbers that are too large.

### 3. Contextual words

**Dropped.** The proposal was `f.Symbol("Ptr", "ptr").FallbackTo("Ident")`, which
would have let the parser read `ptr` as a keyword or as a name, depending on
the position. Gosetta already offers a simpler way:

- Words that choose the structure, such as `mem`, are reserved symbols.
- Other words, such as `load` in `mem.load(...)`, are parsed as `Ident` and
  stay available as names.
- The syntax tree keeps the text of the word. A lowering to a typed tree then
  picks the variant, checks the operands and reports unknown words.

### 4. Lists and optional parts

```go
func (syntaxFactory) List(sort NonTerminalSymbol, field string) listSymbol
func (syntaxFactory) NonEmptyList(sort NonTerminalSymbol, field string) listSymbol
func (listSymbol) DelimitedBy(first occurrence, rest ...occurrence) delimitedList
func (delimitedList) AllowTrailing() trailingList
func (delimitedList) RequireTrailing() trailingList
func (syntaxFactory) Optional(sort NonTerminalSymbol, field string) optionalSymbol
func (irFactory) OptionalField(name string, sort IRSortRef) irField

f.List(decl, "Params").DelimitedBy(f.Term[tokens.CommaToken]()).AllowTrailing() // lean.List[Decl]
f.NonEmptyList(block, "Blocks")                                                 // lean.List[Block]
f.Optional(initializer, "Init")                                                 // lean.Option[Initializer]
f.OptionalField("Init", value)                                                  // lean.Option[Value]
```

This replaces the pairs of `EmptyX` and `MoreX` productions. All passes walk
these fields. In a lowering, `Child` maps over them and `Splice` also accepts an
optional part. The [parser guide](../docs/parser.md#lists-and-optional-parts)
describes the rules for delimiters. Existing grammars that spell out their lists
keep working.

### 5. Stateful attribute passes

```go
func (AttributeFactories) StatefulPassFactory[S, A any](output *AttrTreeSpec[A], upstream treeSpec) statefulFactory[S, A]
func (attrTreeFactory[A]) OnAll() attrTarget

// identified/spec.go
f := gosetta.Attributes().StatefulPassFactory[uint64](identifiedtree.Spec(), typed.Spec())
return f.Pass(identifiedmodel.First, f.Rule(identifiedmodel.Next))
```

Helpers receive a state and return the attribute with the next state. A counter
gives every node a unique ID, and a fresh register or label is the pair of a
node ID and a role. The same pass can compute offsets. See the
[guide](../docs/attributes.md#carry-a-state-through-the-tree).

- Rules of a lowering stay pure, and a parent can name the register of a child
  without the child returning it.
- Later passes cannot read the final state. HVIL does not need it. It could
  become a field of the root.
- The state cannot be reset, for example for offsets that restart per function.
- SAP-1 computes comparable sites with one width rule per variant and could use
  this instead.

### 6. IR cycles and list fields

```go
item := f.Sort("Item")
f.Enum(typ,
	f.Variant("Scalar", f.Field[uint64]("Size")),
	f.Variant("Composite", f.ListField("Items", item)),
),
f.Record(item, f.Field[uint64]("Offset"), f.SortField("Type", typ)),
f.Field[lean.List[uint64]]("Words"), // lists of scalars and value structs
```

`IRSpec` accepts cycles across sorts, as syntax specs already do. It still
rejects types without a finite default value, and records that contain
themselves through direct and optional fields alone, since Go rejects those.

This needed changes in go-lean: mutual recursion, recursion through folds, and
termination proofs across packages. The handwritten size lemmas are gone.

### 7. No placeholder rules

A lowering needs rules only for variants that are reachable through `Child`
and `Splice`. The generator demanded a rule for every variant, which cost SAP-1
29 `Unreachable` rules in two passes.

A rule that is never reached is now an error, so placeholder rules have to be
deleted. Otherwise a forgotten `Child` would silently drop a part of the
program:

| Situation | Error |
| --- | --- |
| Rule missing | `missing lowering rule for Halt, reached through Block.Terminator` |
| Rule never used | `unused lowering rule for Edge: no Child or Splice reaches it` |

### 8. Useful generated errors

Generated failures use the span of the node they are about and include the
name. This table is the complete list of changes:

| Situation | Code now | New code | New message |
| --- | --- | --- | --- |
| Duplicate declaration | `definitions.invalid_declaration` | `definitions.duplicate_name` | `duplicate declaration "x"` |
| Too many declarations | `definitions.invalid_declaration` | `definitions.too_many` | `declaration key space exhausted` |
| Unresolved name | `attribute` | `attribute.unresolved_name` | `unresolved name "x"` |
| Missing declaration key | `attribute` | `attribute.missing_declaration` | `missing declaration` |
| Duplicate index key | `attribute` | `attribute.duplicate_key` | `duplicate attribute key` |
| Unexpected token | `syntax.unexpected_token` | unchanged | `unexpected IdentToken`, without `token 2:` |
| Lexer failures | `lex.*` | unchanged | without `byte 4:` |

The position prefixes are dropped because the span has the same information.

Lowering helpers and checks create their own diagnostics and pass `node.Span`
themselves. Failures that indicate a bug in the generator, such as
`missing_failure` and `unknown_variant`, stay as they are.

### 9. `Abstract` on more passes

**Replaced** by opaque helpers, see step 1 of [the roadmap](no_lean_models.md).

`Abstract` keeps the Go driver and models a pass in Lean as a contract, so its
helpers can use Go that go-lean cannot model. Validation and lowering passes
had it before. Attribute and transform passes now have it too:

```go
func (*AttrSpec) Abstract() *AttrSpec
func (*TransformSpec) Abstract() *TransformSpec

f.Pass(f.Indices(), f.Rules(
	f.For[syntax.LetStmt]().Compute(check.Let),
)).Abstract()
```

- Abstract lowerings accept table and index inputs, which become parameters of
  the contract.
- Helpers of abstract passes may live in any package. go-lean checks every Go
  file of a modeled package, so a helper that it cannot model must stay out of
  the generated `model` package of an attribute pass.

Definition passes need no modifier because their only helper is a generated
name accessor.

### 10. One generation command

**Implemented.**

```
gosetta generate [--check] <packages>
go tool gosetta generate ./...
```

The command finds each function `Spec()`, reads it with `go/types` as Wire
does, and generates all stages and go-lean enums in memory. It writes at the
end, only if every stage succeeded, and deletes files that no longer belong
to a spec. `--check` lists missing, outdated and leftover files and fails.
See [Generate passes and pipelines](../docs/generation.md).

Specs are never run. They may contain `:=`, eDSL calls, calls to other
functions that build specs, constants, references to types and helpers, and
a `return`. Anything else is an error with its position.

This removed `Generate()` on every spec, the programs in
`tools/gosettagen`, the build tag `gosettagen` and the `interface_gen.go`
files. go-lean provides its enum generator as `pkg/codegen`.

### 11. Drivers modeled by go-lean

Gosetta wrote a Go driver and a separate Lean model for each pass, and the
assumption `matchesModel` claimed that the two agree. go-lean now translates
the drivers of lowering, validation, attribute and definition passes. The
assumption and the separate models of these passes are gone, and proofs about
them are about the Go code that runs.

- Helpers of a modeled pass need `//golean:export`.
- Definition passes are no longer a contract in pipelines.
- The translated Lean is harder to read than the separate models were.

A compiler must also work without any verification, so none of this applies
until its author runs `go-lean transpile`. See
[Work without verification first](../docs/generation.md#work-without-verification-first).

Still open: the drivers of transforms, graph projections and pipelines use
closures, pointers and reassignment, which go-lean does not model. They keep
their separate models, and transforms keep the assumption.

### 12. No numbers in the lexer

`Int64` parsed a number in the lexer, which change 2 makes unnecessary. It is
gone, together with the error `lex.invalid_integer`, so tokens carry only text.
`Payload` accepts only tokens with a `string` field.

All three examples now have an abstract `numbered` pass that adds the value.
SAP-1 no longer needs a second token for literals that are too large to convert.

### Not included

- **Error recovery.** The parser stops at the first syntax error.
- **Older Go versions.** The eDSL needs the generic methods of Go 1.27.1.
- **Several files per program.** `Parse` receives one source.

### Order

1. Spans and generated errors (1, 8)
2. Tokens (2)
3. Lists and IRs (4, 6)
4. Lowering and IDs (5, 7)
5. Tooling (9, 10)
6. Modeled drivers (11)
7. Removing `Int64` (12), done together with 2, 7 and 9

Spans come first because every later change produces or walks nodes. Each
change updates its tests, the guide, the
[skill](../.agents/skills/gosetta/SKILL.md) and the
[API reference](../.agents/skills/gosetta/references/spec-api.md).

## Plan for changes 1 and 8

The two changes belong together: useful errors need spans, and both change the
same generated drivers and their Lean models. Doing them at once means the
examples and proofs are adapted only once.

### Rules the implementation follows

1. **Span of a token:** the bytes it matched, half-open.
2. **Span of a node:** from the start of its first non-empty symbol to the end
   of its last non-empty symbol. Delimiters count, so a parenthesized
   expression includes its parentheses.
3. **Empty production:** a zero-width span at the start of the next token, or
   at the end of the input. Rule 2 skips these. Otherwise a node ending in an
   empty list would extend over the following whitespace.
4. **Error at the end of the input:** a zero-width span at the input's length.
5. **Field order:** `Span` is the last field of a syntax node. Attributes
   follow it. In an IR, it is where the schema puts it.
6. **Go and Lean agree:** attribute, transform, lowering and validation
   drivers have Lean models that are assumed to match the driver, so code,
   message and span must be the same in both.

### Step 1: tokens

`internal/application/emit/app_emit_tokens.go`

- Generate `Lexeme`, return it from `Lex`, and record `start` and `end`.
- Drop the `byte N:` prefix in `lexFailure`.

### Step 2: AST and parser

`internal/application/emit/app_emit_ast.go`

- Add `Span` and `UseSpan` to every variant, and the imports of go-lean and
  the compiler's `build` package. The AST has no imports today. The `build`
  package must therefore not import the syntax package.

`internal/domain/syntaxgen`

- Reject a field named `Span` or `UseSpan` with a message that says it is
  generated.

`internal/application/emit/app_emit_parser.go`

- Keep a stack of spans next to `values`, and compute the node's span at each
  reduction with rules 2 and 3.
- Pass the span to `reduce`, which stores it in the node.
- Report syntax errors with the span of the offending token, or rule 4.

### Step 3: trees

`pkg/gosetta/tree_schema.go`, `attribute_render.go`, `lean_lower.go`

- Add the span to the variants returned by `SyntaxSpec.treeSchema`, and mark
  it in `attrField` so that drivers can tell whether a variant has one.
- Teach `typeName`, `zero` and `leanType` about `lean.Option` of the compiler's
  span type. `typeName` cannot render generic types correctly today, and
  `treeZero` needs the reflected type of the field.

Attribute passes rebuild all fields of a variant and validation passes return
their input, so both keep spans without further work.

### Step 4: IR schemas

`pkg/gosetta/ir.go`, `lower.go`, `lower_render.go`

- Add `irFactory.Span`. The type comes from the factory's compiler binding.
- Reserve the name `Span`, so that a field with this name is always the span.
- Accept the option type in `Field` selectors and in the default values of a
  lowering.

### Step 5: transforms

`pkg/gosetta/transform.go`, `lean_transform.go`

- Generate one helper per rewritten sort that fills in a missing span from the
  replaced node, and apply it to every replacement in Go and in Lean.
- Omit the helper for sorts in which no variant has a span, so that SAP-1's IR
  passes do not change.

### Step 6: generated errors

`internal/infrastructure/defwriter/render.go`, `definitions.go`

- Pass the node's span to `declare`, and code and span to `fail`.

`pkg/gosetta/attribute_walk.go`, `lean_attribute.go`, `compiler_types.go`

- Give `fail` and the Lean `failure` a code, a message and a span.
- Build the message for unresolved names from the selected field. Quote it by
  adding `"` on both sides instead of using `%q`, so that Go and Lean produce
  the same bytes.
- Add a counterpart to `leanDiagnosticsSingle` that passes a span to the
  diagnostic constructor.

Nodes without a span, such as IR nodes that do not declare one, produce
diagnostics without a span.

### Step 7: examples

| Place | Change |
| --- | --- |
| All three examples | Regenerate |
| MiniCalc `tokens_test.go` | Compare lexemes |
| MiniCalc `parser_test.go` | Expect spans instead of `token N:` and `byte N` |
| MiniCalc `symbols_test.go`, `chain_test.go`, SAP-1 `compile_test.go` | New messages |
| Tests with hand-built syntax nodes | Set or ignore spans where trees are compared |
| `inferred_proofs.lean` | Extra constructor argument |
| `constfold_proofs.lean` | Extra constructor argument, and a lemma that filling in a span does not change the value of an expression |
| Constant folding helper | Set the span of folded literals to `lean.None[build.SourceSpan]()`, so that they inherit |
| The recursion fixture in `lean_pass_model_test.go` | Extra constructor argument in nodes and proofs |
| Command line tools | Print `path:line:column` |

### Step 8: documentation

- Update `lexer.md`, `parser.md`, `attributes.md`, `definitions.md`,
  `transform.md`, `lowering.md`, `validation.md`, `minicalc.md` and
  `limitations.md`.
- Remove "Source diagnostics" from `roadmap.md`.
- Update the skill and its API reference.

### Tests

| Behavior | Test |
| --- | --- |
| Token spans | Tokens separated by whitespace, first and last token |
| Node spans | Nested, parenthesized, empty, and ending in an empty list |
| Syntax errors | Unexpected token, end of input, empty input |
| Attributes | Spans survive two consecutive attribute passes |
| Transforms | New node inherits, existing child keeps its span, top-down and bottom-up |
| IR | A variant with and one without a span in the same sort, passed on by a lowering and kept by a later pass |
| Definitions | Duplicate name reports the second declaration |
| Attributes | Unresolved name reports the reference |
| Specs | `Span` in a syntax spec, in an IR field and as an attribute is rejected |
| Lean | One proof about the exact diagnostic of an unresolved name, including its span |

### Done when

- `task gosetta:generate` leaves no differences.
- `task test` and `task verify` pass.
- No spec in the examples mentions spans before lowering.
- An unresolved name in MiniCalc prints `file:line:column` and the name.

### Risks

- **Proof effort.** The constant folding proof is the largest affected one.
  Its cost is only known once the transform
  helper from step 5 exists.
- **Import cycles.** A compiler whose `build` package imports its syntax
  package would no longer compile. No example does this.
- **Size of generated code.** Every node grows by an option of a record with a
  string and two integers. This has not been measured.

## Approval

Changes 1, 2 and 4 to 12 were approved with their API, breaks, codes and messages.
