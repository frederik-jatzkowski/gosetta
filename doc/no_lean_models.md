# Roadmap: no Lean models in Gosetta

**Status:** all steps are implemented.

## Goal

- Gosetta generates only Go. go-lean does all modeling.
- A pass is plumbing: it defines input, output, traversal and order. It is
  always translated from the Go code that runs.
- A helper is either visible to Lean (`//golean:export`) or not
  (`//golean:opaque`). That is the only choice an author makes, and it is made
  on the helper, not on the pass.
- A compiler needs no handwritten code between its stages.
- A compiler still works without Lean. See
  [Work without verification first](../docs/generation.md#work-without-verification-first).

## Where we are

Before step 1, go-lean already translated the drivers of definition, attribute,
validation and lowering passes. The three example compilers still contained 69
Lean files from Gosetta, about 3,800 lines:

| Stage | Files | What go-lean cannot translate |
| --- | --- | --- |
| Pipelines | 40 | Reassignment, loops, the generic `transform.Step`, contracts |
| Transforms | 16 | Reassigned fields, closures, `transform.Step` |
| Graph schemas and projections | 6 | Pointers, slices, maps |
| Graph analyses | 3 | Sorting and slices for the index |
| Parsers | 3 | Loops and tables |
| Abstract passes | 3 | Only their helpers, which use `strconv` |

## Steps

| # | Step | Repository | Spec API | Removes |
| --- | --- | --- | --- | --- |
| 1 | Opaque functions replace abstract ones | Both | Removes `.Abstract()` | Contracts and the parameters for them |
| 2 | Translate transforms | Gosetta | None | Transform models, `pkg/transform` |
| 3 | A graph projection is one helper | Both | `Pass` takes one helper instead of collectors | Graph models |
| 4 | Translate pipelines | Gosetta | None | Pipeline models, all Lean and Lake code in Gosetta |
| 5 | Validations that read indexes | Both | Checks, rewrites and attribute rules take producers after the helper | `FromIndex`, `IndexFrom`, `Indices`, handwritten glue in SAP-1 and go-lean |

### 1. Opaque functions replace abstract ones

**Implemented.**

Mark a function as opaque if Lean should know its type and stated laws but not
its body:

```go
//golean:opaque
//golean:assume correct : ∀ graph, Correct graph (Compute graph)
func Compute(graph Graph) lean.List[Entry] { /* any Go */ }
```

It becomes a constant in Lean, so generated code can call it at any depth.
`//golean:abstract` and its contract parameters go away in go-lean, and
`.Abstract()` goes away in Gosetta. Generated parsers and analyses are opaque.

This comes first because every later step calls opaque helpers from
translated code.

### 2. Translate transforms

**Implemented.**

- Nodes are rebuilt without reassigning fields, and lists use named steps.
- Each transform and each pipeline declares its own `Step` with the fields
  `Value` and `Changed`, which replaces `transform.Step[T]`. go-lean needs no
  generic structs for this, because pipelines never pass a `Step` on.

### 3. A graph projection is one helper

**Implemented.**

- The author writes one function from the tree to the `GraphInput` of the graph and
  decides whether Lean sees its body. Gosetta no longer generates a tree walk.
- `NewGraph` keeps its maps and slices. It is opaque, with the assumed law
  `resolvesKeys`.
- The algorithm of an analysis stays a helper, usually an opaque one.

Translating `NewGraph` was tested too. It made graph construction 3 to 8 times
slower and restricted the key types, also for compilers that don't use Lean.

### 4. Translate pipelines

**Implemented.**

- The generated Go has one variable per result and expresses a fixed point with
  `lean.FoldNUntil`. go-lean got `Option.Get()` for this.
- `gosetta generate` writes no Lean files and never reads `lakefile.toml`.
- go-lean, not Gosetta, reports settings functions without a directive. They can
  also be opaque.

### 5. Validations that read indexes

**Implemented.**

- Attribute rules, checks and rewrites follow one rule: the helper takes the node
  and then its indexes, and the spec names the producers in the same order.

  ```go
  f.Check(checkmodel.CheckProgram, dominance.Spec(), types.Spec())
  f.Rewrite(deadletmodel.ReplaceDeadLet, reachability.Spec())
  f.For[resolved.VarExpr]().Compute(inferredmodel.InferVarExpr, declared.Spec())
  ```

- The SSA check of SAP-1 is a validation in an optional pipeline. The
  handwritten functions `analysis.Validate`, `middle.Compile` and
  `compiler.Compile` are gone.
- One generated pipeline runs go-lean's frontend and translation, which
  handwritten code joined before.

## Effect on HVIL

The HVIL rebuild waited for all steps, so it isn't affected by breaking changes.

## Risks

- **Trust.** Nothing checks that an opaque function meets its laws, always
  returns, and gives the same result for the same input. The same was true
  of contracts.
- **Proofs.** Proofs about parsers, pipelines and constant folding need porting.
- **Speed.** Inserting into a `lean.OrderedMap` copies the whole map, which slows
  down large attribute indexes and symbol tables. go-lean needs a faster one.
