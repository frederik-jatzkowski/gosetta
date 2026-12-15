//golean:verify:import examples.minicalc.internal.symbols.Termination
//golean:verify lookupAfterInsert : ∀ name, «DefTable$Lookup» («DefTable$Insert» (DefTable.mk ∅ ∅ ∅ ∅ ∅) (Key.mk 0) (Binding.mk name 1 4 false 4)) (Key.mk 0) = some (Binding.mk name 1 4 false 4)
package symbols
