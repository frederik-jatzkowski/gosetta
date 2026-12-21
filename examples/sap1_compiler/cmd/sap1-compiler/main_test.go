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
				const listing = ".text\nL0:\n  LAI 0x7\n  OUT\n  HLT\n.data\n"
				if stdout.String() != listing || stderr.Len() != 0 {
					t.Fatalf("stdout = %q, stderr = %q", &stdout, &stderr)
				}
			} else if stdout.Len() != 0 || !strings.Contains(stderr.String(), "print requires a U8 value") {
				t.Fatalf("stdout = %q, stderr = %q", &stdout, &stderr)
			}
		})
	}
}

func TestOptimizationFlags(t *testing.T) {
	const source = "func main() { if (true) { print(255 + 1); } }"
	path := filepath.Join(t.TempDir(), "program.sap")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	var baseline, diagnostics bytes.Buffer
	if status := run([]string{path}, &baseline, &diagnostics); status != 0 || diagnostics.Len() != 0 {
		t.Fatalf("baseline status %d, stderr %q", status, &diagnostics)
	}
	for _, tc := range []struct {
		flag, report string
	}{
		{"-O0", "14 instruction bytes, 4 data bytes, 18 total bytes (fits in 16 bytes: false)\n"},
		{"-O1", "3 instruction bytes, 0 data bytes, 3 total bytes (fits in 16 bytes: true)\n"},
		{"-O2", "3 instruction bytes, 0 data bytes, 3 total bytes (fits in 16 bytes: true)\n"},
	} {
		t.Run(tc.flag, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if status := run([]string{tc.flag, path}, &out, &errOut); status != 0 || errOut.String() != tc.report {
				t.Fatalf("status %d, stderr %q; want status 0 and %q", status, &errOut, tc.report)
			}
			if tc.flag == "-O0" && out.String() != baseline.String() {
				t.Fatalf("explicit -O0 changed baseline assembly\n%s", &out)
			}
			if !strings.HasPrefix(out.String(), ".text\n") || !strings.Contains(out.String(), ".data\n") {
				t.Fatalf("missing symbolic assembly sections\n%s", &out)
			}
		})
	}
	for _, args := range [][]string{{"-O3", path}, {"-O0", "-O1", path}, {"-O2"}, {path, "-O1"}} {
		var out, errOut bytes.Buffer
		if status := run(args, &out, &errOut); status != 2 || out.Len() != 0 || !strings.HasPrefix(errOut.String(), "usage:") {
			t.Fatalf("args %v: status %d, stdout %q, stderr %q", args, status, &out, &errOut)
		}
	}
}
