//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
)

// CompilerTypes describes the runtime types used throughout a compiler.
type CompilerTypes[S, D, L any] struct{ config specgen.Compiler }

// NewCompilerTypes binds the compiler's settings and generated diagnostic constructor.
func NewCompilerTypes[S, D, L any](diagnostic func(string, string, string, lean.Option[L]) D) CompilerTypes[S, D, L] {
	pkg, name, err := leanCallable(diagnostic)
	return CompilerTypes[S, D, L]{specgen.Compiler{
		Settings: reflect.TypeFor[S](), Diagnostic: reflect.TypeFor[D](),
		Span: reflect.TypeFor[L](), SpanOption: reflect.TypeFor[lean.Option[L]](),
		Diagnostics:        reflect.TypeFor[lean.List[D]](),
		ConstructorPackage: pkg, ConstructorName: name, Err: err,
	}}
}

func (c CompilerTypes[S, D, L]) compilerConfig() specgen.Compiler { return c.config }

type compilerBinding interface{ compilerConfig() specgen.Compiler }

func configOf(spec any) specgen.Compiler {
	if binding, ok := spec.(compilerBinding); ok {
		return binding.compilerConfig()
	}
	return specgen.Compiler{}
}

func (s specSource) compilerConfig() specgen.Compiler { return s.compiler }

func (s specSource) withCompiler(binding any) specSource {
	s.compiler = configOf(binding)
	return s
}

func validateCompiler(c specgen.Compiler) error {
	if c.Err != nil {
		return fmt.Errorf("diagnostic constructor: %w", c.Err)
	}
	if c.Settings == nil || c.Settings.Name() == "" || c.Settings.PkgPath() == "" {
		return fmt.Errorf("compiler settings must be a named type")
	}
	for _, typ := range []reflect.Type{c.Diagnostic, c.Span} {
		if typ == nil || typ.Kind() != reflect.Struct || typ.Name() == "" || typ.PkgPath() == "" {
			return fmt.Errorf("compiler runtime type %v must be a named record", typ)
		}
	}
	if c.Diagnostic.PkgPath() != c.Span.PkgPath() || c.Diagnostic.PkgPath() != c.ConstructorPackage {
		return fmt.Errorf("diagnostic record, span, and constructor must share a Go package")
	}
	stringType, uintType := reflect.TypeFor[string](), reflect.TypeFor[uint]()
	for _, field := range []struct {
		record reflect.Type
		name   string
		typ    reflect.Type
	}{
		{c.Diagnostic, "Stage", stringType}, {c.Diagnostic, "Code", stringType},
		{c.Diagnostic, "Message", stringType}, {c.Span, "Path", stringType},
		{c.Span, "Start", uintType}, {c.Span, "End", uintType},
	} {
		got, ok := field.record.FieldByName(field.name)
		if !ok || len(got.Index) != 1 || got.Type != field.typ {
			return fmt.Errorf("compiler type %s requires field %s of type %s", field.record, field.name, field.typ)
		}
	}
	span, ok := c.Diagnostic.FieldByName("Span")
	if !ok || len(span.Index) != 1 || span.Type != c.SpanOption {
		return fmt.Errorf("compiler type %s requires field Span of type lean.Option[%s]", c.Diagnostic, c.Span)
	}
	return nil
}

// Driver templates share the diagnostics identifiers here. Specialization
// gives each generated package its compiler's concrete runtime API.
func specializeDiagnostics(files []SourceFile, compiler specgen.Compiler, layout *lakeLayout) []SourceFile {
	if compiler.Diagnostic == nil {
		return files
	}
	pkg := compiler.Diagnostic.PkgPath()
	diagnostic := leanGoName(pkg, compiler.Diagnostic.Name())
	constructor := leanGoName(pkg, compiler.ConstructorName)
	lean := strings.NewReplacer(
		leanDiagnosticsType(), "(List "+diagnostic+")",
		leanDiagnosticsSingle(), "(fun stage code message => ["+constructor+" stage code message none])",
		leanDiagnosticsAt(), "(fun stage code message span => ["+constructor+" stage code message span])",
		leanSourceSpan(), leanGoName(pkg, compiler.Span.Name()),
		leanDiagnosticsModule, leanCompilerModule(compiler.Module, pkg, reflectPackageName(compiler.Diagnostic), layout),
	)
	importPath := fmt.Sprintf("%q", diagnosticsImport)
	compilerImport := fmt.Sprintf("build %q", pkg)
	goCode := strings.NewReplacer(
		"gosetta "+importPath, compilerImport,
		importPath, compilerImport,
		"gosetta.Diagnostics", "lean.List[build."+compiler.Diagnostic.Name()+"]",
		"gosetta.Diagnostic", "build."+compiler.Diagnostic.Name(),
		"gosetta.SourceSpan", "build."+compiler.Span.Name(),
		"gosetta.NewDiagnostic", "build."+compiler.ConstructorName,
		"gosetta.Settings", "build."+compiler.Settings.Name(),
	)
	for i := range files {
		source := lean.Replace(files[i].Source)
		if strings.HasSuffix(files[i].Filename, ".go") {
			source = goCode.Replace(source)
		}
		files[i].Source = source
	}
	return files
}

func leanCompilerModule(module, pkg, name string, layout *lakeLayout) string {
	return (leanPassModel{module: module, layout: layout}).moduleName(pkg, name)
}
