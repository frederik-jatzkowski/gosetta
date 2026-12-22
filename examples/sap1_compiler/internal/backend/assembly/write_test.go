package assembly

import (
	"bytes"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

func TestWriteFallthrough(t *testing.T) {
	entry := machine.Label{Block: 1}
	next := machine.Label{Block: 2}
	last := machine.Label{Block: 3}
	empty := lean.List[machine.Instruction]{}
	data := lean.List[machine.Data]{}
	tail := lean.Cons(machine.MakeBlock(next, empty, machine.MakeHalt()),
		lean.Cons(machine.MakeBlock(last, empty, machine.MakeHalt()), lean.List[machine.Block]{}))
	for _, tt := range []struct {
		name   string
		target machine.Label
		valid  bool
	}{
		{"next block", next, true},
		{"skips block", last, false},
		{"unknown label", machine.Label{Block: 4}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			head := machine.MakeFragment(lean.Cons(machine.MakeBlock(entry, empty, machine.MakeFallthrough(tt.target)), lean.List[machine.Block]{}), data)
			program := machine.MakeProgram(lean.Cons(head, lean.Cons(machine.MakeFragment(tail, data), lean.List[machine.Fragment]{})))
			var out bytes.Buffer
			err := Write(&out, program)
			if (err == nil) != tt.valid {
				t.Fatalf("unexpected assembly result: %v", err)
			}
			if tt.valid && !strings.Contains(out.String(), "L0:\nL1:\n  HLT") {
				t.Fatalf("fallthrough emitted an instruction: %q", out.String())
			}
		})
	}
}
