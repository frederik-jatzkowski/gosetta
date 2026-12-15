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
	return gosetta.NewTokenSpec().
		Symbol("Let", "let").
		Pattern("TypeInt", "int").String("Name").EndPattern().
		Pattern("Ident", "[a-zA-Z_][a-zA-Z_0-9]*").String("Name").EndPattern().
		Pattern("Int", "[0-9]+").Int64("Val").EndPattern().
		Symbol("Colon", ":").
		Symbol("Assign", "=").
		Symbol("Semicolon", ";").
		Symbol("Plus", "+").
		Symbol("Star", "*").
		Symbol("LParen", "(").
		Symbol("RParen", ")").
		Skip("Whitespace", `[ \t\r\n]+`)
}
~~~

The [lexer](lexer.md) picks the longest match. The order of the rules
breaks ties, so `int` is a keyword while `integer` is an identifier.
The type keyword keeps its spelling for Declared Types. The integer
rule converts the matched digits into an `int64` payload.

## 2. Define the grammar and AST

~~~go
var (
	program    = gosetta.NonTerminal("Program")
	statements = gosetta.NonTerminal("Statements")
	stmt       = gosetta.NonTerminal("Stmt")
	expr       = gosetta.NonTerminal("Expr")
)

// Spec declares MiniCalc's grammar and flat AST variants.
func Spec() *gosetta.SyntaxSpec {
	return gosetta.NewSyntaxSpec().
		Start(program).
		Production(program).
		Child(statements, "Statements").
		Child(expr, "Final").
		As("ProgramNode").
		EndProduction().
		Production(statements).
		As("EmptyStatements").
		EndProduction().
		Production(statements).
		Child(stmt, "Head").
		Child(statements, "Tail").
		As("MoreStatements").
		EndProduction().
		Production(stmt).
		Term[tokens.LetToken]().
		Payload[tokens.IdentToken]("Name").
		Term[tokens.ColonToken]().
		Payload[tokens.TypeIntToken]("TypeName").
		Term[tokens.AssignToken]().
		Child(expr, "Init").
		Term[tokens.SemicolonToken]().
		As("LetStmt").
		EndProduction().
		Production(expr).
		Payload[tokens.IntToken]("Value").
		As("IntLit").
		EndProduction().
		Production(expr).
		Payload[tokens.IdentToken]("Name").
		As("VarExpr").
		EndProduction().
		Production(expr).
		Child(expr, "Left").
		Term[tokens.PlusToken]().
		Child(expr, "Right").
		As("AddExpr").
		EndProduction().
		Production(expr).
		Child(expr, "Left").
		Term[tokens.StarToken]().
		Child(expr, "Right").
		As("MulExpr").
		EndProduction().
		Production(expr).
		Term[tokens.LParenToken]().
		Child(expr, "Inner").
		Term[tokens.RParenToken]().
		As("GroupExpr").
		EndProduction().
		Left[tokens.PlusToken]().
		Left[tokens.StarToken]()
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
	return gosetta.NewDefPass(syntax.Spec()).
		IndependentScope[syntax.ProgramNode]().
		Declare[syntax.LetStmt](syntax.LetStmt.UseName).
		VisibleAfter[syntax.LetStmt]().EndDeclare()
}
~~~

The [Definition Pass](definitions.md) opens a program scope and assigns
keys to the declarations in source order. The sample gives `x` key 0 and
`y` key 1. A binding becomes visible when its `LetStmt` exits, so an
initializer can use an earlier declaration but cannot see its own binding.

## 4. Resolve names

~~~go
func Spec() *gosetta.AttrSpec {
	bindings := symbols.Spec().Table("symbols")

	return gosetta.NewAttrPass(syntax.Spec()).
		Attribute[symbols.Key]("DefKey").
		Rule[syntax.LetStmt]().FromDeclaration(bindings).EndRule().
		Rule[syntax.VarExpr]().FromReference(bindings, syntax.VarExpr.UseName).EndRule()
}
~~~

Resolve is an [Attribute Pass](attributes.md). It rebuilds the tree with
a `DefKey` on each declaration and reference. The use of `x` in
`x + 20` gets key 0. The use of `y` in the final expression gets key 1.
The binding table supplies scope and visibility at each occurrence.

## 5. Attach declared types

~~~go
func Spec() *gosetta.AttrSpec {
	return gosetta.NewAttrPass(resolved.Spec()).
		Attribute[types.Type]("DeclaredType").
		Rule[resolved.LetStmt]().
		Compute(parseDeclaredType, resolved.LetStmt.UseTypeName).
		IndexBy(resolved.LetStmt.UseDefKey).EndRule()
}
~~~

~~~go
func parseDeclaredType(name string) lean.Result[types.Type, syntax.CompileError] {
	if name == "int" {
		return lean.Ok[types.Type, syntax.CompileError](types.Int)
	}
	return lean.Err[types.Type](syntax.CompileError{Stage: "declared", Message: "unknown declared type"})
}
~~~

