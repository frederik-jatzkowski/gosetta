package lalrvalue

// Rule is a numbered context-free production in source order.
type Rule struct {
	Left  int
	Right []int
}
