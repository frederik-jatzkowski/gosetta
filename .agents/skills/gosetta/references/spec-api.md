# Gosetta spec API

Import `github.com/frederik-jatzkowski/gosetta/pkg/gosetta` in files built with the `gosetta` tag. The six namespaces are `Syntax()`, `Passes()`, `Attributes()`, `IR()`, `Graphs()`, and `Pipelines()`. Calls below use `f` for the selected factory and omit the package qualifier. Builder values with private types are passed directly into other builders.

## Compiler types and generation

`NewCompilerTypes[S, D, L any](diagnostic func(string, string, string, lean.Option[L]) D) CompilerTypes[S, D, L]` binds the named settings type, diagnostic record, and span record. For example, `gosetta.NewCompilerTypes[Settings](NewDiagnostic)` infers the diagnostic and span types. The constructor receives stage, code, message, and span in that order. The diagnostic has `Stage, Code, Message string` and `Span lean.Option[L]`. The span has `Path string` and `Start, End uint` as half-open byte offsets. The constructor, diagnostic, and span share a package. Below, `types` is this binding, `D` is the diagnostic type, and `Diagnostics` means `lean.List[D]`.

Return a spec from a function `Spec()` without parameters, in the package that owns the output. `gosetta generate <packages>` reads these functions without running them, and writes the stages and enum implementations in dependency order. A spec may contain only `:=`, calls of this API and of other spec-building functions, constants, references to types and helpers, and a `return`. Use named, exported helper functions. Use generated `Type.UseField` method expressions for field selectors.

## Tokens and syntax

| Factory | Calls |
| --- | --- |
| `Syntax().TokenFactory(types)` | `Pattern(name, regex, payload...)`, `Symbol(name, literal)`, `Skip(name, regex)`, `String(field)`, `Spec(rules...) → *TokenSpec` |
| `Syntax().SyntaxFactory(types)` | `NonTerminal(name) → NonTerminalSymbol`, `Production(sort, variant, symbols...)`, `Productions(rules...)`, `Spec(start, productions, precedence...) → *SyntaxSpec` |
| Same syntax factory | `Term[T, K]()`, `NonTerm(sort)`, `Child(sort, field)`, `Payload[T, K](field)`, `Left(term, sameLevel...)`, `Right(term, sameLevel...)`, `Precedence(levels...)`, `Parser(syntax *SyntaxSpec) → *ParserSpec` |
| Same syntax factory | `List(sort, field)`, `NonEmptyList(sort, field)`, each optionally followed by `.DelimitedBy(symbol, rest...)` and then `.AllowTrailing()` or `.RequireTrailing()`, and `Optional(sort, field)` |

Use the payload builders in `Pattern`. A pattern may list nonempty alternatives with a top-level `|`, such as `0x[0-9a-f]+|[0-9]+`, but has no groups. `T` is a generated token payload with `Kind() K`, where `K ~int` is inferred in calls such as `f.Term[tokens.PlusToken]()`. `Payload` binds the token's one exported string field to the AST field. `Child` binds a nonterminal, while `NonTerm` matches it without a field. Empty productions match empty input. `List` and `NonEmptyList` bind a `lean.List`, `Optional` binds a `lean.Option`. A trailing delimiter is a syntax error without a modifier, and an empty list never accepts one. Delimiters are unbound `Term` or `NonTerm` symbols that cannot match empty input. They are not stored in the AST. Order precedence groups from low to high. The first variant of each sort must have a finite zero value. Generate the syntax spec for AST types and the parser spec for the separate parser.

`Lex` returns `[]Lexeme`, each with a `Token` and its `Span`. Every syntax node ends with a generated `Span lean.Option[L]` field and has a `UseSpan` accessor, without any opt-in. `Span` and `UseSpan` are reserved field names. A node covers its first to last non-empty symbol, and an empty production has zero width at the next token. The compiler types package cannot import the syntax package. Modeled helpers that build nodes must set `Span`, for example to `lean.None[build.SourceSpan]()`.

## Definitions, attributes, and validation

