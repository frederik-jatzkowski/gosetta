package inspect

import (
	"bytes"
	"cmp"
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed page.html style.css script.js
var assets embed.FS

var page = template.Must(template.ParseFS(assets, "page.html"))

// Serve shows the recording as a web page until ctx ends. It can start before
// the compilation has ended. The address has the form host:port.
//
// The page contains the source and has no login. On an address other than
// localhost, everyone in the network can read it.
func (r *Recording) Serve(ctx context.Context, address string) error {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", address)
	if err != nil {
		return err
	}
	local := listener.Addr().(*net.TCPAddr).IP.IsLoopback()
	server := &http.Server{Handler: r.handler(local), ReadHeaderTimeout: 10 * time.Second}
	fmt.Fprintf(os.Stderr, "Inspecting %s at http://%s\n", r.name, listener.Addr())
	if !local {
		fmt.Fprintln(os.Stderr, "Warning: everyone who can reach this address can read the source code.")
	}
	stop := context.AfterFunc(ctx, func() { server.Close() })
	defer stop()
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (r *Recording) handler(local bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, request *http.Request) {
		http.Redirect(w, request, fmt.Sprintf("/steps/%d", r.firstStep()), http.StatusFound)
	})
	mux.HandleFunc("GET /steps/{number}", r.servePage)
	files := http.FileServerFS(assets)
	mux.Handle("GET /style.css", files)
	mux.Handle("GET /script.js", files)
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		// Another website could point its own name at this computer.
		if local && !isLocalHost(request.Host) {
			http.Error(w, "this page is only available on localhost", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src data:; style-src 'self'; script-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, request)
	})
}

func isLocalHost(host string) bool {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

// firstStep returns the step that failed, or the first one.
func (r *Recording) firstStep() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, s := range r.steps {
		if s.status == failed || s.status == panicked {
			return i + 1
		}
	}
	return 1
}

// Limits of what one page shows.
const (
	maxItems = 100 // children of one node
	maxRows  = 600
	openSize = 400 // nodes of a subtree that starts open
	maxLines = 400
)

type pageData struct {
	Name           string
	Running        bool
	Steps          []stepLink
	Number         int
	Step           row
	Previous, Next string // links, empty if there is no such step
	Messages       []message
	Crash          string
	Views          []viewLink
	Names          viewLink // shows or hides the names of all fields
	Trees          []tree
	Selected       string // position of the selected source
	Clear          string // link that removes the selection
	Source         []sourceLine
	Before, After  string // links to more source lines
	HasSource      bool
}

type stepLink struct {
	row
	URL string
}

type viewLink struct {
	Name, URL string
	Current   bool
}

type tree struct {
	ID    string
	Title string
	URL   string     // link to the whole tree if only a part is shown
	Path  []viewLink // from the whole tree to the shown part
	Note  string     // says if nothing matches the selection exactly
	Node  *treeNode
	Same  bool
}

// treeNode is a row, with the rows below it.
type treeNode struct {
	Label          string
	Parts          []part
	Change         string
	Position, Mark string // position and link that selects the source
	Selected       bool
	Open           bool
	Children       []*treeNode
	More           string // link that shows hidden children
	MoreText       string
	Less           string // link to earlier items
}

type sourceLine struct {
	Number int
	Parts  []sourcePart
}

type sourcePart struct {
	Text   string
	URL    string // link that selects the smallest node around the text
	Marked bool
}

