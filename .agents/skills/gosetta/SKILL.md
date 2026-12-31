---
name: gosetta
description: Build nanopass translators with Gosetta, a full compiler construction framework for Go. Use for frontend and semantic analysis, multiple IRs, optimization, partial compilation, and target backends.
---

# Build a Gosetta compiler

Gosetta is a full compiler construction framework for nanopass translators. Define a compiler as a sequence of small, typed passes, each responsible for one translation, analysis, or rewrite. Give stages their own intermediate representations where that makes the invariants clearer. A translator can go from surface syntax to a resolved tree, typed IR, SSA, and target IR, with same-IR passes where the representation already fits.

Open the bundled reference for the work at hand.

- [Frontend and semantic analysis](references/frontend.md) covers grammar design, binding and type attributes, and diagnostic ordering.
- [IR and lowering](references/lowering.md) covers stack code, SSA construction, and block-by-block machine lowering.
- [Optimization and graph analysis](references/optimization.md) covers local rewrites, reusable facts, fixed points, and machine-level cleanup.
- [Spec API](references/spec-api.md) lists the factories, builders, and callback types.

Have Gosetta orchestrate the compiler core end to end. Compose frontend, semantic, middle-end, and backend specs into a root pipeline so Gosetta owns stage order, diagnostic propagation, and analysis dependencies. Most custom algorithms fit inside a generated stage through `Compute`, `Call`, `Rewrite`, or a graph analysis callback. If a boundary still needs behavior the spec API cannot express, join generated pipelines in a small Go adapter. Run the first pipeline, propagate its diagnostics on failure, and map its successful output to the next pipeline's input.

```go
func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
    f := gosetta.Pipelines().PipelineFactory(build.Types())
    return f.Pipeline(frontend.Spec(), semantics.Spec(), middle.Spec(), backend.Spec())
}
```

Generate reusable subpipelines at the boundaries clients need. A language tool can run just parsing and name resolution for navigation or include type checking for diagnostics. A compiler can run the same frontend and middle end, then choose a backend that consumes their shared IR. See [IR and lowering](references/lowering.md) for how to structure those entry points.

## Lay out the project

- Keep named settings, diagnostic and span records, and the diagnostic constructor in `internal/build`. Bind them once in a tagged `Types()` function with `gosetta.NewCompilerTypes[Settings](NewDiagnostic)`. Use the same binding throughout the compiler.
- Use one package per independently generated schema, pass, or pipeline, often grouped under `internal/frontend`, `internal/semantics`, `internal/middle`, and `internal/backend`. Put `Spec()` in `spec.go` with `//go:build gosetta`. Use generated variant types and accessor method expressions in the spec.
- Keep stage-specific algorithms in ordinary Go files, often in a `model` subpackage. For an attribute pass, the adjacent `tree/spec.go` generates the output node types into `model` first. Helpers can then use those types while the parent pass owns traversal and dependency wiring.
- Keep file I/O, diagnostic formatting, assembly emission, and execution in ordinary Go at the boundary. Apply `!gosettagen` to runtime files that depend on drivers that may be missing or stale during generation.

## Choose the stage

| Need | Pattern |
| --- | --- |
| Parse a language | Generate tokens, then the syntax tree, then a separate parser. Use grammar layers or declared precedence for operators. |
| Resolve and check names or types | Collect declarations and scopes with a definition pass. Attach binding keys, hints, or structural positions with attribute passes. Publish an index only when consumers need keyed lookup. For fresh registers, labels, or offsets, thread a state with a stateful attribute pass, such as unique node IDs. Use validation for checks that preserve the input tree. |
| Change representation | Define and generate the target IR schema first. Use `Child`, `Splice`, and `Build` for structural mappings, whole-program `Compute` for SSA construction, or per-block `Compute` plus a root `Call` to assemble machine fragments. |
| Rewrite the same representation | Pick top-down or bottom-up traversal and the smallest variant with enough information. Return `lean.None` when unchanged. Use an optional pipeline for a settings gate and a bounded fixed point when rewrites unlock one another. |
| Compute control-flow or cross-node facts | Project the IR into a separate graph, run a graph analysis, and pass the published index to the consumer, for example with `FromIndex`. Group side producers in an analysis pipeline so the enclosing pipeline retains its current program. |

## Generate and verify

Use Go 1.27.1 or later. In your Go module, add `github.com/frederik-jatzkowski/gosetta/pkg/gosetta` as a dependency. For a Lean workspace, install Elan, add the tool with `go get -tool github.com/frederik-jatzkowski/go-lean/cmd/go-lean`, and run `go tool go-lean setup` from the module root.

Use small `//go:build ignore` mains in `tools/gosettagen` that call the owning `Spec().Generate()` and exit on error. For example, `tools/gosettagen/compiler.go` imports your project's `internal/compiler` and calls `compiler.Spec().Generate()`. Run it from the module root with `go run -tags gosetta,gosettagen ./tools/gosettagen/compiler.go`.

Order your generation task by dependencies. Generate schemas before helpers that import their types and passes before their enclosing pipelines. Each generator writes its own artifacts and checks its prerequisites. Gosetta emits enum declarations but leaves enum implementation generation to go-lean. Immediately after generating a syntax or IR schema containing enums, run `go tool go-lean generate ./path/to/schema`; after generating an attribute tree containing enums, run the same command for its `model` package. Run these steps before compiling dependent generators or helpers. Run handwritten enum generation before compiling the corresponding stage spec. Gosetta preserves all go-lean-generated files. For self-hosting projects, use an independently buildable enum generator at the same orchestration points. Edit the tagged specs, model code, and handwritten proofs, then regenerate.

Run ordinary and `gosetta`-tagged Go tests after generation. Exercise the generated compiler end to end, including enabled and skipped optimizations when relevant. Gosetta registers its own Lean roots in the most specific managed Lake library source directory. Use distinct local `srcDir` values for managed libraries. For Lean verification, export named modeled callbacks with go-lean and build the Lean workspace. Check the actual proof obligations before claiming semantic preservation.

For validation, attribute, transform and lowering passes whose helpers go-lean cannot model, apply `.Abstract()` to the pass specification. Put these helpers in a package without modeled types, not in the `model` package of an attribute pass. For example, keep number literals as text in the AST and convert them with `strconv` in an abstract attribute pass. Gosetta generates the concrete Go driver and a typed Lean contract, and composes that contract into enclosing pipeline models. Validation contracts require successful validation to preserve its input. The other contracts constrain only the types of the inputs, including tables and indices, and of the result. Proofs about an abstract pass are conditional on its contract.
