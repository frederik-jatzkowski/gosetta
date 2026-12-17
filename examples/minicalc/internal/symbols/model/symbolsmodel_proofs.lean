import examples.minicalc.internal.symbols.model.symbolsmodel

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model».Proofs

theorem lookupAfterInsert : Laws.lookupAfterInsert := by
  intro entry
  simp [«DefTable$Lookup», «DefTable$Insert»]

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model».Proofs
