package lists_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/functions"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/namespaces"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/namespaces/named"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/projection"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/usegraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/uses"
)

// show renders a tree without spans. Lists are bracketed and absent parts are "-".
func show(tree any) string { return render(reflect.ValueOf(tree)) }

func render(value reflect.Value) string {
	typ := value.Type()
	name, _, _ := strings.Cut(typ.Name(), "[")
	switch {
	case typ.Kind() == reflect.String:
		return value.String()
	case typ.Kind() != reflect.Struct:
		return fmt.Sprint(value)
	case typ.PkgPath() == "github.com/frederik-jatzkowski/go-lean/pkg/lean" && name == "List":
		var items []string
		for node := value.Field(0); !node.IsNil(); node = node.Elem().Field(1).Field(0) {
			items = append(items, render(node.Elem().Field(0)))
		}
		return "[" + strings.Join(items, " ") + "]"
	case typ.PkgPath() == "github.com/frederik-jatzkowski/go-lean/pkg/lean" && name == "Option":
		for _, field := range value.Fields() {
			if field.Kind() == reflect.Bool && !field.Bool() {
				return "-"
			}
		}
		for _, field := range value.Fields() {
			if field.Kind() != reflect.Bool {
				return render(field)
			}
		}
	}
	if payload := value.FieldByName("payload"); payload.IsValid() {
		return render(payload.Elem())
	}
	out := name
	for field, member := range value.Fields() {
		if field.Name != "Span" {
			out += " " + render(member)
		}
	}
	return "(" + out + ")"
}

func parse(source string) lean.Result[syntax.Program, build.Diagnostics] {
	return parser.Parse(lean.ByteArrayFromBytes([]byte(source)))
}

func mustParse(t *testing.T, source string) syntax.Program {
	t.Helper()
	result := parse(source)
	if !result.IsOk() {
		t.Fatalf("%s: %s", source, messages(result))
	}
	return value(result)
}

func messages[T any](result lean.Result[T, build.Diagnostics]) string {
	var all []string
	for _, d := range lean.FoldList(result.Error().UnwrapOr(build.Diagnostics{}), nil, func(d build.Diagnostic, all []build.Diagnostic) []build.Diagnostic { return append(all, d) }) {
		span := d.Span.UnwrapOr(build.SourceSpan{})
		all = append(all, fmt.Sprintf("%s@%d-%d", d.Message, span.Start, span.End))
	}
	return strings.Join(all, ", ")
}

