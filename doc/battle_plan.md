# Gosetta battle plan

## Goal and review cadence

Build Gosetta as a Go library for generating compiler stages. MiniCalc is the
running example, from parsing source to executing stack bytecode. Its reference
program is:

```text
let x: int = 10;
let y: int = x + 20;
y * 2
```

The final VM result is `60`. Keep ASTs and downstream passes modelable in
go-lean. Check three small Lean lemmas about definition lookup, literal type
inference, and literal lowering. The proof boundary for this plan starts at
the AST. Support for abstracting a parser call with a non-scalar signature is
tracked in the go-lean roadmap.

Assign one dedicated subagent to each pass. Review its output and checks at
the end of the gate before starting the next pass. Extend the MkDocs guide
and [MiniCalc walkthrough](../docs/minicalc.md) in the same pass.

## Architecture

- User-owned Go executables register builders with the composer and use the
  shared CLI handler. Each MiniCalc `tools/<pass>gen` executable registers
  its target and prerequisites. The composer derives output directories and
  import paths from one base and the stage names. Keep stage declarations in
  tagged `stage.go` files and rules in tagged `spec.go` files.
- The composer generates dependencies first and installs each stage's
  formatted outputs transactionally. Keep the generated MiniCalc Go files
  in version control so downstream specs can reference their types on a fresh
  checkout. Generate an upstream stage before adding a downstream spec that
  names a newly generated type.
- Lexer specs use `Pattern`, `Symbol`, and `Skip`. Syntax specs use typed
  fluent productions and Go 1.27 generic methods such as
  `.Term[tokens.LetToken]()` and `.Payload[tokens.IntToken]("Value")`.
  Grammar symbols come from the rules. Declare the start and precedence
  explicitly. `SamePrecedence` adds an operator to the preceding level.
- MiniCalc's `internal/syntax` owns the modeled AST. Statement sequences use
  `EmptyStatements` and `MoreStatements`, and parentheses produce
  `GroupExpr`. The table-driven parser lives in `internal/syntax/parser`
  and returns `lean.Result[syntax.Program, syntax.CompileError]`. The lexer
  supplies the spelling stored in `LetStmt.TypeName`.
- Definition specs use the upstream grammar and generated typed field accessors. Keep generated runtime code free of
  reflection and Gosetta imports. Generate zero metadata files. Use
  `lean.Result` to propagate typed stage failures. Use persistent values
  for tables and scope, and flat payloads for generated AST variants.

## Passes and acceptance

| Gate | Deliverable and checks |
| --- | --- |
| **0 · Generation infrastructure** | Complete. Composer, CLI handler, transactional writer, harness configuration, and MkDocs. |
| **1 · Lexer** | Complete. Longest-match DFA, typed token payloads, and `tools/tokensgen`. Declaration order breaks equal-length matches. |
| **2 · Syntax** | Complete. LALR(1) runtime, typed fluent spec, modeled recursive AST, and `tools/syntaxgen`. Tests exercise precedence, grouping, and typed errors. |
| **3A · Symbols** | Implemented locally and pending review. `NewDefPass` walks declarations in source order and builds one immutable binding table. Derive traversal from the upstream grammar, declare scope boundaries by AST variant, and give each declaration rule a typed name accessor and an entry or exit visibility anchor. Reject duplicate declarations in the same scope frame and verify that a nested scope can shadow an outer binding. Verify deterministic keys and the lookup-after-insert lemma. MiniCalc's syntax currently has one declaration scope. |
| **3B · Resolve** | `NewAttrPass` reads the symbols table and emits a fresh AST with a key on declarations and references. Replay declaration identities in the same traversal order as symbols. Resolve an initializer before binding its declaration, then make the binding visible to following siblings. Test unresolved names, self-reference, and key assignment. |
| **4 · Declared types** | A second `NewDefPass` extends the symbols table with each definition's declared type. Update by resolved key and preserve keys and entry data from the input table. Test missing keys and persistence. |
| **5 · Inference** | Attach one `InferredType` attribute to each expression after left-to-right child traversal. Validate initializer types after visiting children. Test a mismatch with a constructed fixture and prove the integer-literal inference lemma. |
| **6 · Lowering** | `NewLowerPass` reads the table and exhaustively lowers the input variants to stack bytecode. Reject missing lowering rules during generation. Check the full reference instruction sequence and VM result of `60`. Prove the literal-lowering lemma. |

Definition Passes create or extend one persistent table. Attribute Passes
read those tables and attach one attribute to fresh AST payloads. Lowering
Passes read the tables and must cover every input variant. Pass helpers can
use named `Call0..3` functions. Validate helper signatures during generation
and propagate typed failures before dependent calls execute.

## Commands at each review gate

Use the local Go workspace with the sibling go-lean checkout that provides
`lean.Result`. From the Gosetta module root, run the current pass's generator
and verify its output before review. For the symbols gate:

```console
go run -tags=gosetta ./examples/minicalc/tools/symbolsgen
go build ./examples/minicalc/...
go test ./...
go test -tags=gosetta ./...
go tool go-harness check
go tool go-harness check --tags gosetta
go tool go-lean verify ./examples/minicalc/internal/symbols
python -m mkdocs build --strict
```

Check that regeneration is deterministic. At later gates, substitute the
current generator and modeled package. Record any tooling blocker with a
small reproducer and stop at the review gate.
