package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/frederik-jatzkowski/gosetta"
	"github.com/spf13/cobra"
)

const skillPath = ".agents/skills/gosetta"

func main() {
	root := &cobra.Command{
		Use:          "gosetta",
		Short:        "Tools for Gosetta compiler projects",
		SilenceUsage: true,
	}
	skills := &cobra.Command{Use: "skills", Short: "Manage Gosetta agent skills"}
	skills.AddCommand(&cobra.Command{
		Use:   "install",
		Short: "Install or update the Gosetta skill in the current project's .agents directory",
		Args:  cobra.NoArgs,
		RunE:  installSkill,
	})
	root.AddCommand(skills, generateCommand())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func installSkill(cmd *cobra.Command, _ []string) error {
	project, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer project.Close()

	return fs.WalkDir(gosetta.Skills, skillPath, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.FromSlash(path)
		if entry.IsDir() {
			return project.MkdirAll(target, 0o755)
		}
		content, err := gosetta.Skills.ReadFile(path)
		if err != nil {
			return err
		}
		if err := project.WriteFile(target, content, 0o644); err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), "Installed", path)
		return nil
	})
}
