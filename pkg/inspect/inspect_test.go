package inspect

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

type sourceSpan struct {
	Path       string
	Start, End uint
}

type diagnostic struct {
	Stage, Code, Message string
	Span                 lean.Option[sourceSpan]
}

type kind uint8

func (k kind) String() string { return [...]string{"zero", "one"}[k] }

type leaf struct {
	Name string
	Kind kind
	Span lean.Option[sourceSpan]
}

type branch struct{ Items lean.List[item] }

type item struct{ payload any }

func (i item) Case() any { return i.payload }

type program struct{ Items lean.List[item] }

func leafItem(name string, start uint) item {
	return item{leaf{Name: name, Span: lean.Some(sourceSpan{Start: start, End: start + 1})}}
}

func items(values ...item) lean.List[item] { return lean.ListFromSlice(values) }

type step1 = lean.Result[program, lean.List[diagnostic]]

// compile parses, adds an item, and then does what end returns.
func compile(end func() step1) func(Observer) {
	return func(observe Observer) {
		source := lean.ByteArrayFromBytes([]byte("a\nb <script>\nc"))
		Observe(observe, Stage{Package: "x/compiler", Kind: "pipeline"}, source, func() step1 {
			first := program{items(leafItem("a", 0), leafItem("b", 2), leafItem("c", 13))}
			Observe(observe, Stage{Package: "x/parser", Kind: "parser"}, source, func() step1 {
				return lean.Ok[program, lean.List[diagnostic]](first)
			})
			second := program{items(leafItem("a", 0), item{branch{items(leafItem("n", 2))}}, leafItem("C", 13))}
			Observe(observe, Stage{Package: "x/passes/rewrite", Kind: "transform", Value: "Value"}, first, func() struct {
				Value   program
				Changed bool
			} {
				return struct {
					Value   program
					Changed bool
				}{second, true}
			})
			Observe(observe, Stage{Package: "x/passes/optional", Kind: "optional pipeline"}, second, func() program {
				Skip(observe)
				return second
			})
			return Observe(observe, Stage{Package: "x/passes/check", Kind: "validation"}, second, end)
		})
	}
}

func succeed() step1 { return lean.Ok[program, lean.List[diagnostic]](program{}) }

func fail() step1 {
	return lean.Err[program](lean.ListFromSlice([]diagnostic{{Stage: "check", Message: "bad <b>", Span: lean.Some(sourceSpan{Start: 4, End: 12})}}))
}

// duration matches the column of times, whose width depends on its contents.
var duration = regexp.MustCompile(` +([0-9.]+(ns|µs|ms|s)|TIME) +`)

func text(t *testing.T, write func(io.Writer) error) string {
	t.Helper()
	var out strings.Builder
	if err := write(&out); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(duration.ReplaceAllString(out.String(), " T "))
}

