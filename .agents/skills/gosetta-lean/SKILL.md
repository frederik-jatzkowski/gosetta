---
name: gosetta-lean
description: Model and verify a Gosetta compiler in Lean with go-lean. Use together with the gosetta skill when the user wants Lean models, laws, or proofs for compiler passes, or when a project already has a lakefile.toml. Not needed to build a compiler.
---

# Verify a Gosetta compiler

This skill adds Lean verification to a compiler built with the [gosetta skill](../gosetta/SKILL.md). Read that skill first for specs, passes, and generation. Use the go-lean skill for its Go subset, directives, laws, and proofs. `go tool go-lean setup` installs it.

Get the compiler working before you model it. Verify single passes once their design has settled. Modeled does not mean proven, so write proofs only for the properties the user asks for.

## Set up

Install Elan, then run from the module root:

```sh
go get -tool github.com/frederik-jatzkowski/go-lean/cmd/go-lean
go tool go-lean setup
```

After each change, regenerate, translate, and build:

```sh
go tool gosetta generate ./...
go tool go-lean transpile ./...
lake build
```

You can also transpile single packages.

## Make a pass modelable

- Put `//golean:export` on every helper that a spec uses, on the diagnostic constructor, and on the settings functions of optional and fixed-point pipelines. `go-lean transpile` reports missing exports by name.
- Keep helpers within go-lean's subset, or mark them with `//golean:opaque` instead of `//golean:export`.
- Every other Go file in the package of a definition, attribute, validation, transform, or lowering pass, a graph projection, or a pipeline must be modelable too, except tests, files tagged `gosetta`, and what only opaque functions use.

## Know what Lean sees

| Stage | In Lean |
| --- | --- |
| Definition, attribute, validation, transform, lowering, graph projection, pipeline | go-lean translates the generated Go into `<package>.lean`, in the namespace `GoLean.«<import path>»`. |
| Parser, graph constructor, graph analysis | An opaque function with one assumed law, `diagnosticStage`, `resolvesKeys` or `indexesEntries`, in `GoLean.«<import path>».Assumptions`. |

## Prove properties

Proofs about a translated pass refer to `Run` and to the functions for each sort, such as `lowerExpr`. These recurse over the tree. Unfold one step with `rw [lowerExpr.eq_def]`, or evaluate a pass on a concrete tree with `cbv`.

The `inspect` package below a pipeline is ordinary Go for debugging and is not modeled.

A pipeline contains `Run`, and `RunTracked` if it is not an analysis pipeline. `RunTracked` returns a `Step` with the fields `Value` and `Changed`. For nested pipelines, prove the result of each stage first, then unfold the pipelines with `simp [Run, RunTracked, stageResult, Except.toOption]`.

A successful Lean build does not show that a pass is correct. Check that a law connects the pass to the semantics of the language or machine before you claim that the pass preserves them.

## Use Go that go-lean cannot model

Mark the helper with `//golean:opaque`. Lean then knows its type but not its body, and still sees the pass around it. For example, convert number literals with `strconv`:

```go
//golean:opaque
func Number(node syntax.Number) lean.Result[uint64, build.Diagnostics] { /* strconv */ }
```

- This works for the helpers of every pass. The spec and the generated Go code stay the same.
- Functions, variables, and types that only opaque helpers use need no directive.
- State what a proof needs with `//golean:assume` on the helper, and name that law as a condition in the theorem. Nothing checks that the Go code meets it.
- If a proof should see a language-specific range of numbers, check it in a later modeled helper.
