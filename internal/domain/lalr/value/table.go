package lalrvalue

// Table encodes accept as -1, shifts as target+1, and reductions as -rule-2.
type Table struct {
	Actions [][]int
	Gotos   [][]int
}
