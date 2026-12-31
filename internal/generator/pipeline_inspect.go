package generator

import (
	"fmt"
	"go/types"
	"strings"
)

const (
	inspectImport = "github.com/frederik-jatzkowski/gosetta/pkg/inspect"
	// inspectPackage is the package below a pipeline that holds its inspected
	// version. There it can use the internal packages of the pipeline.
	inspectPackage = "inspect"
)

// renderInspected renders a second version of a pipeline, which reports every
// step to an observer. It is ordinary Go, so go-lean ignores it.
func renderInspected(ctx stageContext, spec pipelineDescription, resolver *pipelineResolver, output pipelineValue) []SourceFile {
	location := ctx.StageLocation
	ctx.Package, ctx.ImportPath = inspectPackage, location.ImportPath+"/"+inspectPackage
	render := &attrRender{ctx: ctx, imports: map[string]string{leanImport: "lean", diagnosticsImport: "gosetta", inspectImport: "inspect"}}
	typeName := func(typ types.Type) string {
		return types.TypeString(typ, func(pkg *types.Package) string {
			return strings.TrimSuffix(render.qualifier(pkg.Path()), ".")
		})
	}
	settings, _ := spec.pipelineDetails()
	pkg, inputType := render.qualifier(location.ImportPath), typeName(resolver.input.typ)
	params, args := "settings "+settingsType(render, settings)+", input "+inputType, "settings, input"
	for _, input := range resolver.external {
		params += fmt.Sprintf(", %s %s", input.goRef, typeName(input.typ))
		args += ", " + input.goRef
	}
	params, args = params+", observe inspect.Observer", args+", observe"

	observed := func(stage, before, result, value string) string {
		return fmt.Sprintf("inspect.Observe(observe, inspect.Stage{%s}, %s, func() %s { return %s })", stage, before, result, value)
	}
	inspected := func(call pipelineCall, args string) string {
		if child, ok := call.step.(pipelineDescription); ok {
			entry := "RunTracked"
			if child.isAnalysis() {
				entry = "Run"
			}
			return fmt.Sprintf("%s%s(%s, observe)", render.qualifier(call.owner.ImportPath+"/"+inspectPackage), entry, args)
		}
		stage := fmt.Sprintf("Package: %q, Kind: %q", call.owner.ImportPath, stageKind(call.step))
		switch {
		case call.transform:
			stage += `, Value: "Value"`
		case call.side.typ != nil:
			stage += `, Value: "Program", Index: "Index"`
		}
		return observed(stage, call.inputs[0].goRef, typeName(call.result), render.qualifier(call.owner.ImportPath)+call.entry+"("+args+")")
	}
	stage := fmt.Sprintf("Package: %q, Kind: %q", location.ImportPath, stageKind(spec))

	var body strings.Builder
	fmt.Fprintf(&body, "package %s\n", inspectPackage)
	if resolver.analysis {
		// The inspected version of a nested pipeline always returns a Step.
		inner := *resolver
		inner.calls = append([]pipelineCall(nil), resolver.calls...)
		for i, call := range inner.calls {
			child, ok := call.step.(pipelineDescription)
			inner.calls[i].tracked = ok && !child.isAnalysis()
		}
		result := fmt.Sprintf("lean.Result[%sResults, gosetta.Diagnostics]", pkg)
		fmt.Fprintf(&body, `
// Run runs the analysis like %[1]s.Run and passes the result of every step to observe.
func Run(%[2]s) %[3]s {
	return %[4]s
}

func run(%[2]s) %[3]s {
`, location.Package, params, result, observed(stage, "input", result, "run("+args+")"))
		renderCalls(&body, render, &inner, output, pkg+"Results", inspected)
		var fields []string
		for i, value := range resolver.results {
			fields = append(fields, fmt.Sprintf("Value%d: %s", i, value.goRef))
		}
		fmt.Fprintf(&body, "return lean.Ok[%[1]sResults, gosetta.Diagnostics](%[1]sResults{%[2]s})\n}\n", pkg, strings.Join(fields, ", "))
		return inspectedFile(render, body.String())
	}

	driver, step := resolver.treeDriver, pkg+"Step"
	outputType, value := typeName(output.typ), output.goRef
	if driver != nil {
		outputType = inputType
		if driver.projection != nil {
			driver.projection.render(&body, render)
			value = "projectTree" + driver.projection.to.root + "(" + value + ")"
		}
	}
	result := fmt.Sprintf("lean.Result[%s, gosetta.Diagnostics]", step)
	stage += `, Value: "Value"`
	fmt.Fprintf(&body, `
// Run runs the pipeline like %[1]s.Run and passes the result of every step to observe.
func Run(%[2]s) lean.Result[%[3]s, gosetta.Diagnostics] {
	result := RunTracked(%[4]s)
	if result.IsErr() { return lean.Err[%[3]s](result.Error().Get()) }
	return lean.Ok[%[3]s, gosetta.Diagnostics](result.Value().Get().Value)
}

// RunTracked also reports whether any rule rewrote the tree.
func RunTracked(%[2]s) %[5]s {
	return %[6]s
}

`, location.Package, params, outputType, args, result, observed(stage, "input", result, "run("+args+")"))
	if driver != nil && driver.iterative {
		round := observed(fmt.Sprintf(`Package: %q, Kind: "round", Value: "Value"`, location.ImportPath), "step.Value", result, "runRound(settings, step.Value, observe)")
		fmt.Fprintf(&body, `func run(%[1]s) %[2]s {
	step := %[3]s{Value: input, Changed: false}
	for range %[4]s(settings) {
		result := %[5]s
		if result.IsErr() { return result }
		round := result.Value().Get()
		step = %[3]s{Value: round.Value, Changed: step.Changed || round.Changed}
		if !round.Changed { break }
	}
	return lean.Ok[%[3]s, gosetta.Diagnostics](step)
}

func runRound(%[1]s) %[2]s {
`, params, result, step, driver.callback.goName(render), round)
	} else {
		fmt.Fprintf(&body, "func run(%s) %s {\n", params, result)
		if driver != nil {
			fmt.Fprintf(&body, "if !%s(settings) {\ninspect.Skip(observe)\nreturn lean.Ok[%s, gosetta.Diagnostics](%s{Value: input, Changed: false})\n}\n", driver.callback.goName(render), step, step)
		}
	}
	changes := renderCalls(&body, render, resolver, output, step, inspected)
	fmt.Fprintf(&body, "return lean.Ok[%s, gosetta.Diagnostics](%s{Value: %s, Changed: %s})\n}\n", step, step, value, anyChanged(changes))
	return inspectedFile(render, body.String())
}

func inspectedFile(render *attrRender, body string) []SourceFile {
	files := render.file(body)
	for i := range files {
		files[i].Filename = inspectPackage + "/" + files[i].Filename
	}
	return files
}

// stageKind describes a step for readers of an inspection.
func stageKind(step any) string {
	switch step := step.(type) {
	case *ParserSpec:
		return "parser"
	case attributePass:
		return "attributes"
	case *DefSpec:
		return "definitions"
	case *ValidationSpec:
		return "validation"
	case *LowerSpec:
		return "lowering"
	case *TransformSpec:
		return "transform"
	case *GraphProjectionSpec:
		return "graph projection"
	case *GraphAnalysisSpec:
		return "graph analysis"
	case *OptionalPipelineSpec:
		return "optional pipeline"
	case *FixedPointPipelineSpec:
		return "fixed point"
	case pipelineDescription:
		if step.isAnalysis() {
			return "analysis pipeline"
		}
	}
	return "pipeline"
}
