package usesmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/usegraph/model"
)

//golean:export
func Bindings(node resolvedmodel.Let) lean.List[usegraphmodel.Binding] {
	return lean.Cons(usegraphmodel.Binding{Key: node.Key}, lean.List[usegraphmodel.Binding]{})
}

//golean:export
func Reads(_ resolvedmodel.Let) lean.List[usegraphmodel.ReadsEdge] {
	return lean.List[usegraphmodel.ReadsEdge]{}
}

//golean:export
func Uses(node resolvedmodel.Variable) lean.List[bindingsmodel.Key] {
	return lean.Cons(node.Key, lean.List[bindingsmodel.Key]{})
}
