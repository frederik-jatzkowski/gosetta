package compiler

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/sap1"
)

func TestCompileAndExecute(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []byte
	}{
		{"empty", "", nil},
		{"arithmetic", "print(255 + 1); print(0 - 1); print(8 - 3 - 2); print(8 - (3 - 2)); print(15); print(16);", []byte{0, 255, 3, 7, 15, 16}},
		{"comments and zeros", "// inline π\r\nprint(0" + strings.Repeat("0", 100) + "255); // trailing", []byte{255}},
		{"scope", "let x = 1; if (true) { let x = x + 1; x = x + 1; print(x); } print(x); if (true) { x = 4; } print(x);", []byte{3, 1, 4}},
		{"comparisons", "if (0 < 255 && 1 + 1 == 2) { print(1); } if (255 < 0) { print(99); } else { print(2); } if (2 < 2) { print(99); } if (4 != 3 && !(4 != 4)) { print(3); }", []byte{1, 2, 3}},
		{"boolean storage", "let b = true; let c = ((b)); c = false && 0 < 1; if (!c) { print(7); } b = 1 < 2; if (b && c) { print(99); }", []byte{7}},
		{"while and return", "let x = 0; while (x < 3) { print(x); x = x + 1; } if (x == 3) { return; } else { return; } print(99);", []byte{0, 1, 2}},
		{"return from loop", "while (true) { print(8); return; } print(99);", []byte{8}},
		{"nested loop bodies", "let x = 0; while (x < 2) { let y = 0; while (y < 2) { print(x + y); y = y + 1; } x = x + 1; } print(x);", []byte{0, 1, 1, 2, 2}},
		{"subtraction spills", "let a = 17; let b = 6; let c = 2; print(a - (b - c)); print((a - b) - (b - c)); print(20 - (b + c)); print(a + (b + c));", []byte{13, 7, 12, 25}},
		{"live across loop", "let x = 0; let keep = 42; while (x < 3) { let scratch = x + 1; print(keep - scratch); x = scratch; } print(keep);", []byte{41, 40, 39, 42}},
		{"branch join", "let x = 0; let step = 1; while (x < 3) { if (x != 1) { step = x + 1; } else { step = x + 2; } print(step); x = x + 1; }", []byte{1, 3, 3}},
		{"dead store keeps A", "let x = 0; x = 5; print(x); x = 6;", []byte{5}},
		{"loop declaration resets", "let x = 0; while (x < 3) { let y = 9; print(y); y = x; print(y); x = x + 1; }", []byte{9, 0, 9, 1, 9, 2}},
	}
	for _, tc := range tests {
		for _, level := range []sap1.Level{sap1.O0, sap1.O1, sap1.O2} {
			t.Run(fmt.Sprintf("%s/O%d", tc.name, level), func(t *testing.T) {
				source := "func main() {\n" + tc.body + "\n}"
				listing, _ := compileListingAtLevel(t, source, level)
				program := readListing(t, listing)
				got, halted, _ := program.execute(500)
				if !halted || !slices.Equal(got, tc.want) {
					t.Fatalf("output %v, halted %v; want %v and halt\n%s", got, halted, tc.want, listing)
				}
			})
		}
	}
}

func TestLineComments(t *testing.T) {
	const plain = "func main() { print(7); }"
	want := compileListing(t, plain)
	for _, source := range []string{
		"//\n" + plain,
		"//π\r\n" + plain,
		"//π\r" + plain,
		plain + "//π",
		plain + "//",
	} {
		if got := compileListing(t, source); got != want {
			t.Errorf("comment changed output for %q", source)
		}
	}
}

func TestDiagnosticByteOffsetAfterComment(t *testing.T) {
	const source = "//π\r\nfunc main(){ @ }"
	offset := uint(strings.IndexByte(source, '@'))
	result := Compile([]byte(source))
	if result.IsOk() {
		t.Fatal("invalid source compiled successfully")
	}
	matching := lean.FoldList(result.Error().UnwrapOr(build.Diagnostics{}), false, func(d build.Diagnostic, found bool) bool {
		span := d.Span.UnwrapOr(build.SourceSpan{})
		return found || d.Span.IsSome() && span.Start == offset && span.End == offset+1
	})
	if !matching {
		t.Fatalf("no diagnostic for invalid byte at offset %d", offset)
	}
}

