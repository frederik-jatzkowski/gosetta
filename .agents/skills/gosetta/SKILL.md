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
- Keep file I/O, diagnostic formatting, assembly emission, and execution in ordinary Go at the boundary.

## Choose the stage

| Need | Pattern |
| --- | --- |
| Parse a language | Generate tokens, then the syntax tree, then a separate parser. Use grammar layers or declared precedence for operators. |
| Resolve and check names or types | Collect declarations and scopes with a definition pass. Attach binding keys, hints, or structural positions with attribute passes. Publish an index only when consumers need keyed lookup. For fresh registers, labels, or offsets, thread a state with a stateful attribute pass, such as unique node IDs. Use validation for checks that preserve the input tree. |
| Change representation | Define and generate the target IR schema first. Use `Child`, `Splice`, and `Build` for structural mappings, whole-program `Compute` for SSA construction, or per-block `Compute` plus a root `Call` to assemble machine fragments. |
| Rewrite the same representation | Pick top-down or bottom-up traversal and the smallest variant with enough information. Return `lean.None` when unchanged. Use an optional pipeline for a settings gate and a bounded fixed point when rewrites unlock one another. |
| Compute control-flow or cross-node facts | Project the IR into a separate graph, run a graph analysis, and pass the published index to the consumer, for example with `FromIndex`. Group side producers in an analysis pipeline so the enclosing pipeline retains its current program. |

## Generate and test

Use Go 1.27.1 or later. In your Go module, add `github.com/frederik-jatzkowski/gosetta/pkg/gosetta` as a dependency. Helpers use `lean.List`, `lean.Option`, and `lean.Result` from `github.com/frederik-jatzkowski/go-lean/pkg/lean`. This is an ordinary Go package and needs no Lean installation.

Add the generator with `go get -tool github.com/frederik-jatzkowski/gosetta/cmd/gosetta`. Then regenerate everything from the module root:

```sh
go tool gosetta generate ./...
```

`gosetta generate` finds every `Spec()` in files tagged `gosetta`, orders the specs by their imports, and includes specs of the same module they depend on. It also implements the enums declared with `//golean:generate:enum`. It writes only when every stage succeeds, and deletes generated files that no longer belong to a spec. Use `--check` to fail on missing, outdated, or leftover files. Name packages under `testdata` explicitly, since `./...` skips them. Edit the tagged specs and helpers, then regenerate. Never edit generated files.

Gosetta reads specs and never runs them. A spec and the functions it calls to build one may contain only `:=`, Gosetta calls, calls of other such functions, constants, references to types and helpers, and a `return`. Write out repeated rules instead of using loops, conditions, or closures. Helper functions can contain any Go code. The helpers of transforms and graph projections must be in the `model` package of their pass.

Run ordinary and `gosetta`-tagged Go tests after generation. Exercise the generated compiler end to end, including enabled and skipped optimizations when relevant.

## Prefer helpers that can be verified later

Write new helpers in the style that go-lean can model where this costs little. Adding verification then needs few rewrites.

- Write pure, total functions with one unnamed result. Return failures as a `lean.Result`.
- Use `lean.List`, `lean.Option`, `lean.OrderedMap`, and `lean.OrderedSet` instead of slices, pointers, and maps.
- Initialize locals once with `:=` and return early instead of reassigning.
- Traverse with `lean.FoldList` or `lean.FoldN` and a named step function instead of a loop or closure.
- Declare enums with `//golean:generate:enum`, and write out all fields in struct literals.
- Avoid package variables, interfaces, function values, and your own generics.
- Keep code that needs other Go, such as `strconv`, in small helpers in a package of its own, and give it a pass of its own if possible. That pass can become abstract later without affecting the others.

This is a preference, not a requirement. Use ordinary Go when the restricted style makes an algorithm unclear or too slow, and don't rewrite working helpers only for this.

## Optional: verify in Lean

Building a compiler needs no Lean. When the user asks for Lean models or proofs, use the add-on skill `gosetta-lean`. If it is missing, install it with `go tool gosetta skills install --lean`.
