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
task gosetta:generate
go run ./examples/minicalc/cmd/minicalc ./examples/minicalc/testdata/reference.mc
60
~~~

The CLI accepts one source file and prints the final integer. File,
compiler, and VM errors go to standard error. Compiler errors start with
`path:line:column`, where columns count bytes. Each snippet below comes
from the working MiniCalc source.

## 1. Describe the tokens

~~~go
func Spec() *gosetta.TokenSpec {
	f := gosetta.Syntax().TokenFactory(build.Types())
	return f.Spec(
		f.Symbol("Let", "let"),
		f.Pattern("TypeInt", "int", f.String("Name")),
		f.Pattern("Ident", "[a-zA-Z_][a-zA-Z_0-9]*", f.String("Name")),
		f.Pattern("Int", "[0-9]+", f.String("Text")),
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
	f := gosetta.Syntax().SyntaxFactory(build.Types())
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
			f.Payload[tokens.IntToken]("Text"),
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
	f := gosetta.Passes().DefinitionFactory(syntax.Spec())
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
	bindings := symbols.Spec()

	f := gosetta.Attributes().PassFactory(resolvedtree.Spec(), syntax.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[syntax.LetStmt]().FromDeclaration(bindings),
		f.For[syntax.VarExpr]().FromReference(bindings, syntax.VarExpr.UseName),
	))
}
~~~

Resolve is an [Attribute Pass](attributes.md). It rebuilds the tree with
a `DefKey` on each declaration and reference. The use of `x` in
`x + 20` gets key 0. The use of `y` in the final expression gets key 1.
The binding table supplies scope and visibility at each occurrence.

### Convert integer literals

~~~go
func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(numberedtree.Spec(), resolved.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[resolvedmodel.IntLit]().Compute(convert.Integer),
	)).Abstract()
}
~~~

The syntax tree holds the text of each literal. This pass adds the `Value` and
reports literals that do not fit in 64 bits. It is
[abstract](validation.md#use-go-that-go-lean-cannot-model), because
`convert.Integer` uses Go's `strconv`, which go-lean cannot model.

## 5. Attach declared types

~~~go
func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(declaredtree.Spec(), numbered.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[numberedmodel.LetStmt]().Compute(declaredmodel.InferDeclaredType).IndexBy(numberedmodel.LetStmt.UseDefKey),
	))
}
~~~

~~~go
func inferDeclaredType(node LetStmt) lean.Result[types.Type, build.Diagnostics] {
	if node.TypeName == "int" {
		return lean.Ok[types.Type, build.Diagnostics](types.Int)
	}
	return lean.Err[types.Type](lean.Cons(build.NewDiagnostic("declared", "declared.failure", "unknown declared type", node.Span), build.Diagnostics{}))
}
~~~

This pass adds `DeclaredType` to each `LetStmt` and indexes the value by
`DefKey`. Inference can look up a type through a reference's key. The
definition table continues to supply name bindings.

## 6. Infer expression types

~~~go
func Spec() *gosetta.AttrSpec {

	upstream := declared.Spec()
	f := gosetta.Attributes().PassFactory(inferredtree.Spec(), upstream)
	declaredTypes := f.IndexFrom(upstream)
	return f.Pass(f.Indices(declaredTypes), f.Rules(
		f.For[declaredmodel.IntLit]().Use(types.Int),
		f.For[declaredmodel.VarExpr]().Compute(inferredmodel.InferVarExpr, declaredTypes),
		f.For[declaredmodel.GroupExpr]().Compute(inferredmodel.InferGroupExpr),
		f.For[declaredmodel.AddExpr]().Compute(inferredmodel.InferAddExpr),
		f.For[declaredmodel.MulExpr]().Compute(inferredmodel.InferMulExpr),
	))
}
~~~

Literals have type `int`. References use the declared-type index.
The pass processes a group's inner expression first and copies its type.
For arithmetic, it visits both operands left to right and calls the rule’s helper to check that both are integers.

## 7. Check initializer types

~~~go
func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(inferred.Spec())
	return f.Pass(
		f.Check(checkInitializer),
	)
}
~~~

~~~go
type valid struct{}

func checkInitializer(stmt inferred.LetStmt) lean.Result[valid, build.Diagnostics] {
	if stmt.DeclaredType == inferred.TypeOf(stmt.Init) {
		return lean.Ok[valid, build.Diagnostics](valid{})
	}
	return lean.Err[valid](lean.Cons(build.NewDiagnostic("validation", "validation.failure", "initializer type does not match declaration", stmt.Span), build.Diagnostics{}))
}
~~~

The [Validation Pass](validation.md) compares each declared type with
the type inferred for the initializer. On success it returns the same
inferred tree for lowering.

## 8. Lower to structured IR

After validation, MiniCalc lowers the source tree to a structured IR.
The IR keeps resolved declaration keys, expressions, and a list of statements.
It has a synthetic statement variant for optimization.

