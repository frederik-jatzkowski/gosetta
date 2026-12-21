import examples.stack_machine_compiler.internal.compiler.pass_gen

namespace StackMachineCompilerProofs

local notation "Compiler" => Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».Run
local notation "Frontend" => Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend».Run
local notation "Middle" => Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/middle».Run
local notation "Typed" => Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed».Run

theorem parseFailureStopsCompilation (failure : Frontend settings parser source = .error diagnostics) :
    Compiler settings parser source = .error diagnostics := by
  rw [Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».Run, failure]
  rfl

theorem typeFailureStopsCompilation (parsed : Frontend settings parser source = .ok program)
    (failure : Typed program = .error diagnostics) :
    Compiler settings parser source = .error diagnostics := by
  have middleFailed : Middle settings program = .error diagnostics := by
    rw [Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/middle».Run, failure]
    rfl
  rw [Gosetta.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».Run, parsed]
  change (Middle settings program >>= _) = .error diagnostics
  rw [middleFailed]
  rfl

end StackMachineCompilerProofs
