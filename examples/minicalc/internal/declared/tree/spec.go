//go:build gosetta

package declaredtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[types.Type] {
	f := gosetta.Attributes().TreeFactory[types.Type]()
	return f.From(resolvedtree.Spec(), "DeclaredType",
		f.On[resolvedmodel.LetStmt](),
	)
}
