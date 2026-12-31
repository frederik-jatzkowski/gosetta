import examples.minicalc.internal.tooling.testdata.lists.opaque.compiler.pass_gen
import examples.minicalc.internal.tooling.testdata.lists.stateful.compiler.pass_gen

/-! Passes with opaque helpers compose with the stages around them. -/

namespace OpaqueTests

open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/compiler»

abbrev Resolved := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model».Program
abbrev Lengths := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model».Program
abbrev Output := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model».Output
abbrev Index := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model».AttributeIndex

local notation "MeasureLengths" => GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths».Run
local notation "Shrink" => Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/shrink».Run

/-- The optional pipeline passes the index of the attribute pass to the transform. -/
theorem optionalComposition (before after : Lengths) (index : Index) (changed : Bool) (input : Resolved)
    (measured : MeasureLengths input = .ok (.mk before index)) (replaced : Shrink before index = (after, changed)) :
    ∃ output, Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/maybe».RunTracked ⟨2⟩ input = .ok (output, changed) := by
  simp only [Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/maybe».RunTracked, measured, bind, Except.bind, replaced]
  exact ⟨_, rfl⟩

/-- The fixed point stops after the first round that changes nothing. -/
theorem fixedPointStops (tree : Lengths) (index : Index) (input : Resolved)
    (measured : MeasureLengths input = .ok (.mk tree index)) (replaced : Shrink tree index = (tree, false)) :
    ∃ output, Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».RunTracked ⟨2⟩ input = .ok (output, false) := by
  obtain ⟨output, unchanged⟩ : ∃ output, Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».runRound ⟨2⟩ input = .ok (output, false) := by
    simp only [Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».runRound, measured, bind, Except.bind, replaced]
    exact ⟨_, rfl⟩
  refine ⟨output, ?_⟩
  simp [Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».RunTracked, Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/loop».iterate,
    GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/predicate».RepeatLimit, unchanged, bind, Except.bind, pure, Except.pure]

/-- The lowering passes the definition table and the index to its opaque helper. Nested pipelines are
skipped without optimization. -/
theorem loweringComposition (source : ByteArray) (module : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir».Module)
    (parsed : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax/parser».Parse source = .ok (.ProgramNode (.mk [] none)))
    (lowered : ∀ context table index, GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/flat/build».Module context table index [] = .ok module) :
    Run ⟨0⟩ source = .ok module := by
  cbv
  rw [parsed]
  cbv
  rw [lowered]
  rfl

/-- A stateful pass numbers children before their parent. -/
theorem uniqueIDs (name : List UInt8) (typeSpan declSpan programSpan) :
    GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/identified».Run (.ProgramNode (.mk [.TypeDecl (.mk name (.ScalarType (.mk typeSpan)) declSpan)] programSpan)) =
      .ok (.ProgramNode (.mk [.TypeDecl (.mk name (.ScalarType (.mk typeSpan 1)) declSpan 2)] programSpan 3)) := by
  cbv

/-- The optional pipeline passes the tree of the stateful pass to the transform. -/
theorem statefulComposition (issued replaced : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/tickets/model».Program) (changed : Bool) (input : Resolved)
    (hissue : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/tickets».Run input = .ok issued)
    (hreplace : Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/retag».Run issued = (replaced, changed)) :
    ∃ output, Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/maybe».RunTracked ⟨2⟩ input = .ok (output, changed) := by
  simp only [Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/maybe».RunTracked, hissue, bind, Except.bind, hreplace]
  exact ⟨_, rfl⟩

end OpaqueTests
