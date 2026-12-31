package uses

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/usegraph/model"
)

// project collects all bindings and uses in ordinary Go. Lean only knows its type.
//
//golean:opaque
func project(program resolvedmodel.Program) usegraphmodel.GraphInput {
	var c collector
	for _, decl := range items(program.Case().(resolvedmodel.ProgramNode).Decls) {
		if fn, ok := decl.Case().(resolvedmodel.FnDecl); ok {
			c.statements(fn.Body)
		}
	}
	return usegraphmodel.GraphInput{
		Bindings: lean.ListFromSlice(c.bindings),
		Reads:    lean.ListFromSlice(c.reads),
		Uses:     lean.ListFromSlice(c.uses),
	}
}

type collector struct {
	bindings []usegraphmodel.Binding
	reads    []usegraphmodel.ReadsEdge
	uses     []bindingsmodel.Key
}

func (c *collector) statements(body lean.List[resolvedmodel.Stmt]) {
	for _, stmt := range items(body) {
		switch node := stmt.Case().(type) {
		case resolvedmodel.Let:
			c.bindings = append(c.bindings, usegraphmodel.Binding{Key: node.Key})
			before := len(c.uses)
			if init, ok := node.Init.UnwrapOr(resolvedmodel.Initializer{}).Case().(resolvedmodel.InitializerNode); ok {
				c.expression(init.Value)
			}
			for _, key := range c.uses[before:] {
				c.reads = append(c.reads, usegraphmodel.ReadsEdge{From: node.Key, To: key})
			}
		case resolvedmodel.If:
			c.expression(node.Condition)
			c.statements(node.Body)
			if alternative, ok := node.Else.UnwrapOr(resolvedmodel.Alternative{}).Case().(resolvedmodel.AlternativeNode); ok {
				c.statements(alternative.Body)
			}
		case resolvedmodel.Print:
			c.expressions(node.Values)
		}
	}
}

func (c *collector) expressions(values lean.List[resolvedmodel.Expr]) {
	for _, value := range items(values) {
		c.expression(value)
	}
}

func (c *collector) expression(expr resolvedmodel.Expr) {
	switch node := expr.Case().(type) {
	case resolvedmodel.Variable:
		c.uses = append(c.uses, node.Key)
	case resolvedmodel.Tuple:
		c.expressions(node.Values)
	case resolvedmodel.Cell:
		c.expression(node.First)
		if rest, ok := node.Rest.UnwrapOr(resolvedmodel.Rest{}).Case().(resolvedmodel.RestNode); ok {
			c.expression(rest.Value)
		}
	}
}

func items[T any](list lean.List[T]) []T {
	return lean.FoldList(list, nil, func(item T, items []T) []T { return append(items, item) })
}
