# IR and lowering

## Choose the representation for the next stage

Generate a target schema before writing lowering callbacks that import its types. Use records for stable structures such as programs and blocks, enums for instructions and terminators, and lists for ordered instructions. Sorts can contain each other, for example composite types whose items have a type. Use `OptionalField` instead of an invented empty variant. Give every enum a finite default. Preserve semantic information that later stages need, such as resolved binding identities or operand types.

Choose the granularity of the callback based on the information needed to produce the result. A recursive tree mapping fits `Child`, `Splice`, and `Build`. Use `Compute` for algorithms that need to manage control flow, state, or several outputs together. Use `WithContext` for information scoped to a child and its descendants.

## Reuse pipeline boundaries

Give each IR a clear contract. A resolved tree can pair identifier uses with binding keys while preserving source structure. A typed IR can require every operand to have a checked type. An SSA IR can require explicit control-flow edges and defined incoming values at joins. A target IR can make machine instructions and storage explicit. Introduce a new schema when the next stage benefits from stronger invariants or a different structure.

Generate a subpipeline with the complete dependency chain up to the result a client needs. For example, an editor's navigation entry point can run the parser and binding passes and return a resolved tree. Its diagnostics entry point can compose that same subpipeline with type checking. Retain the source locations and binding identities those consumers need. A failed stage returns diagnostics, so features that require a tree for invalid source need an explicit recovery design.

For multiple compilation targets, define a shared pipeline ending at a target-independent IR and a backend pipeline for each target. Each backend lowers that input to its own target schema and runs target-specific passes. Compose separate root specs such as `f.Pipeline(shared.Spec(), bytecode.Spec())` and `f.Pipeline(shared.Spec(), native.Spec())`. Let the outer driver select the generated entry point. Generate the shared and backend subpipelines before the roots.

## Emit stack instructions from a typed tree

Use a program record that contains a list of instruction variants. Lower each expression to an instruction list. For a binary expression, emit the left operand, then the right operand, then the operation. Preserve operand order for subtraction and other noncommutative operations, including the VM's pop order. A literal emits one push. A removed statement can lower to an empty list.

This rule assumes both child expressions lower to `lean.List[stack.Op]` and `emitBinary` returns the one operation for the source node.

```go
binary := f.For[typed.Binary]()
binaryRule := binary.Sequence(
    binary.Child[lean.List[stack.Op]](typed.Binary.UseLeft),
    binary.Child[lean.List[stack.Op]](typed.Binary.UseRight),
    binary.Emit(emitBinary),
)
```

At the root, use `Splice[stack.Op]` to flatten a source statement list, then append any final operation and build the program. Keep the VM separate from the lowering stage. Check both the emitted instruction order and execution for nested arithmetic, bindings, and any value types the VM distinguishes.

## Construct SSA from structured control flow

Use an upstream attribute pass to compute subtree widths or other structural facts if your constructor needs deterministic source-derived identities. Combine each occurrence's position with its role when one source construct introduces several blocks or values. Compute the program as a whole when block construction needs to thread the current binding environment through branches and loops.

Represent joins with block parameters and pass their values on incoming edges. A loop header receives initial values on its entry edge and updated values on its back edges. A conditional join can receive different values for the same source binding. Keep block IDs and value IDs distinct. Validate edge argument counts and types, definition order within blocks, and dominance across blocks at the boundary where downstream code relies on them.

## Lower SSA by block and assemble the target

Emit one fragment per block with a named `Compute` helper. In the program rule, use `Child[lean.List[machine.Fragment]](ssa.Program.UseBlocks)` to gather fragments and give them to a root `Call` that builds the machine program. The initializer can index destination block parameters or storage assignments once and make them available through the lowering context. Keep formatting and binary encoding at the compiler boundary.

Lower block arguments as parallel transfers. If an edge swaps two destinations, sequential writes can destroy a source before the second transfer reads it. Start with a correct scratch-based lowering and remove unnecessary copies only when the dependency order is safe. Test cyclic transfers directly with an executable loop fixture.
