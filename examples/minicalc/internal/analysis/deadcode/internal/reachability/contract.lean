import examples.minicalc.internal.analysis.deadcode.internal.defgraph.spec_gen
import examples.minicalc.internal.analysis.deadcode.internal.reachability.model.reachabilitymodel

namespace MiniCalcReachability

open Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph»

abbrev Key := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model».Key
abbrev Entry := GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/model».Entry

inductive Reachable (graph : Graph) : Key → Prop
  | root : Graph.HasResultUses graph key → Reachable graph key
  | edge : Reachable graph source → Graph.HasReads graph source target → Reachable graph target

def Correct (graph : Graph) (entries : List Entry) : Prop :=
  Graph.WellFormed graph →
    (entries.map (fun entry => entry.«field:Key»)).Nodup ∧
    (∀ key, (∃ entry ∈ entries, entry.«field:Key» = key) ↔ Graph.HasBindings graph key) ∧
    (∀ key, (∃ entry ∈ entries, entry.«field:Key» = key ∧ entry.«field:Fact» = true) ↔
      Reachable graph key)

end MiniCalcReachability
