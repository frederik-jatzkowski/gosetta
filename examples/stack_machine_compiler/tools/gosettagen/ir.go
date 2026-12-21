//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
)

func main() {
	if err := ir.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
