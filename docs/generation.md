# Generate passes and pipelines

One command generates all compiler stages of a module:

```sh
go get -tool github.com/frederik-jatzkowski/gosetta/cmd/gosetta
go tool gosetta generate ./...
```

`gosetta generate` finds each package with a function `Spec()` that returns a Gosetta spec, in files with the build tag `gosetta`. It orders the specs by their imports and includes specs of the same module that they depend on. It also creates the `lean.gen.go` files for go-lean enums, so `go-lean generate` is not needed.

- Files are written only if every stage succeeds, and only if they change.
- Generated files that no longer belong to a spec are deleted. Gosetta only touches files with its own or go-lean's header, and reports a handwritten file that has the name of a generated one.
- Old generated files are never used as input.
- `./...` skips `testdata` directories, as usual in Go. Name such packages explicitly.

`gosetta generate --check ./...` writes nothing. It lists missing, outdated and leftover files and fails if there are any, for example in CI.

Track the handwritten specs, helpers, and proofs. You can generate the Go and Lean artifacts locally or check them in.

## Work without verification first

A compiler needs no Lean at all. Add verification later, and only where you want it:

| Level | Commands | Requirements |
| --- | --- | --- |
| Go only | `go tool gosetta generate ./...` | None for Lean. Helpers can use any Go. |
| Modeled | also `go tool go-lean transpile ./...` and `lake build` | A `lakefile.toml`, and a directive on every helper that a spec uses: `//golean:export` if go-lean can model it, otherwise [`//golean:opaque`](validation.md#use-go-that-go-lean-cannot-model). |
| Proven | also laws and proofs | Proofs only for the properties you state. |

`gosetta generate` never requires a helper to be modeled. If one isn't, `go-lean transpile` reports it by name. You can also transpile single packages.

In this repository, run `task gosetta:generate` to generate the example compilers and their fixtures. `task test` runs the Go tests and `task verify` the Lean build. Both generate first.

## What a spec may contain

Gosetta reads specs and never runs them. A spec, and any function it calls to build one, may contain:

- short variable declarations with `:=`
- calls of the Gosetta API and of other such functions, for example `build.Types()`
- constants, and references to types and helper functions
- a `return`

Anything else is an error with its position:

```
internal/typed/spec.go:14:2: specs are read, not run: "for" is not supported
```

Helper functions can contain any Go code. Gosetta only reads their signatures. Calling the Gosetta API in a running program panics.

## Compose a compiler

```go
func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
    f := gosetta.Pipelines().PipelineFactory(build.Types())
    return f.Pipeline(frontend.Spec(), middle.Spec(), backend.Spec())
}
```

Pass the compiler types to the factory method. `PipelineFactory` infers the settings, diagnostic, and source span types from `build.Types()`.

A pipeline threads each step's primary result to the next step. A nested pipeline runs like a pass and exposes its final primary result. Its generated entry point receives settings first and returns `lean.Result[Output, build.Diagnostics]`. Settings flow unchanged through the child pipeline calls.

Use an analysis pipeline when later steps need side results and the current program. Define it in its own package, such as `reachabilitypipeline`:

```go
func Spec() *gosetta.AnalysisPipelineSpec[build.Settings, build.Diagnostic] {
    f := gosetta.Pipelines().AnalysisFactory(build.Types())
    return f.Analysis(project.Spec(), reachability.Spec())
}
```

In the enclosing pipeline spec, compose it as a step:

```go
return f.Pipeline(reachabilitypipeline.Spec(), deadlet.Spec())
```

The enclosing driver calls the generated analysis driver with the current program and any earlier results the analysis requires. Here the analysis passes the projected graph to reachability, and the enclosing pipeline gives the original program and reachability index to the transform. Use direct producer specs where a dependency cannot be derived from the pass's upstream spec.

An optional pipeline returns its declared input tree type. Its mandatory predicate is a named, exported function of type `func(Settings) bool` or a value-receiver method expression with that type.

```go
f := gosetta.Pipelines().OptionalFactory(build.Types())
return f.Optional(optir.Spec(), build.Settings.ShouldEliminateDeadCode,
    reachabilitypipeline.Spec(), deadlet.Spec())
```

A skipped pipeline returns the incoming tree directly. When the enabled body returns an attributed descendant of the input, the driver keeps the final tree’s edits and removes the attributes added after the declared input. MiniCalc runs dead-code elimination at optimization level 2 or higher and defaults to level 2. Use `minicalc --optimization 1 <file>` or `minicalc -O 1 <file>` to skip it. The `--no-dead-code` flag caps the level at 1.

The stack-machine compiler uses a fixed-point pipeline for constant folding.

```go
f := gosetta.Pipelines().FixedPointFactory(build.Types())
return f.FixedPoint(typed.Spec(), build.Settings.MaxOptimizationIterations, constfold.Spec())
```

Lowering initializes its own context. Pass a named initializer to the lowering spec before its rules. A failed stage returns diagnostics directly. Parent pipelines forward those diagnostics without running later steps.

Every pipeline also gets a package `inspect` below it, which runs the same steps and
reports their results. See [Inspect a compilation](inspect.md).

## Runtime and Lean

Keep the compiler's settings and diagnostics in an untagged package such as
`internal/build`. Define a named `Settings`, `Diagnostic`, and `SourceSpan`
there, with `Diagnostics = lean.List[Diagnostic]`. A tagged `Types()` function
can return `gosetta.NewCompilerTypes[Settings](NewDiagnostic)`. Pass it to the
root spec factories and pipeline factories.

`NewDiagnostic` takes the stage, code, message, and optional source span. It
constructs the compiler's diagnostic record and can initialize additional
fields. Preserve the supplied stage, code, message, and span in the result.
A span carries a path and half-open byte offsets. Generated compiler
code imports these runtime types from the compiler's own module. Spec factories
and generation code use the `gosetta` tag.

Gosetta generates only Go. `go-lean transpile` translates all passes and
pipelines, so proofs about them are about the code that runs. For a pass in the package `internal/lowered`, it writes `lowered.lean` with
the namespace `GoLean.«<import path>»`, which contains `Run` and the
functions for each sort, such as `lowerExpr`. Every other Go file in such a
package must also be one that go-lean can model, except tests, specs and what
only opaque functions use.

These functions recurse over the tree. In proofs, unfold one step with
`rw [lowerExpr.eq_def]`. `cbv` evaluates a pass on a concrete tree.

A pipeline contains `Run`, and `RunTracked` if it isn't an analysis pipeline.
`RunTracked` returns a `Step` with the final `Value` and whether a transform
`Changed` it. To prove something about nested pipelines, first prove the result
of each stage, then unfold the pipelines and simplify with these results. For
example, [this proof](https://github.com/frederik-jatzkowski/gosetta/blob/main/examples/stack_machine_compiler/internal/compiler/compiler_proofs.lean)
shows that parse and type errors stop the stack-machine compiler.

Generated parsers, graph constructors and graph analyses are opaque functions.
Lean knows their types and one assumed law each: `diagnosticStage` for the errors
of a parser, [`resolvesKeys`](graphs.md#use-the-graph-in-lean) for `NewGraph`, and
`indexesEntries` for the index of an analysis. The law is in the namespace
`GoLean.«<import path>».Assumptions`.

Mark the local diagnostic constructor and the settings functions of optional and
fixed-point pipelines with `//golean:export`, or `//golean:opaque`.
