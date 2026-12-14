package syntaxgenvalue

import "github.com/frederik-jatzkowski/gosetta/internal/domain/lalr/value"

// Model is the validated grammar and parse table ready for source emission.
type Model struct {
	Grammar  Grammar
	Lexer    string
	Table    lalrvalue.Table
	Rules    []lalrvalue.Rule
	Variants map[string][]Statement
}
