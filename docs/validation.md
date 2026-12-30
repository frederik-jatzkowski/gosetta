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

## Generate and verify

From the module root, the validation tool regenerates the
[MiniCalc pipeline](minicalc.md) through validation.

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
