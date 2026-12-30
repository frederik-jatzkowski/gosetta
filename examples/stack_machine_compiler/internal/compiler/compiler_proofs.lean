import examples.stack_machine_compiler.internal.compiler.pass_gen

namespace StackMachineCompilerProofs

local notation "Compiler" => Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».Run
local notation "Frontend" => Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend».Run
local notation "FrontendTracked" => Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend».RunTracked
local notation "MiddleTracked" => Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/middle».RunTracked
local notation "Typed" => Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed».Run

theorem parseFailureStopsCompilation (failure : Frontend settings parser numbered source = .error diagnostics) :
    Compiler settings parser numbered source = .error diagnostics := by
  unfold Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend».Run at failure
  unfold Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».Run
    Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».RunTracked
  cases h : FrontendTracked settings parser numbered source with
  | error actual =>
      rw [h] at failure
      change Except.error actual = Except.error diagnostics at failure
      injection failure with same
      change Except.error actual = Except.error diagnostics
      rw [same]
  | ok step =>
      rw [h] at failure
      change Except.ok step.1 = Except.error diagnostics at failure
      cases failure

theorem typeFailureStopsCompilation (parsed : Frontend settings parser numbered source = .ok program)
    (failure : Typed program = .error diagnostics) :
    Compiler settings parser numbered source = .error diagnostics := by
  have middleFailed : MiddleTracked settings program = .error diagnostics := by
    rw [Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/middle».RunTracked, failure]
    rfl
  unfold Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend».Run at parsed
  unfold Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».Run
    Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».RunTracked
  cases h : FrontendTracked settings parser numbered source with
  | error d =>
      rw [h] at parsed
      change Except.error d = Except.ok program at parsed
      cases parsed
  | ok step =>
      rw [h] at parsed
      change Except.ok step.1 = Except.ok program at parsed
      injection parsed with same
      have stopped : MiddleTracked settings step.1 = .error diagnostics := same ▸ middleFailed
      simp [bind, Except.bind, stopped]

end StackMachineCompilerProofs
