# Build the MiniCalc compiler

MiniCalc is a small language with integer literals, `let` declarations,
variable references, addition, multiplication, and parentheses. The
compiler follows the same program from lexer rules through stack IR.

~~~text
let x: int = 10;
let y: int = x + 20;
y * 2
~~~

With the Go version from the [quickstart](quickstart.md), run the
checked-in compiler from the repository root:

~~~console
go run ./examples/minicalc/cmd/minicalc ./examples/minicalc/testdata/reference.mc
60
~~~

The CLI accepts one source file and prints the final integer. File,
compiler, and VM errors go to standard error. Each snippet below comes
from the working MiniCalc source.

## 1. Describe the tokens

~~~go
func Spec() *gosetta.TokenSpec {
	f := gosetta.NewTokenFactory()
	return f.Spec(
		f.Symbol("Let", "let"),
		f.Pattern("TypeInt", "int", f.String("Name")),
		f.Pattern("Ident", "[a-zA-Z_][a-zA-Z_0-9]*", f.String("Name")),
		f.Pattern("Int", "[0-9]+", f.Int64("Val")),
		f.Symbol("Colon", ":"),
		f.Symbol("Assign", "="),
		f.Symbol("Semicolon", ";"),
		f.Symbol("Plus", "+"),
		f.Symbol("Star", "*"),
		f.Symbol("LParen", "("),
		f.Symbol("RParen", ")"),
		f.Skip("Whitespace", `[ \t\r\n]+`),
	)
}
~~~

The [lexer](lexer.md) picks the longest match. The order of the rules
breaks ties, so `int` is a keyword while `integer` is an identifier.
The type keyword keeps its spelling for Declared Types. The integer
rule converts the matched digits into an `int64` payload.

## 2. Define the grammar and AST

~~~go
func Spec() *gosetta.SyntaxSpec {
	f := gosetta.NewSyntaxFactory()
	program := f.NonTerminal("Program")
	statements := f.NonTerminal("Statements")
	stmt := f.NonTerminal("Stmt")
	expr := f.NonTerminal("Expr")
	return f.Spec(program, f.Productions(
		f.Production(program, "ProgramNode",
			f.Child(statements, "Statements"),
			f.Child(expr, "Final"),
		),
		f.Production(statements, "EmptyStatements"),
		f.Production(statements, "MoreStatements",
			f.Child(stmt, "Head"),
			f.Child(statements, "Tail"),
		),
		f.Production(stmt, "LetStmt",
			f.Term[tokens.LetToken](),
			f.Payload[tokens.IdentToken]("Name"),
			f.Term[tokens.ColonToken](),
			f.Payload[tokens.TypeIntToken]("TypeName"),
			f.Term[tokens.AssignToken](),
			f.Child(expr, "Init"),
			f.Term[tokens.SemicolonToken](),
		),
		f.Production(expr, "IntLit",
			f.Payload[tokens.IntToken]("Value"),
		),
		f.Production(expr, "VarExpr",
			f.Payload[tokens.IdentToken]("Name"),
		),
		f.Production(expr, "AddExpr",
			f.Child(expr, "Left"),
			f.Term[tokens.PlusToken](),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "MulExpr",
			f.Child(expr, "Left"),
			f.Term[tokens.StarToken](),
			f.Child(expr, "Right"),
		),
		f.Production(expr, "GroupExpr",
			f.Term[tokens.LParenToken](),
			f.Child(expr, "Inner"),
			f.Term[tokens.RParenToken](),
		),
	), f.Precedence(
		f.Left(f.Term[tokens.PlusToken]()),
		f.Left(f.Term[tokens.StarToken]()),
	),
	)
}
~~~

The [syntax spec](parser.md) generates both the AST and a table-driven
LALR(1) parser. Each production names an AST variant. `Payload` binds a
token field, and `Child` binds a parsed subtree. The final two declarations
make addition and multiplication left-associative and give multiplication
higher precedence. Parentheses produce a `GroupExpr` for later passes.

## 3. Collect definitions

~~~go
func Spec() *gosetta.DefSpec {
	f := gosetta.NewDefPassFactory(syntax.Spec())
	return f.Pass(f.Declarations(
		f.Declare(syntax.LetStmt.UseName, f.VisibleAfter[syntax.LetStmt]()),
	), f.Scopes(
		f.IndependentScope[syntax.ProgramNode](),
	),
	)
}
~~~

The [Definition Pass](definitions.md) opens a program scope and assigns
keys to the declarations in source order. The sample gives `x` key 0 and
`y` key 1. A binding becomes visible when its `LetStmt` exits, so an
initializer can use an earlier declaration but cannot see its own binding.

## 4. Resolve names

