package generator

import (
	"fmt"
	"reflect"
	"strings"
)

// CompilerTypes describes the runtime types used throughout a compiler.
type CompilerTypes struct{ config Compiler }

// NewCompilerTypes binds the compiler's settings and generated diagnostic constructor.
func NewCompilerTypes(settings, diagnostic, span *Type, constructor *Func) CompilerTypes {
	_, err := leanCallable(constructor)
	config := Compiler{Settings: settings, Diagnostic: diagnostic, Span: span, Err: err}
	if err == nil {
		config.ConstructorPackage, config.ConstructorName = constructor.Package, constructor.Name
		// The constructor takes lean.Option[span]. No spec names lean.List[diagnostic].
		config.SpanOption = constructor.Type.In(3)
		config.Diagnostics = constructor.Type.universe.list(config.SpanOption, diagnostic)
	}
	return CompilerTypes{config}
}

func (c CompilerTypes) compilerConfig() Compiler { return c.config }

type compilerBinding interface{ compilerConfig() Compiler }

func configOf(spec any) Compiler {
	if binding, ok := spec.(compilerBinding); ok {
		return binding.compilerConfig()
	}
	return Compiler{}
}

func (s specSource) compilerConfig() Compiler { return s.compiler }

// sourceOf starts a spec with the compiler types of another one. The evaluator
// adds the location.
func sourceOf(binding any) specSource { return specSource{compiler: configOf(binding)} }

func validateCompiler(c Compiler) error {
	if c.Err != nil {
		return fmt.Errorf("diagnostic constructor: %w", c.Err)
	}
	if c.Settings == nil || c.Settings.Name() == "" || c.Settings.PkgPath() == "" {
		return fmt.Errorf("compiler settings must be a named type")
	}
	for _, typ := range []*Type{c.Diagnostic, c.Span} {
		if typ == nil || typ.Kind() != reflect.Struct || typ.Name() == "" || typ.PkgPath() == "" {
			return fmt.Errorf("compiler runtime type %v must be a named record", typ)
		}
	}
	if c.Diagnostic.PkgPath() != c.Span.PkgPath() || c.Diagnostic.PkgPath() != c.ConstructorPackage {
		return fmt.Errorf("diagnostic record, span, and constructor must share a Go package")
	}
	for _, field := range []struct {
		record *Type
		name   string
		typ    string
	}{
		{c.Diagnostic, "Stage", "string"}, {c.Diagnostic, "Code", "string"},
		{c.Diagnostic, "Message", "string"}, {c.Span, "Path", "string"},
		{c.Span, "Start", "uint"}, {c.Span, "End", "uint"},
	} {
		got, ok := field.record.FieldByName(field.name)
		if !ok || !got.Type.is(field.typ) {
			return fmt.Errorf("compiler type %s requires field %s of type %s", field.record, field.name, field.typ)
		}
	}
	span, ok := c.Diagnostic.FieldByName("Span")
	if !ok || span.Type != c.SpanOption {
		return fmt.Errorf("compiler type %s requires field Span of type lean.Option[%s]", c.Diagnostic, c.Span)
	}
	return nil
}

// Driver templates share the diagnostics identifiers here. Specialization
// gives each generated package its compiler's concrete runtime API.
func specializeDiagnostics(files []SourceFile, compiler Compiler, layout *lakeLayout) []SourceFile {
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
		leanDiagnosticsModule, leanCompilerModule(compiler.Module, pkg, compiler.Diagnostic.packageName(), layout),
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
