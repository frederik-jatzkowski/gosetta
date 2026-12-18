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
	f := gosetta.NewTokenFactory()
	return f.Spec(
		f.Symbol("Add", "add"),
		f.Symbol("Sub", "sub"),
		f.Symbol("Eq", "eq"),
		f.Symbol("Lt", "lt"),
		f.Symbol("And", "and"),
		f.Symbol("Not", "not"),
		f.Symbol("True", "true"),
		f.Symbol("False", "false"),
		f.Pattern("LeadingZero", "0[0-9]+"),
		f.Pattern("Int", "[0-9]+", f.Int64("Value")),
		f.Pattern("InvalidWord", "[!-~]+"),
		f.Skip("Whitespace", `[ \t\r\n]+`),
	)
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
	f := gosetta.NewSyntaxFactory()
	program := f.NonTerminal("Program")
	expr := f.NonTerminal("Expr")
	return f.Spec(program, f.Productions(
		f.Production(program, "ProgramNode",
			f.Child(expr, "Expression"),
		),
		f.Production(expr, "IntLit",
			f.Payload[tokens.IntToken]("Value"),
		),
		f.Production(expr, "TrueLit",
			f.Term[tokens.TrueToken](),
		),
		f.Production(expr, "FalseLit",
			f.Term[tokens.FalseToken](),
		),
		f.Production(expr, "AddExpr",
			f.Term[tokens.AddToken](),
			f.Child(expr, "Left"),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "SubExpr",
			f.Term[tokens.SubToken](),
			f.Child(expr, "Left"),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "EqExpr",
			f.Term[tokens.EqToken](),
			f.Child(expr, "Left"),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "LtExpr",
			f.Term[tokens.LtToken](),
			f.Child(expr, "Left"),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "AndExpr",
			f.Term[tokens.AndToken](),
			f.Child(expr, "Left"),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "NotExpr",
			f.Term[tokens.NotToken](),
			f.Child(expr, "Operand"),
		),
	),
	)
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
The integer rule checks the literal's range. Operator helpers read the types from the rebuilt node’s annotated operands.

~~~go
func Spec() *gosetta.AttrSpec {
	f := gosetta.NewAttrPassFactory[types.Type](syntax.Spec(), "InferredType")
	return f.Pass(
		f.For[syntax.IntLit]().ComputeResult(typedmodel.InferIntLit),
		f.For[syntax.TrueLit]().Use(types.Bool),
		f.For[syntax.FalseLit]().Use(types.Bool),
		f.For[syntax.AddExpr]().ComputeResult(typedmodel.InferAddExpr),
		f.For[syntax.SubExpr]().ComputeResult(typedmodel.InferSubExpr),
		f.For[syntax.EqExpr]().ComputeResult(typedmodel.InferEqExpr),
		f.For[syntax.LtExpr]().ComputeResult(typedmodel.InferLtExpr),
		f.For[syntax.AndExpr]().ComputeResult(typedmodel.InferAndExpr),
		f.For[syntax.NotExpr]().ComputeResult(typedmodel.InferNotExpr),
	)
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "typed", Package: "typed", Builder: Spec(), DependsOn: []string{"syntax"}}
}
~~~

Comparison helpers require two `U8` operands and returns `Bool`.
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
	f := gosetta.NewIRFactory()
	program := f.Sort("Program")
	op := f.Sort("Op")
	return f.Spec(program,
		f.Record(program, f.ListField("Ops", op)),
		f.Enum(op,
			f.Variant("PushU8", f.Field[uint8]("Value")),
			f.Variant("PushBool", f.Field[bool]("Value")),
			f.Variant("Add"),
			f.Variant("Sub"),
			f.Variant("Eq"),
			f.Variant("Lt"),
			f.Variant("And"),
			f.Variant("Not"),
			f.Variant("Halt"),
		),
	)
}
~~~

