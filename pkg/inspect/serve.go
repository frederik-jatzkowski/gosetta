package inspect

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"net/url"
	"os"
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
	maxNodes = 600
	openSize = 60 // nodes of a subtree that starts open
	maxLines = 400
)

type pageData struct {
	Name           string
	Running        bool
	Steps          []row
	Number         int
	Step           row
	Previous, Next int // 0 if there is none
	Messages       []message
	Crash          string
	Views          []viewLink
	Trees          []tree
	Source         []sourceLine
	Before, After  string // links to more source lines
	HasSource      bool
}

type viewLink struct {
	Name, URL string
	Current   bool
}

type tree struct {
	Title string
	Up    string // link to the whole tree if only a part is shown
	Node  *treeNode
	Same  bool
}

type treeNode struct {
	Label, Type, Text string
	Fields            []treeField
	Change            string
	Was               string
	Position, Mark    string // position and link that marks the source
	Open              bool
	Children          []*treeNode
	More              string // link that shows hidden children
	MoreText          string
	Less              string // link to earlier items
}

type treeField struct{ Name, Text, Change, Was string }

type sourceLine struct {
	Number              int
	Before, Mark, After string
	First               bool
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
		Name: r.name, Running: !finished, Steps: rows, Number: number, Step: rows[number-1],
		HasSource: r.source != nil,
	}
	if number > 1 {
		data.Previous = number - 1
	}
	if number < len(rows) {
		data.Next = number + 1
	}
	r.mu.Lock()
	data.Messages = r.messages(s)
	if s.status == panicked {
		data.Crash = r.crash
	}
	r.mu.Unlock()

	l := linker{path: request.URL.Path, query: query}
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
	show := func(id, title string, node *diffNode) {
		t := r.tree(l, id, node)
		t.Title = title
		data.Trees = append(data.Trees, t)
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

	mark := parseSpan(query.Get("mark"))
	if mark == nil && len(data.Messages) != 0 {
		mark = data.Messages[0].span
	}
	r.sourceLines(data, l, mark)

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
func (r *Recording) tree(l linker, id string, root *diffNode) tree {
	t := tree{Same: id == "changes" && root.change == same}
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
		}
		if path != "" || from != 0 {
			t.Up = l.with("tree", "", "node", "", "from", "")
		}
	}
	budget := maxNodes
	p := treePrinter{r, l, id, &budget}
	t.Node = p.node(root, path, from, 0)
	return t
}

func join(path string, i int) string {
	if path == "" {
		return strconv.Itoa(i)
	}
	return path + "." + strconv.Itoa(i)
}

type treePrinter struct {
	*Recording
	linker
	id     string
	budget *int
}

var changeNames = map[change]string{same: "", added: "added", removed: "removed", modified: "modified", within: "within"}

func (p treePrinter) node(d *diffNode, path string, from, depth int) *treeNode {
	*p.budget--
	n := &treeNode{Label: d.label, Type: d.typ, Change: changeNames[d.change], Was: d.before}
	switch d.kind {
	case scalar:
		n.Text = shorten(d.text)
	case list, table:
		n.Text = count(len(d.node.children))
	}
	if d.span != nil {
		n.Position = p.position(d.span)
		if p.source != nil {
			n.Mark = p.with("mark", fmt.Sprintf("%d-%d", d.span.start, d.span.end)) + "#mark"
		}
	}
	type child struct {
		*diffNode
		index int
	}
	var children []child
	for i, c := range d.children {
		if d.kind == record && c.kind == scalar {
			n.Fields = append(n.Fields, treeField{c.label, shorten(c.text), changeNames[c.change], c.before})
			continue
		}
		children = append(children, child{c, i})
	}
	if len(children) == 0 {
		return n
	}
	link := func(from int) string {
		start := ""
		if from != 0 {
			start = strconv.Itoa(from)
		}
		return p.with("tree", p.id, "node", path, "from", start)
	}
	// Unchanged parts of a comparison stay closed.
	quiet := p.id == "changes" && d.change == same && depth != 0
	if *p.budget <= 0 || quiet && d.size > openSize {
		n.More, n.MoreText = link(0), "show "+count(len(children))
		return n
	}
	n.Open = !quiet && (depth < 2 || d.size <= openSize || d.change == within)
	from = min(from, len(children)-1)
	if from > 0 {
		n.Less = link(max(from-maxItems, 0))
	}
	for i, c := range children[from:] {
		if i == maxItems || *p.budget <= 0 {
			n.More, n.MoreText = link(from+i), fmt.Sprintf("%d more", len(children)-from-i)
			break
		}
		n.Children = append(n.Children, p.node(c.diffNode, join(path, c.index), 0, depth+1))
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

// sourceLines adds the lines around the mark, or from the parameter line.
func (r *Recording) sourceLines(data *pageData, l linker, mark *span) {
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
	offset := uint(0)
	for i, line := range lines[:last] {
		start := offset
		offset += uint(len(line))
		if i < first {
			continue
		}
		text := strings.TrimRight(string(line), "\r\n")
		shown := sourceLine{Number: i + 1, Before: text}
		if mark != nil && mark.start < offset && mark.end > start {
			from := min(max(mark.start, start)-start, uint(len(text)))
			to := min(min(mark.end, offset)-start, uint(len(text)))
			shown.Before, shown.Mark, shown.After = text[:from], text[from:to], text[to:]
			shown.First = mark.start >= start
		}
		data.Source = append(data.Source, shown)
	}
}
