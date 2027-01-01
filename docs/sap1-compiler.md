# Build the SAP-1 compiler

Optimization is required to fit even the SAP-1 reference program on
the target. The 8-bit CPU has **16 bytes of shared code and data
memory**, and the unoptimized compiler emits **125 bytes** for a loop
that prints a counter and reverses direction whenever it wraps back
to zero. The compiler has to cut about **88%** of that footprint to
fit comfortably in RAM. The optimized listing uses **15 bytes**,
leaving one byte free.

The example compiles a small imperative language to symbolic SAP-1
assembly. Reaching the memory budget takes work at both the SSA and
machine levels. The unoptimized listing spends 95 bytes on
instructions and 30 on data. The optimized listing uses 12
instructions and 3 data bytes after simplifying control flow,
reusing storage, and removing redundant loads, stores, and jumps.

The loop starts with a counter of zero and a step of one. Arithmetic
wraps modulo 256, so negating the step alternates between adding one
and adding 255.

```text
func main() {
  let x = 0;
  let step = 1;

  while (true) {
    print(x);
    x = x + step;
    if (x == 0) {
      step = 0 - step;
    }
  }
}
```

**Contents**

- [Getting started](#getting-started)
- [Architecture](#architecture)
- [From source text to typed IR](#from-source-text-to-typed-ir)
- [Construct and validate SSA](#construct-and-validate-ssa)
- [Simplify SSA with optional passes](#simplify-ssa-with-optional-passes)
- [Lower SSA to SAP-1 instructions](#lower-ssa-to-sap-1-instructions)
- [Recover instruction and data bytes](#recover-instruction-and-data-bytes)
- [Where custom logic fits](#where-custom-logic-fits)
- [Compare the example programs](#compare-the-example-programs)

## Getting started

Follow the [quickstart](quickstart.md) for workspace setup. Then
generate the SAP-1 compiler and run the reference program from the
repository root.

```console
task sap1:generate
go run ./examples/sap1_compiler/cmd/sap1-compiler -O=2 ./examples/sap1_compiler/testdata/reference.sap
```

The CLI defaults to `-O=0`. Change `-O` to compare listings. For the
source grammar, supported types, and instruction encodings, see the
[SAP-1 example specification](https://github.com/frederik-jatzkowski/gosetta/blob/main/examples/sap1_compiler/spec.md).

## Architecture

```text
Source bytes
  -> tokens and parsed syntax
  -> binding facts, resolved names, and typed IR
  -> structural positions and SSA construction
  -> SSA optimization and validation
  -> SAP-1 machine IR and machine optimization
  -> symbolic assembly
```

The example's `spec.go` files connect these stages. Gosetta generates
the IR types, traversals, drivers, and pipeline composition from those
specs. Compiler-specific decisions live in Go model functions that the
generated drivers call. One generated pipeline runs all stages from the
source bytes to machine IR. The assembly writer formats the result for
the CLI.

The two main optimization boundaries are SSA and machine IR. SSA
retains definitions, uses, and control-flow edges, which makes it a
good place to simplify expressions and branches. The machine IR
records the accumulator instructions, RAM slots, and block
terminators that determine the final byte count.

## From source text to typed IR

The [lexer spec](lexer.md) declares keywords, operators, skips, and
typed payloads. For example, an identifier carries its spelling into
the syntax tree, and so does a number. The semantic pipeline converts
the text and reports numbers outside the range of a byte. The
[parser spec](parser.md) declares precedence through grammar layers
for conjunction, comparison, arithmetic, and unary expressions.

Before lowering, the semantic pipeline connects identifier uses to
their declarations. Its [attribute rules](attributes.md) make that
dependency explicit.

```go
bindings := symbols.Spec()
f := gosetta.Attributes().PassFactory(resolvedtree.Spec(), syntax.Spec())
return f.Pass(f.Rules(
	f.For[syntax.LetStmt]().FromDeclaration(bindings),
	f.For[syntax.AssignStmt]().FromReference(bindings, "variables", syntax.AssignStmt.UseName),
	f.For[syntax.VarExpr]().FromReference(bindings, "variables", syntax.VarExpr.UseName),
))
```

The binding analysis supplies the declaration and reference facts.
The resolved tree carries those facts forward, and a type-hint pass
feeds typed lowering. By the time the source reaches the middle end,
arithmetic operands are `U8`, conditions are `Bool`, and variable
references identify bindings even when a nested declaration shadows
an outer one.

## Construct and validate SSA

A structural-width attribute assigns stable positions to source
constructs. SSA construction uses those positions and roles when it
creates block and register identities. The generated SSA schema
contains blocks with parameters, instruction lists, and terminators.
Jump and branch edges carry arguments for the target block's
parameters.

In the reference program, the loop header receives the current
counter and step as block parameters. The entry edge supplies their
initial values. Back edges supply the updated counter and either the
old step or its negation. This representation exposes which values
must survive each edge.

SSA construction uses the [lowering eDSL](lowering.md) with a
whole-program `Compute` callback. This hook lets the model build
blocks, split control flow, and thread binding values across joins
while the generated driver owns the stage interface.

After optimization, a generated
[graph projection](graph-projection.md) collects blocks and successor
edges. A [graph analysis](graph-analysis.md) supplies dominance facts
to a [validation](validation.md#read-an-index), which checks definition
order, dominance, types, and edge arguments:

```go
return f.Pass(f.Check(validatemodel.CheckProgram, dominance.Spec()))
```

An optional pipeline runs the projection, the analysis, and the check. It
skips them if constant branch folding is enabled and unreachable-block
cleanup is disabled, because folding can leave blocks unreachable until
cleanup runs.

## Simplify SSA with optional passes

The middle end groups four passes in a generated fixed-point pipeline.
Each pass is independently gated by a predicate on the compiler
settings.

```go
return gosetta.Pipelines().FixedPointFactory(build.Types()).FixedPoint(
	ssa.Spec(),
	build.Settings.MaxOptimizationIterations,
	copypropagation.Spec(),
	constantexpressions.Spec(),
	constantbranchfolding.Spec(),
	unreachableblocks.Spec(),
)
```

At `-O=0` this loop runs zero rounds. At `-O=1` it can run one round,
and at `-O=2` it can run up to six, stopping early when the passes
report no change. The CLI exposes the level. Go callers and tests can
also use individual settings such as
`DisableConstantExpressionFolding` to isolate a pass.

The order matters. Copy propagation exposes original definitions.
Expression folding can then replace arithmetic or comparisons of
known literals with a new literal at the same result register. A
constant branch becomes a jump, and reachability tells the cleanup
pass which blocks can go. The example
`copies-across-a-branch.sap` illustrates this interaction. Its
comparison has constant inputs, and folding makes one arm removable.

Two later SSA passes prepare the result for this target. Comparison
fusion combines a comparison and its consuming branch when the
comparison result has no other use. Static operand promotion marks
literals used only as right operands of arithmetic or comparisons.
The lowerer can give those literals initialized RAM slots, which
avoids materializing them with loads and stores inside loops.

## Lower SSA to SAP-1 instructions

The machine IR describes fragments containing labeled blocks and data
declarations. The backend's generated driver lowers each SSA block
through a typed `Compute` callback. The program rule uses `Child` to
receive those fragments and `Call` to assemble them. Its context
indexes block parameters so the lowerer knows which slots receive
edge arguments.

Arithmetic reads its right operand from RAM. A conditional jump
reads the flags set by arithmetic. A fused equality branch therefore
loads its left operand, subtracts its right operand, and branches on
the zero flag. A comparison used as a value needs code to materialize
its Boolean result.

Edge arguments are parallel transfers. A swap, for example, must
save both sources before overwriting either destination. The initial
lowering uses scratch slots to preserve that behavior. The edge
transfer pass removes scratch traffic when it can establish that
direct transfers are safe. The `loop-carried-swap.sap` example
exercises the case where dropping that protection would be wrong.

## Recover instruction and data bytes

After lowering, the backend runs optional [transforms](transform.md)
over machine IR. Their jobs fit into three groups.

| Job | How it saves bytes |
|---|---|
| Share storage | Backward RAM liveness and interference let the slot allocator reuse compatible slots. Scratch transfers and initialized data are handled according to their storage constraints. |
| Remove work | Block-local accumulator tracking removes redundant loads and write-backs. RAM liveness removes dead stores, known-RAM analysis removes stores of values already present, and accumulator liveness removes loads whose results are never read. |
| Shorten setup and control flow | Static initializer promotion moves eligible stores from a non-reentered entry prefix into the data image. A late allocation run can remove unreferenced data. Branch compaction bypasses jump-only blocks and turns a jump to the next emitted block into fallthrough. |

Several savings appear only after another pass has run. The reference
program's step can start as `D1: .byte 0x01`. Moving that write to the
data image leaves the startup accumulator load unused, so the
dead-accumulator pass can remove it. In the loop, `STA D0` preserves
the accumulator after `ADD D1`, so the zero test can proceed with
`SUB D2` using the result already in the accumulator.

The optimized listing shows the resulting loop and its three data
bytes.

```text
.text
L0:
L1:
  LAM D0
  OUT
  ADD D1
  STA D0
  SUB D2
  JZ L2
  JMP L1
L2:
  LAI 0x0
  SUB D1
  STA D1
  JMP L1
.data
D0: .byte 0x00
D1: .byte 0x01
D2: .byte 0x00
```

Here the entry label and loop label share an address because the
entry block falls through without emitting an instruction. Packed in
listing order, code occupies addresses `0x0`–`0xB` and data occupies
`0xC`–`0xE`. The CLI emits symbolic assembly. A size greater than
16 bytes is still useful for comparing optimizations, even though
that listing cannot be loaded on the target as shown.

## Where custom logic fits

The example uses three main extension points in the generated
pipeline.

- **`Rewrite`** gives a model function a block or a whole program and
  lets it return an optional replacement. Constant-expression
  folding owns one block. Slot allocation owns a program because
  liveness and data declarations span blocks.
- **`GraphAnalysis.Pass` and index arguments** connect a custom solver to
  a generated fact index and a rewrite or check. In redundant-store
  elimination, the projection creates instruction points and
  successor edges. The analysis propagates known accumulator and RAM
  bytes, keeping a fact at a join only when reachable inputs agree.
  At convergence it records stores that would write the existing
  value. The indexed rewrite removes the marked stores.
- **Lowering callbacks** let the example choose how much of a
  translation a function owns. SSA construction owns a whole
  program, while machine lowering delegates one block at a time
  and assembles the resulting fragments through the generated driver.

The custom optimization and lowering functions are pure Go models
transpiled by go-lean. Settings predicates are modeled too. The CLI,
assembly writer, test simulator, and opaque SSA check use
ordinary Go. A successful Lean build checks the generated models and
drivers together. The simulator tests check output on concrete
programs. A proof of semantic preservation for each pass is outside
the example's current coverage.

## Compare the example programs

Run the suite from the repository root to see instruction and data
counts at each optimization level. The tests execute every listing
in the simulator and check its expected output. They also report
selected runs with individual passes disabled.

```console
go test ./examples/sap1_compiler/internal/compiler -run '^TestOptimizationExamples$' -v
```

| Program in `examples/sap1_compiler/testdata` | `-O=0` bytes | `-O=2` bytes |
|---|---:|---:|
| `alternating-branch-values.sap` | 176 | 33 |
| `constant-branch-pruning.sap` | 70 | 4 |
| `copies-across-a-branch.sap` | 104 | 9 |
| `early-return-from-loop.sap` | 85 | 16 |
| `entry-initialized-countdown.sap` | 62 | 13 |
| `loop-carried-swap.sap` | 124 | 33 |
| `nested-loop-grid.sap` | 135 | 36 |
| `overwritten-assignments.sap` | 43 | 5 |
| `sequential-temporaries.sap` | 58 | 9 |
| `wrapping-byte-arithmetic.sap` | 54 | 11 |

Seven of these ten programs fit within 16 bytes. The reference has
its own regression test, which compares simulated output through
wraparound and checks the packed layout.

After changing a spec or model, regenerate and run the Go and Lean
checks from the repository root.

```console
task sap1:generate
go test ./examples/sap1_compiler/...
go test -tags gosetta ./examples/sap1_compiler/...
lake build
```
