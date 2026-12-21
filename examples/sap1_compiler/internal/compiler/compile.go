//go:build !gosettagen

package compiler

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/sap1"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/typedir"
)

func Compile(source []byte) lean.Result[sap1.Program, build.Diagnostics] {
	return CompileAtLevel(source, sap1.O0)
}

func CompileAtLevel(source []byte, level sap1.Level) lean.Result[sap1.Program, build.Diagnostics] {
	checked := Run(build.Settings{}, lean.ByteArrayFromBytes(source))
	if !checked.IsOk() {
		return lean.Err[sap1.Program](checked.Error().UnwrapOr(build.Diagnostics{}))
	}
	return lean.Ok[sap1.Program, build.Diagnostics](sap1.LowerAtLevel(checked.Value().UnwrapOr(typedir.Program{}), level))
}
