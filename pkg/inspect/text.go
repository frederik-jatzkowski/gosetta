package inspect

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// The text output is made for grep. Except for the list of steps, each line has
// the form
//
//	11 core/addressed added Code[1].Address=1 in Literal @3:3
//
// with the number and name of the step, an event, the path of a node, its
// contents, and the position of the closest node that has one. The events are
// result, index, input, added, removed, changed, unchanged, error and panic.

// WriteSteps waits for the end of the compilation and lists its steps, followed
// by the errors.
func (r *Recording) WriteSteps(w io.Writer) error {
	r.Wait()
	out := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(out, "STEP\tRESULT\tTIME\tNAME")
	rows := r.rows()
	for _, row := range rows {
		fmt.Fprintf(out, "%d\t%s\t%s\t%s%s (%s)\n", row.Number, row.Summary, row.Duration, strings.Repeat("  ", row.Depth), row.Name, row.Kind)
	}
	if err := out.Flush(); err != nil {
		return err
	}
	lines := bufio.NewWriter(w)
	for i, s := range r.steps {
		if s.status == failed || s.status == panicked {
			r.lines(lines, rows[i]).errors(s)
		}
	}
	return lines.Flush()
}

// WriteStep waits for the end of the compilation and writes the full result of
// a step. Steps count from 1. A step without a result shows its input.
func (r *Recording) WriteStep(w io.Writer, step int) error {
	return r.write(w, step, lineWriter.result)
}

// WriteDiff waits for the end of the compilation and writes what a step added,
// removed or changed. If its result has another type than its input, it writes
// the full result.
func (r *Recording) WriteDiff(w io.Writer, step int) error {
	return r.write(w, step, lineWriter.changes)
}

// WriteTrace waits for the end of the compilation and writes what each pass did,
// like WriteDiff. It leaves out pipelines, since they only repeat their passes.
func (r *Recording) WriteTrace(w io.Writer) error {
	r.Wait()
	out := bufio.NewWriter(w)
	rows := r.rows()
	for i, s := range r.steps {
		// A pipeline can also panic by itself, for example in a settings function.
		if len(s.children) != 0 && s.status != panicked || s.status == skipped {
			continue
		}
		r.lines(out, rows[i]).changes(s, s.view())
	}
	return out.Flush()
}

func (r *Recording) write(w io.Writer, number int, write func(lineWriter, *step, *view)) error {
	r.Wait()
	s, v, err := r.view(number)
	if err != nil {
		return err
	}
	out := bufio.NewWriter(w)
	write(r.lines(out, r.rows()[number-1]), s, v)
	return out.Flush()
}

func (r *Recording) lines(out *bufio.Writer, row row) lineWriter {
	return lineWriter{r, out, fmt.Sprintf("%d %s", row.Number, row.Name)}
}

// lineWriter writes the lines of one step.
type lineWriter struct {
	*Recording
	out    *bufio.Writer
	prefix string
}

func (l lineWriter) line(event, text string, position *span) {
	fmt.Fprintf(l.out, "%s %s", l.prefix, event)
	if text != "" {
		l.out.WriteString(" " + strings.NewReplacer("\r", `\r`, "\n", `\n`).Replace(text))
	}
	if position != nil {
		l.out.WriteString(" @" + l.position(position))
	}
	l.out.WriteByte('\n')
}

func (l lineWriter) errors(s *step) {
	for _, m := range l.messages(s) {
		l.line("error", m.Text, m.span)
	}
	if s.status == panicked {
		for line := range strings.Lines(l.crash) {
			if line = strings.TrimSpace(line); line != "" {
				l.line("panic", line, nil)
			}
		}
	}
}

func (l lineWriter) result(s *step, v *view) {
	l.errors(s)
	if v.value == nil {
		l.node("input", "", v.input, nil)
		return
	}
	l.node("result", "", v.value, nil)
	if v.index != nil {
		l.node("index", "", v.index, nil)
	}
}

func (l lineWriter) changes(s *step, v *view) {
	switch {
	case v.diff == nil:
		l.result(s, v)
		return
	case v.diff.change == same:
		l.line("unchanged", "", nil)
	default:
		l.diff("", v.diff, nil)
	}
	if v.index != nil {
		l.node("index", "", v.index, nil)
	}
}

// node writes a line for a node, which includes its scalar fields, and lines for
// the nodes below it.
func (l lineWriter) node(event, path string, n *node, position *span) {
	if n.span != nil {
		position = n.span
	}
	text := pathText(path)
	switch n.kind {
	case scalar:
		text += "=" + n.text
	case list, table:
		text += " " + count(len(n.children))
	case record:
		text += " " + n.typ
		for _, child := range n.children {
			if child.kind == scalar {
				text += " " + child.label + "=" + child.text
			}
		}
	}
	l.line(event, text, position)
	for _, child := range n.children {
		if n.kind != record || child.kind != scalar {
			l.node(event, childPath(path, n, child), child, position)
		}
	}
}

func (l lineWriter) diff(path string, d *diffNode, position *span) {
	if d.span != nil {
		position = d.span
	}
	for _, child := range d.children {
		below := childPath(path, d.node, child.node)
		owner := ""
		if d.kind == record {
			owner = " in " + d.typ
		}
		switch child.change {
		case within:
			l.diff(below, child, position)
		case modified:
			l.line("changed", below+"="+child.text+" was "+child.before+owner, position)
		case added, removed:
			if child.kind == scalar {
				l.line(changeNames[child.change], below+"="+child.text+owner, position)
			} else {
				l.node(changeNames[child.change], below, child.node, position)
			}
		}
	}
	if d.change == modified {
		l.line("changed", pathText(path)+"="+d.text+" was "+d.before, position)
	}
}

// pathText returns the path of a node. The root is a dot.
func pathText(path string) string {
	if path == "" {
		return "."
	}
	return path
}

func childPath(path string, parent, child *node) string {
	if parent.kind != record {
		return path + "[" + child.label + "]"
	}
	if path == "" {
		return child.label
	}
	return path + "." + child.label
}

func count(items int) string {
	switch items {
	case 0:
		return "empty"
	case 1:
		return "1 item"
	}
	return fmt.Sprintf("%d items", items)
}
