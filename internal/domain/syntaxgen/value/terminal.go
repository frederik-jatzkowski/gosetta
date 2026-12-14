package syntaxgenvalue

import (
	"fmt"
	"go/token"
)

// Terminal connects a grammar terminal to a generated Go lexer token kind.
type Terminal struct {
	Name    string
	Kind    int
	Variant string
	Import  string
}

func (t Terminal) Validate() error {
	if t.Name == "" || !token.IsExported(t.Variant) || t.Kind <= 0 || t.Import == "" {
		return fmt.Errorf("invalid terminal %q with kind %d", t.Name, t.Kind)
	}
	return nil
}
