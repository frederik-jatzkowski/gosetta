package build

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

// SourceSpan is a half-open range of byte offsets in the original source.
// Path is empty for unnamed input.
type SourceSpan struct {
	Path  string
	Start uint
	End   uint
}

// Diagnostic describes a failure at the stage where it originated.
type Diagnostic struct {
	Stage   string
	Code    string
	Message string
	Span    lean.Option[SourceSpan]
}

// Diagnostics is an ordered list of compiler diagnostics.
type Diagnostics = lean.List[Diagnostic]

// SingleDiagnostic constructs a diagnostic for a failure without a source location.
//
//golean:export
func SingleDiagnostic(stage string, code string, message string) Diagnostics {
	return lean.Cons(NewDiagnostic(stage, code, message, lean.None[SourceSpan]()), Diagnostics{})
}

// NewDiagnostic constructs a compiler diagnostic.
//
//golean:export
func NewDiagnostic(stage, code, message string, span lean.Option[SourceSpan]) Diagnostic {
	return Diagnostic{Stage: stage, Code: code, Message: message, Span: span}
}
