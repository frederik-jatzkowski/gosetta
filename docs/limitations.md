# Current limitations

Gosetta is a prototype. MiniCalc exercises the pipeline on a small
integer language. Larger grammars and production workloads remain to be
evaluated.

| Area | Current boundary |
| --- | --- |
| Toolchain | The specs use Go 1.27.1 generic methods. Gosetta pins go-lean and go-harness as Go tools, and Lean verification also needs Elan. |
| Lexing | Rules match byte patterns built from literals and character classes with simple repetition. See the [lexer guide](lexer.md) for the supported pattern syntax. |
| Parsing | The grammar must fit LALR(1). The generator rejects unresolved conflicts. The scanner and parser stop at the first error. |
| Analysis | Generated passes use flat enum payloads. Definition visibility uses entry and exit anchors. Each Attribute Pass adds one named field and rebuilds the tree. |
| Lowering | Generated walks inherit typed context by default. A rule can derive a scoped context for a child. Rules cannot thread an updated state. For fresh registers and labels, number the nodes with a [stateful attribute pass](attributes.md#carry-a-state-through-the-tree) before the lowering. |
| Diagnostics | Fallible passes return shared diagnostics. Tokens, syntax nodes and attributed nodes carry byte spans, and IR nodes carry them if the schema declares `Span()`. Spans belong to whole nodes, so a duplicate `let x` points at its statement. `Path` stays empty because `Parse` receives only bytes. The driver adds the path when printing. |
| Execution | The MiniCalc command compiles and executes a single file with `int64` arithmetic. The example targets its own stack VM. Driver code, runtime execution, and language-specific helpers are supplied by the compiler author. |

## Recursion across sorts

Sorts can contain each other through direct, list, and optional fields, and all
generated passes walk them. The [list fixture](https://github.com/frederik-jatzkowski/gosetta/tree/main/examples/minicalc/internal/tooling/testdata/lists)
runs every kind of pass over such trees.

Generated walkers call themselves for nested nodes, so very deep nesting is
limited by the stack. The length of a list is not. The parser uses its own stack.

## Verification boundary

The three checked MiniCalc laws cover definition lookup after insertion,
integer-literal type inference, and integer-literal lowering. They start
from AST or table inputs. The typed parser call is outside the current
go-lean abstraction boundary, and VM execution is covered by Go tests.
The [roadmap](roadmap.md) describes the next verification milestones.
