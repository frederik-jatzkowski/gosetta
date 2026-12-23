# Optimization and graph analysis

## Choose the scope of a rewrite

Use the smallest variant that contains the required information. A typed expression can fold when its operands are known. A block can track accumulator contents across its instructions. A whole-program rewrite can handle allocation when slot lifetimes and data declarations span blocks.

Use bottom-up traversal when a parent benefits from its children being simplified first. Use top-down traversal when replacing an outer construct should skip its original descendants for the sweep. Both styles can produce replacements that need another sweep. Return `None` if you keep the input. Returning `Some` reports a change even if the replacement is equal.

## Project, analyze, and consume facts

Keep the program as the primary pipeline value. Use a graph schema for just the vertices, edges, and roots the analysis needs. A block-level graph fits reachability or dominance. Use instruction points if facts can change within a block, as in propagation of known register or memory values. Use stable keys from the input IR so consumers can look up facts for the same occurrence.

For example, to remove unreachable blocks:

1. Define block vertices keyed by block ID, successor edges, and an entry root. Use projection rules to gather them from the SSA tree.
2. Register a named analysis that takes the generated graph and returns keyed fact entries. Define what an absent fact means. A rewrite can keep a block when the lookup gives no usable result.
3. Wrap projection and analysis in `Pipelines().AnalysisFactory(build.Types()).Analysis(project.Spec(), reachability.Spec())`. Put that group before the prune pass. Use `FromIndex(reachability.Spec(), prune)` so pruning can read both the current SSA program and the index.

Keep a fact producer close to its consumer in the pipeline. After a rewrite changes the graph or the meaning of its keys, recompute the affected facts before another pass relies on them. At control-flow joins, propagate a known constant only when all reachable predecessors agree. For liveness, account for uses from every possible successor.

## Schedule passes that unlock each other

Use a bounded fixed point for interacting rewrites, for example copy propagation, expression folding, constant branch folding, then unreachable block cleanup. The ordering lets a known branch condition simplify control flow in the same round. The round limit gives the caller control over compilation work. Set it to zero to skip the loop or allow more rounds at a higher optimization level.

An optional pipeline can gate a group that includes analysis and rewriting. Keep its input and result compatible so the caller can continue in either case. If an optimization changes an invariant that a later pass needs, schedule the corresponding cleanup before that pass and account for settings that skip cleanup. Keep established validation at the point where its prerequisites hold.

## Apply target-specific rewrites on machine IR

- **Eliminate redundant work.** Track known register contents within a block to remove redundant loads. Use backward liveness before removing stores or loads whose results might be used on another path.
- **Reuse storage.** Build interference from live ranges and share a slot only when the values can safely occupy it at different times. Include initialized data and scratch slots in the relevant constraints.
- **Simplify startup and branches.** Move a write to static initialization only if it preserves observations, including on paths that reenter the block. When compacting jumps, establish that a fallthrough destination is the next emitted block.

Test an optimized and a baseline build on the same fixtures. Compare observable execution first, then check a target metric such as instruction count, data bytes, or peak storage. Use fixtures for branch merges, loops, and aliasing or simultaneous transfers when they are relevant. For formal verification, distinguish a successful Lean build from a checked law that actually connects the pass to the language or machine semantics.