| Factory | Calls |
| --- | --- |
| `Passes().DefinitionFactory(upstream)` | `Declare[T](name func(T) string, visibility)`, `VisibleAfter[T]()`, `VisibleIn[T]()`, `IndependentScope[T]()`, `ShadowingScope[T]()`, `Declarations(rules...)`, `Scopes(rules...)`, `Namespace(name string, declarations, scopes)`, `Pass(namespaces...) → *DefSpec` |
| `Attributes().TreeFactory[A]()` | `On[S]()`, `OnAll()`, `From(input, field, targets...) → *AttrTreeSpec[A]` |
| `Attributes().PassFactory[A](output *AttrTreeSpec[A], upstream)` | `Rules(rules...)`, `Pass(rules) → *AttrSpec`, `For[S]()` |
| `Attributes().StatefulPassFactory[S](output *AttrTreeSpec[A], upstream)` | `Pass(initialize func(Program) S, rules) → *StatefulAttrSpec`, `Rule(helper func(S) lean.Result[Step, Diagnostics])` for all attributed variants, or `Rules(For[V]().Compute(helper func(S, V) lean.Result[Step, Diagnostics]), ...)`. `Step` is a named struct of your own with exactly the fields `Attribute A` and `State S`. |
| Attribute `For[S]()` | `Use(value A)`, `Compute(helper func(S, I...) lean.Result[A, lean.List[D]], producers...)`, `FromDeclaration(table *DefSpec)`, `FromReference(table *DefSpec, namespace string, selector func(S) string)`. Chain `.IndexBy[K](selector func(S) K)` on a rule to publish an index. |
| `Passes().ValidationFactory(upstream)` | `Check(helper func(S, I...) lean.Result[V, lean.List[D]], producers...)`, `Pass(checks...) → *ValidationSpec`, `CollectingPass(checks...) → *ValidationSpec` |

An `upstream` in any factory is the spec that declares the tree: a syntax, IR, or attribute spec. After a lowering, use its target IR, and after a validation, the spec of the tree it checked.

`VisibleIn` activates a declaration on entry to the nearest matching anchor and `VisibleAfter` on exit. Independent scopes isolate lookups. Shadowing scopes allow outer lookups. A variant that declares a name and opens a scope, like a function, declares it in the surrounding scope. Names of different namespaces don't conflict, and scope rules only affect their own namespace. Keys are unique in the whole pass. The attribute tree declares the added field and targeted input variants. An attribute is a scalar or a named struct of these, not a list. The attribute tree has new Go types for all sorts, also for those without the field, so helpers over the input types don't fit it. The pass supplies one rule per target. `Compute` takes the rebuilt output variant and returns `lean.Result[A, Diagnostics]`. Helpers of `Compute`, `Check` and `Rewrite` can read indexes: name the producer specs after the helper, which takes the node and then one index per producer in the same order. Generation reports a helper with other parameter types. `IndexBy` selects a key from the input variant. Validation runs child-first and preserves the successful input. `Pass` reports the first failure and `CollectingPass` accumulates diagnostics. The check's success payload is ignored.

These passes keep source spans, so helpers pass `node.Span` to the diagnostic constructor. An attribute cannot be named `Span` on a node with a source span. Generated errors carry the node's span: `definitions.duplicate_name`, `definitions.too_many`, `attribute.unresolved_name`, `attribute.missing_declaration`, and `attribute.duplicate_key`. Duplicate and unresolved name messages quote the name.

## IR and lowering

| Factory | Calls |
| --- | --- |
| `IR().Factory(types)` | `Sort(name) → IRSortRef`, `Field[T](name)`, `Span()`, `SortField(name, sort)`, `ListField(name, sort)`, `OptionalField(name, sort)`, `Record(sort, fields...)`, `Enum(sort, variants...)`, `Variant(name, fields...)`, `Spec(root, definitions...) → *IRSpec` |
| `IR().LoweringFactory[C](upstream, target *IRSpec)` | `Pass[P](initialize func(P) C, rules...) → *LowerSpec`, `For[S]()` |
| Lowering `For[S]()` | `Child[R, T](selector func(S) T)`, `Splice[I, L](selector func(S) L)`, `WithContext[R, D](child, helper func(C, S) lean.Result[C, lean.List[D]])`, `Field[V](selector func(S) V)` |
| Same variant factory | `Emit[I, D](helper func(C, S) lean.Result[I, lean.List[D]])`, `Sequence[I](steps...)`, `Compute[R, D](helper func(C, S) lean.Result[R, lean.List[D]])` |
| Same variant factory | `Build(constructor, args...)`, `Call(helper, args...)`, `TableValue(table *DefSpec)`, `IndexValue(producer)` |

