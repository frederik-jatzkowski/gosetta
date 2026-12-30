package syntaxgenvalue

import (
	"fmt"
	"strings"
)

// Trailing states whether a list may or must end with its delimiter.
type Trailing int

const (
	NoTrailing Trailing = iota
	AllowTrailing
	RequireTrailing
)

// Repetition is a helper symbol for a list of one sort or an optional sort.
// Productions refer to it by name. It is not an AST sort.
type Repetition struct {
	Element   string
	Optional  bool
	NonEmpty  bool
	Delimiter []string
	Trailing  Trailing
}

// Name identifies equal repetitions, which share their parser rules. Separate
// rules would conflict in productions with a common prefix.
func (r Repetition) Name() string {
	if r.Optional {
		return "optional " + r.Element
	}
	name := "list of " + r.described()
	if r.NonEmpty {
		name = "non-empty " + name
	}
	if r.Trailing == AllowTrailing {
		name += " with optional trailing delimiter"
	}
	return name
}

// ItemsName identifies the non-empty sequence that a list is built from.
func (r Repetition) ItemsName() string { return "elements of " + r.described() }

func (r Repetition) described() string {
	switch {
	case len(r.Delimiter) == 0:
		return r.Element
	case r.Trailing == RequireTrailing:
		return r.Element + " terminated by " + strings.Join(r.Delimiter, " ")
	default:
		return r.Element + " delimited by " + strings.Join(r.Delimiter, " ")
	}
}

func (r Repetition) Validate() error {
	if r.Element == "" {
		return fmt.Errorf("list or optional part requires a sort")
	}
	if len(r.Delimiter) == 0 && r.Trailing != NoTrailing {
		return fmt.Errorf("trailing delimiter requires a delimiter")
	}
	return nil
}

// HelperKind names the value that a helper rule builds.
type HelperKind int

const (
	EmptyList  HelperKind = iota
	FirstItem             // starts a reversed list with the element at Position
	NextItem              // prepends the element at Position to the reversed list
	FinishList            // restores the source order
	NoPart
	SomePart
)

// Helper describes the reduction of a rule that expands a repetition.
type Helper struct {
	Kind     HelperKind
	Element  string
	Position int
}
