//go:build gosetta

package gosetta_test

import (
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

type FixtureToken struct{ Value string }

func (FixtureToken) Kind() int { return 7 }

type MarkerToken struct{}

func (MarkerToken) Kind() int { return 8 }

func TestSyntaxSpecRejectsInvalidRules(t *testing.T) {
	syntax := gosetta.Syntax().SyntaxFactory(nil)
	program := syntax.NonTerminal("Program")
	missing := syntax.NonTerminal("Missing")
	rule := syntax.Productions(syntax.Production(program, "ProgramNode", syntax.Term[MarkerToken]()))
	ctx := specgen.Context{StageLocation: specgen.StageLocation{Package: "syntax", ImportPath: "example.test/syntax"}}
	for _, test := range []struct {
		name string
		spec *gosetta.SyntaxSpec
		want string
	}{
		{"missing start", syntax.Spec(gosetta.NonTerminalSymbol{}, rule), "must be an AST sort"},
		{"undefined nonterminal", syntax.Spec(program, syntax.Productions(syntax.Production(program, "ProgramNode", syntax.Term[MarkerToken](), syntax.NonTerm(missing)))), "undefined nonterminal"},
		{"payload-free token", syntax.Spec(program, syntax.Productions(syntax.Production(program, "ProgramNode", syntax.Payload[MarkerToken]("Value")))), "exactly one exported"},
		{"duplicate binding", syntax.Spec(program, syntax.Productions(syntax.Production(program, "ProgramNode", syntax.Payload[FixtureToken]("Value"), syntax.Payload[FixtureToken]("Value")))), "duplicate field"},
		{"reserved span", syntax.Spec(program, syntax.Productions(syntax.Production(program, "ProgramNode", syntax.Payload[FixtureToken]("Span")))), "reserved for the generated source span"},
		{"unused precedence", syntax.Spec(program, rule, syntax.Precedence(syntax.Left(syntax.Term[FixtureToken]()))), "absent from the grammar"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := specgen.Render(test.spec, ctx)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
}
