package lexgenvalue

// State represents one deterministic scanner state. Zero denotes a dead
// transition or no accepting rule; accepting rules are numbered from one.
type State struct {
	Next   [256]int
	Accept int
}
