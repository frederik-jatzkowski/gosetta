package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/frederik-jatzkowski/gosetta"
	"github.com/spf13/cobra"
)

func TestInstallSkillOverwrites(t *testing.T) {
	t.Chdir(t.TempDir())
	name := skillPath + "/SKILL.md"
	if err := os.MkdirAll(filepath.FromSlash(skillPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.FromSlash(name), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := installSkill(&cobra.Command{}, nil); err != nil {
		t.Fatal(err)
	}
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