func TestShortCircuitSkipsRightComparison(t *testing.T) {
	for _, tc := range []struct {
		left string
		want int
	}{{"false", 0}, {"true", 1}} {
		listing := compileListing(t, "func main() { if ("+tc.left+" && 0 < 1) { print(1); } }")
		_, halted, carryBranches := readListing(t, listing).execute(100)
		if !halted || carryBranches != tc.want {
			t.Fatalf("left %s: executed JC %d times, halted %v; want %d and halt", tc.left, carryBranches, halted, tc.want)
		}
	}
}

func TestReferenceProgram(t *testing.T) {
	source, err := os.ReadFile("../../testdata/reference.sap")
	if err != nil {
		t.Fatal(err)
	}
	want := make([]byte, 259)
	for i := range 256 {
		want[i] = byte(i)
	}
	copy(want[256:], []byte{0, 255, 254})
	for level, size := range [][2]int{{37, 9}, {29, 8}, {11, 3}} {
		t.Run(fmt.Sprintf("O%d", level), func(t *testing.T) {
			listing, compiled := compileListingAtLevel(t, string(source), sap1.Level(level))
			if again, _ := compileListingAtLevel(t, string(source), sap1.Level(level)); listing != again {
				t.Fatal("listing is nondeterministic")
			}
			program := readListing(t, listing)
			code, data := compiled.Size()
			if code != size[0] || data != size[1] || len(program.code) != code || len(program.data) != data {
				t.Fatalf("reported size %d + %d, listing size %d + %d, want %v", code, data, len(program.code), len(program.data), size)
			}
			got, halted, _ := program.execute(9000)
			if halted || len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
				t.Fatalf("reference program did not produce the expected sequence across wraparound (outputs %d, halted %v)", len(got), halted)
			}
		})
	}
}

func TestFitBoundary(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want []bool
	}{
		{"folds to 16", strings.Repeat("print(7); ", 6) + "if (true) { print(254 + 1); }", []bool{false, true, true}},
		{"first fits at O2", "let x = 0; let step = 1; while (x < 3) { print(x); x = x + step; }", []bool{false, false, true}},
		{"17 stays oversized", strings.Repeat("print(7); print(8); ", 4), []bool{false, false, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for level, want := range tc.want {
				listing, compiled := compileListingAtLevel(t, "func main() { "+tc.body+" }", sap1.Level(level))
				program := readListing(t, listing)
				code, data := compiled.Size()
				if code != len(program.code) || data != len(program.data) || (code+data <= 16) != want {
					t.Fatalf("O%d reported %d + %d, listing has %d + %d, want fit %v", level, code, data, len(program.code), len(program.data), want)
				}
				if tc.name == "folds to 16" && level == int(sap1.O1) && code+data != 16 {
					t.Fatalf("O1 uses %d bytes, want exactly 16", code+data)
				}
			}
		})
	}
}

func TestEmptyInfiniteLoop(t *testing.T) {
	for _, level := range []sap1.Level{sap1.O0, sap1.O1, sap1.O2} {
		listing, _ := compileListingAtLevel(t, "func main() { while (true) {} print(9); }", level)
		if out, halted, _ := readListing(t, listing).execute(100); halted || len(out) != 0 {
			t.Fatalf("O%d halted %v with output %v", level, halted, out)
		}
	}
}

func TestOptimizedFallthrough(t *testing.T) {
	listing, _ := compileListingAtLevel(t, "func main() { let x = 0; if (x < 1) { print(7); } else { print(8); } }", sap1.O1)
	program := readListing(t, listing)
	for i, inst := range program.code {
		if inst.op == "JC" && program.code[i+1].op == "LAI" && program.code[i+1].operand == "0x7" {
			return
		}
	}
	t.Fatalf("carry-clear path should fall through into the then block\n%s", listing)
}

