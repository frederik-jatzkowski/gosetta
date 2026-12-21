//go:build gosetta

package gosetta

import (
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

type testSettings struct{}

type testSpan struct {
	Path       string
	Start, End uint
}

type testDiagnostic struct {
	Stage, Code, Message string
	Span                 lean.Option[testSpan]
	Extra                string
}

type invalidDiagnostic struct {
	Stage, Message string
	Span           lean.Option[testSpan]
}

func testDiagnosticConstructor(stage, code, message string, span lean.Option[testSpan]) testDiagnostic {
	return testDiagnostic{Stage: stage, Code: code, Message: message, Span: span}
}

func invalidDiagnosticConstructor(stage, code, message string, span lean.Option[testSpan]) invalidDiagnostic {
	return invalidDiagnostic{Stage: stage, Message: message, Span: span}
}

func TestCompilerTypesValidateRequiredFields(t *testing.T) {
	valid := NewCompilerTypes[testSettings](testDiagnosticConstructor)
	if err := validateCompiler(configOf(valid)); err != nil {
		t.Fatal(err)
	}
	invalid := NewCompilerTypes[testSettings](invalidDiagnosticConstructor)
	if err := validateCompiler(configOf(invalid)); err == nil || !strings.Contains(err.Error(), "field Code") {
		t.Fatalf("got %v, want the missing Code field", err)
	}
}

func TestPipelineRejectsDifferentAnalysisDiagnostics(t *testing.T) {
	outer := Pipelines().PipelineFactory(NewCompilerTypes[testSettings](testDiagnosticConstructor))
	inner := Pipelines().AnalysisFactory(NewCompilerTypes[testSettings](invalidDiagnosticConstructor))
	pipeline := outer.Pipeline(inner.Analysis())
	config := configOf(pipeline)
	if _, err := pipelineOwners(pipeline.steps, config.Settings, config.Diagnostic); err == nil || !strings.Contains(err.Error(), "incompatible compiler diagnostics") {
		t.Fatalf("got %v, want incompatible compiler diagnostics", err)
	}
}
