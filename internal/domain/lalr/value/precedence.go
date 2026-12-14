package lalrvalue

// Precedence is a terminal's positive precedence level and associativity.
type Precedence struct {
	Level int
	Right bool
}
