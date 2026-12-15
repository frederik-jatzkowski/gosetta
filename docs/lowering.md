# Lower an AST to an IR

A Lowering Pass has two specs. The IR schema defines the target Go and
Lean types. The mapping says how each source variant produces a target
value. The schema generates first, so mapping specs can use its typed
constructors.

## Define the target

MiniCalc's target is a program record containing a list of operations.
The operations form an enum with a different payload for each instruction.

```go
program := gosetta.IRSort("Program")
op := gosetta.IRSort("Op")

return gosetta.NewIRSpec().Root(program).
    Record(program).
        ListField("Ops", op).
    EndRecord().
    Enum(op).
        Variant("Push").Field[int64]("Value").EndVariant().
        Variant("Load").Field[uint32]("Slot").EndVariant().
        Variant("Store").Field[uint32]("Slot").EndVariant().
        Variant("Add").EndVariant().
        Variant("Mul").EndVariant().
        Variant("Halt").EndVariant().
    EndEnum()
```

`Field[T]` adds a Go value field, `SortField` refers to another target sort,
and `ListField` adds a `lean.List` of that sort. Sort descriptors can be
used before their definitions. The first enum variant supplies the zero
value, so it must have a finite default.

## Map the input variants

Register exactly one `Rule[Variant]()…EndRule()` block per source variant. Gosetta infers
one result type per source sort from the rules together. For example, a
literal's `Emit(ir.MakePush, ...)` makes its sequence a `lean.List[ir.Op]`.
An empty sequence can get its item type from another variant of its sort
or from a rule that uses it. Use `Sequence().Item[ir.Op]()` to give an otherwise
ambiguous sequence an item type.

```go
Rule[inferred.ProgramNode]().
    Sequence().
        Child(inferred.ProgramNode.UseStatements).
        Child(inferred.ProgramNode.UseFinal).
        Emit(ir.MakeHalt).
    EndSequence().
    Build(ir.MakeProgram).
EndRule()
```

`Child` lowers and splices a child's sequence. `Emit` adds one operation.
The generated walk evaluates these steps left to right. At the root,
`Build` wraps the completed operation list in an IR program.

Use `Build` with explicit arguments to construct a target node directly.
`Field` reads an input field, `LoweredChild` supplies the result of a
child rule, and `Construct` creates a nested target node. For example, a
desugaring pass could lower an `unless` variant to a core `if`:

```go
Rule[surface.UnlessStmt]().
    Build(core.MakeIf,
        gosetta.Construct(core.MakeNot,
            gosetta.LoweredChild(surface.UnlessStmt.UseCondition)),
        gosetta.LoweredChild(surface.UnlessStmt.UseBody),
        gosetta.Construct(core.MakeEmptyBlock)).
EndRule()
```

`Return` can return a lowered child directly. Use `Compute` for a rule
implemented by a named Go helper, or `Call` to use a helper inside another
expression. Helpers can take typed read-only inputs from `TableValue`
and `IndexValue`. A fallible helper returns a `lean.Result` with the source
syntax's `CompileError`. The first failure ends the walk.

## Generate and verify

```console
go run -tags=gosetta ./examples/minicalc/tools/irgen
go run -tags=gosetta ./examples/minicalc/tools/lowergen
go tool go-lean verify ./examples/minicalc/internal/lowered
```

Use `irgen` to regenerate the target types after changing the schema.
Use `lowergen` to regenerate the complete [MiniCalc pipeline](minicalc.md).

## eDSL reference

### Target IR

| eDSL | Purpose |
| --- | --- |
| `IRSort(name)`, `NewIRSpec().Root(sort)` | Declare a target sort and choose the root sort. |
| `Record(sort).…EndRecord()` | Define a record. |
| `Enum(sort).…EndEnum()`, `Variant(name).…EndVariant()` | Define an enum and its payload variants. |
| `Field[T](name)`, `SortField(name, sort)` | Add a Go value field or a field of a target sort to a record or variant. |
| `ListField(name, sort)` | Add a `lean.List` of the target sort to a record. |

### Lowering rules

| eDSL | Purpose |
| --- | --- |
| `NewLowerPass(upstream, ir)`, `Rule[Variant]()`, `EndRule()` | Map each source variant to a target result. |
| `Build(constructor, args...)`, `Compute(helper, args...)`, `Return(arg)` | Construct a target value, call a named helper, or return an argument. |
| `Sequence()`, `Item[T]()` | Start a list-producing rule and optionally specify the item type before its steps. |
| `Child(selector)`, `Emit(fn, args...)` | Splice a child’s lowered list or append one item. Steps run in declaration order. |
| `EndSequence()` | Finish the sequence. Follow it with `EndRule()` or `Build(constructor).EndRule()` to wrap the list. |
| `Field(selector)`, `LoweredChild(selector)` | Read a source field or get a child’s lowered result. |
| `Construct(constructor, args...)`, `Call(helper, args...)` | Build a nested target value or invoke a helper as an argument. |
| `TableValue(table)`, `IndexValue(index)` | Pass a typed definition table or attribute index to a helper. |
