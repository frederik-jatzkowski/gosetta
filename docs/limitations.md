# Current limitations

Gosetta is a prototype. The largest compiler built with it so far is the one for
HVIL in [Havel](https://github.com/frederik-jatzkowski/havel), a typed low-level
language with about 20 operations. Larger grammars and production workloads remain
to be evaluated.

| Area | Current boundary |
| --- | --- |
| Toolchain | The specs use Go 1.27.1 generic methods. Gosetta pins go-lean and go-harness as Go tools, and Lean verification also needs Elan. |
| Lexing | Rules match byte patterns built from literals and character classes with simple repetition. See the [lexer guide](lexer.md) for the supported pattern syntax. |
| Parsing | The grammar must fit LALR(1). The generator rejects unresolved conflicts. The scanner and parser stop at the first error and cannot recover from it. |
| Names | Definition visibility uses entry and exit anchors. All declarations of a definition pass share one namespace, so [separate namespaces](definitions.md#separate-namespaces) need a pass each. |
| Attributes | Each attribute pass adds one named field and rebuilds the tree, with new Go types for all sorts. An attribute is a scalar or a named struct of these, but not a list. Stateful passes neither read nor publish indexes. |
| Analysis | The steps of an analysis group run one after another, each on the result of the previous one. Passes that read the same tree need a group each. |
| Lowering | Generated walks inherit typed context by default. A rule can derive a scoped context for a child. Rules cannot thread an updated state. For fresh registers and labels, number the nodes with a [stateful attribute pass](attributes.md#carry-a-state-through-the-tree) before the lowering. Helpers cannot return slices, maps, or pointers. |
| Diagnostics | Fallible passes return shared diagnostics. Only a [collecting validation](validation.md) reports more than one error, and a failed stage stops the compilation. Tokens, syntax nodes and attributed nodes carry byte spans, and IR nodes carry them if the schema declares `Span()`. Spans belong to whole nodes, so a duplicate `let x` points at its statement. `Path` stays empty because `Parse` receives only bytes. The driver adds the path when printing. |
| Execution | The MiniCalc command compiles and executes a single file with `int64` arithmetic. The example targets its own stack VM. Driver code, runtime execution, and language-specific helpers are supplied by the compiler author. |

## Recursion across sorts

Sorts can contain each other through direct, list, and optional fields, and all
generated passes walk them. The [list fixture](https://github.com/frederik-jatzkowski/gosetta/tree/main/examples/minicalc/internal/tooling/testdata/lists)
runs every kind of pass over such trees.

Generated walkers call themselves for nested nodes, so very deep nesting is
limited by the stack. The length of a list is not. The parser uses its own stack.

## Verification boundary

Lean checks a few laws of the examples. They cover definition lookup after insertion,
unresolved names, type inference and lowering of integer literals, a validation that
preserves its input, constant folding that preserves the meaning of a program, and
parse and type errors that stop a compilation.

Generated parsers, graph constructors, and graph analyses are
[opaque](generation.md#runtime-and-lean). Lean assumes one law for each of them instead
of checking their code. VM execution is covered by Go tests. Nothing proves that a whole
compiler is correct.

The [roadmap](roadmap.md) describes the next milestones.
