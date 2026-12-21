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
    return lean.Err[valid](build.SingleDiagnostic("validation", "validation.initializer_type", "initializer type does not match declaration"))
}
```

## Traversal and error order

The generator derives traversal from the upstream tree schema. It visits
children left to right and checks the current node after its children.
Pass multiple `Check` descriptors to `Pass` to register several checks for the same variant. They run in argument order.
The first failure ends traversal.
On success, the generated `Run` returns the input tree.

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
| `Pass(checks...)` | Build the pass from checks in execution order. |