func (r *Recording) servePage(w http.ResponseWriter, request *http.Request) {
	number, err := strconv.Atoi(request.PathValue("number"))
	if err != nil {
		http.NotFound(w, request)
		return
	}
	finished := r.isFinished()
	rows := r.rows()
	if len(rows) == 0 && !finished {
		w.Header().Set("Refresh", "1")
		fmt.Fprintln(w, "The compilation is starting.")
		return
	}
	s, v, err := r.view(number)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	query := request.URL.Query()
	data := &pageData{
		Name: r.name, Running: !finished, Number: number, Step: rows[number-1],
		HasSource: r.source != nil,
	}
	r.mu.Lock()
	data.Messages = r.messages(s)
	if s.status == panicked {
		data.Crash = r.crash
	}
	r.mu.Unlock()

	mark := parseSpan(query.Get("mark"))
	l := linker{path: request.URL.Path, query: query}
	if mark != nil {
		data.Clear = l.with("mark", "")
	} else if len(data.Messages) != 0 {
		mark = data.Messages[0].span
	}
	data.Selected = r.position(mark)
	for _, row := range rows {
		data.Steps = append(data.Steps, stepLink{row, stepURL(row.Number, mark, query.Get("names"))})
	}
	if number > 1 {
		data.Previous = data.Steps[number-2].URL
	}
	if number < len(rows) {
		data.Next = data.Steps[number].URL
	}
	data.Names = viewLink{"show names", l.with("names", "1"), query.Get("names") != ""}
	if data.Names.Current {
		data.Names.Name, data.Names.URL = "hide names", l.with("names", "")
	}
	views := []string{"result", "input"}
	switch {
	case v.value == nil:
		views = []string{"input"}
	case v.diff != nil:
		views = []string{"changes", "result", "input"}
	default:
		views = []string{"both", "result", "input"}
	}
	current := views[0]
	for _, name := range views {
		if query.Get("view") == name {
			current = name
		}
	}
	for _, name := range views {
		data.Views = append(data.Views, viewLink{name, l.with("view", name, "tree", "", "node", "", "from", ""), name == current})
	}
	spans := map[span]bool{} // of the shown nodes
	show := func(id, title string, node *diffNode) {
		node.collectSpans(spans)
		data.Trees = append(data.Trees, r.tree(l, id, title, node, mark))
	}
	switch current {
	case "changes":
		show("changes", "Changes", v.diff)
	case "both":
		show("input", "Input", whole(v.input, same))
		show("result", "Result", whole(v.value, same))
	case "result":
		show("result", "Result", whole(v.value, same))
	case "input":
		show("input", "Input", whole(v.input, same))
	}
	if v.index != nil && current != "input" {
		show("index", "Index", whole(v.index, same))
	}

	if len(spans) == 0 {
		whole(v.input, same).collectSpans(spans)
	}
	r.sourceLines(data, l, mark, spans)

	var out bytes.Buffer
	if err := page.Execute(&out, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if data.Running {
		w.Header().Set("Refresh", "1")
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(out.Bytes())
}

// stepURL returns the link to a step, which keeps the selection.
func stepURL(number int, mark *span, names string) string {
	l := linker{path: fmt.Sprintf("/steps/%d", number)}
	return l.with("mark", markText(mark), "names", names)
}

func markText(s *span) string {
	if s == nil {
		return ""
	}
	return fmt.Sprintf("%d-%d", s.start, s.end)
}

// linker creates links to the current step with other parameters.
type linker struct {
	path  string
	query url.Values
}

// with replaces parameters, given as names and values. An empty value removes one.
func (l linker) with(pairs ...string) string {
	query := url.Values{}
	for name, values := range l.query {
		query[name] = values
	}
	for i := 0; i < len(pairs); i += 2 {
		query.Del(pairs[i])
		if pairs[i+1] != "" {
			query.Set(pairs[i], pairs[i+1])
		}
	}
	if len(query) == 0 {
		return l.path
	}
	return l.path + "?" + query.Encode()
}

// tree prepares the part of a tree that the parameters tree, node and from
// select. A node is a path of child numbers such as 0.12.
func (r *Recording) tree(l linker, id, title string, root *diffNode, mark *span) tree {
	t := tree{ID: id, Title: title, Same: id == "changes" && root.change == same}
	from, path := 0, ""
	if l.query.Get("tree") == id {
		if from, _ = strconv.Atoi(l.query.Get("from")); from < 0 {
			from = 0
		}
		for _, part := range strings.Split(l.query.Get("node"), ".") {
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(root.children) {
				break
			}
			root = root.children[i]
			path = join(path, i)
			t.Path = append(t.Path, viewLink{root.label, l.with("tree", id, "node", path, "from", ""), false})
		}
		if path != "" || from != 0 {
			t.URL = l.with("tree", "", "node", "", "from", "")
		}
		if path != "" {
			t.Path[len(t.Path)-1].Current = true
		}
	}
	selected := root.closest(mark)
	if mark != nil && id != "index" && root.kind != scalar {
		switch {
		case selected == nil:
			t.Note = "Nothing here comes from " + r.position(mark) + "."
		case *selected != *mark:
			t.Note = "Nothing here comes from exactly " + r.position(mark) + ". The closest node is highlighted."
		}
	}
	budget := maxRows
	p := treePrinter{r, l, id, l.query.Get("names") != "", selected, &budget}
	t.Node = p.node(rowRef{diffNode: root, label: root.label}, path, root.pathTo(selected), from, 0)
	return t
}

func (d *diffNode) collectSpans(spans map[span]bool) {
	if d.span != nil {
		spans[*d.span] = true
	}
	for _, child := range d.children {
		child.collectSpans(spans)
	}
}

// closest returns the mark if a node has this span, or else the smallest span
// around it. It returns nil if there is none.
func (d *diffNode) closest(mark *span) *span {
	if mark == nil {
		return nil
	}
	var best *span
	if s := d.span; s != nil && s.start <= mark.start && mark.end <= s.end {
		best = s
	}
	for _, child := range d.children {
		if s := child.closest(mark); s != nil && (best == nil || s.end-s.start < best.end-best.start) {
			best = s
		}
	}
	return best
}

// pathTo returns the child numbers that lead to the first node with a span, or
// nil if there is none or the node itself has it.
func (d *diffNode) pathTo(s *span) []int {
	path, _ := d.find(s)
	return path
}

func (d *diffNode) find(s *span) ([]int, bool) {
	if s == nil {
		return nil, false
	}
	if d.span != nil && *d.span == *s {
		return nil, true
	}
	for i, child := range d.children {
		if path, ok := child.find(s); ok {
			return append([]int{i}, path...), true
		}
	}
	return nil, false
}

func join(path string, i int) string {
	if path == "" {
		return strconv.Itoa(i)
	}
	return path + "." + strconv.Itoa(i)
}

func joinAll(path string, below []int) string {
	for _, i := range below {
		path = join(path, i)
	}
	return path
}

type treePrinter struct {
	*Recording
	linker
	id        string
	showNames bool  // show the names of all fields
	selected  *span // of the highlighted nodes
	budget    *int  // rows that are left
}

func (p treePrinter) isSelected(d *diffNode) bool {
	return p.selected != nil && d.span != nil && *d.span == *p.selected
}

// markLink returns the link that selects the source of a node.
func (p treePrinter) markLink(s *span) string {
	if p.source == nil {
		return ""
	}
	return p.with("mark", markText(s))
}

var changeNames = map[change]string{same: "", added: "added", removed: "removed", modified: "modified", within: "within"}

// node returns the row of a node, and the rows below it. The target is the path
// to the first selected node, if it is below.
func (p treePrinter) node(d rowRef, path string, target []int, from, depth int) *treeNode {
	*p.budget--
	n := &treeNode{Label: d.label, Change: changeNames[d.change], Selected: p.isSelected(d.diffNode)}
	if d.span != nil {
		n.Position, n.Mark = p.position(d.span), p.markLink(d.span)
	}
	var rows []rowRef
	n.Parts, rows = p.line(d.diffNode)
	below := path // node that the rows belong to
	if d.label == "" && len(n.Parts) != 0 {
		n.Parts[0].Title = d.node.label
	}
	// The entries of a list do not need another row if nothing else is left.
	if len(rows) == 1 && (rows[0].kind == list || rows[0].kind == table) {
		below = joinAll(path, rows[0].path)
		rows = p.fields(rows[0])
	}
	if len(rows) == 0 {
		return n
	}
	first := slices.IndexFunc(rows, func(row rowRef) bool { // leads to the first selected node
		return len(target) >= len(row.path) && slices.Equal(target[:len(row.path)], row.path)
	})
	link := func(from int) string {
		start := ""
		if from != 0 {
			start = strconv.Itoa(from)
		}
		return p.with("tree", p.id, "node", below, "from", start)
	}
	// Unchanged parts of a comparison stay closed.
	quiet := p.id == "changes" && d.change == same && depth != 0
	if first < 0 && (*p.budget <= 0 || quiet && d.size > openSize) {
		n.More, n.MoreText = link(0), "show "+count(len(rows))
		return n
	}
	n.Open = first >= 0 || n.Selected || d.change == within || !quiet && (depth < 2 || d.size <= openSize)
	from = min(from, len(rows)-1)
	if first >= 0 && from == 0 {
		from = first / maxItems * maxItems
	}
	if from > 0 {
		n.Less = link(max(from-maxItems, 0))
	}
	// Large nodes before the selected one must not use all rows.
	reserve := 0
	if first >= from {
		reserve = *p.budget / 2
		*p.budget -= reserve
	}
	for i, row := range rows[from:] {
		i += from
		var inner []int
		if i == first {
			*p.budget += reserve
			inner = target[len(row.path):]
		}
		if i == from+maxItems || *p.budget <= 0 && i > first {
			n.More, n.MoreText = link(i), fmt.Sprintf("%d more", len(rows)-i)
			break
		}
		n.Children = append(n.Children, p.node(row, joinAll(path, row.path), inner, 0, depth+1))
	}
	return n
}

func shorten(text string) string {
	const limit = 300
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return text
}

func parseSpan(text string) *span {
	first, second, ok := strings.Cut(text, "-")
	start, err1 := strconv.ParseUint(first, 10, 32)
	end, err2 := strconv.ParseUint(second, 10, 32)
	if !ok || err1 != nil || err2 != nil || end < start {
		return nil
	}
	return &span{uint(start), uint(end)}
}

// sourceLines adds the lines around the mark, or from the parameter line. Each
// character is a link to the smallest of the spans around it.
func (r *Recording) sourceLines(data *pageData, l linker, mark *span, spans map[span]bool) {
	if r.source == nil {
		return
	}
	lines := bytes.SplitAfter(r.source, []byte("\n"))
	first := 0
	if line, err := strconv.Atoi(l.query.Get("line")); err == nil {
		first = line - 1
	} else if mark != nil {
		line, _ := r.lineOf(mark.start)
		first = line - 1 - maxLines/2
	}
	first = max(0, min(first, len(lines)-1))
	last := min(first+maxLines, len(lines))
	if first > 0 {
		data.Before = l.with("line", strconv.Itoa(max(first-maxLines, 0)+1))
	}
	if last < len(lines) {
		data.After = l.with("line", strconv.Itoa(last+1))
	}
	size := uint(len(r.source))
	targets := make([]*span, size)
	largest := slices.SortedFunc(maps.Keys(spans), func(a, b span) int {
		return cmp.Or(cmp.Compare(b.end-b.start, a.end-a.start), cmp.Compare(a.start, b.start))
	})
	for _, s := range largest {
		for i := s.start; i < min(s.end, size); i++ {
			targets[i] = &s
		}
	}
	offset := uint(0)
	for i, line := range lines[:last] {
		start := offset
		offset += uint(len(line))
		if i < first {
			continue
		}
		shown := sourceLine{Number: i + 1}
		end := start + uint(len(bytes.TrimRight(line, "\r\n")))
		isMarked := func(at uint) bool { return mark != nil && mark.start <= at && at < mark.end }
		for from := start; from < end; {
			to := from + 1
			for to < end && targets[to] == targets[from] && isMarked(to) == isMarked(from) {
				to++
			}
			part := sourcePart{Text: string(r.source[from:to]), Marked: isMarked(from)}
			if targets[from] != nil && strings.TrimSpace(part.Text) != "" {
				// The selected node can be outside of the shown part of a tree.
				part.URL = l.with("mark", markText(targets[from]), "tree", "", "node", "", "from", "")
			}
			shown.Parts = append(shown.Parts, part)
			from = to
		}
		data.Source = append(data.Source, shown)
	}
}