func equal(t *testing.T, got, want string) {
	t.Helper()
	if want = strings.TrimSpace(want); got != want {
		t.Errorf("got:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestSteps(t *testing.T) {
	equal(t, text(t, Record("test", compile(fail)).WriteSteps), `
STEP  RESULT T NAME
1     aborted T compiler (pipeline)
2     new program T parser (parser)
3     changed T passes/rewrite (transform)
4     skipped T passes/optional (optional pipeline)
5     failed T passes/check (validation)
5 passes/check error check: bad <b> @2:3`)
}

const parsed = `
2 parser result . program
2 parser result Items 3 items
2 parser result Items[0] leaf Name="a" Kind=zero @1:1
2 parser result Items[1] leaf Name="b" Kind=zero @2:1
2 parser result Items[2] leaf Name="c" Kind=zero @3:1
`

const rewritten = `
3 passes/rewrite removed Items[1] leaf Name="b" Kind=zero @2:1
3 passes/rewrite added Items[1] branch
3 passes/rewrite added Items[1].Items 1 item
3 passes/rewrite added Items[1].Items[0] leaf Name="n" Kind=zero @2:1
3 passes/rewrite changed Items[2].Name="C" was "c" in leaf @3:1
`

const failure = `
5 passes/check error check: bad <b> @2:3
5 passes/check input . program
5 passes/check input Items 3 items
5 passes/check input Items[0] leaf Name="a" Kind=zero @1:1
5 passes/check input Items[1] branch
5 passes/check input Items[1].Items 1 item
5 passes/check input Items[1].Items[0] leaf Name="n" Kind=zero @2:1
5 passes/check input Items[2] leaf Name="C" Kind=zero @3:1
`

func TestStep(t *testing.T) {
	r := Record("test", compile(fail))
	step := func(write func(io.Writer, int) error, number int) string {
		return text(t, func(w io.Writer) error { return write(w, number) })
	}
	equal(t, step(r.WriteStep, 2), parsed)
	equal(t, step(r.WriteDiff, 2), parsed)
	equal(t, step(r.WriteDiff, 3), rewritten)
	equal(t, step(r.WriteDiff, 4), "4 passes/optional unchanged")
	equal(t, step(r.WriteStep, 5), failure)
	equal(t, step(r.WriteDiff, 5), failure)
	for _, number := range []int{-1, 0, 6} {
		if err := r.WriteStep(io.Discard, number); err == nil {
			t.Errorf("step %d exists", number)
		}
	}
}

func TestTrace(t *testing.T) {
	r := Record("test", compile(fail))
	equal(t, text(t, r.WriteTrace), strings.TrimLeft(parsed, "\n")+strings.TrimLeft(rewritten, "\n")+strings.TrimLeft(failure, "\n"))
}

// Every line stands on its own, also for values that contain line breaks.
func TestLinesStayWhole(t *testing.T) {
	r := Record("test", func(observe Observer) {
		Observe(observe, Stage{Package: "x/check", Kind: "validation"}, 0, func() step1 {
			return lean.Err[program](lean.ListFromSlice([]diagnostic{{Stage: "check", Message: "one\ntwo"}}))
		})
		Observe(observe, Stage{Package: "x/lines", Kind: "lowering"}, 0, func() multiline { return 1 })
	})
	equal(t, text(t, r.WriteTrace), `
1 check error check: one\ntwo
1 check input .=0
2 lines result .=a\nb`)
}

type multiline int

func (multiline) String() string { return "a\nb" }

func TestPanic(t *testing.T) {
	r := Record("test", compile(func() step1 { panic("broken pass") }))
	got := text(t, r.WriteSteps)
	for _, want := range []string{"1     aborted", "5     panic", "5 passes/check panic panic: broken pass", "inspect_test.go"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if got := text(t, r.WriteTrace); !strings.Contains(got, "5 passes/check input Items[0] leaf") {
		t.Errorf("the trace has no input of the broken pass:\n%s", got)
	}
}

func TestValues(t *testing.T) {
	type pointer struct{ Next *pointer }
	cycle := &pointer{}
	cycle.Next = cycle
	for _, test := range []struct {
		value any
		want  string
	}{
		{nil, ".=nil"},
		{lean.None[int](), ".=none"},
		{lean.Some(3), ".=3"},
		{lean.NewBox("a"), `.="a"`},
		{lean.Box[int]{}, ".=none"},
		{lean.Ok[int, string](1), ". Ok Value=1"},
		{lean.Err[int]("e"), `. Err Error="e"`},
		{lean.ArrayFromSlice([]bool{true}), ". 1 item|[0]=true"},
		{lean.OrderedSet[int]{}.Insert(2).Insert(-1), ". 2 items|[0]=-1|[1]=2"},
		{lean.OrderedMap[uint, string]{}.Insert(10, "b").Insert(9, "a"), `. 2 items|[9]="a"|[10]="b"`},
		{lean.OrderedMap[string, int]{}.Insert("x", 1), `. 1 item|["x"]=1`},
		{lean.ByteArrayFromBytes([]byte{0xff, 1}), ".=ff 01"},
		{lean.NewBitVec(4, 9), ".=9 (4 bits)"},
		{kind(1), ".=one"},
		{[2]int{1, 2}, ". 2 items|[0]=1|[1]=2"},
		{map[string]int(nil), ". empty"},
		{cycle, ". pointer Next=(cycle)"},
		{item{}, ". item"},
	} {
		var out strings.Builder
		lines := bufio.NewWriter(&out)
		lineWriter{out: lines, prefix: "1 x"}.node("result", "", newNode("", test.value), nil)
		lines.Flush()
		got := strings.ReplaceAll(strings.TrimSpace(out.String()), "\n", "|")
		equal(t, strings.ReplaceAll(got, "1 x result ", ""), test.want)
	}
}

func TestDiffLists(t *testing.T) {
	numbers := func(text string) lean.List[string] { return lean.ListFromSlice(strings.Split(text, "")) }
	for _, test := range []struct{ old, new, want string }{
		{"abc", "abc", ""},
		{"abc", "ac", "-b"},
		{"ac", "abc", "+b"},
		{"abcdef", "axcef", "~x-d"},
		{"abcd", "bcda", "-a+a"},
		{"ab", "xyz", "~x~y+z"},
	} {
		var got strings.Builder
		for _, child := range diffNodes(newNode("", numbers(test.old)), newNode("", numbers(test.new))).children {
			if child.change != same {
				got.WriteString(map[change]string{added: "+", removed: "-", modified: "~"}[child.change] + strings.Trim(child.text, `"`))
			}
		}
		if got.String() != test.want {
			t.Errorf("%s to %s: got %s, want %s", test.old, test.new, got.String(), test.want)
		}
	}
}

func get(t *testing.T, handler http.Handler, url, host string) (int, string) {
	t.Helper()
	request := httptest.NewRequest("GET", url, nil)
	request.Host = host
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Code, recorder.Body.String()
}

func TestPages(t *testing.T) {
	r := Record("<name>", compile(fail))
	r.Wait()
	handler := r.handler(true)
	for _, test := range []struct {
		url    string
		status int
		want   []string
	}{
		{"/", 302, []string{"/steps/5"}},
		{"/steps/1", 200, []string{"&lt;name&gt;", "aborted", `href="/steps/2?mark=4-12"`}},
		{"/steps/2", 200, []string{"<h3>Input", "<h3>Result", "b &lt;script&gt;"}},
		{"/steps/3", 200, []string{"<h3>Changes", `&#34;c&#34; → </span>`, `class="type removed"`, `mark=13-14`, "3 changes"}},
		{"/steps/3?view=result&mark=13-14", 200, []string{"<h3>Result", `<mark>c</mark>`}},
		{"/steps/3?view=result&tree=result&node=0.1", 200, []string{`<a href="/steps/3?view=result">Result</a> › <a href="/steps/3?node=0&amp;tree=result&amp;view=result">Items</a> › 1</h3>`, "branch"}},
		{"/steps/3?view=result&mark=2-3&names=1", 200, []string{`href="/steps/4?mark=2-3&amp;names=1"`, "hide names", `class="type selected"`, `Selected: <mark>2:1</mark> <a href="/steps/3?names=1&amp;view=result">clear</a>`}},
		{"/steps/2?view=result&mark=5-6", 200, []string{"Nothing here comes from 2:4."}},
		{"/steps/3?tree=changes&node=9.x&from=-4&line=99&mark=9-1", 200, []string{"<h3>Changes"}},
		{"/steps/5", 200, []string{"check: bad &lt;b&gt;", `<mark>&lt;script&gt;</mark>`}},
		{"/steps/9", 404, nil},
		{"/steps/x", 404, nil},
		{"/style.css", 200, []string{"color-scheme"}},
		{"/script.js", 200, []string{"ArrowLeft"}},
		{"/page.html", 404, nil},
	} {
		status, body := get(t, handler, test.url, "localhost:7777")
		if status != test.status {
			t.Errorf("%s: status %d, want %d", test.url, status, test.status)
		}
		for _, want := range test.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s: missing %q in\n%s", test.url, want, body)
			}
		}
		if strings.Contains(body, "<script>") || strings.Contains(body, "<b>") {
			t.Errorf("%s: text is not escaped", test.url)
		}
	}
}

func TestHostCheck(t *testing.T) {
	r := Record("test", compile(fail))
	r.Wait()
	for host, local := range map[string]bool{
		"localhost": true, "localhost:7777": true, "127.0.0.1:7777": true, "[::1]:7777": true,
		"example.com": false, "example.com:7777": false, "localhost.example.com": false, "10.0.0.1:7777": false, "": false,
	} {
		if status, _ := get(t, r.handler(true), "/steps/1", host); (status == 200) != local {
			t.Errorf("host %q has status %d", host, status)
		}
		if status, _ := get(t, r.handler(false), "/steps/1", host); status != 200 {
			t.Errorf("host %q has status %d without the check", host, status)
		}
	}
}

func TestRunningStep(t *testing.T) {
	release, reached := make(chan struct{}), make(chan struct{})
	r := Record("test", compile(func() step1 {
		close(reached)
		<-release
		return succeed()
	}))
	<-reached
	status, body := get(t, r.handler(true), "/steps/5", "localhost")
	if status != 200 || !strings.Contains(body, `<span class="running">`) || !strings.Contains(body, "<h3>Input") {
		t.Errorf("status %d: %s", status, body)
	}
	close(release)
	r.Wait()
	if _, body = get(t, r.handler(true), "/steps/5", "localhost"); strings.Contains(body, `<span class="running">`) {
		t.Error("still running")
	}
}

func TestLargeList(t *testing.T) {
	var many []item
	for range 5000 {
		many = append(many, leafItem("a", 0))
	}
	r := Record("test", func(observe Observer) {
		Observe(observe, Stage{Package: "x/lower", Kind: "lowering"}, program{}, func() program { return program{lean.ListFromSlice(many)} })
	})
	r.Wait()
	_, body := get(t, r.handler(true), "/steps/1?view=result", "localhost")
	if nodes := strings.Count(body, "leaf"); nodes != maxItems || !strings.Contains(body, "4900 more") {
		t.Errorf("%d nodes shown", nodes)
	}
	_, body = get(t, r.handler(true), "/steps/1?view=result&tree=result&node=0&from=4950", "localhost")
	if nodes := strings.Count(body, "leaf"); nodes != 50 || !strings.Contains(body, "earlier items") {
		t.Errorf("%d nodes on the last page", nodes)
	}
}

func TestServe(t *testing.T) {
	r := Record("test", compile(fail))
	if err := r.Serve(t.Context(), "invalid"); err == nil {
		t.Error("an invalid address works")
	}
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error)
	go func() { served <- r.Serve(ctx, "localhost:0") }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-served:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Error("the server does not stop")
	}
}

