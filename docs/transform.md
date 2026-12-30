# Transform an AST

A Transform pass takes an AST or IR and returns a tree of the same type.
Use it for changes such as constant
folding or simplifying a grouped expression.

## Define a pass

The [stack-machine compiler](stack-machine-compiler.md#5-fold-constant-additions)
runs a Transform pass between type checking and lowering.

~~~go
func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(typed.Spec())
	return f.Pass(
		f.Driver(f.TopDown()),
		f.Rules(f.Rewrite(constfoldmodel.FoldExpr)),
	)
}
~~~

`Driver` selects the traversal order. `Rules` associates each helper with the
AST sort inferred from its argument. `FoldExpr` takes `typedmodel.Expr` and
returns `lean.Option[typedmodel.Expr]`. Return `lean.Some(replacement)` when the
rule matches and `lean.None[typedmodel.Expr]()` when it declines. The helper is
a named, exported function in the stage's `model` package. Put multiple
patterns for the same sort inside one helper.

## Choose a traversal order

| Driver | When the rule runs | On a match |
| --- | --- | --- |
| `f.TopDown()` | Before visiting the original children. | Return the replacement and skip that subtree for this sweep. |
| `f.BottomUp()` | After visiting the children and rebuilding the node. | Return the replacement. Its subtree receives no further visits during this sweep. |

With top-down traversal, a declined match still visits the original children.
With bottom-up traversal, a declined match keeps the rebuilt node. A sort
without a rule is rebuilt automatically. Reconstruction preserves child
order and copies fields that are outside the traversal, such as a node's
inferred type.

A replacement without a source span inherits the span of the node it
replaces. A replacement that has a span keeps it, for example an existing
child that takes its parent's place. Helpers therefore set
`Span: lean.None[build.SourceSpan]()` on the nodes they create.

For `add add 255 1 7`, one top-down sweep leaves `add 0 7`. The outer addition
was visited before its inner addition folded. One bottom-up sweep produces
`7` because the outer rule sees the folded operands.

## Generate and run the pass

Call `Spec().Generate()` after generating the upstream spec. The generated `Run` returns a `transform.Step[typedmodel.Program]` from `pkg/transform`.
`Value` is the output tree. `Changed` reports whether any helper returned
`Some`, including a helper that returned an equivalent tree. Each `Run`
performs one sweep.

Gosetta also generates a Lean traversal model. The stack-machine example
proves that folding preserves expression evaluation for both traversal
orders. The modeled compiler connects its Go call to the selected traversal
through a generated `matchesModel` contract.

Add `.Abstract()` to the pass if its helpers use Go that go-lean cannot model.
Lean then gets a contract instead of the traversal model, and the helpers may
live in any package. See
[the example for numbers](validation.md#use-go-that-go-lean-cannot-model).

## Read a fact index

Pass the producer spec directly to
`f.FromIndex(producer.Spec(), rewrite)` to bind it to a sort-level helper. The helper
takes the typed index followed by the subtree and returns an optional
replacement.
Generated `Run` takes each referenced index after the tree, in order of its
first use by a rule.

MiniCalc uses this form to replace dead bindings with no-op statements.
See the [graph analysis guide](graph-analysis.md) for the spec and index
contract.
