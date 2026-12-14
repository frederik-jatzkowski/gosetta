package lexgenvalue

// NFAState can advance to the next state on a byte match, repeat itself on
// that match, or advance without consuming any input.
type NFAState struct {
	Bytes    [256]bool
	Repeat   bool
	Optional bool
	Accept   int
}