// plainLine returns a line as text, or an empty string if it does not fit.
func plainLine(d *diffNode, names bool) string {
	parts, rows := treePrinter{Recording: &Recording{}, showNames: names}.line(d)
	if len(rows) != 0 {
		return ""
	}
	var out strings.Builder
	for _, part := range parts {
		out.WriteString(part.Text)
	}
	return out.String()
}

type operand struct {
	Target lean.Option[kind]
	Path   lean.List[int]
	Size   int
	Inner  any
}

func TestLine(t *testing.T) {
	some := operand{Target: lean.Some(kind(1)), Size: 4, Inner: operand{}}
	for _, test := range []struct {
		value       any
		want, names string
	}{
		{nil, "nil", "nil"},
		{struct{}{}, "struct", "struct"},
		{program{}, "program []", "program Items []"},
		{some, "operand one [] 4 (operand none [] 0 nil)", "operand Target one Path [] Size 4 Inner (operand Target none Path [] Size 0 Inner nil)"},
		{[]any{leaf{Name: "a b"}, branch{}}, `[(leaf "a b" zero) (branch [])]`, `[(leaf Name "a b" Kind zero) (branch Items [])]`},
		{map[string]any{"x": 1, "a": branch{}}, `{"a": (branch []) "x": 1}`, `{"a": (branch Items []) "x": 1}`},
		{make([]int, maxLine/2), "", ""},
		{struct {
			A, B, C int
			D       string
			E       int
		}{1, 2, 3, "d", 4}, `struct A 1 B 2 C 3 "d" 4`, `struct A 1 B 2 C 3 D "d" E 4`},
		{map[string]int{}, "{}", "{}"},
		{strings.Repeat("ä", maxLine-2), `"` + strings.Repeat("ä", maxLine-2) + `"`, `"` + strings.Repeat("ä", maxLine-2) + `"`},
		{operand{Inner: strings.Repeat("ä", maxLine)}, "", ""},
	} {
		d := whole(newNode("", test.value), same)
		equal(t, plainLine(d, false), test.want)
		equal(t, plainLine(d, true), test.names)
	}
}

