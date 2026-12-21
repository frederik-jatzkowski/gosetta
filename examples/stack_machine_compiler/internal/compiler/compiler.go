//go:build !gosettagen

package compiler

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
)

// Compile translates source into executable stack IR.
func Compile(settings build.Settings, source lean.ByteArray) lean.Result[ir.Program, build.Diagnostics] {
	return Run(settings, source)
}
