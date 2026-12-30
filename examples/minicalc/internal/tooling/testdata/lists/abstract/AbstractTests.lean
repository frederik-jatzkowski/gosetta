import examples.minicalc.internal.tooling.testdata.lists.abstract.compiler.pass_gen

/-! Contracts of abstract passes compose with the modeled stages around them. -/

namespace AbstractTests

open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/compiler»

abbrev Resolved := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model».Program
abbrev Lengths := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/lengths/model».Program
abbrev Output := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/lengths/model».Output
abbrev Index := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/lengths/model».AttributeIndex

/-- The optional pipeline passes the index of the abstract attribute pass to the abstract transform. -/
theorem optionalComposition (before after : Lengths) (index : Index) (changed : Bool) (input : Resolved)
    (measure : Resolved → Except _ Output) (replace : Lengths → Index → Lengths × Bool)
    (measured : measure input = .ok (.mk before index)) (replaced : replace before index = (after, changed)) :
    ∃ output, Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/maybe».RunTracked ⟨2⟩ ⟨measure⟩ ⟨replace⟩ input = .ok (output, changed) := by
  simp only [Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/maybe».RunTracked, measured, bind, Except.bind, replaced]
  exact ⟨_, rfl⟩

/-- The fixed point stops after the first round that changes nothing. -/
theorem fixedPointStops (tree : Lengths) (index : Index) (input : Resolved) :
    ∃ output, Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/loop».RunTracked ⟨2⟩
      ⟨fun _ => .ok (.mk tree index)⟩ ⟨fun tree _ => (tree, false)⟩ input = .ok (output, false) :=
  ⟨_, rfl⟩

/-- The lowering receives the definition table and the index. Nested pipelines are skipped without optimization. -/
theorem loweringComposition (module : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir».Module) (tree : Lengths) (index : Index)
    (lower : Lengths → GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings/model».DefTable → Index → Except _ GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir».Module)
    (lowered : ∀ table, lower tree table index = .ok module) (table : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings/model».DefTable) :
    Run ⟨0⟩ ⟨fun _ => .ok (.ProgramNode (.mk [] none)), fun _ => trivial⟩ ⟨fun _ => .ok table, fun _ => rfl⟩
      ⟨fun _ => .error []⟩ ⟨fun tree _ => (tree, false)⟩ ⟨fun _ => .error []⟩ ⟨fun tree _ => (tree, false)⟩
      ⟨fun _ => .ok (.mk tree index)⟩ ⟨lower⟩ .empty = .ok module := by
  simp [Run, RunTracked]
  exact lowered table

end AbstractTests
