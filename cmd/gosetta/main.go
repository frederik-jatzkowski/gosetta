package main

import (
	"errors"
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
		Short: "Install the Gosetta skill in the current project's .agents directory",
		Args:  cobra.NoArgs,
		RunE:  installSkill,
	})
	root.AddCommand(skills)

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
		file, err := project.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			info, err := project.Stat(target)
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("%s is not a regular file", path)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Kept", path)
			return nil
		}
		if err != nil {
			return err
		}
		_, writeErr := file.Write(content)
		if err := errors.Join(writeErr, file.Close()); err != nil {
			return errors.Join(err, project.Remove(target))
		}
		fmt.Fprintln(cmd.OutOrStdout(), "Created", path)
		return nil
	})
}