~~~go
func Spec() *gosetta.AttrSpec {
	bindings := gosetta.NewDefPassFactory(syntax.Spec()).Table(symbols.Spec(), "symbols")

	f := gosetta.NewAttrPassFactory[symbols.Key](syntax.Spec(), "DefKey")
	return f.Pass(
		f.For[syntax.LetStmt]().FromDeclaration(bindings),
		f.For[syntax.VarExpr]().FromReference(bindings, syntax.VarExpr.UseName),
	)
}
~~~

Resolve is an [Attribute Pass](attributes.md). It rebuilds the tree with
a `DefKey` on each declaration and reference. The use of `x` in
`x + 20` gets key 0. The use of `y` in the final expression gets key 1.
The binding table supplies scope and visibility at each occurrence.

## 5. Attach declared types

~~~go
func Spec() *gosetta.AttrSpec {
	f := gosetta.NewAttrPassFactory[types.Type](resolved.Spec(), "DeclaredType")
	return f.Pass(
		f.For[resolved.LetStmt]().ComputeResult(inferDeclaredType).IndexBy(resolved.LetStmt.UseDefKey),
	)
}
~~~

~~~go
func inferDeclaredType(node LetStmt) lean.Result[types.Type, CompileError] {
	if node.TypeName == "int" {
		return lean.Ok[types.Type, CompileError](types.Int)
	}
	return lean.Err[types.Type](CompileError{Stage: "declared", Message: "unknown declared type"})
}
~~~

This pass adds `DeclaredType` to each `LetStmt` and indexes the value by
`DefKey`. Inference can look up a type through a reference's key. The
definition table continues to supply name bindings.

## 6. Infer expression types

~~~go
func Spec() *gosetta.AttrSpec {
	declaredTypes := gosetta.NewAttrPassFactory[types.Type](resolved.Spec(), "DeclaredType").Index(declared.Spec(), "declared")

	f := gosetta.NewAttrPassFactory[types.Type](declared.Spec(), "InferredType")
	return f.Pass(
		f.For[declared.IntLit]().Use(types.Int),
		f.For[declared.VarExpr]().FromIndex(declaredTypes, declared.VarExpr.UseDefKey),
		f.For[declared.GroupExpr]().FromChild(declared.GroupExpr.UseInner),
		f.For[declared.AddExpr]().ComputeResult(inferAddExpr),
		f.For[declared.MulExpr]().ComputeResult(inferMulExpr),
	)
}
~~~

Literals have type `int`. References use the declared-type index.
The pass processes a group's inner expression first and copies its type.
For arithmetic, it visits both operands left to right and calls the rule’s helper to check that both are integers.

## 7. Check initializer types

~~~go
func Spec() *gosetta.ValidationSpec {
	f := gosetta.NewValidationPassFactory[CompileError](inferred.Spec())
	return f.Pass(
		f.Check(checkInitializer),
	)
}
~~~

~~~go
type valid struct{}

func checkInitializer(stmt inferred.LetStmt) lean.Result[valid, CompileError] {
	if stmt.DeclaredType == inferred.TypeOf(stmt.Init) {
		return lean.Ok[valid, CompileError](valid{})
	}
	return lean.Err[valid](CompileError{Stage: "validation", Message: "initializer type does not match declaration"})
}
~~~

The [Validation Pass](validation.md) compares each declared type with
the type inferred for the initializer. On success it returns the same
inferred tree for lowering.

## 8. Define the target and lower into it

~~~go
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
~~~

The IR schema generates a `Program` record with a list of typed stack
operations. The [Lowering Pass](lowering.md) maps each source variant into
that representation.

