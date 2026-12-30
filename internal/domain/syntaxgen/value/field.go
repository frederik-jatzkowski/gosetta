package syntaxgenvalue

import (
	"fmt"
	"go/token"
)

// Field sets one named payload field from a stack value. A child names its
// Sort. A token payload names its token type and field.
type Field struct {
	Name        string
	Position    int
	Sort        string
	List        bool
	Optional    bool
	TokenType   string
	ValueType   string
	TokenField  string
	TokenImport string
}

// Type renders the Go type of the field. The prefix qualifies AST sorts.
func (f Field) Type(prefix string) string {
	switch {
	case f.TokenField != "":
		return f.ValueType
	case f.List:
		return "lean.List[" + prefix + f.Sort + "]"
	case f.Optional:
		return "lean.Option[" + prefix + f.Sort + "]"
	default:
		return prefix + f.Sort
	}
}

func (f Field) Validate() error {
	if !token.IsIdentifier(f.Name) || !token.IsExported(f.Name) {
		return fmt.Errorf("invalid field %q", f.Name)
	}
	return nil
}
