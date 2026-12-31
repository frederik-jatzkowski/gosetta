package generator

import (
	"fmt"
	"strconv"
	"strings"
)

type leanPassModel struct {
	module        string
	ctx           stageContext
	modeledStages map[string]bool
	layout        *lakeLayout
}

func (m leanPassModel) owner(stage string) string {
	dep, _ := dependencyLocation(m.ctx, stage)
	for name, location := range m.ctx.Dependencies {
		if location == dep && m.modeledStages[name] {
			return dep.ImportPath + "/model"
		}
	}
	return dep.ImportPath
}

func leanIdent(name string) string { return "«" + name + "»" }

func leanGoName(path, name string) string {
	return "_root_.GoLean." + leanIdent(path) + "." + leanIdent(name)
}

func (m leanPassModel) importPath() string { return m.ctx.ImportPath + "/model" }

func (m leanPassModel) namespace() string {
	return "Gosetta." + leanIdent(m.ctx.ImportPath)
}

func (m leanPassModel) moduleName(path, stem string) string {
	dir := strings.TrimPrefix(path, m.module+"/")
	if path == m.module {
		dir = "."
	}
	parts := m.layout.moduleParts(dir, stem)
	for i := range parts {
		parts[i] = leanIdent(parts[i])
	}
	return strings.Join(parts, ".")
}

// helper returns the Lean name of a helper function and the module of its package.
func (m leanPassModel) helper(value any) (name, module string, err error) {
	fn, err := leanCallable(value)
	if err != nil {
		return "", "", err
	}
	return leanGoName(fn.Package, fn.Name), m.moduleName(fn.Package, fn.PackageName), nil
}

func leanCallable(value any) (*Func, error) {
	fn, err := attrFunction(value)
	if err != nil {
		return nil, err
	}
	if fn.Receiver != nil {
		return nil, fmt.Errorf("helper %s must be a package function", fn.qualifiedName())
	}
	return fn, nil
}

func leanArgs(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return " " + strings.Join(args, " ")
}

func leanBytes(value string) string {
	items := make([]string, len(value))
	for i := range items {
		items[i] = strconv.Itoa(int(value[i]))
	}
	return "[" + strings.Join(items, ", ") + "]"
}