func TestOptimizedData(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		level      sap1.Level
		data       int
		output     []byte
	}{
		{"pool equal literals", "print(255); print(255);", sap1.O1, 1, []byte{255, 255}},
		{"remove unused store and slot", "let x = 3; x = 7; print(x);", sap1.O2, 0, []byte{7}},
		{"share disjoint mutable slots", "let a = 41; if (a == 41) { print(a); } let b = 42; if (b == 42) { print(b); }", sap1.O2, 3, []byte{41, 42}},
		{"keep overlapping initialized slots", "let a = 41; let b = 42; if (a == 41) { print(b); }", sap1.O2, 3, []byte{42}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listing, _ := compileListingAtLevel(t, "func main() { "+tc.body+" }", tc.level)
			program := readListing(t, listing)
			out, halted, _ := program.execute(500)
			if len(program.data) != tc.data || !halted || !slices.Equal(out, tc.output) {
				t.Fatalf("data %d, output %v, halted %v; want %d data bytes, %v and halt\n%s",
					len(program.data), out, halted, tc.data, tc.output, listing)
			}
		})
	}
}

func TestRejectInvalidSource(t *testing.T) {
	tests := []struct {
		body    string
		message string
	}{
		{"print(256);", "0..255"},
		{"print(" + strings.Repeat("9", 100) + ");", "0..255"},
		{"print(0001000);", "0..255"},
		{"let x = x;", "missing reference"},
		{"x = 0;", "missing reference"},
		{"if (true) { let x = 0; } print(x);", "missing reference"},
		{"let x = 1; let x = 2;", "duplicate declaration"},
		{"let x = true; x = 0;", "binding's type"},
		{"let x = true; let y = ((x)); print(y);", "print requires"},
		{"print(false);", "print requires"},
		{"if (1) {}", "if requires"},
		{"while (1) {}", "while requires"},
		{"let x = !0;", "Bool operand"},
		{"let x = true + 1;", "U8 operands"},
		{"let x = true - 1;", "U8 operands"},
		{"let x = true == false;", "U8 operands"},
		{"let x = true != false;", "U8 operands"},
		{"let x = true < false;", "U8 operands"},
		{"let x = true && 1;", "Bool operands"},
		{"return; print(false);", "print requires"},
		{"print(0)", ""},
		{"let x = 1 < 2 < 3;", ""},
		{"return 1;", ""},
		{"print(0); } func main() {", ""},
	}
	for _, tc := range tests {
		t.Run(tc.body, func(t *testing.T) {
			for _, level := range []sap1.Level{sap1.O0, sap1.O1, sap1.O2} {
				result := CompileAtLevel([]byte("func main() { "+tc.body+" }"), level)
				if result.IsOk() {
					t.Fatalf("O%d compiled invalid source successfully", level)
				}
				if tc.message != "" && !strings.Contains(messages(result.Error().UnwrapOr(build.Diagnostics{})), tc.message) {
					t.Fatalf("O%d diagnostic %q does not contain %q", level, messages(result.Error().UnwrapOr(build.Diagnostics{})), tc.message)
				}
			}
		})
	}
}

func messages(diagnostics build.Diagnostics) string {
	return lean.FoldList(diagnostics, "", func(d build.Diagnostic, text string) string { return text + d.Message + "\n" })
}

func compileListing(t *testing.T, source string) string {
	t.Helper()
	listing, _ := compileListingAtLevel(t, source, sap1.O0)
	return listing
}

func compileListingAtLevel(t *testing.T, source string, level sap1.Level) (string, sap1.Program) {
	t.Helper()
	result := CompileAtLevel([]byte(source), level)
	if !result.IsOk() {
		t.Fatal(messages(result.Error().UnwrapOr(build.Diagnostics{})))
	}
	var out bytes.Buffer
	program := result.Value().UnwrapOr(sap1.Program{})
	if err := program.WriteAssembly(&out); err != nil {
		t.Fatal(err)
	}
	return out.String(), program
}

type testInstruction struct{ op, operand string }
type testMachine struct {
	code   []testInstruction
	labels map[string]int
	data   map[string]byte
}

