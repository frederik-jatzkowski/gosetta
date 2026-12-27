# Generate passes and pipelines

Run `task gosetta:generate` from a clean checkout to generate the example compilers and their fixtures. Use `task test` for the Go tests or `task verify` for the Lean build. Both tasks generate their prerequisites.

A generator is a named Go file under `tools/gosettagen`. For example, `typed.go` runs the full attribute pass:

```go
//go:build ignore

package main

import (
    "log"
    "example.com/compiler/internal/typed"
)

func main() {
    if err := typed.Spec().Generate(); err != nil {
        log.Fatal(err)
    }
}
```

```sh
go run -tags gosetta,gosettagen ./tools/gosettagen/typed_tree.go
go tool go-lean generate ./internal/typed/model
go run -tags gosetta,gosettagen ./tools/gosettagen/typed.go
```

`Generate` resolves the spec's package from its defining source file and writes that package's Go and Lean artifacts. A generator checks its prerequisites without regenerating them. Generated runtime drivers use the `!gosettagen` build constraint so an outdated driver does not prevent rebuilding its spec. Run these commands from the example compiler directory after generating the stage’s prerequisites. The tree generator calls `typedtree.Spec().Generate()` first. It writes the output node and enum declarations to `typed/model`. The explicit go-lean generation command then produces the enum implementation so Go can compile helpers before running the full pass generator. Use the same sequence for enum-bearing syntax and IR schemas, targeting their schema package. Gosetta owns its generated files and preserves go-lean-generated files during regeneration. Self-hosting projects can invoke a standalone enum generator in this sequence. The full generator writes the pass and any published index. Track the handwritten specs, helpers, and proofs. Generate the Go and Lean artifacts locally.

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

Call `reachabilitypipeline.Spec().Generate()` after generating its passes and before generating the enclosing pipeline. The enclosing driver calls the generated analysis driver with the current program and any earlier results the analysis requires. Here the analysis passes the projected graph to reachability, and the enclosing pipeline gives the original program and reachability index to the transform. Use direct producer specs where a dependency cannot be derived from the pass's upstream spec.

An optional pipeline returns its declared input tree type. Its mandatory predicate is a named `//golean:export` function of type `func(Settings) bool` or a value-receiver method expression with that type.

```go
f := gosetta.Pipelines().OptionalFactory(build.Types())
return f.Optional(optir.Spec(), build.Settings.ShouldEliminateDeadCode,
    reachabilitypipeline.Spec(), deadlet.Spec())
```

Generate the optional spec before its enclosing pipeline. A skipped pipeline returns the incoming tree directly. When the enabled body returns an attributed descendant of the input, the driver keeps the final tree’s edits and removes the attributes added after the declared input. MiniCalc runs dead-code elimination at optimization level 2 or higher and defaults to level 2. Use `minicalc --optimization 1 <file>` or `minicalc -O 1 <file>` to skip it. The `--no-dead-code` flag caps the level at 1.

The stack-machine compiler uses a fixed-point pipeline for constant folding.

```go
f := gosetta.Pipelines().FixedPointFactory(build.Types())
return f.FixedPoint(typed.Spec(), build.Settings.MaxOptimizationIterations, constfold.Spec())
```

Lowering initializes its own context. Pass a named initializer to the lowering spec before its rules. A failed stage returns diagnostics directly. Parent pipelines forward those diagnostics without running later steps.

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

The generated Lean drivers use the same call order and data bindings as their
Go counterparts. Model the local constructor with `//golean:export`. Parser
and other abstract stages continue to use contracts.

Gosetta places its generated Lean pass roots in the managed Lake library with the most specific matching local `srcDir`. Define distinct source directories and use a managed roots block for each library. Gosetta preserves handwritten roots and go-lean managed roots.
