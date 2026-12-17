package loweredmodel

import (
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
)

func TestPushU8ConvertsEveryAcceptedLiteral(t *testing.T) {
	for value := int64(0); value <= 255; value++ {
		push := pushU8(value).Case().(ir.PushU8)
		if int64(push.Value) != value {
			t.Fatalf("pushU8(%d) emitted %d", value, push.Value)
		}
	}
}
