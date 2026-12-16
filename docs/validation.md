# Validate an AST

Use a Validation Pass when a rule reads an existing AST and returns a
diagnostic on failure. In MiniCalc, inference attaches the initializer's
type and validation compares it with the type on the declaration.

## Register a check

In the tagged stage spec, select the input variant and register a named Go
function.

```go
func Spec() *gosetta.ValidationSpec {
    return gosetta.NewValidationPass(inferred.Spec()).
        Rule[inferred.LetStmt]().
            Check(checkInitializer).
        EndRule()
}
```

The check takes the concrete variant and returns a `lean.Result` with the
validation package’s generated `CompileError` as its error type. Put the helper in ordinary
Go source so the generated pass can call it with the default build tags.
The success payload is ignored. MiniCalc uses an empty struct.

```go
type valid struct{}

func checkInitializer(stmt inferred.LetStmt) lean.Result[valid, CompileError] {
    if stmt.DeclaredType == inferred.TypeOf(stmt.Init) {
        return lean.Ok[valid, CompileError](valid{})
    }
    return lean.Err[valid](CompileError{
        Stage:   "validation",
        Message: "initializer type does not match declaration",
    })
}
```

## Traversal and error order

The generator derives traversal from the upstream tree schema. It visits
children left to right and checks the current node after its children.
To register several checks on one variant, chain `Check` calls between
`Rule[Variant]()` and `EndRule()`. Those checks run in registration order.
The first failure ends traversal.
On success, the generated `Run` returns the input tree.

MiniCalc runs inference before validation. An inference error later in a
program can therefore surface before an initializer mismatch earlier in
the program.

## Generate and verify

From the module root, the validation tool regenerates the
[MiniCalc pipeline](minicalc.md) through validation.

~~~console
go run -tags=gosetta ./examples/minicalc/tools/validationgen
go test ./examples/minicalc/internal/validation
go tool go-lean verify ./examples/minicalc/internal/validation
~~~

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `NewValidationPass(upstream)` | Derive a validation walk from a syntax, IR, or attribute spec. |
| `Rule[Variant]()` | Select the concrete variant to check. |
| `Check(helper)` | Register a named function that takes the variant and returns `lean.Result[Payload, CompileError]`. Chain checks in execution order. |
| `EndRule()` | Register the checks for that variant. |
