# Frontend and semantic analysis

## Separate tokens, trees, and parsing

Let tokens for names and numerals carry their text, which is the only payload the lexer supports. Represent keywords and punctuation as symbols. Keep numerals as text in the AST and convert them in an attribute pass with `strconv`, which adds the value and reports numbers that do not fit at the literal's span.

Generate tokens first so grammar rules can refer to their Go types. Define your grammar in the syntax package, generate the AST, then use `Parser(syntax.Spec())` in the parser package. Use `Term` for punctuation, `Payload` to capture a token field, and `Child` for a subtree that survives parsing. Use `List` with `DelimitedBy` for sequences and `Optional` for parts that may be absent, instead of spelling them out with recursive or empty productions. Choose a finite first variant for each sort to keep its zero value finite. Use grammar layers to make precedence explicit in the productions, or group operators by increasing precedence in `Precedence` when you want a compact expression grammar.

Test tree shape for mixed precedence and associativity as well as acceptance. Exercise lexical and parser failures through the compiler entry point to check that the source span survives. Report semantic errors with `node.Span`, which the parser fills in and passes keep.

## Keep quirks of the notation out of the AST

If many constructs have a similar form, such as `mem.load(p)` and `alu.add(a, b)`, parse them with one general production and lower this CST to an AST with one variant per construct. The names of the operations then don't need to be keywords, and unknown ones get a clear error. Reserve only the words that decide how to parse. Another compiler can generate the AST directly, so place all checks that it also needs after the AST. Use the same names for what exists in both trees.

## Turn name spelling into binding identity

Use a definition pass to collect scoped declarations. A block can use `ShadowingScope[Block]()` to inherit outer names. For a local declaration, `VisibleAfter[LetStmt]()` makes the binding visible after its initializer. Hoisted declarations can use `VisibleIn[Block]()` to activate at entry to the enclosing block.

Use an attribute tree to add the same binding-key field to declaration and use variants. Its pass reads the definition table. A typical rule block for a language with assignment is:

```go
f := gosetta.Attributes().PassFactory(resolvedtree.Spec(), syntax.Spec())
return f.Pass(f.Rules(
    f.For[syntax.LetStmt]().FromDeclaration(symbols.Spec()),
    f.For[syntax.AssignStmt]().FromReference(symbols.Spec(), "variables", syntax.AssignStmt.UseName),
    f.For[syntax.VarExpr]().FromReference(symbols.Spec(), "variables", syntax.VarExpr.UseName),
))
```

In the example above, `resolvedtree.Spec()` targets those three variants and adds their binding key. Downstream passes can now use that key for type lookup, assigning storage, or finding dependencies. Test that same-spelled names in nested scopes resolve to distinct keys and that initializers obey the visibility rule.

For several namespaces, such as functions and variables, give the definition pass one `Namespace` each, with its own declarations and scopes. `FromReference` names the namespace to search, so one attribute pass can resolve all names. A variant declares a name in at most one namespace.

## Attach facts and diagnose at the right boundary

Use an attribute pass when later stages need a fact on a node. `Compute` receives the rebuilt output variant with its children already annotated, which fits bottom-up tasks such as expression type inference or subtree width. When another pass needs to look up a fact by binding identity, publish it with `IndexBy`, using the selector on the input variant for the key. Name the producer after the helper that reads it, for example `Compute(InferVarExpr, declared.Spec())`. The helper takes the node and then the index.

Use validation for checks that preserve the input tree. A check can read indexes too, as in `f.Check(checkUnused, uses.Spec())`. For example, infer initializer types first, then compare them with declared types in a validation pass. Use a collecting pass if users should see independent failures in one run. Validation visits children first, and a failure in an earlier pipeline stage can prevent any later validation checks. Test diagnostic order when it's part of the compiler's interface.

Keep unresolved names and invalid types out of the IR that assumes they were checked. If type checking and construction fit in one mapping, use fallible lowering callbacks to report diagnostics while constructing the typed IR.
