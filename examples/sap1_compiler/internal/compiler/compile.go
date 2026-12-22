//go:build !gosettagen

package compiler

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

func Compile(source []byte) lean.Result[machine.Program, build.Diagnostics] {
	settings := build.Settings{}
	checked := Run(settings, lean.ByteArrayFromBytes(source))
	if !checked.IsOk() {
		return lean.Err[machine.Program](checked.Error().UnwrapOr(build.Diagnostics{}))
	}
	program := middle.Compile(settings, checked.Value().UnwrapOr(typedir.Program{}))
	if !program.IsOk() {
		return lean.Err[machine.Program](program.Error().UnwrapOr(build.Diagnostics{}))
	}
	return backend.Run(settings, program.Value().UnwrapOr(ssa.Program{}))
}
