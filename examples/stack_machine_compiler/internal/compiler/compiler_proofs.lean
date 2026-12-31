import examples.stack_machine_compiler.internal.compiler.compiler

namespace StackMachineCompilerProofs

local notation "Compiler" => GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».Run
local notation "CompilerTracked" => GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».RunTracked
local notation "Frontend" => GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend».Run
local notation "FrontendTracked" => GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend».RunTracked
local notation "MiddleTracked" => GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/middle».RunTracked
local notation "Typed" => GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed».Run

theorem parseFailureStopsCompilation (failure : Frontend settings source = .error diagnostics) :
    Compiler settings source = .error diagnostics := by
  unfold GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend».Run at failure
  unfold GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».Run GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».RunTracked
  cases h : FrontendTracked settings source <;> simp_all [Except.toOption]

theorem typeFailureStopsCompilation (parsed : Frontend settings source = .ok program)
    (failure : Typed program = .error diagnostics) :
    Compiler settings source = .error diagnostics := by
  have middleFailed : MiddleTracked settings program = .error diagnostics := by
    simp [GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/middle».RunTracked, failure, Except.toOption]
  unfold GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend».Run at parsed
  unfold GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».Run GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler».RunTracked
  cases h : FrontendTracked settings source <;> simp_all [Except.toOption]

end StackMachineCompilerProofs
