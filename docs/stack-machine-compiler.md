# Build the stack-machine compiler

This example adapts the [go-lean stack-machine compiler](https://frederik.jatzkow.ski/go-lean/examples/proven/stack_machine_compiler/)
to gosetta's generated passes and typed stack instructions.
Run the sample expression from the module root.

```console
task gosetta:generate
go run ./examples/stack_machine_compiler/cmd/stack-machine-compiler "and eq add 255 1 0 not false"
Bool: true
```

Each spec below comes from the working example.

## 1. Describe the tokens

~~~go
func Spec() *gosetta.TokenSpec {
	f := gosetta.Syntax().TokenFactory(build.Types())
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
		f.Pattern("Int", "[0-9]+", f.String("Text")),
		f.Pattern("InvalidWord", "[!-~]+"),
		f.Skip("Whitespace", `[ \t\r\n]+`),
	)
}
~~~

The lexer accepts decimal numerals and keywords separated by space, tab,
CR, or LF. Its fallback word rule wins on a longer match, so `notfalse`
is rejected as one word. An earlier rule rejects multi-digit numerals
starting with zero. Numerals keep their text.

## 2. Define the prefix grammar and AST

~~~go
func Spec() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	program := f.NonTerminal("Program")
	expr := f.NonTerminal("Expr")
	return f.Spec(program, f.Productions(
		f.Production(program, "ProgramNode",
			f.Child(expr, "Expression"),
		),
		f.Production(expr, "IntLit",
			f.Payload[tokens.IntToken]("Text"),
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

### Convert the literals

~~~go
func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(numberedtree.Spec(), syntax.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[syntax.IntLit]().Compute(convert.Integer),
	))
}
~~~

This attribute pass adds a `Value` of type `int64` to each literal.
`convert.Integer` is [opaque](validation.md#use-go-that-go-lean-cannot-model),
because it uses Go's `strconv`, which go-lean cannot model. The type
pass checks the range of the value, so that check is still modeled in Lean.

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
	f := gosetta.Attributes().PassFactory(typedtree.Spec(), numbered.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[numberedmodel.IntLit]().Compute(typedmodel.InferIntLit),
		f.For[numberedmodel.TrueLit]().Use(types.Bool),
		f.For[numberedmodel.FalseLit]().Use(types.Bool),
		f.For[numberedmodel.AddExpr]().Compute(typedmodel.InferAddExpr),
		f.For[numberedmodel.SubExpr]().Compute(typedmodel.InferSubExpr),
		f.For[numberedmodel.EqExpr]().Compute(typedmodel.InferEqExpr),
		f.For[numberedmodel.LtExpr]().Compute(typedmodel.InferLtExpr),
		f.For[numberedmodel.AndExpr]().Compute(typedmodel.InferAndExpr),
		f.For[numberedmodel.NotExpr]().Compute(typedmodel.InferNotExpr),
	))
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
	f := gosetta.IR().Factory(build.Types())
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
	f := gosetta.Passes().TransformFactory(typed.Spec())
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
	f := gosetta.IR().LoweringFactory[Context](typed.Spec(), ir.Spec())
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
	return f.Pass(loweredmodel.InitialContext,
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
It returns the result at halt or a diagnostic for faults such as stack
underflow. Both operands of `and` are emitted and evaluated.

## Regenerate and build the models

Run the generation task after changing a spec or an upstream schema. It runs
the per-spec generators in dependency order using the checked-in model types.

```console
task gosetta:generate
go test ./examples/stack_machine_compiler/...
go tool go-lean transpile ./examples/stack_machine_compiler/...
lake build
```

The generated lexer and parser run as ordinary Go. The Lean build covers
the AST, all passes and pipelines, the stack IR, and the VM. It proves semantic
preservation of folding, and that parse and type errors stop the compiler. Go tests cover both traversal orders, and
compilation and execution together.
