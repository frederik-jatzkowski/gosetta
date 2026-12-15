import examples.minicalc.internal.symbols.symbols

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols».Proofs

theorem lookupAfterInsert : Laws.lookupAfterInsert := by
  intro entry
  simp [«DefTable$Lookup», «DefTable$Insert»]

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols».Proofs
