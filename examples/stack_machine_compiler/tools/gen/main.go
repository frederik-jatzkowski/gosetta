//go:build gosetta

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/constfold"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/lowered"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/tooling"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
)

func main() {
	tooling.Run(append(tooling.Frontend(), typed.Stage(), constfold.Stage(), lowered.Stage()))
}
