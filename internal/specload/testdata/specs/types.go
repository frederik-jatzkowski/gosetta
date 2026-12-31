//go:build gosetta

package specs

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

type Settings struct{}

type Span struct {
	Path       string
	Start, End uint
}

type Diagnostic struct {
	Stage, Code, Message string
	Span                 lean.Option[Span]
	Extra                string
}

func NewDiagnostic(stage, code, message string, span lean.Option[Span]) Diagnostic {
	return Diagnostic{Stage: stage, Code: code, Message: message, Span: span}
}

func Types() gosetta.CompilerTypes[Settings, Diagnostic, Span] {
	return gosetta.NewCompilerTypes[Settings](NewDiagnostic)
}

type CodelessDiagnostic struct {
	Stage, Message string
	Span           lean.Option[Span]
}

func NewCodelessDiagnostic(stage, code, message string, span lean.Option[Span]) CodelessDiagnostic {
	return CodelessDiagnostic{Stage: stage, Message: message, Span: span}
}

func ValidTypes() *gosetta.IRSpec {
	f := gosetta.IR().Factory(Types())
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.Span()))
}

// want "field Code"
func MissingCode() *gosetta.IRSpec {
	f := gosetta.IR().Factory(gosetta.NewCompilerTypes[Settings](NewCodelessDiagnostic))
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root))
}
