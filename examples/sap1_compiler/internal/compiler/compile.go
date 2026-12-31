package compiler

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle"
)

// Compile translates source code to a machine program.
//
//golean:export
func Compile(settings build.Settings, source lean.ByteArray) lean.Result[machine.Program, build.Diagnostics] {
	checked := Run(settings, source)
	if checked.IsErr() {
		return lean.Err[machine.Program](checked.Error().Get())
	}
	program := middle.Compile(settings, checked.Value().Get())
	if program.IsErr() {
		return lean.Err[machine.Program](program.Error().Get())
	}
	return backend.Run(settings, program.Value().Get())
}
