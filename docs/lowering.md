# Lower an AST to an IR

A Lowering Pass has two specs. The IR schema defines the target Go and
Lean types. The mapping says how each source variant produces a target
value. The schema generates first, so mapping specs can use its typed
constructors.

## Define the target

MiniCalc's target is a program record containing a list of operations.
The operations form an enum with a different payload for each instruction.

```go
func Spec() *gosetta.IRSpec {
	f := gosetta.NewIRFactory()
	program := f.Sort("Program")
	op := f.Sort("Op")
	return f.Spec(program,
		f.Record(program, f.ListField("Ops", op)),
		f.Enum(op,
			f.Variant("Push", f.Field[int64]("Value")),
			f.Variant("Load", f.Field[uint32]("Slot")),
			f.Variant("Store", f.Field[uint32]("Slot")),
			f.Variant("Add"),
			f.Variant("Mul"),
			f.Variant("Halt"),
		),
	)
}
```

`Field[T]` adds a Go value field, `SortField` refers to another target sort, and `ListField` adds a `lean.List` of that sort. Sort descriptors can be used before their definitions. The first enum variant supplies the zero value and must have a finite default.

## Map the input variants

Pass one expression for each concrete source variant to `Pass`. Use `For[Variant]()` to bind selectors and helpers to that source variant. Nest an expression inside another expression to supply a value.

```go
f := gosetta.NewLowerPassFactory[Context, CompileError](inferred.Spec(), ir.Spec())
program := f.For[inferred.ProgramNode]()
empty := f.For[inferred.EmptyStatements]()
literal := f.For[inferred.IntLit]()
group := f.For[inferred.GroupExpr]()

// Excerpt from f.Pass(...).
rootRule := program.Build(ir.MakeProgram,
    program.Sequence(
        program.Child[lean.List[ir.Op]](inferred.ProgramNode.UseStatements),
        program.Child[lean.List[ir.Op]](inferred.ProgramNode.UseFinal),
        program.Emit(emitHalt),
    ),
)
emptyRule := empty.Sequence[ir.Op]()
literalRule := literal.Sequence(literal.Emit(emitPush))
groupRule := group.Child[lean.List[ir.Op]](inferred.GroupExpr.UseInner)
```

`Sequence` concatenates its steps from left to right. `Emit` calls a helper that receives the context and original source variant and returns one item in a `lean.Result`. The item type is inferred from typed steps. An empty sequence supplies its item type explicitly. A standalone sequence supplies the rule's result, and a nested sequence supplies one list argument.

`Child[Result](selector)` supplies the lowered result of a selected child. For a source list, it maps the list and supplies a list of results. Use `Splice[Item](selector)` for a source list whose elements each produce a list to concatenate in source order. The source selector's result type is inferred in both cases.

Use `Build` with a named function that takes the supplied values in order and returns one value from the target IR schema. Generation checks its signature. Nest `Build` for intermediate values, use `Field` to read a source field, or use `Compute` for a helper that produces the whole rule result. `Call` takes the context followed by explicit arguments, including read-only table and index inputs from `TableValue` and `IndexValue`.

```go
unless := f.For[surface.UnlessStmt]()
rule := unless.Build(makeUnless,
    unless.Child[core.Expr](surface.UnlessStmt.UseCondition),
    unless.Child[core.Stmt](surface.UnlessStmt.UseBody),
)
```

## Pass context

Declare the context and error type on `NewLowerPassFactory[C, E]`. The generated `Run` takes the context after the tree. Define a named empty record when a pass needs no state and pass its zero value at the call site.

```go
type Context struct{}

// In the compiler driver.
result := lowered.Run(program, lowered.Context{})
```

Wrap a child expression with `WithContext(child, helper)` to derive context for that child and its descendants. The helper takes the current context and the original source variant and returns `lean.Result[C, E]`. It runs once before the child, including for an empty child list. Siblings inherit their parent’s context. The first failure stops the traversal.

## Chain IR passes

An IR schema can be the input to a definition, attribute, validation, or
lowering pass. Each stage declares its direct generated package dependencies
in the composer. Pass the successful result of the earlier lowering into the
next stageâ€™s `Run`.

```go
toCminor := gosetta.NewLowerPassFactory[Layout, CminorError](clight.Spec(), cminor.Spec())
toWasm := gosetta.NewLowerPassFactory[WasmContext, WasmError](cminor.Spec(), wasm.Spec())
```

Definition, attribute, validation, and lowering stages each generate their own
`CompileError`. The stage's fallible helpers return that package's error type.
At the pipeline boundary, convert those failures to the public diagnostic type
while preserving the stage and message.

The chained fixture uses the MiniCalc parser and runs definition collection,
attributes, and validation between two lowerings. Regenerate and check it from
the module root.

```console
go run -tags=gosetta ./examples/minicalc/internal/tooling/testdata/irchain/gen
go test ./examples/minicalc/internal/tooling/testdata/irchain
go tool go-lean transpile ./examples/minicalc/internal/tooling/testdata/irchain/...
lake build
```

## Generate and verify

```console
go run -tags=gosetta ./examples/minicalc/tools/irgen
go run -tags=gosetta ./examples/minicalc/tools/lowergen
go tool go-lean verify ./examples/minicalc/internal/lowered
```

Use `irgen` to regenerate the target types after changing the schema.
Use `lowergen` to regenerate the complete [MiniCalc pipeline](minicalc.md).

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `NewIRFactory()`, `Sort(name)`, `Spec(root, declarations...)` | Name sorts and build the target schema. |
| `Record(sort, fields...)`, `Enum(sort, variants...)`, `Variant(name, fields...)` | Define records and enum payloads. |
| `Field[T](name)`, `SortField(name, sort)`, `ListField(name, sort)` | Declare value, sort, and list fields. |
| `NewLowerPassFactory[C, E](upstream, ir)`, `Pass(rules...)`, `For[Variant]()` | Select the trees, context, error, and variant for lowering. |
| `Build(fn, args...)`, `Compute(helper)`, `Call(helper, args...)` | Apply a constructor or invoke a helper. |
| `Sequence[I](steps...)`, `Emit(fn)` | Concatenate steps or emit a singleton list. |
| `Child[R](selector)`, `Splice[I](selector)`, `Field(selector)` | Lower a child, splice a list of child results, or read a field. |
| `WithContext(child, helper)` | Derive context for a child and its descendants. |
| `TableValue(table)`, `IndexValue(index)` | Supply a read-only dependency to a helper. |
