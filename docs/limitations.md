# Current limitations

Gosetta is a prototype. MiniCalc exercises the pipeline on a small
integer language. Larger grammars and production workloads remain to be
evaluated.

| Area | Current boundary |
| --- | --- |
| Toolchain | The specs use Go 1.27.1 generic methods. Gosetta pins go-lean and go-harness as Go tools, and Lean verification also needs Elan. |
| Lexing | Rules match byte patterns built from literals and character classes with simple repetition. See the [lexer guide](lexer.md) for the supported pattern syntax. |
| Parsing | The grammar must fit LALR(1). The generator rejects unresolved conflicts. The scanner and parser stop at the first error. |
| Analysis | Generated passes use flat enum payloads. Recursion support depends on the tree and traversal path. Definition visibility uses entry and exit anchors. Each Attribute Pass adds one named field and rebuilds the tree. |
| Lowering | Generated walks inherit typed context by default. A rule can derive a scoped context for a child. Threading updated state between rules, such as a counter for fresh IDs or labels, is still unsupported. |
| Diagnostics | Fallible passes return shared diagnostics. Tokens, syntax nodes and attributed nodes carry byte spans, and IR nodes carry them if the schema declares `Span()`. Spans belong to whole nodes, so a duplicate `let x` points at its statement. `Path` stays empty because `Parse` receives only bytes. The driver adds the path when printing. |
| Execution | The MiniCalc command compiles and executes a single file with `int64` arithmetic. The example targets its own stack VM. Driver code, runtime execution, and language-specific helpers are supplied by the compiler author. |

## Recursion across sorts

Syntax types and Lean-backed generated traversals support mutual recursion
across sorts. In the [recursion fixture](https://github.com/frederik-jatzkowski/gosetta/blob/3a61534/pkg/gosetta/lean_pass_model_test.go#L143),
`Tree.Branch` has two `Link` children and `Link.More` contains a `Tree`.
The fixture exercises the generated syntax types, validation in Go and Lean,
and definition lookup after the generated Go definition traversal.

`IRSpec` rejects cycles across sorts. Traversals that rely on GoLean to model
the generated Go walker also reject cycles across sorts and recursion through
a list step. Directly recursive variants support recursive sequences on that path.

## Verification boundary

The three checked MiniCalc laws cover definition lookup after insertion,
integer-literal type inference, and integer-literal lowering. They start
from AST or table inputs. The typed parser call is outside the current
go-lean abstraction boundary, and VM execution is covered by Go tests.
The [roadmap](roadmap.md) describes the next verification milestones.
