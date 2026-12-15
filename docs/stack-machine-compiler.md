# Build the stack-machine compiler

This example adapts the [go-lean stack-machine compiler](https://frederik.jatzkow.ski/go-lean/examples/proven/stack_machine_compiler/)
to gosetta's generated passes and typed stack instructions.
Run the sample expression from the module root.

```console
go run ./examples/stack_machine_compiler/cmd/stack-machine-compiler "and eq add 255 1 0 not false"
Bool: true
```

Each spec below comes from the working example.

## 1. Describe the tokens

~~~go
func Spec() *gosetta.TokenSpec {
	return gosetta.NewTokenSpec().
		Symbol("Add", "add").
		Symbol("Sub", "sub").
		Symbol("Eq", "eq").
		Symbol("Lt", "lt").
		Symbol("And", "and").
		Symbol("Not", "not").
		Symbol("True", "true").
		Symbol("False", "false").
		Pattern("LeadingZero", "0[0-9]+").EndPattern().
		Pattern("Int", "[0-9]+").Int64("Value").EndPattern().
		Pattern("InvalidWord", "[!-~]+").EndPattern().
		Skip("Whitespace", `[ \t\r\n]+`)
}
~~~

The lexer accepts decimal numerals and keywords separated by space, tab,
CR, or LF. Its fallback word rule wins on a longer match, so `notfalse`
is rejected as one word. An earlier rule rejects multi-digit numerals
starting with zero. The lexer carries integers as `int64` payloads for
the type pass to check.

## 2. Define the prefix grammar and AST

~~~go
func Spec() *gosetta.SyntaxSpec {
	program := gosetta.NonTerminal("Program")
	expr := gosetta.NonTerminal("Expr")
	return gosetta.NewSyntaxSpec().Start(program).
		Production(program).Child(expr, "Expression").As("ProgramNode").EndProduction().
		Production(expr).Payload[tokens.IntToken]("Value").As("IntLit").EndProduction().
		Production(expr).Term[tokens.TrueToken]().As("TrueLit").EndProduction().
		Production(expr).Term[tokens.FalseToken]().As("FalseLit").EndProduction().
		Production(expr).Term[tokens.AddToken]().Child(expr, "Left").Child(expr, "Right").As("AddExpr").EndProduction().
		Production(expr).Term[tokens.SubToken]().Child(expr, "Left").Child(expr, "Right").As("SubExpr").EndProduction().
		Production(expr).Term[tokens.EqToken]().Child(expr, "Left").Child(expr, "Right").As("EqExpr").EndProduction().
		Production(expr).Term[tokens.LtToken]().Child(expr, "Left").Child(expr, "Right").As("LtExpr").EndProduction().
		Production(expr).Term[tokens.AndToken]().Child(expr, "Left").Child(expr, "Right").As("AndExpr").EndProduction().
		Production(expr).Term[tokens.NotToken]().Child(expr, "Operand").As("NotExpr").EndProduction()
}
~~~

A program is one expression. The operator comes first, so `add 255 1`
means to add 255 and 1. Each operator has a fixed arity. The syntax spec
maps `add Expr Expr` to an `AddExpr` with `Left` and `Right` fields,
and `not Expr` to a `NotExpr` with an `Operand` field. The generated
parser rejects incomplete expressions and trailing tokens.

## 3. Resolve local types

| Expression | Operand types | Result type |
| --- | --- | --- |
| Decimal literal from `0` to `255` | | `U8` |
| `true`, `false` | | `Bool` |
| `add`, `sub` | `U8`, `U8` | `U8` |
| `eq`, `lt` | `U8`, `U8` | `Bool` |
| `and` | `Bool`, `Bool` | `Bool` |
| `not` | `Bool` | `Bool` |

The [Attribute Pass](attributes.md) rebuilds the expression tree with an
`InferredType` on each expression. Boolean literals use a constant type.
The integer rule checks the literal's range. Operators use
`ChildAttribute` to read the types resolved for their operands.

~~~go
func Spec() *gosetta.AttrSpec {
	return gosetta.NewAttrPass(syntax.Spec()).Attribute[types.Type]("InferredType").
		Rule[syntax.IntLit]().Compute(inferLiteral, syntax.IntLit.UseValue).EndRule().
		Rule[syntax.TrueLit]().Use(types.Bool).EndRule().
		Rule[syntax.FalseLit]().Use(types.Bool).EndRule().
		Rule[syntax.AddExpr]().Compute(inferArithmetic, gosetta.ChildAttribute(syntax.AddExpr.UseLeft), gosetta.ChildAttribute(syntax.AddExpr.UseRight)).EndRule().
		Rule[syntax.SubExpr]().Compute(inferArithmetic, gosetta.ChildAttribute(syntax.SubExpr.UseLeft), gosetta.ChildAttribute(syntax.SubExpr.UseRight)).EndRule().
		Rule[syntax.EqExpr]().Compute(inferComparison, gosetta.ChildAttribute(syntax.EqExpr.UseLeft), gosetta.ChildAttribute(syntax.EqExpr.UseRight)).EndRule().
		Rule[syntax.LtExpr]().Compute(inferComparison, gosetta.ChildAttribute(syntax.LtExpr.UseLeft), gosetta.ChildAttribute(syntax.LtExpr.UseRight)).EndRule().
		Rule[syntax.AndExpr]().Compute(inferAnd, gosetta.ChildAttribute(syntax.AndExpr.UseLeft), gosetta.ChildAttribute(syntax.AndExpr.UseRight)).EndRule().
		Rule[syntax.NotExpr]().Compute(inferNot, gosetta.ChildAttribute(syntax.NotExpr.UseOperand)).EndRule()
}
~~~

`inferComparison` requires two `U8` operands and returns `Bool`.
In the sample, `add 255 1` gets `U8`, `eq add 255 1 0` gets
`Bool`, and `not false` gives the outer `and` its second `Bool`
operand. [MiniCalc](minicalc.md) resolves variable names to declarations
and looks up their types. Here the type rules need only the expression's
literal payload or the annotations on its immediate children.

The pass checks the left child, then the right child, then the parent.
For `add true 1`, both children get types and the parent reports
`typed: arithmetic operands must be U8`.

## 4. Define the stack IR

~~~go
func Spec() *gosetta.IRSpec {
	program := gosetta.IRSort("Program")
	op := gosetta.IRSort("Op")
	return gosetta.NewIRSpec().Root(program).
		Record(program).ListField("Ops", op).EndRecord().
		Enum(op).
		Variant("PushU8").Field[uint8]("Value").EndVariant().
		Variant("PushBool").Field[bool]("Value").EndVariant().
		Variant("Add").EndVariant().
		Variant("Sub").EndVariant().
		Variant("Eq").EndVariant().
		Variant("Lt").EndVariant().
		Variant("And").EndVariant().
		Variant("Not").EndVariant().
		Variant("Halt").EndVariant().
		EndEnum()
}
~~~

The IR gives integer and Boolean pushes distinct payload types. Each
program carries a list of these typed instructions.

## 5. Lower and execute

~~~go
func Spec() *gosetta.LowerSpec {
	return gosetta.NewLowerPass(typed.Spec(), ir.Spec()).
		Rule[typed.ProgramNode]().Sequence().Child(typed.ProgramNode.UseExpression).Emit(ir.MakeHalt).EndSequence().Build(ir.MakeProgram).EndRule().
		Rule[typed.IntLit]().Sequence().Emit(pushU8, gosetta.Field(typed.IntLit.UseValue)).EndSequence().EndRule().
		Rule[typed.TrueLit]().Sequence().Emit(pushTrue).EndSequence().EndRule().
		Rule[typed.FalseLit]().Sequence().Emit(pushFalse).EndSequence().EndRule().
		Rule[typed.AddExpr]().Sequence().Child(typed.AddExpr.UseRight).Child(typed.AddExpr.UseLeft).Emit(ir.MakeAdd).EndSequence().EndRule().
		Rule[typed.SubExpr]().Sequence().Child(typed.SubExpr.UseRight).Child(typed.SubExpr.UseLeft).Emit(ir.MakeSub).EndSequence().EndRule().
		Rule[typed.EqExpr]().Sequence().Child(typed.EqExpr.UseRight).Child(typed.EqExpr.UseLeft).Emit(ir.MakeEq).EndSequence().EndRule().
		Rule[typed.LtExpr]().Sequence().Child(typed.LtExpr.UseRight).Child(typed.LtExpr.UseLeft).Emit(ir.MakeLt).EndSequence().EndRule().
		Rule[typed.AndExpr]().Sequence().Child(typed.AndExpr.UseRight).Child(typed.AndExpr.UseLeft).Emit(ir.MakeAnd).EndSequence().EndRule().
		Rule[typed.NotExpr]().Sequence().Child(typed.NotExpr.UseOperand).Emit(ir.MakeNot).EndSequence().EndRule()
}
~~~

The [Lower Pass](lowering.md) emits the right operand before the left.
That puts the left operand on top of the VM's stack. For `sub 1 2`,
the resulting subtraction is `1 - 2`, which wraps to `255`.
The program rule appends `Halt`.

| Emitted instruction(s) | Effect on the sample |
| --- | --- |
| `PushBool false`, `Not` | Compute the right operand of `and` as `true`. |
| `PushU8 0` | Save the right operand of `eq`. |
| `PushU8 1`, `PushU8 255`, `Add` | Compute the left operand of `eq` as `0` using byte arithmetic. |
| `Eq` | Compare the two zeroes and push `true`. |
| `And`, `Halt` | Consume both booleans and return the single result. |

The VM uses an early-stopping go-lean fold over typed instructions.
It returns the result at halt or a stage error for faults such as stack
underflow. Both operands of `and` are emitted and evaluated.

## Regenerate and build the models

Run the staged tools in dependency order when bootstrapping or changing an
upstream schema. With the generated types already present, `gen` runs the
whole pipeline.

```console
go run -tags=gosetta ./examples/stack_machine_compiler/tools/tokensgen
go run -tags=gosetta ./examples/stack_machine_compiler/tools/frontgen
go run -tags=gosetta ./examples/stack_machine_compiler/tools/typegen
go run -tags=gosetta ./examples/stack_machine_compiler/tools/gen
go test ./examples/stack_machine_compiler/...
go tool go-lean transpile ./examples/stack_machine_compiler/...
lake build
```

The generated lexer and parser run as ordinary Go. The Lean build covers
the AST, type annotation, lowering, stack IR, and VM, including termination
of recursive AST walks. Go tests cover compilation and execution together.
