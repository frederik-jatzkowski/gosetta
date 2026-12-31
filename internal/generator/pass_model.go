package generator

import (
	"fmt"
	"strconv"
	"strings"
)

// passModel locates the model packages that a pass and its inputs use.
type passModel struct {
	ctx           stageContext
	modeledStages map[string]bool
}

func (m passModel) owner(stage string) string {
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

func (m passModel) importPath() string { return m.ctx.ImportPath + "/model" }

// helper returns the Lean name of a helper function.
func (m passModel) helper(value any) (string, error) {
	fn, err := leanCallable(value)
	if err != nil {
		return "", err
	}
	return leanGoName(fn.Package, fn.Name), nil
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

func leanBytes(value string) string {
	items := make([]string, len(value))
	for i := range items {
		items[i] = strconv.Itoa(int(value[i]))
	}
	return "[" + strings.Join(items, ", ") + "]"
}
