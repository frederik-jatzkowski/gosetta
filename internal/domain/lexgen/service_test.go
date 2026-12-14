package lexgen

import (
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/domain/lexgen/value"
)

func TestCompileTokenPatterns(t *testing.T) {
	states, err := (Service{}).Compile([]lexgenvalue.Rule{
		{Name: "OptionalAndRepeat", Pattern: `x?[a-c]+z*`},
		{Name: "Literal", Pattern: `x?[a-c]+z*`, Literal: true},
		{Name: "EscapedDash", Pattern: `[a\-]+`},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		input string
		rule  int
		end   int
	}{
		{"xaabzz?", 1, 6},
		{"b!", 1, 1},
		{"x?[a-c]+z*", 2, 10},
		{"aa--!", 3, 4},
		{"a!", 1, 1},
		{"x", 0, 0},
	} {
		state := 1
		accept, end := 0, 0
		for offset := 0; offset < len(test.input); offset++ {
			state = states[state].Next[test.input[offset]]
			if state == 0 {
				break
			}
			if states[state].Accept != 0 {
				accept = states[state].Accept
				end = offset + 1
			}
		}
		if accept != test.rule || end != test.end {
			t.Errorf("%q matched rule %d through byte %d, want rule %d through byte %d", test.input, accept, end, test.rule, test.end)
		}
	}
}

func TestCompileRejectsInvalidRules(t *testing.T) {
	for _, test := range []struct {
		pattern string
		message string
	}{
		{"", "empty input"},
		{"x?[a-c]*", "empty input"},
		{"[z-a]", "descending range"},
		{"[^a]", "unsupported"},
		{"[]", "non-empty"},
		{"[a", "unclosed"},
		{"a**", "unsupported"},
		{"a|b", "unsupported"},
		{`\`, "incomplete escape"},
	} {
		_, err := (Service{}).Compile([]lexgenvalue.Rule{{Name: "Example", Pattern: test.pattern}})
		if err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("%q error = %v, want %q", test.pattern, err, test.message)
		}
	}
}
