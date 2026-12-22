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

func TestOptimizationLevel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "program.sap")
	if err := os.WriteFile(path, []byte("func main() { print(7); }"), 0600); err != nil {
		t.Fatal(err)
	}
	var baseline string
	for _, level := range []string{"", "-O=0", "-O=1", "-O=2", "-O=3"} {
		args := []string{path}
		if level != "" {
			args = []string{level, path}
		}
		var stdout, stderr bytes.Buffer
		status := run(args, &stdout, &stderr)
		switch level {
		case "-O=3":
			if status != 2 || !strings.Contains(stderr.String(), "invalid optimization level") {
				t.Fatalf("invalid level returned %d, stderr = %q", status, &stderr)
			}
		default:
			if status != 0 || stderr.Len() != 0 {
				t.Fatalf("%q returned %d, stderr = %q", level, status, &stderr)
			}
			switch level {
			case "":
				baseline = stdout.String()
			case "-O=0":
				if stdout.String() != baseline {
					t.Fatal("the default level should match -O=0")
				}
			case "-O=1", "-O=2":
				if strings.Count(stdout.String(), ".byte") != strings.Count(baseline, ".byte")-1 {
					t.Fatalf("%q should remove the unused zero slot", level)
				}
			}
		}
	}
}

func TestOptimizedReference(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "reference.sap")
	var listings []string
	for _, level := range []string{"-O=0", "-O=1", "-O=2"} {
		var stdout, stderr bytes.Buffer
		if status := run([]string{level, path}, &stdout, &stderr); status != 0 {
			t.Fatalf("%s returned %d, stderr = %q", level, status, &stderr)
		}
		listings = append(listings, stdout.String())
	}
	if listings[0] == listings[1] {
		t.Fatal("expected branch folding to change the listing")
	}
	if listings[1] != listings[2] {
		t.Fatal("expected one round and fixed-point iteration to produce the same listing")
	}
}
