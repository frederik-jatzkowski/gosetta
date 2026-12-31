# Validate an AST

Use a Validation Pass when a rule reads an existing AST and returns a
diagnostic on failure. In MiniCalc, inference attaches the initializer's
type and validation compares it with the type on the declaration.

## Register a check

In the tagged stage spec, pass a named Go function to the factory. Go infers the input variant from the helper signature.

```go
func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(inferred.Spec())
	return f.Pass(
		f.Check(checkInitializer),
	)
}
```

The check takes the concrete variant and returns a `lean.Result` with the
shared `build.Diagnostics` as its error type. Put the helper in ordinary
Go source so the generated pass can call it with the default build tags.
The success payload is ignored. MiniCalc uses an empty struct.

```go
type valid struct{}

func checkInitializer(stmt inferred.LetStmt) lean.Result[valid, build.Diagnostics] {
    if stmt.DeclaredType == inferred.TypeOf(stmt.Init) {
        return lean.Ok[valid, build.Diagnostics](valid{})
    }
    return lean.Err[valid](lean.Cons(build.NewDiagnostic("validation", "validation.initializer_type", "initializer type does not match declaration", stmt.Span), build.Diagnostics{}))
}
```

## Choose how failures are reported

Use `Pass` for fail-fast validation. The first failing check ends the pass
and returns that check's diagnostics in their original order.

Use `CollectingPass` to run every check and report all findings from the stage.
Later checks on the same node still run after a failure.

```go
return f.CollectingPass(
    f.Check(checkInitializer),
    f.Check(checkBinding),
)
```

## Traversal and diagnostic order

The generator derives traversal from the upstream tree schema. It visits
children in schema field order and list elements from head to tail. Both modes
check each node after its children and run checks for the same variant in
registration order. Collecting validation concatenates each failing check's
diagnostics in that order, preserving the order within each group and any
source spans supplied by the check.

On success, the generated `Run` returns the input tree. A failure in either
mode stops the enclosing pipeline before it runs a later stage.

MiniCalc runs inference before validation. An inference error later in a
program can therefore surface before an initializer mismatch earlier in
the program.

## Use Go that go-lean cannot model

go-lean models a subset of Go. Validation, attribute, transform and lowering
passes have an `Abstract` modifier for helpers outside this subset. The
generated Go code stays the same. In Lean, a contract replaces the model of the
pass, and enclosing pipelines take it as a parameter. You only need this if you
[model the compiler in Lean](generation.md#work-without-verification-first).

A typical case is converting number literals, which the lexer and parser keep
as text. An attribute pass adds the value to the node:

```go
func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(numberedtree.Spec(), syntax.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[syntax.Number]().Compute(convert.Number),
	)).Abstract()
}
```

The helper is ordinary Go and can use the standard library:

```go
package convert

func Number(node numberedmodel.Number) lean.Result[uint64, build.Diagnostics] {
	value, err := strconv.ParseUint(node.Text, 10, 64)
	if err != nil {
		return lean.Err[uint64](lean.Cons(build.NewDiagnostic("numbered", "numbered.range", "number does not fit in 64 bits", node.Span), build.Diagnostics{}))
	}
	return lean.Ok[uint64, build.Diagnostics](value)
}
```

Put such helpers in a package of their own. go-lean checks every Go file of a
modeled package, and the `model` package of an attribute pass contains modeled
types.

The contract of a validation pass states that success returns the input tree.
The other contracts fix only the types. Proofs about an abstract pass therefore
need their own assumptions about it.

## Generate and verify

Run these commands from the module root to regenerate and check the
[MiniCalc pipeline](minicalc.md).

~~~console
task gosetta:generate
go test ./examples/minicalc/internal/validation
go tool go-lean verify ./examples/minicalc/internal/validation
~~~

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `Passes().ValidationFactory(upstream)` | Create a validation factory for a tree. |
| `Check(helper)` | Describe a named function that takes the variant and returns `lean.Result[Payload, E]`. |
| `Pass(checks...)` | Build a fail-fast pass. |
| `CollectingPass(checks...)` | Build a pass that combines diagnostics from every failing check. |
| `(*ValidationSpec).Abstract()` | Replace the Lean model with a contract. |
