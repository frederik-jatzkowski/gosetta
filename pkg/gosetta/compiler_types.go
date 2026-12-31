//go:build gosetta

package gosetta

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

// CompilerTypes describes the runtime types used throughout a compiler.
type CompilerTypes[S, D, L any] struct{}

func (CompilerTypes[S, D, L]) compilerBinding() {}

// NewCompilerTypes binds the compiler's settings and generated diagnostic constructor.
func NewCompilerTypes[S, D, L any](diagnostic func(string, string, string, lean.Option[L]) D) CompilerTypes[S, D, L] {
	panic(notRun)
}
