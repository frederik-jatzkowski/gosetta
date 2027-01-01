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
	f := gosetta.IR().Factory(build.Types())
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

`Field[T]` adds a Go value field, `SortField` refers to another target sort, `ListField` adds a `lean.List` of that sort, and `OptionalField` a `lean.Option`. `Field` also accepts a `lean.List` of a scalar or named value struct. A generated go-lean enum is not a field type. Define it as a sort of the tree instead. Sort descriptors can be used before their definitions.

Sorts may contain each other, for example a composite type with a list of items that have a type. The first enum variant supplies the zero value and must have a finite default. Lists and optional fields are empty by default. A record cannot contain itself through direct and optional fields alone, because Go stores them inline. Put an enum or a list in between.

`Span()` adds the field `Span lean.Option[build.SourceSpan]` to a variant or
record. Lowering is the only place where you decide about source spans, and
later passes over the IR keep them. The constructor takes the span in field
order, and `Field` reads it from the source node:

```go
f.Variant("Load", f.Span(), f.SortField("Target", register))

load := f.For[typed.Load]()
load.Build(mir.MakeLoad,
    load.Field(typed.Load.UseSpan),
    load.Child[mir.Register](typed.Load.UseTarget),
)
```

Generated errors about nodes without a span have no position. The name `Span`
is reserved for this field.

## Map the input variants

Pass a context initializer and one expression for each reached source variant to `Pass`. Use `For[Variant]()` to bind selectors and helpers to that source variant. Nest an expression inside another expression to supply a value.

A sort is reached if it is the root, or if a rule of a reached variant selects it with `Child` or `Splice`. Every variant of a reached sort needs a rule, and no other variant may have one. Generation reports both cases:

| Error | Cause |
| --- | --- |
| `missing lowering rule for Halt, reached through Block.Terminator` | A reached variant has no rule. |
| `unused lowering rule for Edge: no Child or Splice reaches it` | The rule would never run. Remove it, or add the missing `Child` or `Splice`. |

A `Compute` or `Call` helper that handles a part of the tree itself does not reach that part.

```go
f := gosetta.IR().LoweringFactory[Context](optir.Spec(), ir.Spec())
program := f.For[optir.Program]()
noop := f.For[optir.Noop]()
literal := f.For[optir.Literal]()

// Excerpt from f.Pass(...).
rootRule := program.Build(ir.MakeProgram,
    program.Sequence(
        program.Splice[ir.Op](optir.Program.UseStatements),
        program.Child[lean.List[ir.Op]](optir.Program.UseFinal),
        program.Emit(emitHalt),
    ),
)
noopRule := noop.Sequence[ir.Op]()
literalRule := literal.Sequence(literal.Emit(emitPush))
```

`Sequence` concatenates its steps from left to right. `Emit` calls a helper that receives the context and original source variant and returns one item in a `lean.Result`. The item type is inferred from typed steps. An empty sequence supplies its item type explicitly. A standalone sequence supplies the rule's result, and a nested sequence supplies one list argument.

`Child[Result](selector)` supplies the lowered result of a selected child. For a source list, it maps the list and supplies a list of results. For an optional part, the result is a `lean.Option`, and an absent part stays absent. Use `Splice[Item](selector)` for a source list whose elements each produce a list to concatenate in source order. `Splice` also accepts an optional part, which contributes no items if it is absent. The source selector's result type is inferred in both cases.

Use `Build` with a named function that takes the supplied values in order and returns one value from the target IR schema. Generation checks its signature. Nest `Build` for intermediate values, use `Field` to read a source field, or use `Compute` for a helper that produces the whole rule result. `Call` takes the context followed by explicit arguments, including read-only table and index inputs from `TableValue` and `IndexValue`.

```go
unless := f.For[surface.UnlessStmt]()
rule := unless.Build(makeUnless,
    unless.Child[core.Expr](surface.UnlessStmt.UseCondition),
    unless.Child[core.Stmt](surface.UnlessStmt.UseBody),
)
```

## Pass context

Declare the context type on `IR().LoweringFactory[C]`. Pass a named `func(Program) C` initializer as the first argument to `Pass`. The generated `Run` initializes context internally.

```go
type Context struct{}

func InitialContext(optir.Program) Context { return Context{} }

// Pass the initializer before the rules in the lowering spec.
return f.Pass(loweredmodel.InitialContext, rootRule, noopRule, literalRule)
```

Wrap a child expression with `WithContext(child, helper)` to derive context for that child and its descendants. The helper takes the current context and the original source variant and returns `lean.Result[C, build.Diagnostics]`. It runs once before the child, including for an empty child list or an absent child. Siblings inherit their parent’s context. The first failure stops the traversal.

## Chain IR passes

An IR schema can be the input to a definition, attribute, validation, or
lowering pass. Put an earlier lowering and its consumer in the same pipeline
to thread the earlier result into the next pass.

```go
toCminor := gosetta.IR().LoweringFactory[Layout](clight.Spec(), cminor.Spec())
toWasm := gosetta.IR().LoweringFactory[WasmContext](cminor.Spec(), wasm.Spec())
```

For fresh registers and labels, number the nodes with a
[stateful attribute pass](attributes.md#carry-a-state-through-the-tree) before the
lowering, and derive the names from the IDs.

Fallible lowering helpers return shared diagnostics. The generated pipeline
forwards them to its caller.

A helper of `Emit`, `Compute`, or `Call` can return a scalar, a named struct, or a
go-lean type such as `lean.List` or `lean.Option`, also nested. Generation reports
slices, arrays, maps, pointers, functions, and interfaces with methods, also in the
exported fields of a struct. Use `lean.List` instead of a slice. The context can have
any type.

The chained fixture uses the MiniCalc parser and runs definition collection,
attributes, and validation between two lowerings. Regenerate and check it from
the module root.

```console
task gosetta:generate
go test ./examples/minicalc/internal/tooling/testdata/irchain
lake build
```

## Generate and verify

```console
task gosetta:generate
go tool go-lean verify ./examples/minicalc/internal/lowered
```

This regenerates the target types and the complete [MiniCalc pipeline](minicalc.md).

## eDSL reference

| eDSL | Purpose |
| --- | --- |
| `IR().Factory(build.Types())`, `Sort(name)`, `Spec(root, declarations...)` | Name sorts and build the target schema. |
| `Record(sort, fields...)`, `Enum(sort, variants...)`, `Variant(name, fields...)` | Define records and enum payloads. |
| `Field[T](name)`, `SortField(name, sort)`, `ListField(name, sort)`, `OptionalField(name, sort)` | Declare value, sort, list, and optional fields. |
| `IR().LoweringFactory[C](upstream, ir)`, `Pass(initializer, rules...)`, `For[Variant]()` | Select the trees, context, and variant for lowering. The upstream is the spec that declares the tree: a syntax, IR, or attribute spec, not a lowering or validation. |
| `Build(fn, args...)`, `Compute(helper)`, `Call(helper, args...)` | Apply a constructor or invoke a helper. |
| `Sequence[I](steps...)`, `Emit(fn)` | Concatenate steps or emit a singleton list. |
| `Child[R](selector)`, `Splice[I](selector)`, `Field(selector)` | Lower a child, list, or optional part, splice the lists that children produce, or read a field. |
| `WithContext(child, helper)` | Derive context for a child and its descendants. |
| `TableValue(table)`, `IndexValue(index)` | Supply a read-only dependency to a helper. |
