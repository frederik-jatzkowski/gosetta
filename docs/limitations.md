# Current limitations

Gosetta is a prototype. MiniCalc exercises the pipeline on a small
integer language. Larger grammars and production workloads remain to be
evaluated.

| Area | Current boundary |
| --- | --- |
| Toolchain | The specs use Go 1.27.1 generic methods. Gosetta pins go-lean and go-harness as Go tools, and Lean verification also needs Elan. |
| Lexing | Rules match byte patterns built from literals and character classes with simple repetition. See the [lexer guide](lexer.md) for the supported pattern syntax. |
| Parsing | The grammar must fit LALR(1). The generator rejects unresolved conflicts. The scanner and parser stop at the first error. |
| Analysis | Generated passes use flat enum payloads and support directly recursive traversals. Mutual recursion across sorts and recursive list walks are outside the modeled subset. Use direct recursive variants for recursive sequences. Definition visibility uses entry and exit anchors. Each Attribute Pass adds one named field and rebuilds the tree. |
| Lowering | Generated walks inherit typed context by default. A rule can derive a scoped context for a child. Threading updated state between rules, such as a counter for fresh IDs or labels, is still unsupported. |
| Diagnostics | Passes return typed stage errors. MiniCalc's `CompileError` carries a stage and message. Semantic errors have no source spans. |
| Execution | The MiniCalc command compiles and executes a single file with `int64` arithmetic. The example targets its own stack VM. Driver code, runtime execution, and language-specific helpers are supplied by the compiler author. |

## Verification boundary

The three checked MiniCalc laws cover definition lookup after insertion,
integer-literal type inference, and integer-literal lowering. They start
from AST or table inputs. The typed parser call is outside the current
go-lean abstraction boundary, and VM execution is covered by Go tests.
The [roadmap](roadmap.md) describes the next verification milestones.
