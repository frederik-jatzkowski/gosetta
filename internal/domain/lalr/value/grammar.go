package lalrvalue

// Grammar numbers terminals from 0 (end of input) and then nonterminals.
type Grammar struct {
	Terminals  int
	Names      []string
	Start      int
	Rules      []Rule
	Precedence map[int]Precedence
}
