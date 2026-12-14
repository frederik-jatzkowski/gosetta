package lalr

import (
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/domain/lalr/value"
)

// S -> L = R | R; L -> * R | id; R -> L. An SLR construction conflicts
// on "=" because FOLLOW(R) is too broad. LALR propagates the narrower lookahead.
func TestLALRLookahead(t *testing.T) {
	g := lalrvalue.Grammar{Terminals: 4, Names: []string{"EOF", "=", "*", "id", "S", "L", "R"}, Start: 4,
		Rules: []lalrvalue.Rule{
			{Left: 4, Right: []int{5, 1, 6}},
			{Left: 4, Right: []int{6}},
			{Left: 5, Right: []int{2, 6}},
			{Left: 5, Right: []int{3}},
			{Left: 6, Right: []int{5}},
		},
	}
	table, err := (Service{}).Compile(g)
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range [][]int{{3}, {3, 1, 3}, {2, 3, 1, 2, 3}} {
		if !accepts(g, table, source) {
			t.Errorf("rejected %v", source)
		}
	}
	if accepts(g, table, []int{3, 1, 3, 1, 3}) {
		t.Error("accepted a second assignment")
	}
}

// The canonical LR(1) states for this grammar have distinct lookaheads, but
// merging their common LR(0) cores produces a reduce/reduce conflict.
func TestReportsConflictFromMergedCores(t *testing.T) {
	g := lalrvalue.Grammar{Terminals: 6, Names: []string{"EOF", "a", "b", "c", "d", "e", "S", "A", "B"}, Start: 6,
		Rules: []lalrvalue.Rule{
			{Left: 6, Right: []int{1, 7, 4}},
			{Left: 6, Right: []int{2, 7, 5}},
			{Left: 6, Right: []int{1, 8, 5}},
			{Left: 6, Right: []int{2, 8, 4}},
			{Left: 7, Right: []int{3}},
			{Left: 8, Right: []int{3}},
		},
	}
	if _, err := (Service{}).Compile(g); err == nil || !strings.Contains(err.Error(), "reduce/reduce") {
		t.Fatalf("expected LALR conflict, got %v", err)
	}
}

func TestRejectsUnresolvedShiftReduce(t *testing.T) {
	g := lalrvalue.Grammar{Terminals: 3, Names: []string{"EOF", "id", "+", "Expr"}, Start: 3,
		Rules: []lalrvalue.Rule{
			{Left: 3, Right: []int{1}},
			{Left: 3, Right: []int{3, 2, 3}},
		},
	}
	if _, err := (Service{}).Compile(g); err == nil || !strings.Contains(err.Error(), "shift/reduce") {
		t.Fatalf("expected conflict without precedence, got %v", err)
	}
}

func TestAssociativity(t *testing.T) {
	g := lalrvalue.Grammar{
		Terminals: 3, Names: []string{"EOF", "id", "+", "Expr"}, Start: 3,
		Rules: []lalrvalue.Rule{{Left: 3, Right: []int{1}}, {Left: 3, Right: []int{3, 2, 3}}},
	}
	for _, test := range []struct {
		right bool
		want  string
	}{
		{false, "((a+b)+c)"},
		{true, "(a+(b+c))"},
	} {
		g.Precedence = map[int]lalrvalue.Precedence{2: {Level: 1, Right: test.right}}
		table, err := (Service{}).Compile(g)
		if err != nil {
			t.Fatal(err)
		}
		stack := []int{0}
		names := []string{"a", "+", "b", "+", "c"}
		input := []int{1, 2, 1, 2, 1, 0}
		var values []string
		for cursor := 0; ; {
			action := table.Actions[stack[len(stack)-1]][input[cursor]]
			if action == -1 {
				break
			}
			if action == 0 {
				t.Fatal("parser rejected a+b+c")
			}
			if action > 0 {
				stack = append(stack, action-1)
				values = append(values, names[cursor])
				cursor++
				continue
			}
			rule := g.Rules[-action-2]
			base := len(values) - len(rule.Right)
			if len(rule.Right) == 3 {
				values = append(values[:base], "("+values[base]+"+"+values[base+2]+")")
			}
			stack = append(stack[:base+1], table.Gotos[stack[base]][rule.Left-g.Terminals]-1)
		}
		if len(values) != 1 || values[0] != test.want {
			t.Errorf("right associative = %v produced %v, want %s", test.right, values, test.want)
		}
	}
}

func accepts(g lalrvalue.Grammar, table lalrvalue.Table, source []int) bool {
	stack := []int{0}
	for cursor := 0; ; {
		input := 0
		if cursor < len(source) {
			input = source[cursor]
		}
		action := table.Actions[stack[len(stack)-1]][input]
		switch {
		case action == 0:
			return false
		case action == -1:
			return true
		case action > 0:
			stack = append(stack, action-1)
			cursor++
		default:
			rule := g.Rules[-action-2]
			stack = stack[:len(stack)-len(rule.Right)]
			stack = append(stack, table.Gotos[stack[len(stack)-1]][rule.Left-g.Terminals]-1)
		}
	}
}
