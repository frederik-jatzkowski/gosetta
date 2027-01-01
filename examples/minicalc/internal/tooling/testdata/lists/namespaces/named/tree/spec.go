//go:build gosetta

package namedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/namespaces/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[namespacesmodel.Key] {
	f := gosetta.Attributes().TreeFactory[namespacesmodel.Key]()
	return f.From(syntax.Spec(), "Key",
		f.On[syntax.FnDecl](), f.On[syntax.ParamNode](), f.On[syntax.Let](), f.On[syntax.LabelNode](), f.On[syntax.Variable](),
	)
}
