import examples.minicalc.internal.analysis.deadcode.internal.defgraph.defgraph
import examples.minicalc.internal.analysis.deadcode.internal.reachability.model.reachabilitymodel

namespace MiniCalcReachability

abbrev Graph := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph/model».Graph
abbrev Key := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model».Key
abbrev Entry := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/model».Entry

namespace Graph

def HasBinding (graph : Graph) (key : Key) : Prop :=
  ∃ binding ∈ graph.«field:BindingsData», binding.«field:DefKey» = key

def HasRead (graph : Graph) (source target : Key) : Prop :=
  ∃ (i : Nat), ∃ row, graph.«field:ReadsData»[i]? = some row ∧ ∃ index ∈ row,
    (graph.«field:BindingsData»[i]?).map (·.«field:DefKey») = some source ∧
    (graph.«field:BindingsData»[index.toNat]?).map (·.«field:DefKey») = some target

def HasResultUse (graph : Graph) (key : Key) : Prop :=
  ∃ index ∈ graph.«field:ResultUsesData»,
    (graph.«field:BindingsData»[index.toNat]?).map (·.«field:DefKey») = some key

def WellFormed (graph : Graph) : Prop :=
  (graph.«field:BindingsData».toList.map (·.«field:DefKey»)).Nodup ∧
  graph.«field:ReadsData».size = graph.«field:BindingsData».size ∧
  (∀ row ∈ graph.«field:ReadsData», ∀ index ∈ row, index.toNat < graph.«field:BindingsData».size) ∧
  (∀ index ∈ graph.«field:ResultUsesData», index.toNat < graph.«field:BindingsData».size)

end Graph

/-- NewGraph only returns well-formed graphs if it meets its assumed law. -/
theorem newGraph_wellFormed
    (resolvesKeys : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph».Assumptions.resolvesKeys)
    {input graph}
    (built : GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph».NewGraph input = .ok graph) :
    Graph.WellFormed graph := by
  obtain ⟨vertices, unique, rows, bounds, _, roots⟩ := resolvesKeys input graph built
  refine ⟨by simpa [vertices] using unique, by simpa [vertices] using rows,
    by simpa [vertices] using bounds, ?_⟩
  intro index found
  have listed := Array.mem_toList_iff.mpr found
  have resolved := List.mem_map_of_mem
    (f := fun index => (input.«field:Bindings»[index.toNat]?).map (·.«field:DefKey»)) listed
  rw [roots] at resolved
  obtain ⟨key, _, equal⟩ := List.mem_map.mp resolved
  obtain ⟨binding, lookup, _⟩ := Option.map_eq_some_iff.mp equal.symm
  simpa [vertices] using (List.getElem?_eq_some_iff.mp lookup).1

inductive Reachable (graph : Graph) : Key → Prop
  | root : Graph.HasResultUse graph key → Reachable graph key
  | edge : Reachable graph source → Graph.HasRead graph source target → Reachable graph target

def Correct (graph : Graph) (entries : List Entry) : Prop :=
  Graph.WellFormed graph →
    (entries.map (fun entry => entry.«field:Key»)).Nodup ∧
    (∀ key, (∃ entry ∈ entries, entry.«field:Key» = key) ↔ Graph.HasBinding graph key) ∧
    (∀ key, (∃ entry ∈ entries, entry.«field:Key» = key ∧ entry.«field:Fact» = true) ↔
      Reachable graph key)

end MiniCalcReachability
