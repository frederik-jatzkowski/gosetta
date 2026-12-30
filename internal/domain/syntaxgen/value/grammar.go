package syntaxgenvalue

import (
	"fmt"
	"go/token"
)

// Grammar holds one compiler's declarative syntax.
type Grammar struct {
	Package     string
	Import      string
	Start       string
	Terminals   []Terminal
	Sorts       []Sort
	Repetitions []Repetition
	Statements  []Statement
	Precedence  []Precedence
}

// Validate checks the generated AST package identity.
func (g Grammar) Validate() error {
	for _, terminal := range g.Terminals {
		if err := terminal.Validate(); err != nil {
			return err
		}
	}
	for _, sort := range g.Sorts {
		if err := sort.Validate(); err != nil {
			return err
		}
	}
	for _, repetition := range g.Repetitions {
		if err := repetition.Validate(); err != nil {
			return err
		}
	}
	for _, statement := range g.Statements {
		if err := statement.Validate(); err != nil {
			return err
		}
	}
	for _, level := range g.Precedence {
		if err := level.Validate(); err != nil {
			return err
		}
	}
	if !token.IsIdentifier(g.Package) || g.Package == "_" || g.Import == "" {
		return fmt.Errorf("syntax requires a Go package name and import path")
	}
	return nil
}