// Only a changed value has a name.
func TestChangedLine(t *testing.T) {
	line := func(old, new any) string { return plainLine(diffNodes(newNode("", old), newNode("", new)), false) }
	equal(t, line(operand{Size: 1}, operand{Size: 8}), "operand none [] Size 1 → 8 nil")
	equal(t, line(operand{Inner: operand{Size: 1}}, operand{Inner: operand{Size: 2}}), "operand none [] 0 (operand none [] Size 1 → 2 nil)")
	equal(t, line(operand{Inner: program{}}, operand{Inner: branch{}}), "operand none [] 0 Inner (program []) Inner (branch [])")
}

type function struct {
	Name               string
	Parameters, Locals lean.List[item]
	Body               branch
	Key                int
}

// outline returns the rows of a tree as indented text. Closed ones have a plus.
func outline(value any, id string) string {
	budget := maxRows
	p := treePrinter{Recording: &Recording{}, id: id, budget: &budget}
	var out strings.Builder
	var write func(n *treeNode, indent string)
	write = func(n *treeNode, indent string) {
		out.WriteString(indent)
		if len(n.Children) != 0 && !n.Open {
			out.WriteString("+ ")
		}
		if n.Label != "" {
			out.WriteString(n.Label + ":")
			if len(n.Parts) != 0 {
				out.WriteString(" ")
			}
		}
		for _, part := range n.Parts {
			out.WriteString(part.Text)
		}
		out.WriteString("\n")
		for _, child := range n.Children {
			write(child, indent+"  ")
		}
	}
	write(p.node(rowRef{diffNode: whole(newNode("", value), same)}, "", nil, 0, 0), "")
	return strings.TrimSpace(out.String())
}