func readListing(t *testing.T, listing string) testMachine {
	t.Helper()
	sections := strings.Split(listing, ".data\n")
	if len(sections) != 2 || !strings.HasPrefix(sections[0], ".text\n") {
		t.Fatalf("missing assembly sections\n%s", listing)
	}
	p := testMachine{labels: make(map[string]int), data: make(map[string]byte)}
	for _, line := range strings.Split(strings.TrimSpace(sections[0][len(".text\n"):]), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 1 && strings.HasSuffix(fields[0], ":") {
			name := strings.TrimSuffix(fields[0], ":")
			if _, exists := p.labels[name]; exists {
				t.Fatalf("duplicate label %s", name)
			}
			p.labels[name] = len(p.code)
			continue
		}
		switch len(fields) {
		case 1:
			p.code = append(p.code, testInstruction{op: fields[0]})
		case 2:
			p.code = append(p.code, testInstruction{op: fields[0], operand: fields[1]})
		default:
			t.Fatalf("invalid instruction %q", line)
		}
	}
	for line := range strings.SplitSeq(sections[1], "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 3 || fields[1] != ".byte" || !strings.HasSuffix(fields[0], ":") {
			t.Fatalf("invalid data line %q", line)
		}
		name := strings.TrimSuffix(fields[0], ":")
		if _, exists := p.data[name]; exists {
			t.Fatalf("duplicate data symbol %s", name)
		}
		if _, exists := p.labels[name]; exists {
			t.Fatalf("overlapping code and data symbol %s", name)
		}
		p.data[name] = readByte(t, fields[2], 8)
	}
	for i, inst := range p.code {
		switch inst.op {
		case "STA", "LAM", "ADD", "SUB":
			if _, ok := p.data[inst.operand]; !ok {
				t.Fatalf("%s has unknown data operand %q", inst.op, inst.operand)
			}
		case "LAI":
			readByte(t, inst.operand, 4)
		case "JZ", "JC":
			if i == 0 || p.code[i-1].op != "SUB" {
				t.Fatalf("instruction %d branches on stale flags", i)
			}
			fallthrough
		case "JMP":
			if target, ok := p.labels[inst.operand]; !ok || target >= len(p.code) {
				t.Fatalf("bad jump target %q", inst.operand)
			}
		case "OUT", "HLT":
			if inst.operand != "" {
				t.Fatalf("unexpected operand on %s", inst.op)
			}
		default:
			t.Fatalf("invalid opcode %q", inst.op)
		}
	}
	for _, next := range p.labels {
		if next >= len(p.code) {
			t.Fatalf("label at instruction %d points outside code", next)
		}
		if op := p.code[next].op; op == "JZ" || op == "JC" {
			t.Fatalf("label at instruction %d skips the flag producer", next)
		}
	}
	if last := p.code[len(p.code)-1].op; last != "HLT" && last != "JMP" {
		t.Fatal("code falls into data")
	}
	return p
}

func readByte(t *testing.T, value string, bits int) byte {
	t.Helper()
	parsed, err := strconv.ParseUint(value, 0, bits)
	if err != nil {
		t.Fatalf("invalid %d-bit value %q", bits, value)
	}
	return byte(parsed)
}

func (p testMachine) execute(stepLimit int) (out []byte, halted bool, carryBranches int) {
	var a byte
	var carry, zero bool
	pc := 0
	for range stepLimit {
		inst := p.code[pc]
		pc++
		switch inst.op {
		case "LAM":
			a = p.data[inst.operand]
		case "STA":
			p.data[inst.operand] = a
		case "LAI":
			value, _ := strconv.ParseUint(inst.operand, 0, 4)
			a = byte(value)
		case "ADD":
			sum := uint16(a) + uint16(p.data[inst.operand])
			a, carry = byte(sum), sum > 255
			zero = a == 0
		case "SUB":
			rhs := p.data[inst.operand]
			a, carry = a-rhs, a >= rhs
			zero = a == 0
		case "JZ":
			if zero {
				pc = p.labels[inst.operand]
			}
		case "JC":
			carryBranches++
			if carry {
				pc = p.labels[inst.operand]
			}
		case "JMP":
			pc = p.labels[inst.operand]
		case "OUT":
			out = append(out, a)
		case "HLT":
			return out, true, carryBranches
		}
	}
	return out, false, carryBranches
}
