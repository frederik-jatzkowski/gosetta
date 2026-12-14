package lexgenvalue

// Rule matches either a pattern or an exact literal.
type Rule struct {
	Name      string
	Pattern   string
	Literal   bool
	Skip      bool
	Field     string
	FieldType string
}
