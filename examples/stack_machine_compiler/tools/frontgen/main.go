//go:build gosetta

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/tooling"
)

func main() { tooling.Run(tooling.Frontend()) }
