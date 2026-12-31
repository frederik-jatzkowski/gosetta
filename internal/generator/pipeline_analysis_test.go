package generator

import (
	"strings"
	"testing"
)

func TestAnalysisDriverBindsNestedInputsAndPublishesResults(t *testing.T) {
	loader := newTestPackages(t)
	pkg := loader.add
	stage := func(name string) specSource {
		return specSource{place: &Location{StageLocation: StageLocation{Package: name, ImportPath: testModule + "/" + name}, Module: testModule}}
	}
	settings, diagnostic := loader.typ(testSettings, "Settings"), loader.typ(testSettings, "Diagnostic")
	newResolver := func(analysis bool) *pipelineResolver {
		return &pipelineResolver{loader: loader, settings: settings, diagnostic: diagnostic, analysis: analysis}
	}
	def := &DefSpec{specSource: stage("defs")}
	pkg(def.producerKey(), "package defs; func Run(int) string")
	consumer := &AttrSpec{specSource: stage("consumer"), rules: []*attrRule{{table: tableInput{spec: def}}}}
	pkg(consumer.producerKey(), "package consumer; func Run(int, string) bool")

	resolver := newResolver(true)
	_, available, err := resolver.resolve([]pipelineStep{consumer}, pipelineValue{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	results := resolver.published(available)
	if len(resolver.external) != 1 || resolver.external[0].producer != def.producerKey() ||
		len(results) != 1 || results[0].producer != consumer.producerKey() {
		t.Fatalf("unexpected standalone interface: inputs %v, results %v", resolver.external, results)
	}

	driver := func(name, declarations, signature string) string {
		return "package " + name + "\nimport (\"" + leanImport + "\"; \"" + settings.PkgPath() + "\")\n" +
			declarations + "\nfunc Run(build.Settings, " + signature + ") lean.Result[Results, lean.List[build.Diagnostic]]"
	}
	child := &AnalysisPipelineSpec{specSource: stage("child"), steps: []pipelineStep{consumer}}
	childOutputs := "type Results struct{ Value0 bool }\nconst AnalysisValue0Producer = \"" + consumer.producerKey() + "\""
	pkg(child.producerKey(), driver("child", childOutputs+"\nconst AnalysisInput0Producer = \""+def.producerKey()+"\"", "int, string"))

	resolver = newResolver(true)
	output, available, err := resolver.resolve([]pipelineStep{child}, pipelineValue{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if output.goRef != "input" || len(available) != 1 || available[0].producer != consumer.producerKey() ||
		len(resolver.external) != 1 || resolver.external[0].producer != def.producerKey() {
		t.Fatalf("unexpected nested bindings: output %v, available %v, inputs %v", output, available, resolver.external)
	}

	producer := &AnalysisPipelineSpec{specSource: stage("producer"), steps: []pipelineStep{def}}
	pkg(producer.producerKey(), driver("producer", "type Results struct{ Value0 string; Value1 int }\n"+
		"const AnalysisValue0Producer = \""+def.producerKey()+"\"\nconst AnalysisValue1Producer = \""+def.producerKey()+"\"", "int"))

	sink := &AttrSpec{specSource: stage("sink"), rules: []*attrRule{{indexes: []indexProducer{consumer}}}}
	pkg(sink.producerKey(), "package sink; func Run(int, bool) int")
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
	generated := renderPipeline(ctx, settings, resolver, output)[0].Source
	if !strings.Contains(generated, ".Run(settings, input, value0.Value0)") ||
		!strings.Contains(generated, "if result1.IsErr() { return lean.Err[Step](result1.Error().Get()) }") ||
		!strings.Contains(generated, ".Run(input, value1.Value0)") {
		t.Fatalf("unexpected enclosing driver:\n%s", generated)
	}

	resolver.treeDriver = &treePipelineDriver{
		callback:  settingsCallable{pkg: settings.PkgPath(), function: "Limit"},
		iterative: true,
	}
	generated = renderPipeline(ctx, settings, resolver, output)[0].Source
	_, round, found := strings.Cut(generated, "func runRound(")
	if !found || !strings.Contains(generated, "result := runRound(state.Settings, state.Step.Value)") ||
		!strings.Contains(round, ".Run(settings, input)") ||
		!strings.Contains(round, ".Run(settings, input, value0.Value0)") ||
		!strings.Contains(round, ".Run(input, value1.Value0)") {
		t.Fatalf("expected analysis and its consumer to run inside each round:\n%s", generated)
	}

	stale := &PipelineSpec{specSource: stage("stale")}
	pkg(stale.producerKey(), "package stale; import (\""+leanImport+"\"; \""+settings.PkgPath()+"\"); "+
		"func Run(build.Settings, int) lean.Result[int, lean.List[build.Diagnostic]]")
	_, _, err = newResolver(false).resolve([]pipelineStep{stale}, pipelineValue{}, nil)
	if err == nil || !strings.Contains(err.Error(), "compatible RunTracked") {
		t.Fatalf("expected stale tracked pipeline interface error, got %v", err)
	}

	_, _, err = newResolver(false).resolve([]pipelineStep{producer, producer, child}, pipelineValue{}, nil)
	if err == nil || !strings.Contains(err.Error(), "2 earlier producers") {
		t.Fatalf("expected ambiguous producer error, got %v", err)
	}
	pkg(child.producerKey(), driver("child", childOutputs, "int, string"))
	_, _, err = newResolver(false).resolve([]pipelineStep{child}, pipelineValue{}, nil)
	if err == nil || !strings.Contains(err.Error(), "stale analysis interface") {
		t.Fatalf("expected stale analysis interface error, got %v", err)
	}
	location, err := def.sourceLocation()
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = resolvePipeline(location, settings, nil, []pipelineStep{def}, true, loader)
	if err == nil || !strings.Contains(err.Error(), "depends on itself") {
		t.Fatalf("expected self-dependency error, got %v", err)
	}
}
