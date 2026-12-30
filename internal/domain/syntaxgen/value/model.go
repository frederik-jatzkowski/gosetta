package syntaxgenvalue

import "github.com/frederik-jatzkowski/gosetta/internal/domain/lalr/value"

// Model is the validated grammar and parse table ready for source emission.
// Rules holds one rule per statement, followed by one rule per helper.
type Model struct {
	Grammar  Grammar
	Lexer    string
	Table    lalrvalue.Table
	Rules    []lalrvalue.Rule
	Helpers  []Helper
	Variants map[string][]Statement
}
