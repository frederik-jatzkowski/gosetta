package generator

import (
	"fmt"
	"go/types"
	"slices"
	"strings"
)

func buildPipeline(spec interface {
	ownedSpec
	pipelineDescription
}, ctx stageContext) ([]SourceFile, error) {
	location, err := spec.sourceLocation()
	if err != nil {
		return nil, err
	}
	settings, steps := spec.pipelineDetails()
	input, callback, resultType, role := treePipelineOptions(spec)
	var driver *treePipelineDriver
	var declared pipelineTree
	if role != "" {
		callableRole := "optional predicate"
		if role == "fixed-point" {
			callableRole = "fixed-point limit"
			rewrites, err := fixedPointRewrites(steps)
			if err != nil {
				return nil, err
			}
			if !rewrites {
				return nil, fmt.Errorf("fixed-point pipeline requires a transform on its primary tree flow")
			}
		}
		callable, err := resolveSettingsCallable(callback, settings, resultType, callableRole)
		if err != nil {
			return nil, err
		}
		declared, err = describePipelineTree(input)
		if err != nil {
			return nil, err
		}
		driver = &treePipelineDriver{callback: callable, iterative: role == "fixed-point"}
	}
	resolver, output, err := resolvePipeline(location, settings, ctx.Compiler.Diagnostic, steps, spec.isAnalysis(), ctx.Host)
	if err != nil {
		return nil, err
	}
	if driver != nil {
		if !declared.matches(resolver.input.typ) {
			return nil, fmt.Errorf("%s pipeline starts with %s, expected %s.%s", role, resolver.input.typ, declared.pkg, declared.root)
		}
		driver.projection, err = treePipelineProjection(input, declared, output.typ, steps, role)
		if err != nil {
			return nil, err
		}
		resolver.treeDriver = driver
	}
	if err := checkNestedAnalyses(resolver); err != nil {
		return nil, err
	}
	files := renderPipeline(ctx, settings, resolver, output)
	return append(files, renderInspected(ctx, spec, resolver, output)...), nil
}

func resolvePipeline(location specLocation, settings, diagnostic *Type, steps []pipelineStep, analysis bool, loader Host) (*pipelineResolver, pipelineValue, error) {
	owners, err := pipelineOwners(steps, settings, diagnostic)
	if err != nil {
		return nil, pipelineValue{}, err
	}
	for _, owner := range owners {
		if owner.ImportPath == location.ImportPath {
			return nil, pipelineValue{}, fmt.Errorf("pipeline %s depends on itself", owner.ImportPath)
		}
	}
	resolver := &pipelineResolver{settings: settings, diagnostic: diagnostic, loader: loader, analysis: analysis}
	output, available, err := resolver.resolve(steps, pipelineValue{}, nil)
	if analysis && err == nil {
		resolver.results = resolver.published(available)
	}
	return resolver, output, err
}

