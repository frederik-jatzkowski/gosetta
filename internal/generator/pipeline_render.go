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
}, model *leanPassModel) ([]SourceFile, error) {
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
	resolver, output, err := resolvePipeline(location, settings, model.ctx.Compiler.Diagnostic, steps, spec.isAnalysis(), model.ctx.Host)
	if err != nil {
		return nil, err
	}
	if driver != nil {
		if !declared.matches(resolver.input.typ) {
			return nil, fmt.Errorf("%s pipeline starts with %s, expected %s.%s", role, resolver.input.typ, declared.pkg, declared.root)
		}
		pkg, err := resolver.loader.Import(driver.callback.pkg)
		if err != nil {
			return nil, err
		}
		driver.callback.packageName = pkg.Name()
		driver.projection, err = treePipelineProjection(input, declared, output.typ, steps, role)
		if err != nil {
			return nil, err
		}
		resolver.treeDriver = driver
	}
	files := renderGoPipeline(model.ctx, settings, resolver, output)
	lean, err := renderLeanPipeline(*model, settings, resolver, output)
	if err != nil {
		return nil, err
	}
	return append(files, lean), nil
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

func renderGoPipeline(ctx stageContext, settings *Type, resolver *pipelineResolver, output pipelineValue) []SourceFile {
	render := attrRender{ctx: ctx, imports: map[string]string{leanImport: "lean", diagnosticsImport: "gosetta"}}
	typeName := func(typ types.Type) string {
		return types.TypeString(typ, func(pkg *types.Package) string {
			return strings.TrimSuffix(render.qualifier(pkg.Path()), ".")
		})
	}
	var body strings.Builder
	fmt.Fprintf(&body, "package %s\n\n", ctx.Package)
	outputType := typeName(output.typ)
	if resolver.treeDriver != nil {
		outputType = typeName(resolver.input.typ)
		if projection := resolver.treeDriver.projection; projection != nil {
			projection.renderGo(&body, &render)
		}
	}
	if resolver.analysis {
		outputType = "Results"
		for i, input := range resolver.external {
			fmt.Fprintf(&body, "const AnalysisInput%dProducer = %q\n", i, input.producer)
		}
		for i, value := range resolver.results {
			fmt.Fprintf(&body, "const AnalysisValue%dProducer = %q\n", i, value.producer)
		}
		fmt.Fprintln(&body, "\n// Results contains the values published by the analysis.\ntype Results struct {")
		for i, value := range resolver.results {
			fmt.Fprintf(&body, "Value%d %s\n", i, typeName(value.typ))
		}
		fmt.Fprintln(&body, "}")
	}
	settingsType := "gosetta.Settings"
	if settings.PkgPath() != ctx.Compiler.Diagnostic.PkgPath() {
		settingsType = render.typeName(settings)
	}
	params := fmt.Sprintf("settings %s, input %s", settingsType, typeName(resolver.input.typ))
	for _, input := range resolver.external {
		params += fmt.Sprintf(", %s %s", input.goRef, typeName(input.typ))
	}
	entry, resultType := "Run", outputType
	if !resolver.analysis {
		entry = "RunTracked"
		resultType = render.qualifier(transformImport) + "Step[" + outputType + "]"
		fmt.Fprintf(&body, "func Run(%s) lean.Result[%s, gosetta.Diagnostics] {\n", params, outputType)
		fmt.Fprintf(&body, "result := RunTracked(settings, input)\nif failure := result.Error(); failure.IsSome() { return lean.Err[%s](failure.UnwrapOr(gosetta.Diagnostics{})) }\n", outputType)
		fmt.Fprintf(&body, "return lean.Ok[%s, gosetta.Diagnostics](result.Value().UnwrapOr(%s{}).Value)\n}\n", outputType, resultType)
	}
	driver := resolver.treeDriver
	if driver != nil && driver.iterative {
		fmt.Fprintf(&body, "func RunTracked(%s) lean.Result[%s, gosetta.Diagnostics] {\n", params, resultType)
		fmt.Fprintf(&body, "current := %s{Value: input}\n", resultType)
		fmt.Fprintf(&body, "for remaining := %s(settings); remaining > 0; remaining-- {\n", driver.callback.goName(&render))
		fmt.Fprintln(&body, "result := runRound(settings, current.Value)\nif result.IsErr() { return result }")
		fmt.Fprintf(&body, "round := result.Value().UnwrapOr(%s{})\n", resultType)
		fmt.Fprintln(&body, "current.Value = round.Value\ncurrent.Changed = current.Changed || round.Changed\nif !round.Changed { break }\n}")
		fmt.Fprintf(&body, "return lean.Ok[%s, gosetta.Diagnostics](current)\n}\n", resultType)
		entry = "runRound"
	}
	fmt.Fprintf(&body, "func %s(%s) lean.Result[%s, gosetta.Diagnostics] {\n", entry, params, resultType)
	if driver != nil && !driver.iterative {
		fmt.Fprintf(&body, "if !%s(settings) { return lean.Ok[%s, gosetta.Diagnostics](%s{Value: input}) }\n", driver.callback.goName(&render), resultType, resultType)
	}
	if !resolver.analysis {
		fmt.Fprintln(&body, "changed := false")
	}
	for i, call := range resolver.calls {
		var args []string
		if call.settings {
			args = append(args, "settings")
		}
		for _, input := range call.inputs {
			args = append(args, input.goRef)
		}
		name := fmt.Sprintf("value%d", i)
		entry := call.entry
		if call.tracked {
			entry = "RunTracked"
		}
		operation := fmt.Sprintf("%s%s(%s)", render.qualifier(call.owner.ImportPath), entry, strings.Join(args, ", "))
		switch {
		case call.fallible:
			fmt.Fprintf(&body, "result%d := %s\n", i, operation)
			fmt.Fprintf(&body, "if failure := result%d.Error(); failure.IsSome() { return lean.Err[%s](failure.UnwrapOr(gosetta.Diagnostics{})) }\n", i, resultType)
			if call.tracked {
				step := render.qualifier(transformImport) + "Step[" + typeName(call.output) + "]"
				fmt.Fprintf(&body, "step%d := result%d.Value().UnwrapOr(%s{})\n", i, i, step)
				fmt.Fprintf(&body, "changed = changed || step%d.Changed\n%s := step%d.Value\n", i, name, i)
			} else {
				fmt.Fprintf(&body, "var zero%d %s\n%s := result%d.Value().UnwrapOr(zero%d)\n", i, typeName(call.output), name, i, i)
			}
		case call.transform:
			if resolver.analysis {
				fmt.Fprintf(&body, "%s := %s.Value\n", name, operation)
			} else {
				fmt.Fprintf(&body, "step%d := %s\nchanged = changed || step%d.Changed\n%s := step%d.Value\n", i, operation, i, name, i)
			}
		default:
			fmt.Fprintf(&body, "%s := %s\n", name, operation)
		}
		isUsed := func(input pipelineValue) bool {
			return input.goRef == call.primary.goRef || input.goRef == call.side.goRef ||
				slices.ContainsFunc(call.published, func(value pipelineValue) bool { return input.goRef == value.goRef })
		}
		used := !resolver.analysis && isUsed(output) || slices.ContainsFunc(resolver.results, isUsed)
		for _, later := range resolver.calls[i+1:] {
			for _, input := range later.inputs {
				used = used || isUsed(input)
			}
		}
		if !used {
			fmt.Fprintf(&body, "_ = %s\n", name)
		}
	}
	result := output.goRef
	if resolver.treeDriver != nil && resolver.treeDriver.projection != nil {
		result = "projectTree" + resolver.treeDriver.projection.to.root + "(" + result + ")"
	}
	if resolver.analysis {
		var fields []string
		for i, value := range resolver.results {
			fields = append(fields, fmt.Sprintf("Value%d: %s", i, value.goRef))
		}
		result = "Results{" + strings.Join(fields, ", ") + "}"
	}
	if !resolver.analysis {
		result = fmt.Sprintf("%s{Value: %s, Changed: changed}", resultType, result)
	}
	fmt.Fprintf(&body, "return lean.Ok[%s, gosetta.Diagnostics](%s)\n}\n", resultType, result)
	return render.file(body.String())
}

// hasLeanModel reports whether Gosetta writes the Lean model of a step. The
// other steps are modeled by go-lean from their Go code.
func hasLeanModel(step pipelineStep) bool {
	switch step.(type) {
	case *TransformSpec, *GraphProjectionSpec, pipelineDescription:
		return true
	default:
		return false
	}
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

func renderLeanPipeline(model leanPassModel, settings *Type, resolver *pipelineResolver, output pipelineValue) (SourceFile, error) {
	if err := checkNestedAnalyses(resolver); err != nil {
		return SourceFile{}, err
	}
	imports := map[string]bool{leanDiagnosticsModule: true}
	if settings.PkgPath() != "" {
		imports[model.moduleName(settings.PkgPath(), settings.packageName())] = true
	}
	for _, call := range resolver.calls {
		stem := call.owner.Package
		if hasLeanModel(call.step) {
			stem = "pass_gen"
		}
		imports[model.moduleName(call.owner.ImportPath, stem)] = true
	}
	if resolver.treeDriver != nil {
		predicate := resolver.treeDriver.callback
		imports[model.moduleName(predicate.pkg, predicate.packageName)] = true
		if projection := resolver.treeDriver.projection; projection != nil {
			imports[model.moduleName(projection.from.pkg, projection.from.moduleStem)] = true
			imports[model.moduleName(projection.to.pkg, projection.to.moduleStem)] = true
		}
	}
	var modules []string
	for module := range imports {
		modules = append(modules, module)
	}
	slices.Sort(modules)
	var body strings.Builder
	fmt.Fprintln(&body, "-- Code generated by gosetta. DO NOT EDIT.")
	for _, module := range modules {
		fmt.Fprintln(&body, "import", module)
	}
	fmt.Fprintf(&body, "\nnamespace %s\n\n", model.namespace())
	diagnostics := leanGoName(diagnosticsImport, "Diagnostics")
	settingsType := leanGoName(settings.PkgPath(), settings.Name())
	if settings.PkgPath() == "" {
		settingsType = leanBasicType(settings.Kind().String())
	}
	settingsName := "_settings"
	for _, call := range resolver.calls {
		if call.settings {
			settingsName = "settings"
			break
		}
	}
	outputType := leanPipelineType(output.typ)
	if resolver.treeDriver != nil {
		settingsName = "settings"
		outputType = leanPipelineType(resolver.input.typ)
		if projection := resolver.treeDriver.projection; projection != nil {
			projection.renderLean(&body)
		}
	}
	if resolver.analysis {
		outputType = "Results"
		fmt.Fprintln(&body, "structure Results where")
		for i, value := range resolver.results {
			fmt.Fprintf(&body, "  value%d : %s\n", i, leanPipelineType(value.typ))
		}
		fmt.Fprintln(&body)
	}
	signature := fmt.Sprintf("(%s : %s) (input : %s)",
		settingsName, settingsType, leanPipelineType(resolver.input.typ))
	for _, input := range resolver.external {
		signature += fmt.Sprintf(" (%s : %s)", input.lean, leanPipelineType(input.typ))
	}
	entry, resultType, bodySignature := "Run", outputType, signature
	driver := resolver.treeDriver
	if !resolver.analysis {
		entry = "RunTracked"
		resultType = "(" + outputType + " × Bool)"
	}
	if driver != nil && driver.iterative {
		entry = "runRound"
		if !slices.ContainsFunc(resolver.calls, func(call pipelineCall) bool { return call.settings }) {
			bodySignature = strings.Replace(signature, "(settings :", "(_settings :", 1)
		}
		fmt.Fprintf(&body, `def iterate {Tree : Type} (round : Tree → Except %s (Tree × Bool)) :
    Nat → (Tree × Bool) → Except %s (Tree × Bool)
  | 0, current => .ok current
  | remaining + 1, current => do
      let next ← round current.1
      let result := (next.1, current.2 || next.2)
      if next.2 then iterate round remaining result else pure result

`, diagnostics, diagnostics)
	}
	fmt.Fprintf(&body, "noncomputable def %s %s : Except %s %s := do\n", entry, bodySignature, diagnostics, resultType)
	if driver != nil && !driver.iterative {
		fmt.Fprintf(&body, "  if !(%s settings) then return (input, false)\n", driver.callback.leanName())
	}
	var changes []string
	for i, call := range resolver.calls {
		callee := leanGoName(call.owner.ImportPath, call.entry)
		if hasLeanModel(call.step) {
			callee = "Gosetta." + leanIdent(call.owner.ImportPath) + ".Run"
		}
		if _, ok := call.step.(*GraphProjectionSpec); ok {
			callee = "Gosetta." + leanIdent(call.owner.ImportPath) + ".project"
		}
		if call.tracked {
			callee += "Tracked"
		}
		var args []string
		if call.settings {
			args = append(args, "settings")
		}
		for _, input := range call.inputs {
			args = append(args, input.lean)
		}
		name := fmt.Sprintf("value%d", i)
		switch {
		case call.tracked || call.transform && !resolver.analysis:
			bind := ":="
			if call.tracked {
				bind = "←"
			}
			fmt.Fprintf(&body, "  let step%d %s %s %s\n", i, bind, callee, strings.Join(args, " "))
			fmt.Fprintf(&body, "  let %s := step%d.1\n", name, i)
			changes = append(changes, fmt.Sprintf("step%d.2", i))
		case call.fallible:
			fmt.Fprintf(&body, "  let %s ← %s %s\n", name, callee, strings.Join(args, " "))
		case call.transform:
			fmt.Fprintf(&body, "  let %s := (%s %s).1\n", name, callee, strings.Join(args, " "))
		default:
			fmt.Fprintf(&body, "  let %s := %s %s\n", name, callee, strings.Join(args, " "))
		}
	}
	result := output.lean
	if resolver.treeDriver != nil && resolver.treeDriver.projection != nil {
		result = "(projectTree" + resolver.treeDriver.projection.to.root + " " + result + ")"
	}
	if resolver.analysis {
		var fields []string
		for _, value := range resolver.results {
			fields = append(fields, value.lean)
		}
		result = "⟨" + strings.Join(fields, ", ") + "⟩"
	}
	if !resolver.analysis {
		if len(changes) == 0 {
			changes = append(changes, "false")
		}
		result = "(" + result + ", " + strings.Join(changes, " || ") + ")"
	}
	fmt.Fprintf(&body, "  pure %s\n\n", result)
	if driver != nil && driver.iterative {
		fmt.Fprintf(&body, "noncomputable def RunTracked %s : Except %s %s :=\n", signature, diagnostics, resultType)
		fmt.Fprintf(&body, "  iterate (runRound settings) (%s settings).toNat (input, false)\n\n", driver.callback.leanName())
	}
	if !resolver.analysis {
		fmt.Fprintf(&body, "noncomputable def Run %s : Except %s %s := do\n", signature, diagnostics, outputType)
		fmt.Fprintf(&body, "  let result ← RunTracked %s input\n  pure result.1\n\n", settingsName)
	}
	fmt.Fprintf(&body, "end %s\n", model.namespace())
	return SourceFile{Filename: "pass_gen.lean", Source: body.String()}, nil
}

func leanPipelineType(typ types.Type) string {
	switch typ := types.Unalias(typ).(type) {
	case *types.Named:
		name := typ.Obj()
		if name.Pkg().Path() == leanImport && name.Name() == "ByteArray" {
			return "ByteArray"
		}
		return leanGoName(name.Pkg().Path(), name.Name())
	case *types.Basic:
		return leanBasicType(typ.Name())
	default:
		return "Unit"
	}
}

func leanBasicType(name string) string {
	switch name {
	case "string":
		return "(List UInt8)"
	case "bool":
		return "Bool"
	case "uint":
		return "UInt64"
	case "int":
		return "Int64"
	default:
		return strings.ToUpper(name[:1]) + name[1:]
	}
}
