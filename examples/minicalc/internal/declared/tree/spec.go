//go:build gosetta

package declaredtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[types.Type] {
	f := gosetta.Attributes().TreeFactory[types.Type]()
	return f.From(numberedtree.Spec(), "DeclaredType",
		f.On[numberedmodel.LetStmt](),
	)
}
