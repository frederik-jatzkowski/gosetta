//go:build gosetta

package gosetta

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type analysisTestImporter map[string]*types.Package
type AnalysisTestSettings struct{}
type AnalysisTestDiagnostic struct{}

func (i analysisTestImporter) Import(path string) (*types.Package, error) {
	if pkg := i[path]; pkg != nil {
		return pkg, nil
	}
	return nil, fmt.Errorf("unknown fixture package %s", path)
}

func TestAnalysisDriverBindsNestedInputsAndPublishesResults(t *testing.T) {
	root := t.TempDir()
	write := func(name, contents string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "go.mod"), "module pipeline.test\n")
	stage := func(name string) specSource {
		file := filepath.Join(root, name, "spec.go")
		write(file, "package "+name+"\n")
		return specSource{file: file, key: "pipeline.test/" + name}
	}
	loader := analysisTestImporter{}
	pkg := func(path, source string) {
		t.Helper()
		set := token.NewFileSet()
		file, err := parser.ParseFile(set, "run.go", source, 0)
		if err != nil {
			t.Fatal(err)
		}
		config := types.Config{Importer: loader}
		loader[path], err = config.Check(path, set, []*ast.File{file}, nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	pkg(leanImport, "package lean; type Result[T,E any] struct{}; type List[T any] struct{}")
	settings, diagnostic := reflect.TypeFor[AnalysisTestSettings](), reflect.TypeFor[AnalysisTestDiagnostic]()
	pkg(settings.PkgPath(), "package gosetta; type AnalysisTestSettings struct{}; type AnalysisTestDiagnostic struct{}")
	newResolver := func(analysis bool) *pipelineResolver {
		return &pipelineResolver{loader: loader, settings: settings, diagnostic: diagnostic, analysis: analysis}
	}
	def := &DefSpec{specSource: stage("defs")}
	pkg(def.key, "package defs; func Run(int) string")
	consumer := &AttrSpec{specSource: stage("consumer"), rules: []*attrRule{{table: tableInput{spec: def}}}}
	pkg(consumer.key, "package consumer; func Run(int, string) bool")

	resolver := newResolver(true)
	_, available, err := resolver.resolve([]pipelineStep{consumer}, pipelineValue{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	results := resolver.published(available)
	if len(resolver.external) != 1 || resolver.external[0].producer != def.key ||
		len(results) != 1 || results[0].producer != consumer.key {
		t.Fatalf("unexpected standalone interface: inputs %v, results %v", resolver.external, results)
	}

	driver := func(name, declarations, signature string) string {
		return "package " + name + "\nimport (\"" + leanImport + "\"; \"" + settings.PkgPath() + "\")\n" +
			declarations + "\nfunc Run(gosetta.AnalysisTestSettings, " + signature + ") lean.Result[Results, lean.List[gosetta.AnalysisTestDiagnostic]]"
	}
	child := &AnalysisPipelineSpec[AnalysisTestSettings, AnalysisTestDiagnostic]{specSource: stage("child"), steps: []pipelineStep{consumer}}
	childOutputs := "type Results struct{ Value0 bool }\nconst AnalysisValue0Producer = \"" + consumer.key + "\""
	pkg(child.key, driver("child", childOutputs+"\nconst AnalysisInput0Producer = \""+def.key+"\"", "int, string"))

	resolver = newResolver(true)
	output, available, err := resolver.resolve([]pipelineStep{child}, pipelineValue{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if output.goRef != "input" || len(available) != 1 || available[0].producer != consumer.key ||
		len(resolver.external) != 1 || resolver.external[0].producer != def.key {
		t.Fatalf("unexpected nested bindings: output %v, available %v, inputs %v", output, available, resolver.external)
	}

	producer := &AnalysisPipelineSpec[AnalysisTestSettings, AnalysisTestDiagnostic]{specSource: stage("producer"), steps: []pipelineStep{def}}
	pkg(producer.key, driver("producer", "type Results struct{ Value0 string; Value1 int }\n"+
		"const AnalysisValue0Producer = \""+def.key+"\"\nconst AnalysisValue1Producer = \""+def.key+"\"", "int"))

	sink := &AttrSpec{specSource: stage("sink"), indices: attrIndices{{producer: consumer}}}
	pkg(sink.key, "package sink; func Run(int, bool) int")
	resolver = newResolver(false)
	output, _, err = resolver.resolve([]pipelineStep{producer, child, sink}, pipelineValue{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if output.goRef != "value2" || resolver.calls[1].inputs[1].goRef != "value0.Value0" ||
		resolver.calls[2].inputs[0].goRef != "input" || resolver.calls[2].inputs[1].goRef != "value1.Value0" {
		t.Fatalf("unexpected enclosing pipeline bindings: %v", resolver.calls)
	}
	ctx := stageContext{StageLocation: stageLocation{Package: "parent"}}
	ctx.Compiler.Diagnostic = diagnostic
	generated := renderGoPipeline(ctx, settings, resolver, output)[0].Source
	if !strings.Contains(generated, ".Run(settings, input, value0.Value0)") ||
		!strings.Contains(generated, "if failure := result1.Error(); failure.IsSome() { return lean.Err[") ||
		!strings.Contains(generated, ".Run(input, value1.Value0)") {
		t.Fatalf("unexpected enclosing driver:\n%s", generated)
	}

	resolver.treeDriver = &treePipelineDriver{
		callback:  settingsCallable{pkg: settings.PkgPath(), function: "Limit"},
		iterative: true,
	}
	generated = renderGoPipeline(ctx, settings, resolver, output)[0].Source
	_, round, found := strings.Cut(generated, "func runRound(")
	if !found || !strings.Contains(generated, "result := runRound(settings, current.Value)") ||
		!strings.Contains(round, ".Run(settings, input)") ||
		!strings.Contains(round, ".Run(settings, input, value0.Value0)") ||
		!strings.Contains(round, ".Run(input, value1.Value0)") {
		t.Fatalf("expected analysis and its consumer to run inside each round:\n%s", generated)
	}

	stale := &PipelineSpec[AnalysisTestSettings, AnalysisTestDiagnostic]{specSource: stage("stale")}
	pkg(stale.key, "package stale; import (\""+leanImport+"\"; \""+settings.PkgPath()+"\"); "+
		"func Run(gosetta.AnalysisTestSettings, int) lean.Result[int, lean.List[gosetta.AnalysisTestDiagnostic]]")
	_, _, err = newResolver(false).resolve([]pipelineStep{stale}, pipelineValue{}, nil)
	if err == nil || !strings.Contains(err.Error(), "compatible RunTracked") {
		t.Fatalf("expected stale tracked pipeline interface error, got %v", err)
	}

	_, _, err = newResolver(false).resolve([]pipelineStep{producer, producer, child}, pipelineValue{}, nil)
	if err == nil || !strings.Contains(err.Error(), "2 earlier producers") {
		t.Fatalf("expected ambiguous producer error, got %v", err)
	}
	pkg(child.key, driver("child", childOutputs, "int, string"))
	_, _, err = newResolver(false).resolve([]pipelineStep{child}, pipelineValue{}, nil)
	if err == nil || !strings.Contains(err.Error(), "stale analysis interface") {
		t.Fatalf("expected stale analysis interface error, got %v", err)
	}
	location, err := def.sourceLocation()
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = resolvePipeline(location, settings, nil, []pipelineStep{def}, true)
	if err == nil || !strings.Contains(err.Error(), "depends on itself") {
		t.Fatalf("expected self-dependency error, got %v", err)
	}
}
