# Roadmap: no Lean models in Gosetta

**Status:** steps 1 to 3 are implemented. Each further step needs its own approved plan.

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
| 5 | Validations that read indexes | Gosetta | Adds an optional input to checks | Handwritten glue in SAP-1 |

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

- Give each intermediate value its own variable.
- Express a fixed point with `lean.FoldNUntil`, which was tested.

The settings functions of optional and fixed-point pipelines are the only
helpers for which `gosetta generate` still requires `//golean:export`. This check
moves to go-lean.

Pipelines come last because they call every other kind of stage. Then
`gosetta generate` writes no Lean files, and the code for Lake roots,
Lean names and `lakefile.toml` can be deleted.

### 5. Validations that read indexes

SAP-1 runs its SSA check in a handwritten function, because a check receives
only a node and not the result of an analysis. If checks can take indexes, as
attribute helpers can, the check becomes a stage, and an optional pipeline can
skip it. Then `middle.Compile` and `compiler.Compile` need no logic of their
own. go-lean also joins two pipelines by hand, which this step should examine.

This step doesn't depend on the others and can move forward.

## Effect on HVIL

The HVIL rebuild starts when all steps are done, so it isn't affected by
breaking changes.

## Risks

- **Trust.** Nothing checks that an opaque function meets its laws, always
  returns, and gives the same result for the same input. The same was true
  of contracts.
- **Proofs.** Proofs about parsers, pipelines and constant folding need porting.
- **Speed.** Inserting into a `lean.OrderedMap` copies the whole map, which slows
  down large attribute indexes and symbol tables. go-lean needs a faster one.
