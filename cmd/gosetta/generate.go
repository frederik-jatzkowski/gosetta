package main

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/gowriter"
	"github.com/frederik-jatzkowski/gosetta/internal/specload"
)

func generateCommand() *cobra.Command {
	var check bool
	command := &cobra.Command{
		Use:   "generate <packages>",
		Short: "Generate the compiler stages that the specs in the packages describe",
		Long: `Generate reads the function Spec of each package and writes its files, together
with the enums of go-lean. Specs of other packages in the module are included if
a spec depends on them. Nothing is written if any spec fails.

Generated files that no longer belong to a spec are deleted.`,
		Example: "  gosetta generate ./...",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, patterns []string) error {
			return generate(cmd, ".", patterns, check)
		},
	}
	command.Flags().BoolVar(&check, "check", false, "write nothing and fail if generated files are missing, outdated or left over")
	return command
}

func generate(cmd *cobra.Command, dir string, patterns []string, check bool) error {
	root, changes, err := specload.Plan(dir, patterns...)
	if err != nil {
		return err
	}
	created, updated, deleted := "Created", "Updated", "Deleted"
	if check {
		created, updated, deleted = "Missing", "Outdated", "Left over"
	} else if err := gowriter.Apply(root, changes); err != nil {
		return err
	}
	for _, change := range changes {
		action := updated
		switch {
		case change.Old == nil:
			action = created
		case change.New == nil:
			action = deleted
		}
		fmt.Fprintln(cmd.OutOrStdout(), action, filepath.ToSlash(change.Path))
	}
	if check && len(changes) != 0 {
		return errors.New("generated files are not up to date")
	}
	return nil
}
