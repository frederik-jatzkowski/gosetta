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
literal's `Emit(emitPush)` produces a `lean.List[ir.Op]` because the helper's
result carries an `ir.Op`.
An empty sequence can get its item type from another variant of its sort
or from a rule that uses it. Use `Sequence().Item[ir.Op]()` to give an otherwise
ambiguous sequence an item type.

```go
Rule[inferred.ProgramNode]().
    Build(ir.MakeProgram).
    Sequence().
        Child(inferred.ProgramNode.UseStatements).
        Child(inferred.ProgramNode.UseFinal).
        Emit(emitHalt).
    EndSequence().
    EndBuild().EndRule()
```

`Child` lowers and splices a child's sequence. `Emit` calls a helper that receives the context and original source variant and returns one operation in a `lean.Result`.
The generated walk evaluates these steps left to right. At the root,
`Build` wraps the completed operation list in an IR program.

A standalone sequence returns the list directly. In the stack-machine
example, `AddExpr` lowers the right operand before the left.

```go
Rule[typed.AddExpr]().Sequence().
    Child(typed.AddExpr.UseRight).
    Child(typed.AddExpr.UseLeft).
    Emit(emitAdd).
    EndSequence().EndRule()
```

A named function passed to `Build` takes exactly the values supplied by the
builder, in order, and returns one value from the target IR schema. This
convention applies to generated constructors and handwritten functions.
A completed sequence supplies a single list. Each explicit argument or
fluent `Child` supplies one value. `Field` reads a source field, and `Arg`
appends an argument after a child.

```go
Rule[surface.UnlessStmt]().
    Build(makeUnless).
    Child(surface.UnlessStmt.UseCondition).
    Child(surface.UnlessStmt.UseBody).
    EndBuild().EndRule()

func makeUnless(condition core.Expr, body core.Stmt) core.Stmt {
    return core.MakeIf(core.MakeNot(condition), body, core.MakeEmptyBlock())
}
```

A child or context failure stops the walk before the build function runs.

Use `Rule[Variant]().Child(selector).EndRule()` to return a lowered child directly.
Use `Compute(helper)` when a helper produces the whole rule result. Like an
`Emit` helper, it takes the context and the original source variant and returns
a `lean.Result` with the lowering package’s generated `CompileError`. `Call` takes the
context followed by its explicit arguments, including read-only table and index
inputs where needed. The first failure ends the walk.

Declare the context using `NewLowerPass[C]`. A custom context is the second
argument to `Run` and is forwarded to children by default. Use `NewLowerPass[struct{}]`
for a pass whose `Run` needs no context argument. Its helpers take the generated
`EmptyContext` type, which go-lean can model as a named record.

Use `Child(selector).WithContext(helper)` to derive a context for one child.
The helper takes the current context and the original parent variant, and
returns `lean.Result[C, CompileError]`. The generated walk calls it once
before visiting the child. Descendants inherit the returned context and
siblings inherit their parent's context. A helper failure stops the walk
before visiting the child.

## Chain IR passes

An IR schema can be the input to a definition, attribute, validation, or
lowering pass. Each stage declares its direct generated package dependencies
in the composer. Pass the successful result of the earlier lowering into the
next stage’s `Run`.

```go
toCminor := gosetta.NewLowerPass[Layout](clight.Spec(), cminor.Spec())
toWasm := gosetta.NewLowerPass[WasmContext](cminor.Spec(), wasm.Spec())
```

For a source list, constructor `Child` lowers each element and passes the
resulting list as one argument. In a sequence, `Child` splices the sequence
produced by each element in order. A context helper runs once before the list,
including for an empty list. It supplies the same context to each element.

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
| `NewLowerPass[C](upstream, ir)`, `Rule[Variant]()`, `EndRule()` | Map each source variant to a target result. |
| `Build(fn, args...).EndBuild()`, `Compute(helper)`, `Return(arg)` | Assemble a target value from supplied arguments, call a whole-rule helper, or return an argument. |
| `Sequence()`, `Item[T]()` | Start a list-producing rule and optionally specify the item type before its steps. |
| `Child(selector)`, `Emit(fn)` | Use a lowered child or append one emitted item in a sequence. Each child in `Build` outside a sequence supplies one argument. Steps run in declaration order. |
| `EndSequence()` | Finish the sequence. Within `Build(fn).Sequence()`, close with `EndBuild().EndRule()`. Standalone sequences close with `EndRule()`. |
| `Field(selector)`, `Arg(arg)` | Read a source field or append an argument to a constructor. |
| `Child(selector).WithContext(helper)` | Derive the context for the selected child and its descendants. |
| `Construct(constructor, args...)`, `Call(helper, args...)` | Build a nested target value or invoke a helper as an argument. |
| `TableValue(table)`, `IndexValue(index)` | Pass a typed definition table or attribute index to a helper. |
