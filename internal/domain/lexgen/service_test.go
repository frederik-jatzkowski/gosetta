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
		{Name: "Number", Pattern: `0b[01]+|0x[0-9a-f]+|[0-9]+`},
		{Name: "Bar", Pattern: `=\||[|]>|<`},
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
		{"0b102", 4, 4},
		{"0xfg", 4, 3},
		{"0042 ", 4, 4},
		{"0x", 4, 1},
		{"0b2", 4, 1},
		{"=|", 5, 2},
		{"|>", 5, 2},
		{"<|", 5, 1},
		{"=", 0, 0},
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
		{"[^]", "non-empty"},
		{"[^a", "unclosed"},
		{"[^z-a]", "descending range"},
		{"[a^]", "unsupported"},
		{"[^a]*", "empty input"},
		{"[]", "non-empty"},
		{"[a", "unclosed"},
		{"a**", "unsupported"},
		{"a||b", "pattern byte 2: empty alternative"},
		{"|a", "pattern byte 0: empty alternative"},
		{"a|", "pattern byte 1: empty alternative"},
		{"a|b*", "empty input"},
		{"a|*", "unsupported"},
		{`\`, "incomplete escape"},
	} {
		_, err := (Service{}).Compile([]lexgenvalue.Rule{{Name: "Example", Pattern: test.pattern}})
		if err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("%q error = %v, want %q", test.pattern, err, test.message)
		}
	}
}

func TestCompileNegatedClasses(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		end     int
	}{
		{`[^a-c]+`, "\x00A\x80\xffb", 4},
		{`[^a-c]+`, "cA", 0},
		{`[^\^]+`, "a^b", 1},
		{`[\^]+`, "^^a", 2},
		{`x[^a]?z`, "xyz", 3},
		{`x[^a]?z`, "xz", 2},
		{`x[^a]?z`, "xaz", 0},
		{`//[^\r\n]*`, "//π\r\n", 4},
		{`//[^\r\n]*`, "//\n", 2},
	}
	for _, tt := range tests {
		states, err := (Service{}).Compile([]lexgenvalue.Rule{{Name: "Example", Pattern: tt.pattern}})
		if err != nil {
			t.Fatal(err)
		}
		state, end := 1, 0
		for i := 0; i < len(tt.input); i++ {
			state = states[state].Next[tt.input[i]]
			if state == 0 {
				break
			}
			if states[state].Accept != 0 {
				end = i + 1
			}
		}
		if end != tt.end {
			t.Errorf("%s matched %q through byte %d, want %d", tt.pattern, tt.input, end, tt.end)
		}
	}
}
