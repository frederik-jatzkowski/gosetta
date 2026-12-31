package inspect

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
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
		{"/steps/1", 200, []string{"&lt;name&gt;", "aborted", `href="/steps/2"`}},
		{"/steps/2", 200, []string{"<h3>Input", "<h3>Result", "b &lt;script&gt;"}},
		{"/steps/3", 200, []string{"<h3>Changes", "<del>&#34;c&#34;</del>", `class="head removed"`, `mark=13-14`}},
		{"/steps/3?view=result&mark=13-14", 200, []string{"<h3>Result", `<mark id="mark">c</mark>`}},
		{"/steps/3?view=result&tree=result&node=0.1", 200, []string{"show all", "branch"}},
		{"/steps/3?tree=changes&node=9.x&from=-4&line=99&mark=9-1", 200, []string{"<h3>Changes"}},
		{"/steps/5", 200, []string{"check: bad &lt;b&gt;", `<mark id="mark">&lt;script&gt;</mark>`}},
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