IR sorts can be referenced before definition. `ListField` uses `lean.List` and `OptionalField` uses `lean.Option`. `Field[lean.List[T]]` accepts scalars and named value structs. A generated go-lean enum is not a field type. Define it as a sort of the tree instead. Sorts can contain each other, but a record cannot contain itself through direct and optional fields alone. `Span()` declares the field `Span lean.Option[L]`, which is the only way to use that name. Pass it in lowering with `Field(ast.Node.UseSpan)`. Variants without it produce errors without a position. The first variant of each enum supplies its finite default. Lowering initializes context once from the input root `P`. Supply a rule for each variant of the root sort and of every sort that a reached rule selects with `Child` or `Splice`. Generation rejects missing rules and rules that are never reached. `Child[R]` lowers a selected child or maps a list or optional part, with `R` the expression's result type, such as `lean.List[T]` or `lean.Option[T]`. `Splice[I]` flattens child results that are lists of `I`. An absent optional part contributes nothing. `WithContext` changes the context for the wrapped child only. `Emit` wraps one produced item in a list. `Sequence` concatenates list expressions left to right and needs an explicit item type when empty. `Compute` produces the rule result in one callback. Helpers of `Emit`, `Compute` and `Call` can return scalars, named structs, and go-lean types such as `lean.List` and `lean.Option`, also nested. Generation rejects slices, arrays, maps, pointers, functions, and interfaces with methods, also in exported fields of a struct. The context can have any type. `Build` takes a constructor receiving explicit values in order and returning a target value. `Call` takes a helper returning `lean.Result[R, Diagnostics]` and receiving context followed by explicit values, including table or index dependencies.

## Graphs and transforms

| Factory | Calls |
| --- | --- |
| `Graphs().IRFactory(types)` | `Field[T](name)`, `Vertex(name, key, fields...)`, `Edge(name, fromVertex, toVertex)`, `RootSet(name, vertex)`, `Vertices(records...)`, `Edges(edges...)`, `Roots(roots...)`, `Spec(vertices, edges, roots) → *GraphIRSpec` |
| `Graphs().ProjectionFactory(upstream, graph *GraphIRSpec)` | `Pass[P, I](project func(P) I) → *GraphProjectionSpec` |
| `Graphs().AnalysisFactory(graph *GraphIRSpec)` | `Pass[G, E](compute func(G) lean.List[E]) → *GraphAnalysisSpec` |
| `Passes().TransformFactory(upstream)` | `TopDown()`, `BottomUp()`, `Driver(traversal)`, `Rewrite(helper func(S, I...) lean.Option[S], producers...)`, `Rules(rules...)`, `Pass(driver, rules) → *TransformSpec` |

A projection helper takes the root of the tree and returns the `GraphInput` from the `model` package of the graph, with one `lean.List` per vertex family, edge family, and root set. In ordinary Go, build slices and convert them with `lean.ListFromSlice`. Edge records use `From` and `To` fields of the endpoint key types. Analysis receives the generated graph type `G` and returns entries with `Key` and `Fact` fields. The generated index rejects duplicate keys and exposes `Lookup` returning an option. Index producers include graph analysis and attribute passes that publish an index. A graph analysis exposes `Index` as an alias of its `model.Index`; callbacks can use either spelling of that type. Top-down replacement skips the replaced subtree for that sweep. Bottom-up replacement sees rebuilt children. A replacement without a source span inherits the replaced node's span, and one with a span keeps it. A rewrite returning `Some` reports a change even if the replacement is equal. The generated package declares `Step` with the fields `Value` and `Changed`, and its `Run` returns it.

## Pipelines

Each factory below takes `CompilerTypes[S, D, L]` and infers all three type arguments from `types`.

| Factory | Builder | Behavior |
| --- | --- | --- |
| `Pipelines().PipelineFactory(types)` | `Pipeline(steps...) → *PipelineSpec[S, D]` | Thread the primary value through executable stages and nested pipelines. |
| `Pipelines().AnalysisFactory(types)` | `Analysis(steps...) → *AnalysisPipelineSpec[S, D]` | Publish results to later steps while preserving the enclosing pipeline's primary value. Each step receives the result of the previous one, so passes that read the same tree need an analysis pipeline each. |
| `Pipelines().OptionalFactory(types)` | `Optional(input, enabled func(S) bool, steps...) → *OptionalPipelineSpec[S, D]` | Return the declared input tree type and forward the input when skipped. A body ending in an attributed descendant drops the extra attributes at the boundary. |
| `Pipelines().FixedPointFactory(types)` | `FixedPoint(input, maxIterations func(S) uint, steps...) → *FixedPointPipelineSpec[S, D]` | Return the declared input tree type, repeat up to the settings limit, and stop early when no rewrite reports a change. |

Use a named exported settings function or value-receiver method expression for the predicate and iteration limit. A pipeline entry point takes settings first and returns a `lean.Result` with shared diagnostics. A failed stage stops subsequent execution. Compose executable specs such as parsers, passes, and nested pipelines. Generate token, syntax, attribute tree, IR, and graph schema dependencies separately.

Every pipeline package `p` also gets a generated package `p/inspect`, without a spec. Its `Run` takes the same parameters followed by an `inspect.Observer` from `pkg/inspect`, and `RunTracked` exists as in `p`. The name `inspect` is therefore reserved below a pipeline. It imports `p`, so a Go function that uses both belongs into another package than `p`.