func renderPipeline(ctx stageContext, settings *Type, resolver *pipelineResolver, output pipelineValue) []SourceFile {
	render := &attrRender{ctx: ctx, imports: map[string]string{leanImport: "lean", diagnosticsImport: "gosetta"}}
	typeName := func(typ types.Type) string {
		return types.TypeString(typ, func(pkg *types.Package) string {
			return strings.TrimSuffix(render.qualifier(pkg.Path()), ".")
		})
	}
	var body strings.Builder
	fmt.Fprintf(&body, "package %s\n\n", ctx.Package)
	settingsType := settingsType(render, settings)
	inputType := typeName(resolver.input.typ)
	params := fmt.Sprintf("settings %s, input %s", settingsType, inputType)
	for _, input := range resolver.external {
		params += fmt.Sprintf(", %s %s", input.goRef, typeName(input.typ))
	}
	if resolver.analysis {
		renderResults(&body, resolver, typeName)
		fmt.Fprintf(&body, "//golean:export\nfunc Run(%s) lean.Result[Results, gosetta.Diagnostics] {\n", params)
		renderCalls(&body, render, resolver, output, "Results", nil)
		var fields []string
		for i, value := range resolver.results {
			fields = append(fields, fmt.Sprintf("Value%d: %s", i, value.goRef))
		}
		fmt.Fprintf(&body, "return lean.Ok[Results, gosetta.Diagnostics](Results{%s})\n}\n", strings.Join(fields, ", "))
		return render.file(body.String())
	}

	driver := resolver.treeDriver
	outputType, result := typeName(output.typ), output.goRef
	if driver != nil {
		outputType = inputType
		if driver.projection != nil {
			driver.projection.render(&body, render)
			result = "projectTree" + driver.projection.to.root + "(" + result + ")"
		}
	}
	renderStep(&body, "Step", outputType)
	fmt.Fprintf(&body, `
//golean:export
func Run(%[1]s) lean.Result[%[2]s, gosetta.Diagnostics] {
	result := RunTracked(settings, input)
	if result.IsErr() { return lean.Err[%[2]s](result.Error().Get()) }
	return lean.Ok[%[2]s, gosetta.Diagnostics](result.Value().Get().Value)
}

`, params, outputType)
	if driver != nil && driver.iterative {
		renderRounds(&body, params, settingsType, driver.callback.goName(render))
		fmt.Fprintf(&body, "\nfunc runRound(%s) lean.Result[Step, gosetta.Diagnostics] {\n", params)
	} else {
		fmt.Fprintf(&body, "//golean:export\nfunc RunTracked(%s) lean.Result[Step, gosetta.Diagnostics] {\n", params)
		if driver != nil {
			fmt.Fprintf(&body, "if !%s(settings) { return lean.Ok[Step, gosetta.Diagnostics](Step{Value: input, Changed: false}) }\n", driver.callback.goName(render))
		}
	}
	changes := renderCalls(&body, render, resolver, output, "Step", nil)
	fmt.Fprintf(&body, "return lean.Ok[Step, gosetta.Diagnostics](Step{Value: %s, Changed: %s})\n}\n", result, anyChanged(changes))
	return render.file(measureRecursion(body.String()))
}

func settingsType(render *attrRender, settings *Type) string {
	if settings.PkgPath() != render.ctx.Compiler.Diagnostic.PkgPath() {
		return render.typeName(settings)
	}
	return "gosetta.Settings"
}

// anyChanged joins the expressions from renderCalls.
func anyChanged(changes []string) string {
	if len(changes) == 0 {
		return "false"
	}
	return strings.Join(changes, " || ")
}

func renderResults(out *strings.Builder, resolver *pipelineResolver, typeName func(types.Type) string) {
	for i, input := range resolver.external {
		fmt.Fprintf(out, "const AnalysisInput%dProducer = %q\n", i, input.producer)
	}
	for i, value := range resolver.results {
		fmt.Fprintf(out, "const AnalysisValue%dProducer = %q\n", i, value.producer)
	}
	fmt.Fprintln(out, "\n// Results contains the values published by the analysis.\ntype Results struct {")
	for i, value := range resolver.results {
		fmt.Fprintf(out, "Value%d %s\n", i, typeName(value.typ))
	}
	fmt.Fprint(out, "}\n\n")
}

// renderRounds writes the fixed point around runRound.
func renderRounds(out *strings.Builder, params, settings, limit string) {
	fmt.Fprintf(out, `//golean:export
func RunTracked(%[1]s) lean.Result[Step, gosetta.Diagnostics] {
	start := rounds{Settings: settings, Step: Step{Value: input, Changed: false}, Failure: lean.None[gosetta.Diagnostics]()}
	final := lean.FoldNUntil(%[3]s(settings), start, nextRound).State
	if final.Failure.IsSome() { return lean.Err[Step](final.Failure.Get()) }
	return lean.Ok[Step, gosetta.Diagnostics](final.Step)
}

type rounds struct {
	Settings %[2]s
	Step Step
	Failure lean.Option[gosetta.Diagnostics]
}

// nextRound stops at a failure and after a round that changes nothing.
func nextRound(_ uint, state rounds) lean.FoldControl[rounds] {
	result := runRound(state.Settings, state.Step.Value)
	if result.IsErr() {
		failed := rounds{Settings: state.Settings, Step: state.Step, Failure: result.Error()}
		return lean.FoldControl[rounds]{State: failed, Stop: true}
	}
	round := result.Value().Get()
	step := Step{Value: round.Value, Changed: state.Step.Changed || round.Changed}
	next := rounds{Settings: state.Settings, Step: step, Failure: state.Failure}
	return lean.FoldControl[rounds]{State: next, Stop: !round.Changed}
}
`, params, settings, limit)
}

