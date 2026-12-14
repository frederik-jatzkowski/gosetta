package gowriter

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnumAndASTRollbackTogether(t *testing.T) {
	dir := t.TempDir()
	const initialAST = "package syntax\n\ntype Before struct{}\n"
	const nextAST = "package syntax\n\ntype After struct{}\n"
	build := func(source string) func() ([]SourceFile, error) {
		return func() ([]SourceFile, error) {
			return []SourceFile{{Filename: "ast_gen.go", Source: source}}, nil
		}
	}
	emit := func(name string) func(string) error {
		return func(scratch string) error {
			return os.WriteFile(filepath.Join(scratch, leanEnumFile), []byte(string(leanEnumHeader)+"\n\npackage syntax\n\ntype "+name+" struct{}\n"), 0644)
		}
	}
	if err := Update(dir, "syntax", build(initialAST), emit("OldEnum")); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"ast_gen.go": initialAST, leanEnumFile: "type OldEnum struct{}"}
	if err := Update(dir, "syntax", build(nextAST), func(string) error { return errors.New("generation refused") }); err == nil {
		t.Fatal("expected enum generation to fail")
	}
	for name, content := range want {
		body, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !strings.Contains(string(body), content) {
			t.Fatalf("%s after rollback = %s, %v", name, body, err)
		}
	}
	if err := Update(dir, "syntax", build(nextAST), emit("NewEnum")); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"ast_gen.go": nextAST, leanEnumFile: "type NewEnum struct{}"} {
		body, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !strings.Contains(string(body), content) {
			t.Fatalf("%s after replacement = %s, %v", name, body, err)
		}
	}
}
