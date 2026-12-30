package lexgen

import (
	"fmt"

	"github.com/frederik-jatzkowski/gosetta/internal/domain/lexgen/value"
)

// parse returns the atoms of each alternative.
func parse(rule lexgenvalue.Rule) ([][]lexgenvalue.Atom, error) {
	var alternatives [][]lexgenvalue.Atom
	var atoms []lexgenvalue.Atom
	for remaining := rule.Pattern; remaining != ""; {
		if !rule.Literal && remaining[0] == '|' {
			if len(atoms) == 0 || len(remaining) == 1 {
				return nil, fmt.Errorf("pattern byte %d: empty alternative", len(rule.Pattern)-len(remaining))
			}
			alternatives, atoms = append(alternatives, atoms), nil
			remaining = remaining[1:]
			continue
		}
		var atom lexgenvalue.Atom
		if rule.Literal {
			atom.Bytes[remaining[0]] = true
			remaining = remaining[1:]
		} else {
			var err error
			atom.Bytes, remaining, err = parseAtom(remaining)
			if err != nil {
				offset := len(rule.Pattern) - len(remaining)
				return nil, fmt.Errorf("pattern byte %d: %w", offset, err)
			}
			if remaining != "" && isQuantifier(remaining[0]) {
				atom.Quantifier = remaining[0]
				remaining = remaining[1:]
			}
		}
		atoms = append(atoms, atom)
	}
	return append(alternatives, atoms), nil
}

func isQuantifier(char byte) bool {
	return char == '?' || char == '*' || char == '+'
}

func parseAtom(input string) ([256]bool, string, error) {
	if input[0] == '[' {
		return parseClass(input)
	}
	var mask [256]bool
	char, rest, err := readPatternByte(input, false)
	if err != nil {
		return mask, rest, err
	}
	mask[char] = true
	return mask, rest, nil
}

func parseClass(input string) ([256]bool, string, error) {
	var mask [256]bool
	remaining := input[1:]
	negated := len(remaining) > 0 && remaining[0] == '^'
	if negated {
		remaining = remaining[1:]
	}
	if remaining == "" || remaining[0] == ']' {
		return mask, input, fmt.Errorf("expected a non-empty character class")
	}
	for remaining != "" && remaining[0] != ']' {
		first, rest, err := readPatternByte(remaining, true)
		if err != nil {
			return mask, remaining, err
		}
		last := first
		if len(rest) > 1 && rest[0] == '-' && rest[1] != ']' {
			last, rest, err = readPatternByte(rest[1:], true)
			if err != nil {
				return mask, remaining, err
			}
			if first > last {
				return mask, remaining, fmt.Errorf("descending range %q-%q", first, last)
			}
		}
		for char := int(first); char <= int(last); char++ {
			mask[char] = true
		}
		remaining = rest
	}
	if remaining == "" {
		return mask, input, fmt.Errorf("unclosed character class")
	}
	if negated {
		for i := range mask {
			mask[i] = !mask[i]
		}
	}
	return mask, remaining[1:], nil
}

func readPatternByte(input string, inClass bool) (byte, string, error) {
	if input[0] == '\\' {
		if len(input) < 2 {
			return 0, input, fmt.Errorf("incomplete escape")
		}
		char := input[1]
		switch char {
		case 'n':
			char = '\n'
		case 'r':
			char = '\r'
		case 't':
			char = '\t'
		case '\\', '[', ']', '-', '+', '*', '?', '.', '(', ')', '{', '}', '|', '^', '$':
		default:
			return 0, input, fmt.Errorf("unsupported escape %q", input[:2])
		}
		return char, input[2:], nil
	}
	char := input[0]
	if char >= 128 || char == '[' || char == ']' || char == '^' ||
		(!inClass && (isQuantifier(char) || char == '.' || char == '(' || char == ')' ||
			char == '{' || char == '}' || char == '|' || char == '$')) {
		return 0, input, fmt.Errorf("unsupported pattern byte %q", char)
	}
	return char, input[1:], nil
}