This pass adds `DeclaredType` to each `LetStmt` and indexes the value by
`DefKey`. Inference can look up a type through a reference's key. The
definition table continues to supply name bindings.

## 6. Infer expression types

~~~go
func Spec() *gosetta.AttrSpec {
	declaredTypes := declared.Spec().Index("declared")

	return gosetta.NewAttrPass(declared.Spec()).
		Attribute[types.Type]("InferredType").
		Rule[declared.IntLit]().Use(types.Int).EndRule().
		Rule[declared.VarExpr]().FromIndex(declaredTypes, declared.VarExpr.UseDefKey).EndRule().
		Rule[declared.GroupExpr]().FromChild(declared.GroupExpr.UseInner).EndRule().
		Rule[declared.AddExpr]().Compute(inferArithmetic,
		gosetta.ChildAttribute(declared.AddExpr.UseLeft),
		gosetta.ChildAttribute(declared.AddExpr.UseRight)).EndRule().
		Rule[declared.MulExpr]().Compute(inferArithmetic,
		gosetta.ChildAttribute(declared.MulExpr.UseLeft),
		gosetta.ChildAttribute(declared.MulExpr.UseRight)).EndRule()
}
~~~

Literals have type `int`. References use the declared-type index.
The pass processes a group's inner expression first and copies its type.
For arithmetic, it visits both operands left to right and calls
`inferArithmetic` to check that both are integers.

## 7. Check initializer types

~~~go
func Spec() *gosetta.ValidationSpec {
	return gosetta.NewValidationPass(inferred.Spec()).
		Rule[inferred.LetStmt]().Check(checkInitializer).EndRule()
}
~~~

~~~go
type valid struct{}

func checkInitializer(stmt inferred.LetStmt) lean.Result[valid, syntax.CompileError] {
	if stmt.DeclaredType == inferred.TypeOf(stmt.Init) {
		return lean.Ok[valid, syntax.CompileError](valid{})
	}
	return lean.Err[valid](syntax.CompileError{Stage: "validation", Message: "initializer type does not match declaration"})
}
~~~

The [Validation Pass](validation.md) compares each declared type with
the type inferred for the initializer. On success it returns the same
inferred tree for lowering.

## 8. Define the target and lower into it

~~~go
func Spec() *gosetta.IRSpec {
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
}
~~~

The IR schema generates a `Program` record with a list of typed stack
operations. The [Lowering Pass](lowering.md) maps each source variant into
that representation.

~~~go
func Spec() *gosetta.LowerSpec {
	return gosetta.NewLowerPass(inferred.Spec(), ir.Spec()).
		Rule[inferred.ProgramNode]().
		Sequence().
		Child(inferred.ProgramNode.UseStatements).
		Child(inferred.ProgramNode.UseFinal).
		Emit(ir.MakeHalt).
		EndSequence().
		Build(ir.MakeProgram).
		EndRule().
		Rule[inferred.EmptyStatements]().
		Sequence().EndSequence().
		EndRule().
		Rule[inferred.MoreStatements]().
		Sequence().
		Child(inferred.MoreStatements.UseHead).
		Child(inferred.MoreStatements.UseTail).
		EndSequence().
		EndRule().
		Rule[inferred.LetStmt]().
		Sequence().
		Child(inferred.LetStmt.UseInit).
		Emit(storeSlot, gosetta.Field(inferred.LetStmt.UseDefKey)).
		EndSequence().
		EndRule().
		Rule[inferred.IntLit]().
		Sequence().
		Emit(ir.MakePush, gosetta.Field(inferred.IntLit.UseValue)).
		EndSequence().
		EndRule().
		Rule[inferred.VarExpr]().
		Sequence().
		Emit(loadSlot, gosetta.Field(inferred.VarExpr.UseDefKey)).
		EndSequence().
		EndRule().
		Rule[inferred.AddExpr]().
		Sequence().
		Child(inferred.AddExpr.UseLeft).
		Child(inferred.AddExpr.UseRight).
		Emit(ir.MakeAdd).
		EndSequence().
		EndRule().
		Rule[inferred.MulExpr]().
		Sequence().
		Child(inferred.MulExpr.UseLeft).
		Child(inferred.MulExpr.UseRight).
		Emit(ir.MakeMul).
		EndSequence().
		EndRule().
		Rule[inferred.GroupExpr]().
		Return(gosetta.LoweredChild(inferred.GroupExpr.UseInner)).
		EndRule()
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
	return lowered.Run(checked.Value().UnwrapOr(inferred.Program{}))
}

func fail(err lean.Option[syntax.CompileError]) lean.Result[ir.Program, syntax.CompileError] {
	return lean.Err[ir.Program](err.UnwrapOr(syntax.CompileError{}))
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
