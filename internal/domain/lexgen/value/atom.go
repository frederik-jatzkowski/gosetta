package lexgenvalue

// Atom matches one byte, with an optional repetition operator.
type Atom struct {
	Bytes      [256]bool
	Quantifier byte
}
