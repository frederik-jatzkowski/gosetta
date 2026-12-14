package syntaxgenvalue

import (
	"fmt"
	"go/token"
)

// Sort is an AST nonterminal.
type Sort struct {
	Name string
}

func (s Sort) Validate() error {
	if !token.IsIdentifier(s.Name) || !token.IsExported(s.Name) || s.Name == "CompileError" {
		return fmt.Errorf("invalid sort %q", s.Name)
	}
	return nil
}
