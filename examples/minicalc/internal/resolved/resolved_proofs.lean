import examples.minicalc.internal.resolved.pass_gen

namespace Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved».Proofs

open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build»
open GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model»

private def bytes (text : String) : List UInt8 :=
  text.toList.map fun char => char.toNat.toUInt8

/-- A name without a visible declaration is reported by name, at the span of its node. -/
theorem unresolvedName (table : DefTable) (name : List UInt8) (span : Option SourceSpan) (state : UInt64)
    (missing : «DefTable$ResolveAt» table name (state + 1) = none) :
    runExpr table state (.VarExpr (.mk name span)) =
      .error [NewDiagnostic (bytes "resolved") (bytes "attribute.unresolved_name")
        (bytes "unresolved name \"" ++ name ++ bytes "\"") span] := by
  unfold runExpr
  dsimp only
  split
  · rename_i found
    cases found.symm.trans missing
  · rfl

end Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved».Proofs
