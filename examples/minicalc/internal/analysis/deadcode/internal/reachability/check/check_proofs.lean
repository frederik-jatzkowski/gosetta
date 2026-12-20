import «examples».«minicalc».«internal».«analysis».«deadcode».«internal».«reachability».«check».«check»

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/check».Proofs

theorem «emptyRootFacts» : Laws.«emptyRootFacts» := by
  rfl

theorem «assumedFacts» : Laws.«assumedFacts» := by
  intro dependency graph
  exact dependency.reachableFacts graph

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/check».Proofs