~~~go
func Spec() *gosetta.LowerSpec {
	f := gosetta.NewLowerPassFactory[Context, CompileError](inferred.Spec(), ir.Spec())
	programNode := f.For[inferred.ProgramNode]()
	emptyStatements := f.For[inferred.EmptyStatements]()
	moreStatements := f.For[inferred.MoreStatements]()
	letStmt := f.For[inferred.LetStmt]()
	intLit := f.For[inferred.IntLit]()
	varExpr := f.For[inferred.VarExpr]()
	addExpr := f.For[inferred.AddExpr]()
	mulExpr := f.For[inferred.MulExpr]()
	groupExpr := f.For[inferred.GroupExpr]()
	return f.Pass(
		programNode.Build(ir.MakeProgram, programNode.Sequence(
			programNode.Child[lean.List[ir.Op]](inferred.ProgramNode.UseStatements),
			programNode.Child[lean.List[ir.Op]](inferred.ProgramNode.UseFinal),
			programNode.Emit(emitHalt),
		)),
		emptyStatements.Sequence[ir.Op](),
		moreStatements.Sequence(
			moreStatements.Child[lean.List[ir.Op]](inferred.MoreStatements.UseHead),
			moreStatements.Child[lean.List[ir.Op]](inferred.MoreStatements.UseTail),
		),
		letStmt.Sequence(letStmt.Child[lean.List[ir.Op]](inferred.LetStmt.UseInit), letStmt.Emit(storeSlot)),
		intLit.Sequence(intLit.Emit(emitPush)),
		varExpr.Sequence(varExpr.Emit(loadSlot)),
		addExpr.Sequence(
			addExpr.Child[lean.List[ir.Op]](inferred.AddExpr.UseLeft),
			addExpr.Child[lean.List[ir.Op]](inferred.AddExpr.UseRight),
			addExpr.Emit(emitAdd),
		),
		mulExpr.Sequence(
			mulExpr.Child[lean.List[ir.Op]](inferred.MulExpr.UseLeft),
			mulExpr.Child[lean.List[ir.Op]](inferred.MulExpr.UseRight),
			mulExpr.Emit(emitMul),
		),
		groupExpr.Child[lean.List[ir.Op]](inferred.GroupExpr.UseInner),
	)
}
~~~

The mapping lowers an initializer before storing it in a slot, and lowers
both operands before emitting an arithmetic operation. The handwritten
`loadSlot` and `storeSlot` helpers turn a definition key into an IR slot.
Grouping passes through its lowered child.

The sample emits:

~~~text
Push 10
Store 0
Load 0
Push 20
Add
Store 1
Load 1
Push 2
Mul
Halt
~~~

## 9. Compile and execute

~~~go
// Compile translates source into executable stack IR.
func Compile(source lean.ByteArray) lean.Result[ir.Program, syntax.CompileError] {
	parsed := parser.Parse(source)
	if err := parsed.Error(); err.IsSome() {
		return fail(err)
	}
	program := parsed.Value().UnwrapOr(syntax.Program{})
	collected := symbols.Run(program)
	if err := collected.Error(); err.IsSome() {
		return fail(err)
	}
	bindings := resolved.Run(program, collected.Value().UnwrapOr(symbols.DefTable{}))
	if err := bindings.Error(); err.IsSome() {
		return fail(err)
	}
	declarations := declared.Run(bindings.Value().UnwrapOr(resolved.Program{}))
	if err := declarations.Error(); err.IsSome() {
		return fail(err)
	}
	output := declarations.Value().UnwrapOr(declared.Output{})
	annotations := inferred.Run(output.Program, output.Index)
	if err := annotations.Error(); err.IsSome() {
		return fail(err)
	}
	checked := validation.Run(annotations.Value().UnwrapOr(inferred.Program{}))
	if err := checked.Error(); err.IsSome() {
		return fail(err)
	}
	result := lowered.Run(checked.Value().UnwrapOr(inferred.Program{}), lowered.Context{})
	if err := result.Error(); err.IsSome() {
		return fail(err)
	}
	return lean.Ok[ir.Program, syntax.CompileError](result.Value().UnwrapOr(ir.Program{}))
}

func fail[E ~struct{ Stage, Message string }](err lean.Option[E]) lean.Result[ir.Program, syntax.CompileError] {
	var zero E
	return lean.Err[ir.Program](syntax.CompileError(err.UnwrapOr(zero)))
}
~~~

The handwritten driver passes each stage's successful result to its next
consumer. The CLI passes the resulting `ir.Program` to the handwritten VM.
`Store` pops a value into a local slot, `Load` pushes it back, and `Halt`
returns the single value left on the stack.

## Regenerate and verify

The lowering tool registers the stages below and calls the shared
[generator CLI](generation.md). The dependencies ensure validation and
the target IR are generated before lowering.

~~~go
func Stages() []gosetta.Stage {
    return append(validation.Stages(), ir.Stage(), gosetta.Stage{
        Name: "lowered", Package: "lowered",
        DependsOn: []string{"inferred", "validation", "ir", "syntax"},
        Builder: Spec(),
    })
}
~~~

Run `irgen` after changing the target schema so the mapping can import the
updated constructors. `lowergen` composes the whole pipeline. Earlier
generators can rebuild through an individual stage, such as `syntaxgen`
for tokens, AST, and parser.

~~~console
go run -tags=gosetta ./examples/minicalc/tools/irgen
go run -tags=gosetta ./examples/minicalc/tools/lowergen
go test ./examples/minicalc/...
go tool go-lean verify ./examples/minicalc/internal/lowered
~~~

The Lean checks include three local laws for definition lookup, literal
inference, and literal lowering. See the [limitations](limitations.md)
for the proof boundary.