~~~go
f.Enum(stmt,
    f.Variant("Noop"),
    f.Variant("Let",
        f.Field[symbolsmodel.Key]("DefKey"),
        f.SortField("Init", expr),
    ),
)
~~~

The first lowering emits a `Let` for each declaration, turns statement
cells into a list, and lowers grouping to its inner expression. Because
this runs after validation, an invalid initializer is diagnosed even if
its binding would be dead.

## 9. Find and replace dead bindings

### Define the binding graph

The `defgraph` package defines the graph's shape. A `Binding` vertex is keyed
by its resolved declaration key. A `Reads` edge points from a binding to a
binding its initializer reads. `ResultUses` holds the roots.

~~~go
// defgraph/spec.go
func Spec() *gosetta.GraphIRSpec {
    f := gosetta.Graphs().IRFactory(build.Types())
    binding := f.Vertex("Binding", f.Field[symbolsmodel.Key]("DefKey"))

    return f.Spec(
        f.Vertices(binding),
        f.Edges(f.Edge("Reads", binding, binding)),
        f.Roots(f.RootSet("ResultUses", binding)),
    )
}
~~~

### Project the structured IR

The [projection](graph-projection.md) fills that schema. Each `Let` contributes
a vertex and its initializer's edges. The program's final expression
contributes the roots.

~~~go
// project/spec.go
func Spec() *gosetta.GraphProjectionSpec {
    f := gosetta.Graphs().ProjectionFactory(optir.Spec(), defgraph.Spec())
    return f.Pass(
        f.VerticesFrom("Binding", projectmodel.Bindings),
        f.EdgesFrom("Reads", projectmodel.InitializerReads),
        f.RootsFrom("ResultUses", projectmodel.FinalUses),
    )
}
~~~

### Analyze reachability and apply the facts

The [reachability analysis](graph-analysis.md) registers one algorithm
against the binding graph schema. The generated stage calls `Compute` and
builds an index from its entries.

~~~go
func Spec() *gosetta.GraphAnalysisSpec {
    f := gosetta.Graphs().AnalysisFactory(defgraph.Spec())
    return f.Pass(algorithm.Compute)
}
~~~

`Compute` follows `Reads` edges from `ResultUses` and returns one entry per
binding. Each entry uses the original `DefKey` so the transform can look up
the fact directly from a `Let` statement.

~~~go
// reachability/model/entry.go
type Entry struct {
    Key  symbolsmodel.Key
    Fact bool
}
~~~

The bottom-up transform declares that index as a dependency:

~~~go
f := gosetta.Passes().TransformFactory(optir.Spec())

return f.Pass(
    f.Driver(f.BottomUp()),
    f.Rules(f.FromIndex(reachability.Spec(), deadletmodel.ReplaceDeadLet)),
)
~~~

`ReplaceDeadLet` matches `Let` directly. A false fact produces a
`Noop`. A missing fact defaults to live and keeps the binding.

~~~go
// Inside ReplaceDeadLet, after matching node as optir.Let.
if !live.Lookup(node.DefKey).UnwrapOr(true) {
    return lean.Some(optir.MakeNoop())
}
~~~

~~~text
let spare: int = 99;
let seed: int = 2;
let unused: int = spare * 7;
let answer: int = seed + 3;
answer
~~~

Both `spare` and `unused` are dead. The dependency from `unused` to
`spare` has no path from the final expression. In the optimized IR the
statement list is:

~~~text
Noop
Let #1 = 2
Noop
Let #3 = #1 + 3
Final = #3
~~~

## 10. Lower to stack IR and execute

The final [lowering pass](lowering.md) emits stack operations for each
structured statement. The `Noop` rule emits an empty sequence. Surviving
declaration keys remain the slot numbers.

~~~go
noop := f.For[optir.Noop]()
// Include this rule in f.Pass:
noop.Sequence[ir.Op]()
~~~

For the dead-binding example, the compiler test checks these exact operations:

~~~text
Push 2
Store 1
Load 1
Push 3
Add
Store 3
Load 3
Halt
~~~

Neither dead initializer contributes instructions. The VM pushes constants,
uses `Store` and `Load` to move values between the stack and local slots,
and returns `5` at `Halt`.

The compiler driver runs validation, structured lowering, the graph
projection and reachability analysis, the dead-binding transform, and
stack lowering. It passes a successful result to the next stage and
returns the first diagnostic.

## Regenerate and verify

Run these commands from the module root:

~~~console
task gosetta:generate
go tool go-lean transpile ./examples/minicalc/internal/optir
go tool go-lean transpile ./examples/minicalc/internal/structured/model
go tool go-lean transpile ./examples/minicalc/internal/analysis/deadcode/...
go tool go-lean transpile ./examples/minicalc/internal/lowered/model
go test ./examples/minicalc/...
lake build
~~~

`irgen` regenerates the structured and stack schemas. `graphgen` regenerates
the dependency graph schema. The [generation task](generation.md) generates the compiler pipeline after those prerequisites.