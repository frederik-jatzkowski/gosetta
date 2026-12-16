package annotated

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings"
)

func lastKey(entry Entry, _ bindings.Key) bindings.Key {
	switch node := entry.Case().(type) {
	case Declare:
		return node.Key
	case Reference:
		return node.Key
	}
	return bindings.Key{ID: 0}
}

func checkRebuilt(node Program) bindings.Key {
	return lean.FoldList(node.Entries, bindings.Key{ID: 0}, lastKey)
}
