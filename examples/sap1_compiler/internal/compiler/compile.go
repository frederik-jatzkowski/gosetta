//go:build !gosettagen

package compiler

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/sap1"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/typedir"
)

func Compile(source []byte) lean.Result[sap1.Program, build.Diagnostics] {
	checked := Run(build.Settings{}, lean.ByteArrayFromBytes(maskComments(source)))
	if !checked.IsOk() {
		return lean.Err[sap1.Program](checked.Error().UnwrapOr(build.Diagnostics{}))
	}
	return lean.Ok[sap1.Program, build.Diagnostics](sap1.Lower(checked.Value().UnwrapOr(typedir.Program{})))
}

// Gosetta's byte patterns lack negated character classes. Mask comment bytes
// before lexing so arbitrary comment text is accepted and offsets stay intact.
func maskComments(source []byte) []byte {
	masked := append([]byte(nil), source...)
	for i := 0; i+1 < len(masked); i++ {
		if masked[i] != '/' || masked[i+1] != '/' {
			continue
		}
		for i < len(masked) && masked[i] != '\n' && masked[i] != '\r' {
			masked[i] = ' '
			i++
		}
	}
	return masked
}
