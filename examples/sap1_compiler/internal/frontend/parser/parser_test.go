package parser

import (
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/frontend/syntax"
)

func TestPrintHasDedicatedSyntaxNode(t *testing.T) {
	parsed := Parse(lean.ByteArrayFromBytes([]byte("func main() { print(1); }")))
	if !parsed.IsOk() {
		t.Fatal("print did not parse")
	}
	program := parsed.Value().UnwrapOr(syntax.Program{}).Case().(syntax.ProgramNode)
	block := program.Body.Case().(syntax.BlockNode)
	statements := block.Statements.Case().(syntax.MoreStatements)
	if _, ok := statements.Head.Case().(syntax.PrintStmt); !ok {
		t.Fatalf("parsed print as %T", statements.Head.Case())
	}
}
