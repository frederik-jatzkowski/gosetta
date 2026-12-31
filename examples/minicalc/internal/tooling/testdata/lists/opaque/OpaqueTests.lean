import examples.minicalc.internal.tooling.testdata.lists.indexed.compiler.compiler
import examples.minicalc.internal.tooling.testdata.lists.indexed.all.all
import examples.minicalc.internal.tooling.testdata.lists.opaque.compiler.compiler
import examples.minicalc.internal.tooling.testdata.lists.stateful.compiler.compiler

/-! Passes with opaque helpers compose with the stages around them. -/

namespace OpaqueTests

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/compiler»

abbrev Resolved := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model».Program
abbrev Lengths := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model».Program
abbrev Output := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model».Output
abbrev Index := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model».AttributeIndex

local notation "MeasureLengths" => GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths».Run
local notation "Shrink" => GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/shrink».Run

/-- The optional pipeline passes the index of the attribute pass to the transform. -/
theorem optionalComposition (before after : Lengths) (index : Index) (changed : Bool) (input : Resolved)
    (measured : MeasureLengths input = .ok (.mk before index)) (replaced : Shrink before index = ⟨after, changed⟩) :
    ∃ output, GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/maybe».RunTracked ⟨2⟩ input = .ok ⟨output, changed⟩ := by
  have enabled : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/predicate».Enabled ⟨2⟩ = true := by cbv
  simp [GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/maybe».RunTracked, enabled, measured, replaced, Except.toOption]

/-- The fixed point stops after the first round that changes nothing. -/
theorem fixedPointStops (tree : Lengths) (index : Index) (input : Resolved)
    (measured : MeasureLengths input = .ok (.mk tree index)) (replaced : Shrink tree index = ⟨tree, false⟩) :
    ∃ output, GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».RunTracked ⟨2⟩ input = .ok ⟨output, false⟩ := by
  obtain ⟨output, unchanged⟩ : ∃ output, GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».runRound ⟨2⟩ input = .ok ⟨output, false⟩ := by
    simp [GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».runRound, measured, replaced, Except.toOption]
  refine ⟨output, ?_⟩
  have limit : (GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/predicate».RepeatLimit ⟨2⟩).toNat = 5 := by cbv
  simp [GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».RunTracked, GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».nextRound, GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».fold.countUntil, limit, unchanged, Except.toOption]

/-- The lowering passes the definition table and the index to its opaque helper. Nested pipelines are
skipped without optimization. -/
theorem loweringComposition (source : ByteArray) (module : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir».Module)
    (parsed : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax/parser».Parse source = .ok (.ProgramNode (.mk [] none)))
    (lowered : ∀ context table index, GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/flat/build».Module context table index [] = .ok module) :
    Run ⟨0⟩ source = .ok module := by
  simp only [Run, RunTracked, parsed]
  repeat (cbv; simp only [lowered])
  rfl

/-- A stateful pass numbers children before their parent. -/
theorem uniqueIDs (name : List UInt8) (typeSpan declSpan programSpan) :
    GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/identified».Run (.ProgramNode (.mk [.TypeDecl (.mk name (.ScalarType (.mk typeSpan)) declSpan)] programSpan)) =
      .ok (.ProgramNode (.mk [.TypeDecl (.mk name (.ScalarType (.mk typeSpan 1)) declSpan 2)] programSpan 3)) := by
  cbv

/-- The optional pipeline passes the tree of the stateful pass to the transform. -/
theorem statefulComposition (issued replaced : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/tickets/model».Program) (changed : Bool) (input : Resolved)
    (hissue : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/tickets».Run input = .ok issued)
    (hreplace : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/retag».Run issued = ⟨replaced, changed⟩) :
    ∃ output, GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/maybe».RunTracked ⟨2⟩ input = .ok ⟨output, changed⟩ := by
  have enabled : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/predicate».Enabled ⟨2⟩ = true := by cbv
  simp [GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/maybe».RunTracked, enabled, hissue, hreplace, Except.toOption]

/-- A collecting validation passes both indexes through lists to its helpers. -/
theorem checksReadIndexes (key) :
    (GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/all».Run
      (.ProgramNode (.mk [.FnDecl (.mk [102] [] none [.Let (.mk [97] none none key 1)] none)] none)) ⟨∅⟩ ⟨none⟩).toOption = none := by
  cbv

end OpaqueTests