The IR gives integer and Boolean pushes distinct payload types. Each
program carries a list of these typed instructions.

## 5. Fold constant additions

The compiler runs one top-down [Transform pass](transform.md) after type checking.

~~~go
func Spec() *gosetta.TransformSpec {
	f := gosetta.NewTransformPassFactory(typed.Spec())
	return f.Pass(
		f.Driver(f.TopDown()),
		f.Rules(f.Rewrite(constfoldmodel.FoldExpr)),
	)
}
~~~

`FoldExpr` receives an expression and returns a replacement for additions of
two byte literals. Top-down visits the original children when the rule declines.
With `f.BottomUp()`, the rule sees the rebuilt expression after its children
have run. Both strategies finish a node immediately after a replacement.
The generated `Run` returns the typed program and whether any rewrite fired.

## 6. Lower and execute

~~~go
func Spec() *gosetta.LowerSpec {
	f := gosetta.NewLowerPassFactory[Context, CompileError](typed.Spec(), ir.Spec())
	programNode := f.For[typed.ProgramNode]()
	intLit := f.For[typed.IntLit]()
	trueLit := f.For[typed.TrueLit]()
	falseLit := f.For[typed.FalseLit]()
	addExpr := f.For[typed.AddExpr]()
	subExpr := f.For[typed.SubExpr]()
	eqExpr := f.For[typed.EqExpr]()
	ltExpr := f.For[typed.LtExpr]()
	andExpr := f.For[typed.AndExpr]()
	notExpr := f.For[typed.NotExpr]()
	return f.Pass(
		programNode.Build(ir.MakeProgram, programNode.Sequence(
			programNode.Child[lean.List[ir.Op]](typed.ProgramNode.UseExpression),
			programNode.Emit(emitHalt),
		)),
		intLit.Sequence(intLit.Emit(emitU8)),
		trueLit.Sequence(trueLit.Emit(emitTrue)),
		falseLit.Sequence(falseLit.Emit(emitFalse)),
		addExpr.Sequence(
			addExpr.Child[lean.List[ir.Op]](typed.AddExpr.UseRight),
			addExpr.Child[lean.List[ir.Op]](typed.AddExpr.UseLeft),
			addExpr.Emit(emitAdd),
		),
		subExpr.Sequence(
			subExpr.Child[lean.List[ir.Op]](typed.SubExpr.UseRight),
			subExpr.Child[lean.List[ir.Op]](typed.SubExpr.UseLeft),
			subExpr.Emit(emitSub),
		),
		eqExpr.Sequence(
			eqExpr.Child[lean.List[ir.Op]](typed.EqExpr.UseRight),
			eqExpr.Child[lean.List[ir.Op]](typed.EqExpr.UseLeft),
			eqExpr.Emit(emitEq),
		),
		ltExpr.Sequence(
			ltExpr.Child[lean.List[ir.Op]](typed.LtExpr.UseRight),
			ltExpr.Child[lean.List[ir.Op]](typed.LtExpr.UseLeft),
			ltExpr.Emit(emitLt),
		),
		andExpr.Sequence(
			andExpr.Child[lean.List[ir.Op]](typed.AndExpr.UseRight),
			andExpr.Child[lean.List[ir.Op]](typed.AndExpr.UseLeft),
			andExpr.Emit(emitAnd),
		),
		notExpr.Sequence(notExpr.Child[lean.List[ir.Op]](typed.NotExpr.UseOperand), notExpr.Emit(emitNot)),
	)
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "lowered", Package: "lowered", Builder: Spec(), DependsOn: []string{"typed", "ir", "syntax"}}
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "lowered", Package: "lowered", Builder: Spec(), DependsOn: []string{"typed", "ir", "syntax"}}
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
| `PushU8 0` | Push the folded left operand of `eq`. |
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
the AST, type annotation, folding, lowering, stack IR, and VM, including
semantic preservation of folding under both traversal orders. Go tests cover
compilation and execution together.
