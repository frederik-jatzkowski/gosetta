package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		source string
		status int
	}{
		{"valid", "func main() { print(7); }", 0},
		{"invalid", "func main() { print(7); print(true); }", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "program.sap")
			if err := os.WriteFile(path, []byte(tc.source), 0600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			if status := run([]string{path}, &stdout, &stderr); status != tc.status {
				t.Fatalf("status = %d, want %d; stderr: %s", status, tc.status, &stderr)
			}
			if tc.status == 0 {
				const listing = ".text\nL0:\n  LAI 0x7\n  STA D1\n  LAM D1\n  OUT\n  HLT\n.data\nD0: .byte 0x00\nD1: .byte 0x00\n"
				if stdout.String() != listing || stderr.Len() != 0 {
					t.Fatalf("stdout = %q, stderr = %q", &stdout, &stderr)
				}
			} else if stdout.Len() != 0 || !strings.Contains(stderr.String(), "print requires a U8 value") {
				t.Fatalf("stdout = %q, stderr = %q", &stdout, &stderr)
			}
		})
	}
}