func TestRows(t *testing.T) {
	short, long := leafItem("a", 0), leafItem(strings.Repeat("x", 80), 0)
	text := `leaf "` + strings.Repeat("x", 80) + `" zero`
	// The first fields stay on the line, and the rest is below.
	equal(t, outline(function{Name: "f", Parameters: items(short), Body: branch{items(long, long)}}, "result"), `
function "f" Parameters [(leaf "a" zero)] Locals []
  branch
    0: `+text+`
    1: `+text+`
  0`)
	// If only a list is left, its entries are directly below.
	equal(t, outline(branch{items(long, item{branch{items(short, long, long)}})}, "result"), `
branch
  0: `+text+`
  1: branch
    0: leaf "a" zero
    1: `+text+`
    2: `+text)
	equal(t, outline(map[string]any{"x": long, "y": long}, "result"), `
2 items
  "x": `+text+`
  "y": `+text)
	value := strings.Repeat("x", maxLine)
	equal(t, outline(operand{Inner: value}, "result"), `
operand none [] 0
  "`+value+`"`)
}

func TestSelection(t *testing.T) {
	spanned := func(start, end uint, children ...*node) *node {
		n := finish(&node{kind: record, typ: "n", children: children})
		n.span = &span{start, end}
		return n
	}
	root := whole(spanned(0, 20, spanned(2, 9, spanned(3, 4)), spanned(3, 4), spanned(10, 12)), same)
	for _, test := range []struct {
		mark, want string
		path       []int
	}{
		{"3-4", "3-4", []int{0, 0}},
		{"10-12", "10-12", []int{2}},
		{"5-6", "2-9", []int{0}},
		{"12-13", "0-20", nil},
		{"19-21", "", nil},
		{"", "", nil},
	} {
		selected := root.closest(parseSpan(test.mark))
		if got := markText(selected); got != test.want {
			t.Errorf("%s: selected %q, want %q", test.mark, got, test.want)
		}
		if got := root.pathTo(selected); !slices.Equal(got, test.path) {
			t.Errorf("%s: path %v, want %v", test.mark, got, test.path)
		}
	}
}

