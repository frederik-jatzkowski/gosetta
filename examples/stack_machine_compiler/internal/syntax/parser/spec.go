//go:build gosetta

package parser

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ParserSpec {
	return gosetta.Syntax().SyntaxFactory(build.Types()).Parser(syntax.Spec())
}
