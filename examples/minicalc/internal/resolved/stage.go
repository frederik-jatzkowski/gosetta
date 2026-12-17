//go:build gosetta

package resolved

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Stages returns this pass and its prerequisites.
func Stages() []gosetta.Stage {
	return append(append([]gosetta.Stage{tokens.Stage()}, syntax.Stages()...), parser.Stage(), symbols.Stage(), gosetta.Stage{
		Name: "resolved", Package: "resolved", DependsOn: []string{"syntax", "symbols"},
		Builder: Spec(),
	})
}
