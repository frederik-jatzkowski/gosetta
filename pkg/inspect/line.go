package inspect

import (
	"slices"
	"unicode/utf8"
)

// maxLine is the number of characters that fit on a line.
const maxLine = 120

// part is a piece of text in a line.
type part struct {
	Text     string
	Class    string // label, type, text or empty
	Change   string
	Title    string // name of the field, and the position if there is a link
	Mark     string // link that selects the source of the node
	Selected bool
}

// rowRef is a node that has its own row below another one.
type rowRef struct {
	*diffNode
	label string // empty if the name of the field is not shown
	path  []int  // child numbers that lead to it
}

// lineBuilder writes the line of a node. Its methods return false as soon as the
// line gets too long.
type lineBuilder struct {
	treePrinter
	parts []part
	width int
}

// line returns the line of a node and the rows below it. A node that is too
// long keeps as many of its first fields on the line as possible.
func (p treePrinter) line(d *diffNode) ([]part, []rowRef) {
	b := lineBuilder{treePrinter: p}
	if d.size <= maxLine && b.whole(d, "") { // every node needs a character
		return b.parts, nil
	}
	b = lineBuilder{treePrinter: p}
	rows := p.fields(rowRef{diffNode: d})
	switch d.kind {
	case scalar:
		b.scalar(d, "")
		return b.parts, nil
	case list, table:
		return []part{{Text: count(len(d.node.children)), Class: "text"}}, rows
	}
	b.add(b.typePart(d, ""))
	for i, row := range rows {
		before := b
		if !b.field(row, part{Text: " "}) {
			return before.parts, rows[i:]
		}
	}
	return b.parts, nil
}

// fields returns the children of a node. The name of a field is shown next to
// one of the same type, and if the field has changed.
func (p treePrinter) fields(d rowRef) []rowRef {
	rows := make([]rowRef, len(d.children))
	for i, c := range d.children {
		rows[i] = rowRef{diffNode: c, path: append(slices.Clone(d.path), i)}
		changed := d.change == within && c.change != same && c.change != within
		if d.kind != record || p.showNames || c.named || changed {
			rows[i].label = c.label
		}
	}
	return rows
}

func (b *lineBuilder) add(p part) bool {
	b.width += utf8.RuneCountInString(p.Text)
	b.parts = append(slices.Clip(b.parts), p)
	return b.width <= maxLine
}

// whole writes a complete node. The title is the name of the field, or empty for
// the first node of a line. Other records with fields get parentheses.
func (b *lineBuilder) whole(d *diffNode, title string) bool {
	plain := func(text string) bool { return b.add(part{Text: text, Change: ownChange(d), Title: title}) }
	opening, closing, space := "", "", ""
	switch {
	case d.kind == scalar:
		return b.scalar(d, title)
	case d.kind == list:
		opening, closing = "[", "]"
	case d.kind == table:
		opening, closing = "{", "}"
	case title != "" && len(d.children) != 0:
		opening, closing = "(", ")"
	}
	if opening != "" && !plain(opening) {
		return false
	}
	if d.kind == record {
		space = " "
		if !b.add(b.typePart(d, title)) {
			return false
		}
	}
	for _, row := range b.fields(rowRef{diffNode: d}) {
		switch d.kind {
		case list:
			row.label = "" // the position in the list
		case table:
			row.label += ":"
		}
		if !b.field(row, part{Text: space, Change: ownChange(d)}) {
			return false
		}
		space = " "
	}
	return closing == "" || plain(closing)
}

// field writes a child of a node after a space.
func (b *lineBuilder) field(row rowRef, space part) bool {
	if space.Text != "" {
		b.add(space)
	}
	if row.label != "" {
		b.add(part{Text: row.label + " ", Class: "label", Change: ownChange(row.diffNode)})
	}
	return b.whole(row.diffNode, row.node.label)
}

// ownChange returns the change of a node, but not of something below it.
func ownChange(d *diffNode) string {
	if d.change == within {
		return ""
	}
	return changeNames[d.change]
}

func (b *lineBuilder) scalar(d *diffNode, title string) bool {
	change := changeNames[d.change]
	if d.change == modified && !b.add(part{Text: shorten(d.before) + " → ", Class: "before", Change: change, Title: title}) {
		return false
	}
	return b.add(part{Text: shorten(d.text), Class: "text", Change: change, Title: title})
}

// typePart returns the name of a record. Except for the first node of a line,
// whose position is at the end, it is the link to the source.
func (b *lineBuilder) typePart(d *diffNode, title string) part {
	p := part{Text: d.typ, Class: "type", Change: ownChange(d), Title: title}
	if p.Text == "" {
		p.Text = "struct"
	}
	if title != "" && d.span != nil {
		p.Title += ", " + b.position(d.span)
		p.Mark = b.markLink(d.span)
		p.Selected = b.isSelected(d)
	}
	return p
}
