import examples.minicalc.internal.resolved.resolved

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved».Proofs

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved»
open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build»
open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model»

private def bytes (text : String) : List UInt8 :=
  text.toList.map fun char => char.toNat.toUInt8

/-- A name without a visible declaration is reported by name, at the span of its node. -/
theorem unresolvedName (table : DefTable) (name : List UInt8) (span : Option SourceSpan) (clock : UInt64)
    (missing : «DefTable$ResolveAt» table (bytes "variables") name (clock + 1) = none) :
    (walkExpr (.VarExpr (.mk name span)) ⟨clock, none, false, table⟩).«field:State».«field:Failure» =
      some [NewDiagnostic (bytes "resolved") (bytes "attribute.unresolved_name")
        (bytes "unresolved name \"" ++ name ++ bytes "\"") span] := by
  replace missing : «DefTable$ResolveAt» table [118, 97, 114, 105, 97, 98, 108, 101, 115] name (clock + 1) = none := missing
  rw [walkExpr.eq_def]
  simp [«passState$advance», «passState$fail», «passState$withFailure», missing]
  rfl

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved».Proofs
