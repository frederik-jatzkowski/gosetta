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

Gosetta registers its own Lean roots in the managed Lake library with the most specific source directory. Use distinct local `srcDir` values for managed libraries.

After each change, regenerate, translate, and build:

```sh
go tool gosetta generate ./...
go tool go-lean transpile ./...
lake build
```

You can also transpile single packages.

## Make a pass modelable

- Put `//golean:export` on every helper that a spec uses, on the diagnostic constructor, and on the settings functions of optional and fixed-point pipelines. `go-lean transpile` reports missing exports by name.
- Keep helpers within go-lean's subset, or make the pass abstract.
- Every other Go file in the package of a definition, attribute, validation, or lowering pass must be modelable too, except tests and files tagged `gosetta`.

## Know what Lean sees

| Stage | In Lean |
| --- | --- |
| Definition, attribute, validation, lowering | go-lean translates the generated Go into `<package>.lean`, in the namespace `GoLean.«<import path>»`. |
| Transform, graph projection, pipeline | Gosetta generates a separate model in the namespace `Gosetta.«<import path>»`. For a transform, the assumption `matchesModel` connects it to the Go code. |
| Parser, graph analysis, abstract pass | A contract. Enclosing pipelines take the operation and the evidence for its contract as parameters. |

## Prove properties

Proofs about a translated pass refer to `Run` and to the functions for each sort, such as `lowerExpr`. These recurse over the tree. Unfold one step with `rw [lowerExpr.eq_def]`, or evaluate a pass on a concrete tree with `cbv`.

A successful Lean build does not show that a pass is correct. Check that a law connects the pass to the semantics of the language or machine before you claim that the pass preserves them.

## Use Go that go-lean cannot model

Call `.Abstract()` on a validation, attribute, lowering, or transform spec whose helpers need Go outside the subset. The generated Go code stays the same, and Lean gets a contract. For example, convert number literals with `strconv` in an abstract attribute pass:

```go
return f.Pass(f.Indices(), f.Rules(
    f.For[syntax.Number]().Compute(convert.Number),
)).Abstract()
```

- Put these helpers in a package without modeled types, not in the `model` package of an attribute pass.
- The contract of a validation says that success returns the input tree. The other contracts fix only the types of the inputs, including tables and indices, and of the result. Proofs about an abstract pass are conditional on its contract.
- Later passes can still use an index that an abstract attribute pass publishes.
- If a proof should see a language-specific range of numbers, check it in a later modeled pass.
- The contract appears as `//golean:assume abstractBoundary`, on `Apply` for transforms and on `Run` otherwise. Nested pipelines pass on the parameters of their abstract passes.
