package annotatedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings/model"
)

func lastKey(entry Entry, _ bindingsmodel.Key) bindingsmodel.Key {
	switch node := entry.Case().(type) {
	case Declare:
		return node.Key
	case Reference:
		return node.Key
	}
	return bindingsmodel.Key{ID: 0}
}

//golean:export
func CheckRebuilt(node Program) lean.Result[bindingsmodel.Key, build.Diagnostics] {
	return lean.Ok[bindingsmodel.Key, build.Diagnostics](lean.FoldList(node.Entries, bindingsmodel.Key{ID: 0}, lastKey))
}
