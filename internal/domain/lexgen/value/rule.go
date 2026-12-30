package lexgenvalue

// Rule matches either a pattern or an exact literal.
type Rule struct {
	Name    string
	Pattern string
	Literal bool
	Skip    bool
	Field   string // Holds the matched text. Empty for tokens without a payload.
}