// The tree opens at the selected node, also after large nodes and in a long list.
func TestSelectionInLargeTree(t *testing.T) {
	long := strings.Repeat("x", maxLine)
	var groups []item
	for group := range 20 {
		var many []item
		for i := range 250 {
			many = append(many, leafItem(long, uint(group*1000+i)))
		}
		groups = append(groups, item{branch{items(many...)}})
	}
	r := Record("test", func(observe Observer) {
		source := lean.ByteArrayFromBytes(make([]byte, 20000))
		Observe(observe, Stage{Package: "x/parser", Kind: "parser"}, source, func() program { return program{items(groups...)} })
	})
	r.Wait()
	for _, mark := range []string{"1-2", "3150-3151", "19249-19250"} {
		_, body := get(t, r.handler(true), "/steps/1?view=result&mark="+mark, "localhost")
		if got := strings.Count(body, `class="head selected"`); got != 1 {
			t.Errorf("%s: %d nodes are selected", mark, got)
		}
		if rows := strings.Count(body, `class="head`); rows > 2*maxRows {
			t.Errorf("%s: %d rows", mark, rows)
		}
	}
}

func TestShortNames(t *testing.T) {
	r := Record("test", func(observe Observer) {
		stage := func(name string, inner ...func() int) func() int {
			return func() int {
				return Observe(observe, Stage{Package: "x/" + name, Kind: "pipeline"}, 0, func() int {
					for _, run := range inner {
						run()
					}
					return 0
				})
			}
		}
		stage("text", stage("core", stage("core/names", stage("core/scope")), stage("core/fold", stage("core/fold"))), stage("vm/lower"), stage("corelike"))()
	})
	r.Wait()
	var names []string
	for _, row := range r.rows() {
		names = append(names, row.Short)
	}
	equal(t, strings.Join(names, " "), "text core names scope fold fold vm/lower corelike")
}

// Inside a line, the type of a node with its own position selects its source.
func TestLinkInLine(t *testing.T) {
	r := &Recording{source: []byte("a\nb")}
	inner := leafItem("b", 2)
	parts, _ := treePrinter{Recording: r, linker: linker{path: "/steps/1"}, selected: &span{2, 3}}.line(whole(newNode("", operand{Inner: inner}), same))
	i := slices.IndexFunc(parts, func(p part) bool { return p.Mark != "" })
	if i < 0 {
		t.Fatal("no link")
	}
	if got, want := parts[i], (part{Text: "leaf", Class: "type", Title: "Inner, 2:1", Mark: "/steps/1?mark=2-3", Selected: true}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// A click on the source selects the smallest shown node around it.
func TestSourceLinks(t *testing.T) {
	r := &Recording{source: []byte("ab\n cd")}
	data := &pageData{HasSource: true}
	l := linker{path: "/steps/1", query: url.Values{"tree": {"result"}, "node": {"0"}, "names": {"1"}}}
	r.sourceLines(data, l, &span{4, 5}, map[span]bool{{0, 6}: true, {1, 2}: true, {5, 9}: true})
	all := "/steps/1?mark=0-6&names=1"
	want := []sourceLine{
		{1, []sourcePart{{"a", all, false}, {"b", "/steps/1?mark=1-2&names=1", false}}},
		{2, []sourcePart{{" ", "", false}, {"c", all, true}, {"d", "/steps/1?mark=5-9&names=1", false}}},
	}
	if !reflect.DeepEqual(data.Source, want) {
		t.Errorf("got %v, want %v", data.Source, want)
	}
}
