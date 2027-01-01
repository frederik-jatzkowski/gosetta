package inspect

import (
	"bytes"
	"fmt"
	"reflect"
	"runtime/debug"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

type status int

const (
	running status = iota
	done
	skipped
	failed
	panicked
	aborted // a step inside failed
)

func (s status) String() string {
	return [...]string{"running", "done", "skipped", "failed", "panic", "aborted"}[s]
}

// step is a pass or pipeline that ran.
type step struct {
	stage                            Stage
	depth                            int
	children                         []*step
	status                           status
	input, value, index, diagnostics any
	start                            time.Time
	duration                         time.Duration
	compared                         bool
	changes                          int // number of changes, valid if compared is set
}

// Recording holds the results of all steps of a compilation. Its methods are
// safe for concurrent use.
type Recording struct {
	name     string
	finished chan struct{}

	mu     sync.Mutex
	source []byte
	steps  []*step
	open   []*step
	crash  string
	viewed map[int]*view
}

// Record runs compile in the background and collects its events. It also
// records a panic. The name is a title, usually the path of the source file.
func Record(name string, compile func(Observer)) *Recording {
	r := &Recording{name: name, finished: make(chan struct{})}
	go func() {
		defer close(r.finished)
		defer func() {
			if value := recover(); value != nil {
				r.panicked(fmt.Sprintf("panic: %v\n\n%s", value, debug.Stack()))
			}
		}()
		compile(r.observe)
	}()
	return r
}

// Wait returns when the compilation has ended.
func (r *Recording) Wait() { <-r.finished }

func (r *Recording) observe(event Event) {
	now := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()
	if event.Kind == Started {
		s := &step{stage: event.Stage, depth: len(r.open), input: event.Input}
		if len(r.steps) == 0 {
			if source, ok := event.Input.(lean.ByteArray); ok {
				r.source = source.ToBytes()
			}
		}
		if len(r.open) != 0 {
			parent := r.open[len(r.open)-1]
			parent.children = append(parent.children, s)
		}
		r.steps, r.open = append(r.steps, s), append(r.open, s)
		s.start = time.Now()
		return
	}
	if len(r.open) == 0 {
		return
	}
	s := r.open[len(r.open)-1]
	if event.Kind == Skipped {
		s.status = skipped
		return
	}
	r.open = r.open[:len(r.open)-1]
	s.duration = now.Sub(s.start)
	s.value, s.index, s.diagnostics = event.Value, event.Index, event.Diagnostics
	switch {
	case event.Kind == Finished && s.status != skipped:
		s.status = done
	case event.Kind == Failed:
		s.status = failed
		for _, child := range s.children {
			if child.status == failed || child.status == aborted {
				s.status = aborted
			}
		}
	}
}

func (r *Recording) panicked(message string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.crash = message
	for i, s := range r.open {
		s.duration = time.Since(s.start)
		s.status = aborted
		if i == len(r.open)-1 {
			s.status = panicked
		}
	}
	r.open = nil
}

func (r *Recording) isFinished() bool {
	select {
	case <-r.finished:
		return true
	default:
		return false
	}
}

// keepsSchema reports whether the input and the result are versions of one tree.
func (s *step) keepsSchema() bool {
	switch s.stage.Kind {
	case "attributes", "validation", "transform", "optional pipeline", "fixed point", "round":
		return true
	case "pipeline":
		for _, child := range s.children {
			switch child.stage.Kind {
			case "definitions", "graph projection", "graph analysis", "analysis pipeline":
				// These publish side results.
			default:
				if !child.keepsSchema() {
					return false
				}
			}
		}
		return true
	}
	return false
}

// view holds what a step shows.
type view struct {
	input, value, index *node
	diff                *diffNode // nil if input and result cannot be compared
}

// view returns the trees of a step, numbered from 1. It keeps the last few.
func (r *Recording) view(number int) (*step, *view, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if number < 1 || number > len(r.steps) {
		return nil, nil, fmt.Errorf("there is no step %d, the last one is %d", number, len(r.steps))
	}
	s := r.steps[number-1]
	if v := r.viewed[number]; v != nil {
		return s, v, nil
	}
	v := s.view()
	if s.status != running {
		if len(r.viewed) >= 4 || r.viewed == nil {
			r.viewed = map[int]*view{}
		}
		r.viewed[number] = v
	}
	return s, v, nil
}

func (s *step) view() *view {
	v := &view{input: newNode("", s.input)}
	if s.value != nil {
		v.value = newNode("", s.value)
		if s.index != nil {
			v.index = newNode("", s.index)
		}
		if s.keepsSchema() && alike(v.input, v.value) {
			v.diff = diffNodes(v.input, v.value)
		}
	}
	return v
}

// summary describes the outcome of a step in a few words.
func (s *step) summary() string {
	if s.status != done || s.value == nil {
		return s.status.String()
	}
	if !s.keepsSchema() {
		return "new " + typeName(reflect.TypeOf(s.value))
	}
	if !s.compared {
		s.compared = true
		s.changes = countChanges(pair(newNode("", s.input), newNode("", s.value)))
	}
	if s.changes != 0 {
		return "changed"
	}
	return "unchanged"
}

// countChanges counts a changed value and an added or removed subtree once.
func countChanges(nodes []*diffNode) int {
	total := 0
	for _, d := range nodes {
		switch d.change {
		case same:
		case within:
			total += countChanges(d.children)
		default:
			total++
		}
	}
	return total
}

func typeName(typ reflect.Type) string {
	name, _, _ := strings.Cut(typ.Name(), "[")
	return name
}

// row is a line in the list of steps.
type row struct {
	Number   int
	Depth    int
	Name     string
	Short    string // name without the path of the closest enclosing step
	Kind     string
	Summary  string
	Changes  int
	Duration string
}

func (r *Recording) rows() []row {
	r.mu.Lock()
	defer r.mu.Unlock()
	prefix := r.commonPrefix()
	rows := make([]row, len(r.steps))
	var open []int // steps that enclose the current one
	for i, s := range r.steps {
		duration := s.duration
		if s.status == running {
			duration = time.Since(s.start)
		}
		name := strings.TrimPrefix(s.stage.Package, prefix)
		open = open[:s.depth]
		short := name
		for j := len(open) - 1; j >= 0; j-- {
			outer := rows[open[j]]
			if name == outer.Name {
				short = outer.Short
				break
			}
			if rest, ok := strings.CutPrefix(name, outer.Name+"/"); ok {
				short = rest
				break
			}
		}
		open = append(open, i)
		rows[i] = row{
			Number: i + 1, Depth: s.depth, Name: name, Short: short, Kind: s.stage.Kind,
			Summary: s.summary(), Changes: s.changes, Duration: shortDuration(duration),
		}
	}
	return rows
}

// commonPrefix returns the directories that all packages share.
func (r *Recording) commonPrefix() string {
	var prefix []string
	for i, s := range r.steps {
		parts := strings.Split(s.stage.Package, "/")
		parts = parts[:len(parts)-1]
		if i == 0 {
			prefix = parts
		}
		for j := range prefix {
			if j >= len(parts) || prefix[j] != parts[j] {
				prefix = prefix[:j]
				break
			}
		}
	}
	if len(prefix) == 0 {
		return ""
	}
	return strings.Join(prefix, "/") + "/"
}

func shortDuration(duration time.Duration) string {
	switch {
	case duration < time.Millisecond:
		return duration.Round(time.Microsecond).String()
	case duration < time.Second:
		return duration.Round(100 * time.Microsecond).String()
	}
	return duration.Round(10 * time.Millisecond).String()
}

// message is a diagnostic of a failed step.
type message struct {
	Position string // line and column, or empty
	Text     string
	span     *span
}

func (r *Recording) messages(s *step) []message {
	if s.diagnostics == nil {
		return nil
	}
	list := reflect.ValueOf(s.diagnostics)
	if leanType(list.Type()) != "List" {
		return nil
	}
	values := call(list, "ToSlice")
	var messages []message
	for i := range values.Len() {
		value := values.Index(i)
		found, _ := spanOf(value.FieldByName("Span"))
		messages = append(messages, message{
			Position: r.position(found),
			Text:     value.FieldByName("Stage").String() + ": " + value.FieldByName("Message").String(),
			span:     found,
		})
	}
	return messages
}

// position returns the line and column of a span. Without source it returns
// the byte offsets.
func (r *Recording) position(s *span) string {
	if s == nil {
		return ""
	}
	if r.source == nil {
		return fmt.Sprintf("bytes:%d-%d", s.start, s.end)
	}
	line, column := r.lineOf(s.start)
	return fmt.Sprintf("%d:%d", line, column)
}

// lineOf counts lines and columns from 1.
func (r *Recording) lineOf(offset uint) (line, column int) {
	before := r.source[:min(offset, uint(len(r.source)))]
	return bytes.Count(before, []byte("\n")) + 1, utf8.RuneCount(before[bytes.LastIndexByte(before, '\n')+1:]) + 1
}