func TestListForms(t *testing.T) {
	statement := func(body string) string { return "fn f() { " + body + "; }" }
	for _, test := range []struct{ name, source, want string }{
		{"adjacent, empty", "", "(ProgramNode [])"},
		{"adjacent, one", "type a = int", "(ProgramNode [(TypeDecl a (ScalarType))])"},
		{"adjacent, three", "type a = int type b = int type c = int", "(ProgramNode [(TypeDecl a (ScalarType)) (TypeDecl b (ScalarType)) (TypeDecl c (ScalarType))])"},

		{"delimited, empty", "type a = {}", "(CompositeType [])"},
		{"delimited, one", "type a = {x: int}", "[(ItemNode x (ScalarType))]"},
		{"delimited, three", "type a = {x: int, y: int, z: int}", "[(ItemNode x (ScalarType)) (ItemNode y (ScalarType)) (ItemNode z (ScalarType))]"},
		{"delimited, nested", "type a = {x: {y: {}}, z: int}", "[(ItemNode x (CompositeType [(ItemNode y (CompositeType []))])) (ItemNode z (ScalarType))]"},
		{"delimited, trailing", "type a = {x: int,}", "error: unexpected RBrace"},
		{"delimited, missing", "type a = {x: int y: int}", "error: unexpected Ident"},
		{"delimited, double", "type a = {x: int,, y: int}", "error: unexpected Comma"},
		{"delimited, lone", "type a = {,}", "error: unexpected Comma"},

		{"allowed, empty", "fn f() {}", "(FnDecl f [] - [])"},
		{"allowed, one", "fn f(a: int) {}", "(FnDecl f [(ParamNode a (ScalarType))] - [])"},
		{"allowed, one trailing", "fn f(a: int,) {}", "(FnDecl f [(ParamNode a (ScalarType))] - [])"},
		{"allowed, three trailing", "fn f(a: int, b: int, c: int,) {}", "[(ParamNode a (ScalarType)) (ParamNode b (ScalarType)) (ParamNode c (ScalarType))]"},
		{"allowed, double trailing", "fn f(a: int,,) {}", "error: unexpected Comma"},
		{"allowed, lone", "fn f(,) {}", "error: unexpected Comma"},

		{"required, one", "fn f() { let a; }", "[(Let a -)]"},
		{"required, three", "fn f() { let a; let b; let c; }", "[(Let a -) (Let b -) (Let c -)]"},
		{"required, missing last", "fn f() { let a; let b }", "error: unexpected RBrace"},
		{"required, lone", "fn f() { ; }", "error: unexpected Semicolon"},

		{"non-empty adjacent, empty", statement("mark"), "error: unexpected Semicolon"},
		{"non-empty adjacent, one", statement("mark a"), "(Mark [(LabelNode a)])"},
		{"non-empty adjacent, three", statement("mark a b c"), "(Mark [(LabelNode a) (LabelNode b) (LabelNode c)])"},

		{"two tokens, one", statement("print 1"), "(Print [(Number 1)])"},
		{"two tokens, three", statement("print 1 ,| 2 ,| 3"), "(Print [(Number 1) (Number 2) (Number 3)])"},
		{"two tokens, trailing", statement("print 1 ,| 2 ,|"), "(Print [(Number 1) (Number 2)])"},
		{"two tokens, half", statement("print 1 , 2"), "error: unexpected Int"},
		{"two tokens, half trailing", statement("print 1 ,"), "error: unexpected Semicolon"},

		{"alternatives", statement("print (1, 2; 3)"), "(Tuple [(Number 1) (Number 2) (Number 3)])"},
		{"alternatives, empty", statement("print ()"), "error: unexpected RParen"},

		{"optional, absent", "fn f() {}", "(FnDecl f [] - [])"},
		{"optional, present", "fn f(): int {}", "(FnDecl f [] (ResultNode (ScalarType)) [])"},
		{"optional, last absent", statement("let a"), "(Let a -)"},
		{"optional, last present", statement("let a = 1"), "(Let a (InitializerNode (Number 1)))"},
		{"optional, recursive", statement("print [1, [2]]"), "(Cell (Number 1) (RestNode (Cell (Number 2) -)))"},
		{"optional, block", statement("if 1 { mark a; } else { mark b; }"), "(If (Number 1) [(Mark [(LabelNode a)])] (AlternativeNode [(Mark [(LabelNode b)])]))"},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := parse(test.source)
			got := describe(result)
			if !strings.Contains(got, test.want) {
				t.Fatalf("got %s, want %s", got, test.want)
			}
		})
	}
}

// A node that declares a name and opens a scope belongs to the scope around it.
func TestDeclarationOpensScope(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"own name as parameter", "fn f(f: int) {}", "f in 1, f in 2"},
		{"same parameters", "fn f(a: int) {} fn g(a: int) {}", "f in 1, a in 2, g in 1, a in 3"},
		{"duplicate", "fn f(g: int) {} fn g() {} fn f() {}", `error: duplicate declaration "f"@26-35`},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := functions.Run(mustParse(t, test.source))
			got := "error: " + messages(result)
			if result.IsOk() {
				var bindings []string
				entries := value(result).Entries
				for id := uint32(0); entries.Contains(id); id++ {
					binding := entries.Find(id).Get()
					bindings = append(bindings, fmt.Sprintf("%s in %d", binding.Name, binding.ScopeID))
				}
				got = strings.Join(bindings, ", ")
			}
			if got != test.want {
				t.Fatalf("got %s, want %s", got, test.want)
			}
		})
	}
}

