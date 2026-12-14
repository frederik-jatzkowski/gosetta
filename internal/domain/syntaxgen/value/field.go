package syntaxgenvalue

import (
	"fmt"
	"go/token"
)

// Field sets one named payload field from a stack value.
type Field struct {
	Name        string
	Position    int
	TokenType   string
	ValueType   string
	TokenField  string
	TokenImport string
}

func (f Field) Validate() error {
	if !token.IsIdentifier(f.Name) || !token.IsExported(f.Name) {
		return fmt.Errorf("invalid field %q", f.Name)
	}
	return nil
}
