package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/frederik-jatzkowski/gosetta"
)

func install(t *testing.T, args ...string) {
	t.Helper()
	cmd := installCommand()
	cmd.SetArgs(args)
	cmd.SetOut(io.Discard)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestInstallLeanSkill(t *testing.T) {
	t.Chdir(t.TempDir())
	base, lean := filepath.FromSlash(skillPath+"/SKILL.md"), filepath.FromSlash(leanSkillPath+"/SKILL.md")
	install(t)
	if _, err := os.Stat(base); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(lean); !os.IsNotExist(err) {
		t.Errorf("the Lean skill was installed without --lean: %v", err)
	}
	install(t, "--lean")
	if _, err := os.Stat(lean); err != nil {
		t.Error(err)
	}
}

func TestInstallSkillOverwrites(t *testing.T) {
	t.Chdir(t.TempDir())
	name := skillPath + "/SKILL.md"
	if err := os.MkdirAll(filepath.FromSlash(skillPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.FromSlash(name), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	install(t)
	got, err := os.ReadFile(filepath.FromSlash(name))
	if err != nil {
		t.Fatal(err)
	}
	want, err := gosetta.Skills.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("the outdated skill was not replaced")
	}
}