// Functions, variables and types can have the same name. Keys are unique.
func TestNamespaces(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"same name", "type a = int fn a(a: int) {} fn b(b: int) { mark a; print b; }",
			"(ProgramNode [(TypeDecl a (ScalarType)) (FnDecl a [(ParamNode a (ScalarType) (Key 2))] - [] (Key 1)) " +
				"(FnDecl b [(ParamNode b (ScalarType) (Key 4))] - [(Mark [(LabelNode a (Key 1))]) (Print [(Variable b (Key 4))])] (Key 3))])"},
		{"scopes of one namespace only", "fn a() {} fn b() { let a; if 1 { let a; mark a; print a; }; print a; }",
			"(FnDecl b [] - [(Let a - (Key 2)) (If (Number 1) [(Let a - (Key 3)) (Mark [(LabelNode a (Key 0))]) (Print [(Variable a (Key 3))])] -) (Print [(Variable a (Key 2))])] (Key 1))"},
		{"declared in another namespace", "fn a() {} fn b() { print a; }", `error: unresolved name "a"@25-26`},
		{"visibility", "fn a() { mark a; }", `error: unresolved name "a"@14-15`},
		{"duplicate function", "fn a() {} fn a() {}", `error: duplicate declaration "a"@10-19`},
		{"duplicate variable", "fn a(a: int) { let a; }", `error: duplicate declaration "a"@15-20`},
	} {
		t.Run(test.name, func(t *testing.T) {
			program := mustParse(t, test.source)
			table := namespaces.Run(program)
			got := "error: " + messages(table)
			if table.IsOk() {
				got = describe(named.Run(program, value(table)))
			}
			if !strings.Contains(got, test.want) {
				t.Fatalf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestLongList(t *testing.T) {
	const count = 100_000
	program := mustParse(t, "fn f("+strings.Repeat("a: int, ", count)+") {}")
	decl := lean.FoldList(program.Case().(syntax.ProgramNode).Decls, syntax.Decl{}, func(decl, _ syntax.Decl) syntax.Decl { return decl })
	if got := lean.FoldList(decl.Case().(syntax.FnDecl).Params, 0, func(_ syntax.Param, n int) int { return n + 1 }); got != count {
		t.Fatalf("got %d elements", got)
	}
}

// Elements exclude their delimiter. Parents include every delimiter, but absent
// parts and empty lists do not extend them.
func TestSpans(t *testing.T) {
	text := func(source string, span lean.Option[build.SourceSpan]) string {
		if !span.IsSome() {
			return "none"
		}
		value := span.UnwrapOr(build.SourceSpan{})
		return source[value.Start:value.End]
	}
	source := "  fn f(a: int , b: int ,) { let c ; let d = 1 ; print 1 ,| 2 ,| ; }  "
	program := mustParse(t, source).Case().(syntax.ProgramNode)
	var got []string
	add := func(span lean.Option[build.SourceSpan]) { got = append(got, text(source, span)) }
	add(program.Span)
	fn := lean.FoldList(program.Decls, syntax.Decl{}, func(decl, _ syntax.Decl) syntax.Decl { return decl }).Case().(syntax.FnDecl)
	lean.FoldList(fn.Params, 0, func(param syntax.Param, _ int) int { add(param.Case().(syntax.ParamNode).Span); return 0 })
	lean.FoldList(fn.Body, 0, func(stmt syntax.Stmt, _ int) int {
		switch node := stmt.Case().(type) {
		case syntax.Let:
			add(node.Span)
			if node.Init.IsSome() {
				add(node.Init.UnwrapOr(syntax.Initializer{}).Case().(syntax.InitializerNode).Span)
			}
		case syntax.Print:
			add(node.Span)
		}
		return 0
	})
	want := []string{strings.TrimSpace(source), "a: int", "b: int", "let c", "let d = 1", "= 1", "print 1 ,| 2 ,|"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	empty := mustParse(t, "   ").Case().(syntax.ProgramNode).Span
	if span := empty.UnwrapOr(build.SourceSpan{}); !empty.IsSome() || span.Start != span.End {
		t.Fatalf("empty program has span %+v", empty)
	}
}

func compile(source string) string {
	return describe(compiler.Run(build.Settings{}, lean.ByteArrayFromBytes([]byte(source))))
}

func describe[T any](result lean.Result[T, build.Diagnostics]) string {
	if !result.IsOk() {
		return "error: " + messages(result)
	}
	return show(value(result))
}

func TestPasses(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"empty", "", "(Module [])"},
		{"cyclic type", "type a = {x: int, y: {z: int}}", "(Module [(Alias a (Composite [(Item x (Scalar 4)) (Item y (Composite [(Item z (Scalar 4))]))]))])"},
		{"optional child absent", "fn f() {}", "(Function f [] - [])"},
		{"optional child present", "fn f(a: int): {x: int} {}", "(Function f [(Param a (Scalar 4))] (Composite [(Item x (Scalar 4))]) [])"},
		{"splice, absent and present", "fn f() { let a; let b = 5; }", "[(Declare 0) (Declare 1) (Assign 1 (Constant 5))]"},
		{"splice, order", "fn f(a: int) { if a { let b = 1; mark x y; } else { print a ,| 3; }; mark z; }",
			"[(Branch) (Declare 1) (Assign 1 (Constant 2)) (Labels [x y]) (Output [(Load 0) (Constant 3)]) (Labels [z])]"},
		{"recursive option", "fn f() { print [1, [3, (4, 1)]]; }", "(Output [(Pair (Constant 2) (Pair (Constant 3) (Group [(Constant 4) (Constant 2)])))])"},

		{"definition error in list", "fn f() { let a; let a; }", `error: duplicate declaration "a"@16-21`},
		{"definition error in option", "fn f() { if 1 {} else { let a; let a; }; }", `error: duplicate declaration "a"@31-36`},
		{"attribute error in list", "fn f() { print 1 ,| x; }", `error: unresolved name "x"@20-21`},
		{"attribute error in option", "fn f() { let a = a; }", `error: unresolved name "a"@17-18`},
		{"scope of an optional part", "fn f() { if 1 {} else { let a; }; print a; }", `error: unresolved name "a"@40-41`},
		{"number bases", "fn f() { print 0b101 ,| 0x2f ,| 010 ,| 0; }", "(Output [(Constant 5) (Constant 47) (Constant 10) (Constant 0)])"},
		{"number above 64 bits", "fn f() { print 1 ,| 18446744073709551616; }", "error: 18446744073709551616 does not fit in 64 bits@20-40"},
		{"hexadecimal above 64 bits", "fn f() { print 0x10000000000000000; }", "error: 0x10000000000000000 does not fit in 64 bits@15-34"},
		{"binary above 64 bits", "fn f() { print 0b1" + strings.Repeat("0", 64) + "; }", "does not fit in 64 bits@15-82"},
		{"prefix without digits", "fn f() { print 0x; }", "error: unexpected Ident"},
		{"first failure", "fn f() { print 1 ,| 101 ,| 102; }", "error: large number@20-23"},
		{"first failure in option", "fn f() { let a = 101; print 102; }", "error: large number@17-20"},
		{"lowering error in list", "fn f() { print 1 ,| 13; }", "error: unlucky number@20-22"},
		{"lowering error in option", "fn f() { print [1, 13]; }", "error: unlucky number@19-21"},
		{"lowering error in spliced option", "fn f() { let a = 13; }", "error: unlucky number@17-19"},
		{"collected errors", "type a = {bad: {bad: int}} fn f(): {bad: int} { print [7, (7, 1)]; }", "error: bad item@0-0, bad item@0-0, bad item@0-0, seven@0-0, seven@0-0"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := compile(test.source); !strings.Contains(got, test.want) {
				t.Fatalf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestLargestNumbers(t *testing.T) {
	for _, text := range []string{"18446744073709551615", "0xffffffffffffffff", "0b" + strings.Repeat("1", 64)} {
		program := mustParse(t, "fn f() { print "+text+"; }")
		got := describe(numbered.Run(value(resolved.Run(program, value(bindings.Run(program))))))
		if want := "(Number " + text + " 18446744073709551615)"; !strings.Contains(got, want) {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestProjections(t *testing.T) {
	program := mustParse(t, "type a = {x: int} fn f(p: int): int { let a = [p, p]; if a {} else { let b = (a, 2); }; }")
	result := projection.Run(build.DefaultSettings(), program)
	if !result.IsOk() || !reflect.DeepEqual(value(result), program) {
		t.Fatalf("got %s, want %s", describe(result), show(program))
	}
	table := bindings.Run(program)
	if !table.IsOk() {
		t.Fatal(messages(table))
	}
	tree := resolved.Run(program, value(table))
	if !tree.IsOk() {
		t.Fatal(messages(tree))
	}
	// Uses of the parameter have no vertex, so only the let bindings can link.
	program = mustParse(t, "fn f() { let a = 1; let b = [a, a]; if b {} else { let c = (a, 2); }; }")
	graph := uses.Run(value(resolved.Run(program, value(bindings.Run(program)))))
	if !graph.IsOk() {
		t.Fatal(messages(graph))
	}
	built := value(graph)
	if built.Bindings().Size() != 3 || built.Uses().Size() != 4 {
		t.Fatalf("got %d bindings and %d uses, want 3 and 4", built.Bindings().Size(), built.Uses().Size())
	}
	if row := built.ReadsFrom(1); !reflect.DeepEqual(row, lean.Some(lean.ArrayFromSlice([]usegraph.BindingIndex{0, 0}))) {
		t.Fatalf("got reads %v, want 0 and 0", row)
	}
}

func value[T any](result lean.Result[T, build.Diagnostics]) T {
	var zero T
	return result.Value().UnwrapOr(zero)
}
