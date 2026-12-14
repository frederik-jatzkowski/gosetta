package syntaxgenvalue

import "fmt"

// Statement describes the operation performed by a production.
type Statement struct {
	Left    string
	Right   []string
	Variant string
	Fields  []Field
}

func (s Statement) Validate() error {
	for _, field := range s.Fields {
		if err := field.Validate(); err != nil {
			return err
		}
	}
	if s.Left == "" {
		return fmt.Errorf("empty production sort")
	}
	return nil
}
