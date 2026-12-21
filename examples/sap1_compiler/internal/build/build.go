package build

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

type Settings struct{}

type SourceSpan struct {
	Path  string
	Start uint
	End   uint
}

type Diagnostic struct {
	Stage   string
	Code    string
	Message string
	Span    lean.Option[SourceSpan]
}

type Diagnostics = lean.List[Diagnostic]

//golean:export
func NewDiagnostic(stage, code, message string, span lean.Option[SourceSpan]) Diagnostic {
	return Diagnostic{Stage: stage, Code: code, Message: message, Span: span}
}
