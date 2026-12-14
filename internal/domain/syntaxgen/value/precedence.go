package syntaxgenvalue

import "fmt"

// Precedence groups terminals from lower to higher binding strength.
type Precedence struct {
	Names []string
	Right bool
}

func (p Precedence) Validate() error {
	if len(p.Names) == 0 {
		return fmt.Errorf("empty precedence level")
	}
	return nil
}