// renderCalls runs the stages up to the first failure. It returns the
// expressions that report whether a stage rewrote the tree. The inspected
// version renders the calls itself, from their arguments.
func renderCalls(out *strings.Builder, render *attrRender, resolver *pipelineResolver, output pipelineValue, resultType string, inspected func(call pipelineCall, args string) string) []string {
	var changes []string
	for i, call := range resolver.calls {
		var args []string
		if call.settings {
			args = append(args, "settings")
		}
		for _, input := range call.inputs {
			args = append(args, input.goRef)
		}
		entry := call.entry
		if call.tracked {
			entry = "RunTracked"
		}
		var value string
		if inspected != nil {
			value = inspected(call, strings.Join(args, ", "))
		} else {
			value = fmt.Sprintf("%s%s(%s)", render.qualifier(call.owner.ImportPath), entry, strings.Join(args, ", "))
		}
		if call.fallible {
			fmt.Fprintf(out, "result%d := %s\nif result%d.IsErr() { return lean.Err[%s](result%d.Error().Get()) }\n", i, value, i, resultType, i)
			value = fmt.Sprintf("result%d.Value().Get()", i)
		}
		if (call.tracked || call.transform) && !resolver.analysis {
			fmt.Fprintf(out, "step%d := %s\n", i, value)
			value = fmt.Sprintf("step%d", i)
			changes = append(changes, value+".Changed")
		}
		if call.tracked || call.transform {
			value += ".Value"
		}
		if resolver.uses(i, output) {
			fmt.Fprintf(out, "value%d := %s\n", i, value)
		}
	}
	return changes
}

// uses reports whether a later stage or the pipeline reads the value of a call.
func (r *pipelineResolver) uses(index int, output pipelineValue) bool {
	call := r.calls[index]
	reads := func(value pipelineValue) bool {
		return value.goRef == call.primary.goRef || value.goRef == call.side.goRef ||
			slices.ContainsFunc(call.published, func(result pipelineValue) bool { return value.goRef == result.goRef })
	}
	return !r.analysis && reads(output) || slices.ContainsFunc(r.results, reads) ||
		slices.ContainsFunc(r.calls[index+1:], func(later pipelineCall) bool { return slices.ContainsFunc(later.inputs, reads) })
}

// checkNestedAnalyses rejects generated analysis interfaces that no longer
// match their spec.
func checkNestedAnalyses(resolver *pipelineResolver) error {
	for _, call := range resolver.calls {
		step, ok := call.step.(pipelineDescription)
		if !ok {
			continue
		}
		settings, children := step.pipelineDetails()
		nested, _, err := resolvePipeline(call.owner, settings, resolver.diagnostic, children, step.isAnalysis(), resolver.loader)
		if err != nil {
			return err
		}
		if step.isAnalysis() && (!sameAnalysisPorts(call.external, nested.external) ||
			!sameAnalysisPorts(call.published, nested.results) ||
			types.TypeString(call.inputs[0].typ, nil) != types.TypeString(nested.input.typ, nil)) {
			return fmt.Errorf("%s has a stale analysis interface; regenerate the analysis before its caller", call.owner.ImportPath)
		}
		if err := checkNestedAnalyses(nested); err != nil {
			return err
		}
	}
	return nil
}

func sameAnalysisPorts(generated, resolved []pipelineValue) bool {
	return slices.EqualFunc(generated, resolved, func(a, b pipelineValue) bool {
		// The driver and its caller may use different Go importers.
		return a.producer == b.producer && types.TypeString(a.typ, nil) == types.TypeString(b.typ, nil)
	})
}
