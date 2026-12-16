//go:build gosetta

package main

import (
	"fmt"
	"os"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/tokens"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func main() {
	composer := gosetta.NewComposerFactory().Composer(".", "examples/stack_machine_compiler/internal")
	if err := composer.Register(gosetta.Stage{Name: "tokens", Package: "tokens", Builder: tokens.Spec()}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(composer.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
