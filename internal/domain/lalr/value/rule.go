package lalrvalue

// Rule is a numbered context-free production in source order.
type Rule struct {
	Left  int
	Right []int
	// Neutral rules take no part in precedence, so their conflicts are reported.
	Neutral bool
}
